package dal

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/model"
	"github.com/cloudwego/biz-demo/gomall/app/product/conf"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/product"
	"github.com/dgraph-io/ristretto"
	"github.com/olivere/elastic/v7"
	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/singleflight"
	"gorm.io/gorm"
	"math/rand"
	"strconv"
	"strings"
	"sync"
	"time"
)

var sf *singleflight.Group
var once sync.Once

func GetSf() *singleflight.Group {
	once.Do(func() {
		sf = &singleflight.Group{}
	})
	return sf
}

type ProductQuery struct {
	db *gorm.DB
}

func NewProductQuery(db *gorm.DB) ProductQuery {
	return ProductQuery{db: db}
}
func (p ProductQuery) GetById(ctx context.Context, productId int) (product *model.Product, err error) {
	err = p.db.WithContext(ctx).
		Model(&model.Product{}).
		Where(&model.Product{Base: model.Base{ID: productId}}).
		First(&product).Error
	return
}
func (p ProductQuery) GetProductsByCategoryName(ctx context.Context, name string, page, pageSize int) (res []*model.ProductOverview, total int64, err error) {

	offset := (page - 1) * pageSize

	err = p.db.WithContext(ctx).
		Table("products p").
		Joins("JOIN shops s ON s.id = p.shop_id").
		Joins("JOIN product_categories pc ON pc.product_id = p.id").
		Joins("JOIN categories c ON c.id = pc.category_id").
		Where("c.name = ?", name).
		Count(&total).Error
	if err != nil {
		return
	}

	err = p.db.WithContext(ctx).
		Table("products p").
		Select("p.*, s.name as shop_name").
		Joins("JOIN shops s ON s.id = p.shop_id").
		Joins("JOIN product_categories pc ON pc.product_id = p.id").
		Joins("JOIN categories c ON c.id = pc.category_id").
		Order("p.id DESC").
		Offset(offset).
		Limit(pageSize).
		Scan(&res).Error

	return
}

type LogicalExpireValue[T any] struct {
	Data     T     `json:"data"`
	ExpireAt int64 `json:"expire_at"` // 逻辑过期时间（Unix 秒）
}
type CachedProductQuery struct {
	ProductQuery ProductQuery
	cacheClient  *redis.Client
	sf           *singleflight.Group
	prefix       string
}

type localProductEntry struct {
	product *model.Product
	version int64
}

var (
	localProductCache     *ristretto.Cache
	localProductCacheOnce sync.Once
	localProductTTL       = 30 * time.Second
	localProductTTLJitter = 10 * time.Second
)

func initLocalProductCache() {
	localProductCacheOnce.Do(func() {
		cache, err := ristretto.NewCache(&ristretto.Config{
			NumCounters: 10000,
			MaxCost:     1 << 20, // ~1MB, adjust if needed
			BufferItems: 64,
		})
		if err == nil {
			localProductCache = cache
		}
	})
}

func getLocalProduct(productId int) *model.Product {
	initLocalProductCache()
	if localProductCache == nil {
		return nil
	}
	if v, ok := localProductCache.Get(productId); ok {
		if entry, ok := v.(localProductEntry); ok {
			return entry.product
		}
	}
	return nil
}

func setLocalProduct(product *model.Product) {
	if product == nil {
		return
	}
	initLocalProductCache()
	if localProductCache == nil {
		return
	}
	entry := localProductEntry{product: product, version: product.Version}
	// Ristretto TTL with small jitter to avoid stampede
	ttl := localProductTTL + time.Duration(rand.Int63n(int64(localProductTTLJitter)))
	_ = localProductCache.SetWithTTL(product.ID, entry, 1, ttl)
}

func SetLocalProductCache(product *model.Product) {
	setLocalProduct(product)
}

func NewCachedProductQuery(pq ProductQuery, cacheClient *redis.Client, sf *singleflight.Group) *CachedProductQuery {
	return &CachedProductQuery{ProductQuery: pq, cacheClient: cacheClient, sf: sf, prefix: "cloudwego_shop"}
}

// 1.实现了逻辑过期。
func (c *CachedProductQuery) GetById(ctx context.Context, productId int) (*model.Product, error) {
	cacheKey := fmt.Sprintf("%s:product_%d", c.prefix, productId)

	if p := getLocalProduct(productId); p != nil {
		return p, nil
	}

	// 1. 查缓存
	val, err := c.cacheClient.Get(ctx, cacheKey).Bytes()
	if err != nil {
		// 缓存不存在，正常回源
		return c.loadAndSet(ctx, cacheKey, productId)
	}

	// 2. 反序列化
	var wrapper LogicalExpireValue[*model.Product]
	if err := json.Unmarshal(val, &wrapper); err != nil {
		// 缓存损坏，回源
		return c.loadAndSet(ctx, cacheKey, productId)
	}

	now := time.Now().Unix()

	// 3. 未逻辑过期
	if wrapper.ExpireAt > now {
		setLocalProduct(wrapper.Data)
		return wrapper.Data, nil
	}

	// 4. 已逻辑过期 —— 返回旧值 + 异步刷新
	go c.asyncRefresh(ctx, cacheKey, productId)

	return wrapper.Data, nil
}

