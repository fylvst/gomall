package mq

import (
	"context"
	"encoding/json"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/service"
	config_contract "github.com/cloudwego/biz-demo/gomall/common/config-contract"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/mq"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/stock"
	"github.com/cloudwego/kitex/pkg/klog"
	"github.com/segmentio/kafka-go"
	"log"
	"time"
)

type StockConsumer struct {
	readers               []*kafka.Reader
	confirmDeductService  *service.ConfirmDeductService
	rollbackDeductService *service.RollbackDeductService
}

func NewStockConsumer(brokers []string,
	groupId string,
	topics []string,
	confirmDeductService *service.ConfirmDeductService,
	rollbackDeductService *service.RollbackDeductService) *StockConsumer {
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
	return &StockConsumer{readers: readers, confirmDeductService: confirmDeductService, rollbackDeductService: rollbackDeductService}
}

func (s *StockConsumer) Start(ctx context.Context) {
	klog.Infof("stock consumer started ...")
	for _, reader := range s.readers {
		go func(*kafka.Reader) {
			for {
				msg, err := reader.ReadMessage(ctx)
				if err != nil {
					klog.Errorf("read message error, %v", err)
					continue
				}
				topic := msg.Topic
				klog.Infof("kafka read message topic: %s, message: %s", topic, msg.Value)

				switch topic {
				case config_contract.GetConf().Kafka.Topic.OrderTimeout:
					s.HandleOrderTimeout(&msg, ctx)
				case config_contract.GetConf().Kafka.Topic.ConfirmDeduct:
					s.HandleConfirmStockDeduct(&msg, ctx)
				case config_contract.GetConf().Kafka.Topic.RollbackDeduct:
					s.HandleRollbackDeduct(&msg, ctx)
				}
				if err := reader.CommitMessages(ctx, msg); err != nil {
					log.Printf("[Kafka] Commit offset error: %v", err)
				}
			}
		}(reader)
	}
}

func (s *StockConsumer) Close() {
	for _, reader := range s.readers {
		reader.Close()
	}
}

func (s *StockConsumer) HandleConfirmStockDeduct(msg *kafka.Message, ctx context.Context) error {
	var evt mq.ConfirmDeductStockEvent
	if err := json.Unmarshal(msg.Value, &evt); err != nil {
		klog.Errorf("kafka unmarshal message error, %v", err)
		return err
	}
	_, err := s.confirmDeductService.BatchConfirm(ctx, &stock.BatchConfirmDeductReq{ProductItems: evt.ProductItems, OrderId: evt.OrderId})
	if err != nil {
		klog.Errorf("kafka confirm deduct stock error, %v", err)
		return err
	}
	return nil
}

func (s *StockConsumer) HandleRollbackDeduct(msg *kafka.Message, ctx context.Context) error {
	var evt mq.RollbackDeductEvent
	if err := json.Unmarshal(msg.Value, &evt); err != nil {
		klog.Errorf("kafka unmarshal message error, %v", err)
		return err
	}
	_, err := s.rollbackDeductService.BatchRollbackDeduct(ctx, &stock.BatchRollbackDeductReq{OrderId: evt.OrderId, ProductItems: evt.ProductItems})
	if err != nil {
		klog.Errorf("kafka rollback deduct stock error, %v", err)
		return err
	}
	return nil
}

func (s *StockConsumer) HandleOrderTimeout(msg *kafka.Message, ctx context.Context) {
	var evt mq.OrderTimeoutEvent
	if err := json.Unmarshal(msg.Value, &evt); err != nil {
		klog.Errorf("kafka unmarshal message error, %v", err)
		return
	}
	_, err := s.rollbackDeductService.RollbackDeduct(ctx, &stock.RollbackStockReq{
		&stock.ProductStockItem{ProductId: evt.ProductId, StockNum: 1}})
	if err != nil {
		klog.Errorf("kafka rollback deduct stock error, %v", err)
	}
}
