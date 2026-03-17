package consumer

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/cloudwego/biz-demo/gomall/app/order/biz/service"
	config_contract "github.com/cloudwego/biz-demo/gomall/common/config-contract"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/mq"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/order"
	"github.com/cloudwego/kitex/pkg/klog"
	"github.com/segmentio/kafka-go"
)

type OrderConsumer struct {
	readers            []*kafka.Reader
	updateOrderService *service.UpdateOrderService
	placeOrderService  *service.PlaceOrderService
}

type debeziumEnvelope struct {
	Payload debeziumPayload `json:"payload"`
}

type debeziumPayload struct {
	Op    string                 `json:"op"`
	After map[string]interface{} `json:"after"`
}

func NewOrderConsumer(brokers []string, groupID string, topics []string,
	updateService *service.UpdateOrderService,
	placeOrderService *service.PlaceOrderService) *OrderConsumer {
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
	return &OrderConsumer{readers: readers, updateOrderService: updateService, placeOrderService: placeOrderService}
}

func (c *OrderConsumer) Start(ctx context.Context) {
	klog.Infof("order consumer started ...")
	cdcTopic := config_contract.GetConf().Kafka.Topic.OrderOutboxCDC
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
				case cdcTopic:
					c.HandleOrderCreateFromCDC(&msg, ctx)
				case config_contract.GetConf().Kafka.Topic.OrderCreate:
					c.HandleOrderCreate(&msg, ctx)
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

func (c *OrderConsumer) HandleOrderPaid(msg *kafka.Message, ctx context.Context) error {
	var evt mq.OrderPaidEvent
	if err := json.Unmarshal(msg.Value, &evt); err != nil {
		klog.Errorf("kafka unmarshal message error: %s", err.Error())
		return err
	}
	_, err := c.updateOrderService.MarkOrderPaid(ctx, &order.OrderPaidReq{
		TradeNo: evt.TradeNo,
		OrderId: evt.OrderId,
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
	_, err := c.updateOrderService.CancelOrder(ctx, &order.CancelOrderReq{
		OrderId: evt.OrderId,
	})
	if err != nil {
		klog.Errorf("kafka cancel order error: %s", err.Error())
		return err
	}
	return nil
}

func (c *OrderConsumer) HandleOrderCreate(msg *kafka.Message, ctx context.Context) {
	var evt mq.OrderCreateEvent
	if err := json.Unmarshal(msg.Value, &evt); err != nil {
		klog.Errorf("kafka unmarshal message error: %s", err.Error())
		return
	}
	if evt.MessageId <= 0 || evt.UserId == 0 || evt.ProductId == 0 || evt.Quantity <= 0 || evt.ShopId == 0 {
		klog.Errorf("invalid event data: %+v", evt)
		return
	}

	if err := c.placeOrderService.PlaceOrderFromMessage(ctx, evt); err != nil {
		klog.Errorf("failed to handle order create event (message_id=%d): %v", evt.MessageId, err)
		return
	}
}

func (c *OrderConsumer) HandleOrderCreateFromCDC(msg *kafka.Message, ctx context.Context) {
	klog.Infof("get CDC Message ----------------")
	var env debeziumEnvelope
	if err := json.Unmarshal(msg.Value, &env); err != nil {
		klog.Errorf("cdc unmarshal envelope error: %s", err.Error())
		return
	}
	if env.Payload.Op != "c" && env.Payload.Op != "r" && env.Payload.Op != "u" {
		return
	}
	if env.Payload.After == nil {
		return
	}

	status, ok := getInt64(env.Payload.After["status"])
	if ok && status != 0 {
		// only process pending outbox rows
		return
	}

	payloadBytes, err := getPayloadBytes(env.Payload.After["payload"])
	if err != nil {
		klog.Errorf("cdc payload decode error: %v", err)
		return
	}

	var evt mq.OrderCreateEvent
	if err := json.Unmarshal(payloadBytes, &evt); err != nil {
		klog.Errorf("cdc payload unmarshal error: %s", err.Error())
		return
	}
	if evt.MessageId <= 0 || evt.UserId == 0 || evt.ProductId == 0 || evt.Quantity <= 0 || evt.ShopId == 0 {
		klog.Errorf("invalid cdc event data: %+v", evt)
		return
	}

	if err := c.placeOrderService.PlaceOrderFromMessage(ctx, evt); err != nil {
		klog.Errorf("failed to handle cdc order create (message_id=%d): %v", evt.MessageId, err)
		return
	}
}

func getPayloadBytes(v interface{}) ([]byte, error) {
	switch t := v.(type) {
	case nil:
		return nil, fmt.Errorf("payload is nil")
	case string:
		s := strings.TrimSpace(t)
		if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
			if unq, err := strconv.Unquote(s); err == nil {
				s = strings.TrimSpace(unq)
			}
		}
		if decoded, err := base64.StdEncoding.DecodeString(s); err == nil && len(decoded) > 0 {
			trim := strings.TrimSpace(string(decoded))
			if len(trim) > 0 && (trim[0] == '{' || trim[0] == '[') {
				return decoded, nil
			}
		}
		return []byte(s), nil
	case []byte:
		return t, nil
	case map[string]interface{}:
		return json.Marshal(t)
	default:
		return json.Marshal(t)
	}
}

func getInt64(v interface{}) (int64, bool) {
	switch t := v.(type) {
	case int64:
		return t, true
	case int32:
		return int64(t), true
	case float64:
		return int64(t), true
	case float32:
		return int64(t), true
	case json.Number:
		i, err := t.Int64()
		if err == nil {
			return i, true
		}
	}
	return 0, false
}
