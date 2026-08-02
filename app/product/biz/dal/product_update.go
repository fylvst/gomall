package dal

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"strconv"
	"time"

	"github.com/cloudwego/biz-demo/gomall/app/product/biz/model"
	"github.com/cloudwego/biz-demo/gomall/app/product/conf"
	"github.com/cloudwego/biz-demo/gomall/common/datatypes"
	"github.com/olivere/elastic/v7"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ProductUpdate struct {
	db          *gorm.DB
	es          *elastic.Client
	cacheClient *redis.Client
	cachePrefix string
}

func NewProductUpdate(db *gorm.DB, es *elastic.Client, cacheClient *redis.Client) *ProductUpdate {
	return &ProductUpdate{db: db, es: es, cacheClient: cacheClient, cachePrefix: "cloudwego_shop"}
}
func (p *ProductUpdate) Add(ctx context.Context, product *model.Product) (int, error) {
	if product.Version == 0 {
		product.Version = 1
	}
	err := p.db.WithContext(ctx).Create(product).Error
	if err != nil {
		return 0, err
	}
	err = p.UpsertProductES(ctx, int64(product.ID), product)
	if err != nil {
		return product.ID, err
	}
	_ = p.updateCacheIfNewer(ctx, product)
	return product.ID, nil
}

func (p *ProductUpdate) UpsertProductES(ctx context.Context, productId int64, product *model.Product) error {
	_, err := p.es.Index().
		Index(conf.GetConf().ElasticSearch.Index).
		Id(strconv.FormatInt(productId, 10)).
		BodyJson(product).Do(ctx)
	return err
}

func (p *ProductUpdate) UpsertProductByDB(ctx context.Context, productId int64) error {
	product := &model.Product{}
	if err := p.db.WithContext(ctx).
		Model(model.Product{}).
		Where("id = ?", productId).
		First(&model.Product{}).Error; err != nil {
		return err
	}
	return p.UpsertProductES(ctx, int64(product.ID), product)
}

func (p *ProductUpdate) Update(ctx context.Context, id int64, updates map[string]interface{}) error {
	if id == 0 {
		return fmt.Errorf("product id is required")
	}

	payloadObj := model.ProductUpdatedPayload{
		ProductID: id,
	}

	payloadBytes, err := json.Marshal(payloadObj)
	if err != nil {
		return err
	}

	err = p.db.Transaction(func(tx *gorm.DB) error {
		var current model.Product
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Model(&model.Product{}).
			Where("id = ?", id).
			First(&current).Error; err != nil {
			return err
		}

		updates["version"] = current.Version + 1
		res := tx.Model(&model.Product{}).
			Where("id = ?", id).
			Updates(updates)
		if res.Error != nil {
			return res.Error
		}

		pb := &model.ProductOutbox{
			AggregateID: id,
			EventType:   "PRODUCT_UPDATED",
			Payload:     datatypes.JSONB{payloadBytes},
		}
		if err := tx.Model(model.ProductOutbox{}).Create(&pb).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("Transaction failed: %v", err.Error())
	}

	product := &model.Product{}
	if err := p.db.WithContext(ctx).Model(&model.Product{}).Where("id = ?", id).First(product).Error; err == nil {
		_ = p.updateCacheIfNewer(ctx, product)
	}
	return nil
}

func (p *ProductUpdate) updateCacheIfNewer(ctx context.Context, product *model.Product) error {
	if p.cacheClient == nil || product == nil {
		return nil
	}
	cacheKey := fmt.Sprintf("%s:product_%d", p.cachePrefix, product.ID)
	versionKey := fmt.Sprintf("%s:product_ver_%d", p.cachePrefix, product.ID)

	wrapper := LogicalExpireValue[*model.Product]{
		Data:     product,
		ExpireAt: time.Now().Add(30 * time.Minute).Unix(),
	}
	val, err := json.Marshal(wrapper)
	if err != nil {
		return err
	}

	ttl := time.Hour + time.Duration(rand.Int63n(int64(10*time.Minute)))
	ttlSeconds := int64(ttl / time.Second)

	const lua = `
local verKey = KEYS[1]
local dataKey = KEYS[2]
local newVer = tonumber(ARGV[1])
local ttl = tonumber(ARGV[2])
local data = ARGV[3]
local cur = tonumber(redis.call('GET', verKey) or '0')
if newVer <= cur then
  return 0
end
redis.call('SET', verKey, newVer, 'EX', ttl)
redis.call('SET', dataKey, data, 'EX', ttl)
return 1
`
	result, err := p.cacheClient.Eval(ctx, lua, []string{versionKey, cacheKey},
		strconv.FormatInt(product.Version, 10),
		strconv.FormatInt(ttlSeconds, 10),
		string(val),
	).Result()
	if err != nil {
		return err
	}
	if r, ok := result.(int64); ok && r == 1 {
		SetLocalProductCache(product)
	}
	return nil
}
