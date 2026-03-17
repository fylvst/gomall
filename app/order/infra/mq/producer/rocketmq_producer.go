package producer

import (
	"context"
	"fmt"
	"github.com/cloudwego/biz-demo/gomall/app/order/conf"

	"github.com/apache/rocketmq-client-go/v2"
	"github.com/apache/rocketmq-client-go/v2/primitive"
	"github.com/apache/rocketmq-client-go/v2/producer"
)

// DelayProducer 延迟消息生产者
type DelayProducer struct {
	client rocketmq.Producer
}

// NewDelayProducer 创建延迟消息生产者
func NewDelayProducer(nameServer string) (*DelayProducer, error) {
	p, err := rocketmq.NewProducer(
		producer.WithNsResolver(primitive.NewPassthroughResolver([]string{nameServer})),
		producer.WithRetry(2),
	)
	if err != nil {
		return nil, fmt.Errorf("create producer failed: %w", err)
	}

	if err = p.Start(); err != nil {
		return nil, fmt.Errorf("start producer failed: %w", err)
	}

	return &DelayProducer{client: p}, nil
}

// Send 发送延迟消息
// delayLevel: 1～18（对应 1s ～ 2h）
func (dp *DelayProducer) send(ctx context.Context, topic string, body []byte, delayLevel int) (string, error) {
	if delayLevel < 1 || delayLevel > 18 {
		return "", fmt.Errorf("invalid delay level: %d, must be 1～18", delayLevel)
	}

	msg := &primitive.Message{
		Topic: topic,
		Body:  body,
	}
	msg.WithDelayTimeLevel(delayLevel)

	result, err := dp.client.SendSync(ctx, msg)
	if err != nil {
		return "", fmt.Errorf("send message failed: %w", err)
	}
	return result.MsgID, nil
}

func (dp *DelayProducer) SendOrderTimeout(ctx context.Context, body []byte) (string, error) {
	return dp.send(ctx, conf.GetConf().RocketMQ.Topic.OrderTimeout, body, 13)
}

// Close 关闭生产者
func (dp *DelayProducer) Close() error {
	return dp.client.Shutdown()
}
