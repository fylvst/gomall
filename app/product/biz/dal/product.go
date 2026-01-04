package dal

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/model"
	"github.com/cloudwego/biz-demo/gomall/app/product/conf"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/product"
	"github.com/olivere/elastic/v7"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"strconv"
	"strings"
	"time"
)

type ProductUpdate struct {
	ctx context.Context
	db  *gorm.DB
	es  *elastic.Client
}

func NewProductUpdate(ctx context.Context, db *gorm.DB, es *elastic.Client) *ProductUpdate {
	return &ProductUpdate{ctx: ctx, db: db, es: es}
}
func (p *ProductUpdate) Add(product *model.Product) (int, error) {
	err := p.db.WithContext(p.ctx).Create(product).Error
	if err != nil {
		return 0, err
	}
	err = p.UpsertProductES(int64(product.ID), product)
	if err != nil {
		return product.ID, err
	}
	return product.ID, nil
}

func (p *ProductUpdate) UpsertProductES(productId int64, product *model.Product) error {
	_, err := p.es.Index().
		Index(conf.GetConf().ElasticSearch.Index).
		Id(strconv.FormatInt(productId, 10)).
		BodyJson(product).Refresh("true").Do(p.ctx)
	return err
}

type ProductQuery struct {
	ctx context.Context
	db  *gorm.DB
}

func (p ProductQuery) GetById(productId int) (product model.Product, err error) {
	err = p.db.WithContext(p.ctx).Model(&model.Product{}).Where(&model.Product{Base: model.Base{ID: productId}}).First(&product).Error
	return
}

func NewProductQuery(ctx context.Context, db *gorm.DB) ProductQuery {
	return ProductQuery{ctx: ctx, db: db}
}

type CachedProductQuery struct {
	productQuery ProductQuery
	cacheClient  *redis.Client
	prefix       string
}

func (c CachedProductQuery) GetById(productId int) (product model.Product, err error) {
	cacheKey := fmt.Sprintf("%s_%s_%d", c.prefix, "product_by_id", productId)
	cachedResult := c.cacheClient.Get(c.productQuery.ctx, cacheKey)

	err = func() error {
		err1 := cachedResult.Err()
		if err1 != nil {
			return err1
		}
		cachedResultByte, err2 := cachedResult.Bytes()
		if err2 != nil {
			return err2
		}
		err3 := json.Unmarshal(cachedResultByte, &product)
		if err3 != nil {
			return err3
		}
		return nil
	}()
	if err != nil {
		product, err = c.productQuery.GetById(productId)
		if err != nil {
			return model.Product{}, err
		}
		encoded, err := json.Marshal(product)
		if err != nil {
			return product, nil
		}
		_ = c.cacheClient.Set(c.productQuery.ctx, cacheKey, encoded, time.Hour)
	}
	return
}

func NewCachedProductQuery(pq ProductQuery, cacheClient *redis.Client) CachedProductQuery {
	return CachedProductQuery{productQuery: pq, cacheClient: cacheClient, prefix: "cloudwego_shop"}
}

type ESProductQuery struct {
	ctx context.Context
	db  *gorm.DB
	es  *elastic.Client
}

func NewESProductQuery(ctx context.Context, db *gorm.DB, es *elastic.Client) *ESProductQuery {
	return &ESProductQuery{ctx: ctx, db: db, es: es}
}

//todo:elasticsearch实现
func SearchProduct(db *gorm.DB, ctx context.Context, q string) (product []*model.Product, err error) {
	err = db.WithContext(ctx).Model(&model.Product{}).Find(&product, "name like ? or description like ?", "%"+q+"%", "%"+q+"%").Error
	return product, err
}

func (q *ESProductQuery) BatchGetProductById(productIds []int64) ([]*model.Product, error) {
	mgetSvc := q.es.MultiGet()
	for _, id := range productIds {
		mgetSvc.Add(elastic.NewMultiGetItem().
			Index(conf.GetConf().ElasticSearch.Index).
			Id(strconv.FormatInt(id, 10)))
	}
	rsp, err := mgetSvc.Do(q.ctx)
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

func (q *ESProductQuery) SearchProduct(query string, page, pageSize int) ([]*product.SearchedProduct, int64, error) {
	offset := (page - 1) * pageSize
	boolQuery := elastic.NewBoolQuery()
	boolQuery.Should(elastic.NewMatchQuery("title", query))
	searchResult, err := q.es.Search().
		Index(conf.GetConf().ElasticSearch.Index).
		Query(boolQuery).
		Size(pageSize).
		From(offset).
		Do(q.ctx)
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
