package dal

import (
	"context"
	"github.com/cloudwego/biz-demo/gomall/app/checkout/biz/model"
	"gorm.io/gorm"
)

func CreateOrderOutbox(ctx context.Context, db *gorm.DB, orderOutbox *model.OrderOutbox) error {
	return db.WithContext(ctx).Create(orderOutbox).Error
}
