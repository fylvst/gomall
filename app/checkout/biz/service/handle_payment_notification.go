package service

import (
	"context"
	"fmt"
	"github.com/cloudwego/biz-demo/gomall/app/checkout/infra/mq"
	"github.com/cloudwego/biz-demo/gomall/app/checkout/infra/mq/producer"
	"github.com/cloudwego/biz-demo/gomall/app/checkout/infra/rpc"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/checkout"
	mq1 "github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/mq"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/order"
	"github.com/cloudwego/kitex/pkg/klog"
)

type HandlePaymentNotificationService struct {
	ctx           context.Context
	kafkaProducer *producer.CheckoutProducer
}

func NewHandlePaymentNotificationService(ctx context.Context) *HandlePaymentNotificationService {
	return &HandlePaymentNotificationService{ctx: ctx, kafkaProducer: producer.NewCheckoutProducer(mq.Brokers)}
}

func (s *HandlePaymentNotificationService) Run(req *checkout.PaymentNotificationRequest) (resp *checkout.PaymentNotificationResp, err error) {
	// TODO:
	// - 查订单
	// - 校验金额
	// - 判断是否已处理
	// - 更新订单状态
	switch req.TradeStatus {
	case "TRADE_SUCCESS", "TRADE_FINISHED":
		return s.handlerPaymentSucceed(req)
	case "TRADE_CLOSED":
		return s.handlerPaymentFailed(req)
	default:
		klog.Errorf("未知支付状态: %s", req.TradeStatus)
		return nil, fmt.Errorf("未知支付状态: %s", req.TradeStatus)
	}
}

func (s *HandlePaymentNotificationService) handlerPaymentSucceed(req *checkout.PaymentNotificationRequest) (resp *checkout.PaymentNotificationResp, err error) {
	//todo:清空购物车
	//订单服务
	s.kafkaProducer.PublishOrderPaidEvent(s.ctx, &mq1.OrderPaidEvent{CheckoutId: req.CheckoutId, TradeNo: req.TradeNo})
	//payment服务
	s.kafkaProducer.PublishPaymentSucceed(s.ctx, &mq1.PaymentSucceedEvent{CheckoutId: req.CheckoutId, Amount: req.Amount})
	//确认扣减库存
	o, err := rpc.OrderClient.GetOrderByCheckoutId(s.ctx, &order.GetOrderReq{CheckoutId: req.CheckoutId})
	cost := float32(0)
	for _, item := range o.Order.OrderItems {
		cost += item.Cost
		s.kafkaProducer.PublishConfirmDeductEvent(s.ctx, &mq1.ConfirmDeductStockEvent{ProductId: item.Item.ProductId, StockNum: int64(item.Item.Quantity), CheckoutId: req.CheckoutId})
	}
	if cost != req.Amount {
		//todo:错误处置
		return nil, fmt.Errorf("amount failed")
	}
	//通知服务
	return
}

func (s *HandlePaymentNotificationService) handlerPaymentFailed(req *checkout.PaymentNotificationRequest) (resp *checkout.PaymentNotificationResp, err error) {
	//取消订单
	s.kafkaProducer.PublishOrderCancelEvent(s.ctx, &mq1.OrderCancelEvent{CheckoutId: req.CheckoutId})
	//payment服务重试
	s.kafkaProducer.PublishPaymentFailed(s.ctx, &mq1.PaymentFailedEvent{CheckoutId: req.CheckoutId})
	//释放stock
	s.kafkaProducer.PublishRollbackDeductEvent(s.ctx, &mq1.RollbackDeductEvent{CheckoutId: req.CheckoutId})
	return
}
