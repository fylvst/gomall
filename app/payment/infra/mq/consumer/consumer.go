package consumer

import (
	"context"
	"encoding/json"
	"github.com/cloudwego/biz-demo/gomall/app/payment/biz/service"
	config_contract "github.com/cloudwego/biz-demo/gomall/common/config-contract"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/mq"
	"github.com/cloudwego/kitex/pkg/klog"
	"github.com/segmentio/kafka-go"
	"gorm.io/gorm"
	"time"
)

type PaymentConsumer struct {
	readers []*kafka.Reader
	db      *gorm.DB
}

func NewPaymentConsumer(brokers []string, groupId string, topics []string, db *gorm.DB) *PaymentConsumer {
	readers := make([]*kafka.Reader, 0)
	for _, topic := range topics {
		reader := kafka.NewReader(kafka.ReaderConfig{
			Brokers:        brokers,
			Topic:          topic,
			GroupID:        groupId,
			MinBytes:       1024,
			MaxBytes:       1024 * 1024,
			MaxWait:        3 * time.Second,
			CommitInterval: time.Second,
		})
		readers = append(readers, reader)
	}
	return &PaymentConsumer{readers: readers, db: db}
}

func (p *PaymentConsumer) Start(ctx context.Context) {
	klog.Infof("payment consumer started ...")
	for _, reader := range p.readers {
		go func(reader *kafka.Reader) {
			for {
				msg, err := reader.ReadMessage(ctx)
				if err != nil {
					klog.Errorf("kafka read message error: %s", err.Error())
					continue
				}

				topic := msg.Topic
				klog.Infof("kafka read msg topic: %s, msg: %s", topic, msg.Value)

				switch topic {
				case config_contract.GetConf().Kafka.Topic.PaymentSuccess:
					p.HandlePaymentSuccess(&msg, ctx)
				case config_contract.GetConf().Kafka.Topic.PaymentFailed:
					p.HandlePaymentFailed(&msg, ctx)
				}
				if err := reader.CommitMessages(ctx, msg); err != nil {
					klog.Errorf("[kafka] Commit offset error: %v", err)
				}
			}
		}(reader)
	}
}

func (p *PaymentConsumer) HandlePaymentSuccess(m *kafka.Message, ctx context.Context) error {
	var evt mq.PaymentSucceedEvent
	if err := json.Unmarshal(m.Value, &evt); err != nil {
		klog.Errorf("[kafka] unmarshal message error: %s", err.Error())
		return err
	}
	err := service.NewPaymentState(ctx).PaymentSuccess(evt)
	if err != nil {
		klog.Errorf("[kafka] Payment success error: %s", err.Error())
		return err
	}
	return nil
}

func (p *PaymentConsumer) HandlePaymentFailed(m *kafka.Message, ctx context.Context) error {
	var evt mq.PaymentFailedEvent
	if err := json.Unmarshal(m.Value, &evt); err != nil {
		klog.Errorf("[kafka] unmarshal message error: %s", err.Error())
		return err
	}
	err := service.NewPaymentState(ctx).PaymentFailed(evt)
	if err != nil {
		klog.Errorf("[kafka] Payment failed error: %s", err.Error())
		return err
	}
	return nil
}

func (c *PaymentConsumer) Close() {
	for _, reader := range c.readers {
		reader.Close()
	}
}
