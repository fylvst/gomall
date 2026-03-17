package service

import (
	"context"
	"github.com/cloudwego/biz-demo/gomall/app/checkout/biz/model"
	"gorm.io/gorm"
)

type OrderOutboxService struct {
	db *gorm.DB
}

func NewOrderOutboxService(db *gorm.DB) *OrderOutboxService {
	return &OrderOutboxService{db: db}
}

func (s *OrderOutboxService) GetValidOutbox(ctx context.Context, maxRetries int32, batchSize int) ([]*model.OrderOutbox, error) {
	messages := make([]*model.OrderOutbox, 0)
	if err := s.db.WithContext(ctx).
		Where("status IN (?) AND retry_count < ?",
			[]int8{0, 1}, maxRetries). // 0=待发送, 1=发送中
		Limit(batchSize).
		Find(&messages).Error; err != nil {
		return nil, err
	}
	return messages, nil
}

func (s *OrderOutboxService) UpdateOrderOutbox(ctx context.Context, messageId int64,maxRetry int32, updates map[string]any) (error) {
	return s.db.WithContext(ctx).Model(&model.OrderOutbox{}).
		Where("message_id = ? AND status != ? AND retry_count < ?",messageId,2, maxRetry).
		Updates(updates).Error
}

func (s *OrderOutboxService) SetOrderOutboxProcessed(ctx context.Context, messageId int64) (error) {
	return s.db.WithContext(ctx).Model(&model.OrderOutbox{}).Where("message_id = ?",messageId).Update("status", model.SUCCESS).Error
}

func (service *OrderOutboxService) CreateOrderOutbox(ctx context.Context, outbox *model.OrderOutbox) error {
	return service.db.WithContext(ctx).Create(outbox).Error
}
