package service

import (
	"context"
	"fmt"
	"github.com/cloudwego/biz-demo/gomall/app/payment/biz/dal/mysql"
	"github.com/cloudwego/biz-demo/gomall/app/payment/biz/model"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/mq"
)

type PaymentState struct {
	ctx context.Context
}

func NewPaymentState(ctx context.Context) *PaymentState {
	return &PaymentState{ctx: ctx}
}

func (p *PaymentState) PaymentSuccess(event mq.PaymentSucceedEvent) error {
	pl, err := model.GetPaymentLog(mysql.DB, p.ctx, event.CheckoutId)
	if err != nil {
		return err
	}
	if pl.State == model.PaymentStatePaid {
		return fmt.Errorf("order %s has been paid", event.CheckoutId)
	}
	if pl.Amount != event.Amount {
		return fmt.Errorf("amount %d not equal %d", pl.Amount, event.Amount)
	}
	return model.UpdatePaymentLog(mysql.DB, p.ctx, event.CheckoutId, model.PaymentStatePaid)
}

func (p *PaymentState) PaymentFailed(event mq.PaymentFailedEvent) error {
	pl, err := model.GetPaymentLog(mysql.DB, p.ctx, event.CheckoutId)
	if err != nil {
		return err
	}
	if pl.State == model.PaymentStatePaid {
		return fmt.Errorf("order %s has been paid", event.CheckoutId)
	}
	return model.UpdatePaymentLog(mysql.DB, p.ctx, event.CheckoutId, model.PaymentStateFailed)
}
