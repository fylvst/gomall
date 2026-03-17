package service

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/cloudwego/biz-demo/gomall/app/checkout/infra/mq/producer"
	"github.com/cloudwego/biz-demo/gomall/app/checkout/infra/rpc"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/checkout"
	mq1 "github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/mq"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/order"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/stock"
	"github.com/cloudwego/kitex/pkg/klog"
)

type HandlePaymentNotificationService struct {
	kafkaProducer *producer.CheckoutProducer
}

func NewHandlePaymentNotificationService(checkoutProducer *producer.CheckoutProducer) *HandlePaymentNotificationService {
	return &HandlePaymentNotificationService{kafkaProducer: checkoutProducer}
}

func (s *HandlePaymentNotificationService) Run(ctx context.Context, req *checkout.PaymentNotificationRequest) (resp *checkout.PaymentNotificationResp, err error) {
	if req == nil || req.OrderId == 0 || req.TradeStatus == "" {
		return nil, errors.New("invalid payment notification request")
	}

	switch req.TradeStatus {
	case "TRADE_SUCCESS", "TRADE_FINISHED":
		return s.handlerPaymentSucceed(ctx, req)
	case "TRADE_CLOSED":
		return s.handlerPaymentFailed(ctx, req)
	default:
		return nil, fmt.Errorf("unknown trade status: %s", req.TradeStatus)
	}
}

func (s *HandlePaymentNotificationService) handlerPaymentSucceed(ctx context.Context, req *checkout.PaymentNotificationRequest) (resp *checkout.PaymentNotificationResp, err error) {
	o, err := rpc.OrderClient.GetOrderById(ctx, &order.GetOrderReq{OrderId: req.OrderId})
	if err != nil {
		return nil, fmt.Errorf("get order failed: %w", err)
	}
	if o == nil || o.Order == nil || len(o.Order.OrderItems) == 0 {
		return nil, errors.New("order is empty")
	}

	cost := float32(0)
	items := make([]*stock.ProductStockItem, 0, len(o.Order.OrderItems))
	for _, item := range o.Order.OrderItems {
		if item == nil || item.Item == nil {
			continue
		}
		cost += item.Cost
		items = append(items, &stock.ProductStockItem{ProductId: item.Item.ProductId, StockNum: item.Item.Quantity})
	}
	if len(items) == 0 {
		return nil, errors.New("order items are invalid")
	}
	if math.Abs(float64(cost-req.Amount)) > 1e-5 {
		return nil, fmt.Errorf("amount mismatch: order=%f notify=%f", cost, req.Amount)
	}

	if _, err = rpc.StockClient.BatchConfirmDeduct(ctx, &stock.BatchConfirmDeductReq{OrderId: req.OrderId, ProductItems: items}); err != nil {
		return nil, fmt.Errorf("confirm stock deduct failed: %w", err)
	}

	if err = s.kafkaProducer.PublishOrderPaidEvent(ctx, &mq1.OrderPaidEvent{OrderId: req.OrderId, TradeNo: req.TradeNo}); err != nil {
		klog.Errorf("publish order paid event failed: %v", err)
		return nil, err
	}
	if err = s.kafkaProducer.PublishPaymentSucceed(ctx, &mq1.PaymentSucceedEvent{OrderId: req.OrderId, Amount: req.Amount}); err != nil {
		klog.Errorf("publish payment success event failed: %v", err)
		return nil, err
	}

	return &checkout.PaymentNotificationResp{}, nil
}

func (s *HandlePaymentNotificationService) handlerPaymentFailed(ctx context.Context, req *checkout.PaymentNotificationRequest) (resp *checkout.PaymentNotificationResp, err error) {
	o, err := rpc.OrderClient.GetOrderById(ctx, &order.GetOrderReq{OrderId: req.OrderId})
	if err != nil {
		return nil, fmt.Errorf("get order failed: %w", err)
	}

	items := make([]*stock.ProductStockItem, 0)
	if o != nil && o.Order != nil {
		for _, item := range o.Order.OrderItems {
			if item == nil || item.Item == nil {
				continue
			}
			items = append(items, &stock.ProductStockItem{ProductId: item.Item.ProductId, StockNum: item.Item.Quantity})
		}
	}

	if err = s.kafkaProducer.PublishOrderCancelEvent(ctx, &mq1.OrderCancelEvent{OrderId: req.OrderId}); err != nil {
		return nil, err
	}
	if err = s.kafkaProducer.PublishPaymentFailed(ctx, &mq1.PaymentFailedEvent{OrderId: req.OrderId}); err != nil {
		return nil, err
	}
	if err = s.kafkaProducer.PublishRollbackDeductEvent(ctx, &mq1.RollbackDeductEvent{OrderId: req.OrderId, ProductItems: items}); err != nil {
		return nil, err
	}
	return &checkout.PaymentNotificationResp{}, nil
}
