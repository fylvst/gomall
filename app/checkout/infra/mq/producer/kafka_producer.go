package producer

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	config_contract "github.com/cloudwego/biz-demo/gomall/common/config-contract"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/mq"
	"github.com/cloudwego/kitex/pkg/klog"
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
		// 将批量等待时间从 1s 缩短到 10ms (甚至更小)
		BatchTimeout: 10 * time.Millisecond,
		// 如果你希望每一条消息都立即触发发送，可以把 BatchSize 设为 1
		BatchSize: 1,
		//RequiredAcks: kafka.RequireOne,
		Async: false,
	}
	return &CheckoutProducer{writer: writer}
}

func (p *CheckoutProducer) PublishOrderCreateEvent(ctx context.Context, evt *mq.OrderCreateEvent) error {
	now := time.Now()
	data, err := json.Marshal(evt)
	if err != nil {
		return err
	}
	msg := kafka.Message{Topic: config_contract.GetConf().Kafka.Topic.OrderCreate, Key: []byte(fmt.Sprintf("message_%d", evt.MessageId)), Value: data, Time: time.Now()}
	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		klog.Errorf("failed to send order create event: %v", err)
		return err
	}
	klog.Infof("kafka sent message cost %d ms", time.Since(now).Milliseconds())
	return nil
}

func (p *CheckoutProducer) PublishOrderPaidEvent(ctx context.Context, evt *mq.OrderPaidEvent) error {
	data, err := json.Marshal(evt)
	if err != nil {
		return err
	}
	msg := kafka.Message{Topic: config_contract.GetConf().Kafka.Topic.OrderPaid, Key: []byte(fmt.Sprintf("order_%d", evt.OrderId)), Value: data, Time: time.Now()}
	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		klog.Errorf("failed to send order paid event: %v", err)
		return err
	}
	return nil
}

func (p *CheckoutProducer) PublishOrderCancelEvent(ctx context.Context, evt *mq.OrderCancelEvent) error {
	data, err := json.Marshal(evt)
	if err != nil {
		return err
	}
	msg := kafka.Message{Topic: config_contract.GetConf().Kafka.Topic.OrderCancel, Key: []byte(fmt.Sprintf("order_%d", evt.OrderId)), Value: data, Time: time.Now()}
	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		klog.Errorf("failed to send order cancel event: %v", err)
		return err
	}
	return nil
}

func (p *CheckoutProducer) PublishPaymentSucceed(ctx context.Context, evt *mq.PaymentSucceedEvent) error {
	data, err := json.Marshal(evt)
	if err != nil {
		return err
	}
	msg := kafka.Message{Topic: config_contract.GetConf().Kafka.Topic.PaymentSuccess, Key: []byte(fmt.Sprintf("order_%d", evt.OrderId)), Value: data, Time: time.Now()}
	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		klog.Errorf("failed to send payment success event: %v", err)
		return err
	}
	return nil
}

func (p *CheckoutProducer) PublishPaymentFailed(ctx context.Context, evt *mq.PaymentFailedEvent) error {
	data, err := json.Marshal(evt)
	if err != nil {
		return err
	}
	msg := kafka.Message{Topic: config_contract.GetConf().Kafka.Topic.PaymentFailed, Key: []byte(fmt.Sprintf("order_%d", evt.OrderId)), Value: data, Time: time.Now()}
	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		klog.Errorf("failed to send payment failed event: %v", err)
		return err
	}
	return nil
}

func (p *CheckoutProducer) PublishEmptyCartEvent(ctx context.Context, evt *mq.EmptyCartEvent) error {
	data, err := json.Marshal(evt)
	if err != nil {
		return err
	}
	msg := kafka.Message{Topic: config_contract.GetConf().Kafka.Topic.EmptyCart, Key: []byte(fmt.Sprintf("user_%d", evt.UserId)), Value: data, Time: time.Now()}
	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		klog.Errorf("failed to send empty cart event: %v", err)
		return err
	}
	return nil
}

func (p *CheckoutProducer) PublishRollbackDeductEvent(ctx context.Context, evt *mq.RollbackDeductEvent) error {
	data, err := json.Marshal(evt)
	if err != nil {
		return err
	}
	msg := kafka.Message{Topic: config_contract.GetConf().Kafka.Topic.RollbackDeduct, Key: []byte(fmt.Sprintf("order_%d", evt.OrderId)), Value: data, Time: time.Now()}
	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		klog.Errorf("failed to send rollback deduct event: %v", err)
		return err
	}
	return nil
}

func (p *CheckoutProducer) PublishConfirmDeductEvent(ctx context.Context, evt *mq.ConfirmDeductStockEvent) error {
	data, err := json.Marshal(evt)
	if err != nil {
		return err
	}
	msg := kafka.Message{Topic: config_contract.GetConf().Kafka.Topic.ConfirmDeduct, Key: []byte(fmt.Sprintf("order_%d", evt.OrderId)), Value: data, Time: time.Now()}
	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		klog.Errorf("failed to send confirm deduct event: %v", err)
		return err
	}
	return nil
}
