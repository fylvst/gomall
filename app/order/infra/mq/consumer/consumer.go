package consumer

import (
	"context"
	"encoding/json"
	"github.com/cloudwego/biz-demo/gomall/app/order/biz/service"
	config_contract "github.com/cloudwego/biz-demo/gomall/common/config-contract"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/mq"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/order"
	"github.com/cloudwego/kitex/pkg/klog"
	"github.com/segmentio/kafka-go"
	"gorm.io/gorm"
	"log"
	"time"
)

type OrderConsumer struct {
	readers []*kafka.Reader
	db      *gorm.DB
}

func NewOrderConsumer(brokers []string, groupID string, topics []string, db *gorm.DB) *OrderConsumer {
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
	return &OrderConsumer{readers: readers, db: db}
}

func (c *OrderConsumer) Start(ctx context.Context) {
	//todo:消费多个topic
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
				case config_contract.GetConf().Kafka.Topic.OrderCreate:
					c.CreateOrder(&msg, ctx)
				case config_contract.GetConf().Kafka.Topic.OrderPaid:
					c.HandleOrderPaid(&msg, ctx)
				case config_contract.GetConf().Kafka.Topic.OrderCancel:
					c.HandleOrderCancel(&msg, ctx)
				}
				if err := reader.CommitMessages(ctx, msg); err != nil {
					log.Printf("[Kafka] Commit offset error: %v", err)
				}
			}
		}(reader)
	}
}

func (c *OrderConsumer) Close() {
	for _, reader := range c.readers {
		reader.Close()
	}
}

func (c *OrderConsumer) CreateOrder(msg *kafka.Message, ctx context.Context) error {
	var evt mq.OrderCreateEvent
	if err := json.Unmarshal(msg.Value, &evt); err != nil {
		klog.Errorf("kafka unmarshal message error: %s", err.Error())
		return err
	}
	_, err := service.NewPlaceOrderService(ctx).Run(&order.PlaceOrderReq{
		UserId:       evt.UserId,
		UserCurrency: evt.UserCurrency,
		Address:      evt.Address,
		Email:        evt.Email,
		CheckoutId:   evt.CheckoutId,
		OrderItems:   evt.OrderItems,
	})
	if err != nil {
		klog.Errorf("kafka create order error: %s", err.Error())
		return err
	}
	return nil
}

func (c *OrderConsumer) HandleOrderPaid(msg *kafka.Message, ctx context.Context) error {
	var evt mq.OrderPaidEvent
	if err := json.Unmarshal(msg.Value, &evt); err != nil {
		klog.Errorf("kafka unmarshal message error: %s", err.Error())
		return err
	}
	_, err := service.NewMarkOrderPaidService(ctx).Run(&order.OrderPaidReq{
		TradeNo:    evt.TradeNo,
		CheckoutId: evt.CheckoutId,
	})
	if err != nil {
		klog.Errorf("kafka update order to database error: %s", err.Error())
		return err
	}
	return nil
}

func (c *OrderConsumer) HandleOrderCancel(msg *kafka.Message, ctx context.Context) error {
	var evt mq.OrderCancelEvent
	if err := json.Unmarshal(msg.Value, &evt); err != nil {
		klog.Errorf("kafka unmarshal message error: %s", err.Error())
		return err
	}
	_, err := service.NewCancelOrderService(ctx).Run(&order.CancelOrderReq{
		CheckoutId: evt.CheckoutId,
	})
	if err != nil {
		klog.Errorf("kafka cancel order error: %s", err.Error())
		return err
	}
	return nil
}
