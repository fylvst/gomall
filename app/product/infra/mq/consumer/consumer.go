package consumer

import (
	"context"
	"encoding/json"
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/dal"
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/model"
	config_contract "github.com/cloudwego/biz-demo/gomall/common/config-contract"
	"github.com/cloudwego/kitex/pkg/klog"
	"github.com/segmentio/kafka-go"
	"gorm.io/gorm"
	"log"
	"time"
)

type ProductConsumer struct {
	readers       []*kafka.Reader
	db            *gorm.DB
	productUpdate *dal.ProductUpdate
}

func NewProductConsumer(brokers []string, groupID string, topics []string, db *gorm.DB) *ProductConsumer {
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
	return &ProductConsumer{readers: readers, db: db}
}

func (c *ProductConsumer) Start(ctx context.Context) {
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
				case config_contract.GetConf().Kafka.Topic.ProductEvent:
					c.HandleProductEvent(&msg, ctx)
				}
				if err := reader.CommitMessages(ctx, msg); err != nil {
					log.Printf("[Kafka] Commit offset error: %v", err)
				}
			}
		}(reader)
	}
}

func (c *ProductConsumer) HandleProductEvent(msg *kafka.Message, ctx context.Context) error {
	// 解析 Debezium 外层
	var debeziumMsg model.DebeziumMessage
	if err := json.Unmarshal(msg.Value, &debeziumMsg); err != nil {
		return err
	}

	// 只关心 INSERT（op = c）
	if debeziumMsg.Payload.Op != "c" {
		return nil
	}

	// 解析 after 为 outbox 行
	var outbox model.ProductOutboxRow
	if err := json.Unmarshal(debeziumMsg.Payload.After, &outbox); err != nil {
		return err
	}

	// 再解析业务 payload（注意：这是 string）
	var payload model.ProductUpdatedPayload
	if err := json.Unmarshal([]byte(outbox.Payload), &payload); err != nil {
		return err
	}

	// ⑤ 根据事件类型分发
	switch outbox.EventType {
	case "PRODUCT_UPDATED":
		return c.UpdateProductToES(ctx, payload.ProductID)
	default:
		return nil
	}
}

func (c *ProductConsumer) Close() {
	for _, reader := range c.readers {
		reader.Close()
	}
}

func (c *ProductConsumer) UpdateProductToES(ctx context.Context, id int64) error {
	return c.productUpdate.UpsertProductByDB(ctx, id)
}