// singleflight避免缓存击穿
func (c *CachedProductQuery) loadAndSet(
	ctx context.Context,
	cacheKey string,
	productId int,
) (*model.Product, error) {

	// singleflight 防止并发回源
	v, err, _ := c.sf.Do(cacheKey, func() (interface{}, error) {
		// double check
		if val, err := c.cacheClient.Get(ctx, cacheKey).Bytes(); err == nil {
			var w LogicalExpireValue[*model.Product]
			if json.Unmarshal(val, &w) == nil && w.ExpireAt > time.Now().Unix() {
				return w.Data, nil
			}
		}

		// 查 DB
		product, err := c.ProductQuery.GetById(ctx, productId)
		if err != nil {
			return nil, err
		}

		// 写缓存
		c.setLogicalExpire(ctx, cacheKey, product)

		return product, nil
	})

	if err != nil {
		return nil, err
	}
	return v.(*model.Product), nil
}

func (c *CachedProductQuery) asyncRefresh(ctx context.Context, cacheKey string, productId int) {
	_, _, _ = c.sf.Do(cacheKey+":refresh", func() (interface{}, error) {
		product, err := c.ProductQuery.GetById(ctx, productId)
		if err != nil {
			return nil, err
		}

		c.setLogicalExpire(ctx, cacheKey, product)
		return nil, nil
	})
}
func (c *CachedProductQuery) setLogicalExpire(
	ctx context.Context,
	cacheKey string,
	product *model.Product,
) {
	wrapper := LogicalExpireValue[*model.Product]{
		Data:     product,
		ExpireAt: time.Now().Add(30 * time.Minute).Unix(), // 逻辑过期时间
	}

	val, err := json.Marshal(wrapper)
	if err != nil {
		return
	}

	// Redis TTL 设得更长
	ttl := time.Hour + time.Duration(rand.Int63n(int64(10*time.Minute)))

	_ = c.cacheClient.Set(ctx, cacheKey, val, ttl)
	versionKey := fmt.Sprintf("%s:product_ver_%d", c.prefix, product.ID)
	_ = c.cacheClient.Set(ctx, versionKey, product.Version, ttl)
	setLocalProduct(product)
}

type ESProductQuery struct {
	db *gorm.DB
	es *elastic.Client
}

func NewESProductQuery(db *gorm.DB, es *elastic.Client) *ESProductQuery {
	return &ESProductQuery{db: db, es: es}
}

func (q *ESProductQuery) BatchGetProductById(ctx context.Context, productIds []int64) ([]*model.Product, error) {
	mgetSvc := q.es.MultiGet()
	for _, id := range productIds {
		mgetSvc.Add(elastic.NewMultiGetItem().
			Index(conf.GetConf().ElasticSearch.Index).
			Id(strconv.FormatInt(id, 10)))
	}
	rsp, err := mgetSvc.Do(ctx)
	if err != nil {
		return nil, err
	}
	entities := make([]*model.Product, 0)
	for _, doc := range rsp.Docs {
		var entity *model.Product
		if err := json.Unmarshal(doc.Source, &entity); err != nil {
			return nil, err
		}
		entities = append(entities, entity)
	}
	return entities, nil
}

func (q *ESProductQuery) SearchProduct(ctx context.Context, req *product.SearchProductsReq) ([]*product.SearchedProduct, int64, error) {
	page := int(req.Page)
	pageSize := int(req.PageSize)
	offset := (page - 1) * pageSize
	boolQuery := elastic.NewBoolQuery()
	hasCondition := false

	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = strings.TrimSpace(req.Query)
	}
	if name != "" {
		boolQuery.Must(elastic.NewMatchQuery("title", name))
		hasCondition = true
	}
	brand := strings.TrimSpace(req.Brand)
	if brand != "" {
		boolQuery.Must(elastic.NewMatchQuery("brand", brand))
		hasCondition = true
	}
	if req.MinPrice > 0 || req.MaxPrice > 0 {
		rangeQuery := elastic.NewRangeQuery("price")
		if req.MinPrice > 0 {
			rangeQuery = rangeQuery.Gte(req.MinPrice)
		}
		if req.MaxPrice > 0 {
			rangeQuery = rangeQuery.Lte(req.MaxPrice)
		}
		boolQuery.Must(rangeQuery)
		hasCondition = true
	}

	if !hasCondition {
		boolQuery = elastic.NewBoolQuery().Must(elastic.NewMatchAllQuery())
	}
	searchResult, err := q.es.Search().
		Index(conf.GetConf().ElasticSearch.Index).
		Query(boolQuery).
		Size(pageSize).
		From(offset).
		Do(ctx)
	if err != nil {
		return nil, 0, err
	}
	if searchResult.Hits.TotalHits.Value <= 0 || len(searchResult.Hits.Hits) <= 0 {
		return nil, 0, nil
	}
	ret := make([]*product.SearchedProduct, 0)
	for _, hit := range searchResult.Hits.Hits {
		m := map[string]interface{}{}
		if err := json.Unmarshal(hit.Source, &m); err != nil {
			return nil, 0, err
		}
		images := []string{}
		for _, v := range m["images"].([]interface{}) {
			images = append(images, v.(string))
		}
		entity := &product.SearchedProduct{
			Title:     m["title"].(string),
			ShopName:  m["shop_name"].(string),
			Images:    images,
			Price:     float32(m["price"].(float64)),
			RealSales: int32(m["real_sales"].(float64)),
			Procity:   m["procity"].(string),
		}
		id, _ := strconv.Atoi(strings.Trim(hit.Id, "product"))
		entity.Id = uint32(id)
		ret = append(ret, entity)
	}
	return ret, searchResult.Hits.TotalHits.Value, nil
}
