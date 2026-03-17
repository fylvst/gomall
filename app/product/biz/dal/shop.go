package dal

import (
	"context"
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/model"
	"gorm.io/gorm"
)

type ShopQuery struct {
	db *gorm.DB
}

func NewShopQuery(db *gorm.DB) *ShopQuery {
	return &ShopQuery{
		db: db,
	}
}
func (q *ShopQuery) GetShopById(ctx context.Context, id int) (*model.Shop, error) {
	shop := &model.Shop{}
	if err := q.db.WithContext(ctx).Where("id=?", id).First(&shop).Error; err != nil {
		return nil, err
	}
	return shop, nil
}
