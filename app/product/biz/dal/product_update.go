package dal

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/model"
	"github.com/cloudwego/biz-demo/gomall/app/product/conf"
	"github.com/cloudwego/biz-demo/gomall/common/datatypes"
	"github.com/olivere/elastic/v7"
	"gorm.io/gorm"
	"strconv"
)

type ProductUpdate struct {
	db *gorm.DB
	es *elastic.Client
}

func NewProductUpdate(db *gorm.DB, es *elastic.Client) *ProductUpdate {
	return &ProductUpdate{db: db, es: es}
}
func (p *ProductUpdate) Add(ctx context.Context, product *model.Product) (int, error) {
	err := p.db.WithContext(ctx).Create(product).Error
	if err != nil {
		return 0, err
	}
	err = p.UpsertProductES(ctx, int64(product.ID), product)
	if err != nil {
		return product.ID, err
	}
	return product.ID, nil
}

func (p *ProductUpdate) UpsertProductES(ctx context.Context, productId int64, product *model.Product) error {
	_, err := p.es.Index().
		Index(conf.GetConf().ElasticSearch.Index).
		Id(strconv.FormatInt(productId, 10)).
		BodyJson(product).Refresh("true").Do(ctx)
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

func (p *ProductUpdate) Update(ctx context.Context, updates map[string]interface{}) error {
	payloadObj := model.ProductUpdatedPayload{
		ProductID: updates["id"].(int64),
	}

	payloadBytes, err := json.Marshal(payloadObj)
	if err != nil {
		return err
	}

	err = p.db.Transaction(func(tx *gorm.DB) error {
		// 更新商品
		if err := tx.Model(&model.Product{}).Where("id = ?", updates["id"]).Updates(updates).Error; err != nil {
			return err
		}
		// 写Outbox
		pb := &model.ProductOutbox{AggregateID: updates["id"].(int64), EventType: "PRODUCT_UPDATED", Payload: datatypes.JSONB{payloadBytes}}
		if err := tx.Model(model.ProductOutbox{}).Create(&pb).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("Transaction failed: %v", err.Error())
	} else {
		return nil
	}
}
