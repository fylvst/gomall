package dal

import (
	"context"
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/model"
	"gorm.io/gorm"
)

func GetProductsByCategoryName(db *gorm.DB, ctx context.Context, name string, page, pageSize int) (products []*model.Product, total int64, err error) {
	cate := model.Category{}
	if err := db.WithContext(ctx).
		Model(&model.Category{}).
		Where("name = ?", name).
		First(&cate).Error; err != nil {
		return nil, 0, err
	}
	if err := db.WithContext(ctx).
		Model(&model.ProductCategory{}).
		Where("category_id = ?", cate.ID).
		Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * pageSize
	pcs := []*model.ProductCategory{}
	if err := db.WithContext(ctx).
		Model(&model.ProductCategory{}).
		Where("category_id = ?", cate.ID).
		Offset(offset).
		Limit(pageSize).
		Find(&pcs).Error; err != nil {
		return nil, 0, err
	}
	for _, pc := range pcs {
		ps := []*model.Product{}
		if err := db.WithContext(ctx).
			Model(&model.Product{}).
			Where("id = ?", pc.ProductId).
			First(&ps).Error; err != nil {
			return nil, 0, err
		}
		products = append(products, ps...)
	}
	return
}
