package service

import (
	"context"
	"fmt"
	"github.com/cloudwego/biz-demo/gomall/app/payment/biz/model"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/mq"
	"gorm.io/gorm"
)

type PaymentStateService struct {
	db *gorm.DB
}

func NewPaymentStateService(db *gorm.DB) *PaymentStateService {
	return &PaymentStateService{db: db}
}

func (p *PaymentStateService) PaymentSuccess(ctx context.Context, event mq.PaymentSucceedEvent) error {
	pl, err := model.GetPaymentLog(ctx, p.db, event.OrderId)
	if err != nil {
		return err
	}
	if pl.State == model.PaymentStatePaid {
		return fmt.Errorf("order %d has been paid", event.OrderId)
	}
	if pl.Amount != event.Amount {
		return fmt.Errorf("amount %d not equal %d", pl.Amount, event.Amount)
	}
	return model.UpdatePaymentLog(ctx, p.db, event.OrderId, model.PaymentStatePaid)
}

func (p *PaymentStateService) PaymentFailed(ctx context.Context, event mq.PaymentFailedEvent) error {
	pl, err := model.GetPaymentLog(ctx, p.db, event.OrderId)
	if err != nil {
		return err
	}
	if pl.State == model.PaymentStatePaid {
		return fmt.Errorf("order %d has been paid", event.OrderId)
	}
	return model.UpdatePaymentLog(ctx, p.db, event.OrderId, model.PaymentStateFailed)
}
