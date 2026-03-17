package consumer

import (
	"context"
	"encoding/json"
	"github.com/cloudwego/biz-demo/gomall/app/checkout/biz/service"
	config_contract "github.com/cloudwego/biz-demo/gomall/common/config-contract"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/mq"
	"github.com/cloudwego/kitex/pkg/klog"
	"github.com/segmentio/kafka-go"
	"log"
	"time"
)

type CheckoutConsumer struct {
	readers       []*kafka.Reader
	outboxService *service.OrderOutboxService
}

func NewCheckoutConsumer(brokers []string, groupID string, topics []string, outboxService *service.OrderOutboxService) *CheckoutConsumer {
	readers := make([]*kafka.Reader, 0)
	for _, topic := range topics {
		reader := kafka.NewReader(kafka.ReaderConfig{
			Brokers:        brokers,
			Topic:          topic,
			GroupID:        groupID,
			MinBytes:       1024,
			MaxBytes:       1024 * 1024,
			MaxWait:        3 * time.Second,
			CommitInterval: time.Second,
		})
		readers = append(readers, reader)
	}
	return &CheckoutConsumer{readers: readers, outboxService: outboxService}
}

func (c *CheckoutConsumer) Start(ctx context.Context) {
	klog.Infof("order consumer started ...")
	for _, reader := range c.readers {
		go func(*kafka.Reader) {
			for {
				msg, err := reader.ReadMessage(ctx)
				if err != nil {
					klog.Errorf("kafka read message error: %s", err.Error())
					continue
				}

				topic := msg.Topic
				klog.Infof("kafka read message topic: %s, message: %s", topic, msg.Value)

				switch topic {
				case config_contract.GetConf().Kafka.Topic.OrderCreated:
					c.HandleOrderCreated(ctx, msg)
				}
				if err := reader.CommitMessages(ctx, msg); err != nil {
					log.Printf("[Kafka] Commit offset error: %v", err)
				}
			}
		}(reader)
	}
}

func (c *CheckoutConsumer) Close() {
	for _, reader := range c.readers {
		reader.Close()
	}
}

func (c *CheckoutConsumer) HandleOrderCreated(ctx context.Context, msg kafka.Message) {
	var evt mq.OrderCreatedEvent
	if err := json.Unmarshal(msg.Value, &evt); err != nil {
		klog.Errorf("kafka unmarshal message error: %s", err.Error())
		return
	}
	c.outboxService.SetOrderOutboxProcessed(ctx, evt.MessageId)
}
