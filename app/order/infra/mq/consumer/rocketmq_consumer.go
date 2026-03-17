package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/apache/rocketmq-client-go/v2"
	"github.com/apache/rocketmq-client-go/v2/consumer"
	"github.com/apache/rocketmq-client-go/v2/primitive"
	"github.com/cloudwego/biz-demo/gomall/app/order/biz/service"
	"github.com/cloudwego/biz-demo/gomall/app/order/conf"
	rocketmq1 "github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/rocketmq"
	"github.com/cloudwego/kitex/pkg/klog"
)

// MessageHandler 消息处理函数类型
type MessageHandler func(context.Context, []*primitive.MessageExt) error

// Consumer 普通消息消费者
type Consumer struct {
	client rocketmq.PushConsumer
}

// NewConsumer 创建消费者
func NewConsumer(nameServer, group string, topics []string, orderUpdateService *service.UpdateOrderService) (*Consumer, error) {
	c, err := rocketmq.NewPushConsumer(
		consumer.WithNsResolver(primitive.NewPassthroughResolver([]string{nameServer})),
		consumer.WithConsumerModel(consumer.Clustering),
		consumer.WithConsumeFromWhere(consumer.ConsumeFromLastOffset),
		consumer.WithGroupName(group),
	)
	if err != nil {
		return nil, fmt.Errorf("create consumer failed: %w", err)
	}

	// 订阅多个 Topic
	for _, topic := range topics {
		switch topic {
		case conf.GetConf().RocketMQ.Topic.OrderTimeout:
			err = c.Subscribe(topic, consumer.MessageSelector{}, func(ctx context.Context, msgs ...*primitive.MessageExt) (consumer.ConsumeResult, error) {
				if err := HandleOrderTimeout(ctx, msgs, orderUpdateService); err != nil {
					return consumer.ConsumeRetryLater, err
				}
				return consumer.ConsumeSuccess, nil
			})
			if err != nil {
				_ = c.Shutdown()
				return nil, fmt.Errorf("subscribe topic %s failed: %w", topic, err)
			}
		}
	}

	if err = c.Start(); err != nil {
		_ = c.Shutdown()
		return nil, fmt.Errorf("start consumer failed: %w", err)
	}

	return &Consumer{client: c}, nil
}

func HandleOrderTimeout(ctx context.Context, messages []*primitive.MessageExt, orderService *service.UpdateOrderService) error {
	for _, msg := range messages {
		orderTimeout := &rocketmq1.OrderTimeout{}
		if err := json.Unmarshal(msg.Body, orderTimeout); err != nil {
			klog.Errorf("Unmarshal rocketmq order message failed: %v", err)
			continue
		}
		if err := orderService.OrderTimeout(ctx, orderTimeout.OrderId); err != nil {
			klog.Errorf("reocketmq handler handle order timeout failed: %v", err)
			continue
		}
	}
	return nil
}

// Close 关闭消费者
func (c *Consumer) Close() error {
	return c.client.Shutdown()
}
