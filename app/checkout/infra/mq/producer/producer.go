package producer

import (
	"context"
	"encoding/json"
	"fmt"
	config_contract "github.com/cloudwego/biz-demo/gomall/common/config-contract"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/mq"
	"github.com/cloudwego/kitex/pkg/klog"
	"time"

	"github.com/segmentio/kafka-go"
)

type CheckoutProducer struct {
	writer *kafka.Writer
}

func NewCheckoutProducer(brokers []string) *CheckoutProducer {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Balancer:     &kafka.LeastBytes{},
		RequiredAcks: kafka.RequireAll,
	}
	return &CheckoutProducer{writer: writer}
}

func (p *CheckoutProducer) PublishOrderCreateEvent(ctx context.Context, evt *mq.OrderCreateEvent) error {
	data, err := json.Marshal(evt)
	if err != nil {
		return err
	}

	msg := kafka.Message{
		Topic: config_contract.GetConf().Kafka.Topic.OrderCreate,
		Key:   []byte(fmt.Sprintf("order_%s", evt.CheckoutId)),
		Value: data,
		Time:  time.Now(),
	}

	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		klog.Errorf("Failed to send order event: %v\n", err)
		return err
	}

	klog.Infof("Sent order create event for CheckoutID=%s\n", evt.CheckoutId)
	return nil
}

func (p *CheckoutProducer) PublishOrderPaidEvent(ctx context.Context, evt *mq.OrderPaidEvent) error {
	data, err := json.Marshal(evt)
	if err != nil {
		return err
	}
	msg := kafka.Message{
		Topic: config_contract.GetConf().Kafka.Topic.OrderPaid,
		Key:   []byte(fmt.Sprintf("order_%s", evt.CheckoutId)),
		Value: data,
		Time:  time.Now(),
	}
	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		klog.Errorf("Failed to send order event: %v\n", err)
		return err
	}
	klog.Infof("Sent order paid event for CheckoutID=%s\n", evt.CheckoutId)
	return nil
}

func (p *CheckoutProducer) PublishOrderCancelEvent(ctx context.Context, evt *mq.OrderCancelEvent) error {
	data, err := json.Marshal(evt)
	if err != nil {
		return err
	}
	msg := kafka.Message{
		Topic: config_contract.GetConf().Kafka.Topic.OrderCancel,
		Key:   []byte(fmt.Sprintf("order_%s", evt.CheckoutId)),
		Value: data,
		Time:  time.Now(),
	}
	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		klog.Errorf("Failed to send order event: %v\n", err)
		return err
	}
	klog.Infof("Sent order cancel event for CheckoutID=%s\n", evt.CheckoutId)
	return nil
}

func (p *CheckoutProducer) PublishPaymentSucceed(ctx context.Context, evt *mq.PaymentSucceedEvent) error {
	data, err := json.Marshal(evt)
	if err != nil {
		return err
	}
	msg := kafka.Message{
		Topic: config_contract.GetConf().Kafka.Topic.PaymentSuccess,
		Key:   []byte(fmt.Sprintf("order_%s", evt.CheckoutId)),
		Value: data,
		Time:  time.Now(),
	}
	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		klog.Errorf("Failed to send payment event: %v\n", err)
		return err
	}
	klog.Infof("Sent payment success event for CheckoutID=%s\n", evt.CheckoutId)
	return nil
}

func (p *CheckoutProducer) PublishPaymentFailed(ctx context.Context, evt *mq.PaymentFailedEvent) error {
	data, err := json.Marshal(evt)
	if err != nil {
		return err
	}
	msg := kafka.Message{
		Topic: config_contract.GetConf().Kafka.Topic.PaymentFailed,
		Key:   []byte(fmt.Sprintf("order_%s", evt.CheckoutId)),
		Value: data,
		Time:  time.Now(),
	}
	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		klog.Errorf("Failed to send payment event: %v\n", err)
		return err
	}
	klog.Infof("Sent payment failed event for CheckoutID=%s\n", evt.CheckoutId)
	return nil
}

func (p *CheckoutProducer) PublishEmptyCartEvent(ctx context.Context, evt *mq.EmptyCartEvent) error {
	data, err := json.Marshal(evt)
	if err != nil {
		return err
	}
	msg := kafka.Message{
		Key:   []byte(fmt.Sprintf("user_%d", evt.UserId)),
		Topic: config_contract.GetConf().Kafka.Topic.EmptyCart,
		Value: data,
		Time:  time.Now(),
	}
	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		klog.Errorf("Failed to send empty cart event: %v\n", err)
		return err
	}
	klog.Infof("Sent empty cart event for User:%d\n", evt.UserId)
	return nil
}

func (p *CheckoutProducer) PublishRollbackDeductEvent(ctx context.Context, evt *mq.RollbackDeductEvent) error {
	data, err := json.Marshal(evt)
	if err != nil {
		return err
	}

	msg := kafka.Message{
		Topic: config_contract.GetConf().Kafka.Topic.RollbackDeduct,
		Key:   []byte(fmt.Sprintf("order_%s", evt.CheckoutId)),
		Value: data,
		Time:  time.Now(),
	}

	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		klog.Errorf("Failed to send rollback deduct event: %v\n", err)
		return err
	}
	klog.Infof("Sent rollback deduct event for data:%v\n", evt)
	return nil
}

func (p *CheckoutProducer) PublishConfirmDeductEvent(ctx context.Context, evt *mq.ConfirmDeductStockEvent) error {
	data, err := json.Marshal(evt)
	if err != nil {
		return err
	}

	msg := kafka.Message{
		Topic: config_contract.GetConf().Kafka.Topic.ConfirmDeduct,
		Key:   []byte(fmt.Sprintf("order_%s", evt.CheckoutId)),
		Value: data,
		Time:  time.Now(),
	}
	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		klog.Errorf("Failed to send stock event: %v\n", err)
		return err
	}

	klog.Infof("Sent confirm deduct event for data:%v\n", evt)
	return nil
}
