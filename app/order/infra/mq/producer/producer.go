package producer

import (
	"context"
	"encoding/json"
	"fmt"
	config_contract "github.com/cloudwego/biz-demo/gomall/common/config-contract"
	mq1 "github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/mq"
	"github.com/cloudwego/kitex/pkg/klog"
	"github.com/segmentio/kafka-go"
	"time"
)

type OrderProducer struct {
	writer *kafka.Writer
}

func NewOrderProducer(brokers []string) *OrderProducer {
	writer := kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Balancer:     &kafka.LeastBytes{},
		RequiredAcks: kafka.RequireAll,
		Async:        true,
	}
	return &OrderProducer{writer: &writer}
}

func (p *OrderProducer) PublishOrderCreatedEvent(ctx context.Context, evt *mq1.OrderCreatedEvent) error {
	data, err := json.Marshal(evt)
	if err != nil {
		return err
	}
	msg := kafka.Message{
		Topic: config_contract.GetConf().Kafka.Topic.OrderCreated,
		Key:   []byte(fmt.Sprintf("order_%d", evt.MessageId)),
		Value: data,
		Time:  time.Now(),
	}
	if err = p.writer.WriteMessages(ctx, msg); err != nil {
		klog.Errorf("Failed to send order created event: %v\n", err)
		return err
	}
	klog.Infof("Sent order craeted event for order_%d\n", evt.OrderId)
	return nil
}

func (p *OrderProducer) PublishOrderTimeoutEvent(ctx context.Context, evt *mq1.OrderTimeoutEvent) error {
	data, err := json.Marshal(evt)
	if err != nil {
		return err
	}
	msg := kafka.Message{
		Topic: config_contract.GetConf().Kafka.Topic.OrderTimeout,
		Key:   []byte(fmt.Sprintf("order_%d", evt.OrderId)),
		Value: data,
		Time:  time.Now(),
	}
	if err = p.writer.WriteMessages(ctx, msg); err != nil {
		klog.Errorf("Failed to send order timeout event: %v\n", err)
		return err
	}
	klog.Infof("Sent order timeout event for order_%d\n", evt.OrderId)
	return nil
}
