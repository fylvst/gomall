package dal

import (
	"context"
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/model"
	"gorm.io/gorm"
)

func GetShopById(db *gorm.DB, ctx context.Context, id int) (*model.Shop, error) {
	shop := &model.Shop{}
	if err := db.WithContext(ctx).Where("id=?", id).First(&shop).Error; err != nil {
		return nil, err
	}
	return shop, nil
}
