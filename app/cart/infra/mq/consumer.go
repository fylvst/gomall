package mq

import (
	"context"
	"encoding/json"
	"github.com/cloudwego/biz-demo/gomall/app/cart/biz/service"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/cart"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/mq"
	"github.com/cloudwego/kitex/pkg/klog"
	"github.com/segmentio/kafka-go"
	"gorm.io/gorm"
	"time"
)

type CartConsumer struct {
	readers []*kafka.Reader
	db      *gorm.DB
}

func NewCartConsumer(brokers []string, groupID string, topics []string, db *gorm.DB) *CartConsumer {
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
	return &CartConsumer{readers: readers, db: db}
}

func (c *CartConsumer) Start(ctx context.Context) {
	klog.Infof("cart consumer started...")
	for _, reader := range c.readers {
		go func() {
			for {
				msg, err := reader.ReadMessage(ctx)
				if err != nil {
					klog.Errorf("cart consumer read message error: %s", err.Error())
					continue
				}

				var evt mq.EmptyCartEvent
				if err = json.Unmarshal(msg.Value, &evt); err != nil {
					klog.Errorf("cart consumer unmarshal message error: %s", err.Error())
					continue
				}
				_, err = service.NewEmptyCartService(ctx).Run(&cart.EmptyCartReq{
					evt.UserId,
				})
				if err != nil {
					klog.Errorf("empty cart error: %s", err.Error())
					continue
				}
				klog.Infof("cart consumer successfully consumed event: %s", string(msg.Value))
			}
		}()
	}

}

func (c *CartConsumer) Close() {
	for _, reader := range c.readers {
		reader.Close()
	}
}
