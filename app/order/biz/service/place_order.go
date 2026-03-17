// Copyright 2024 CloudWeGo Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/cloudwego/biz-demo/gomall/app/order/biz/model"
	"github.com/cloudwego/biz-demo/gomall/app/order/infra/mq/producer"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/mq"
	order "github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/order"
	rocketmq1 "github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/rocketmq"
	"github.com/cloudwego/kitex/pkg/klog"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type PlaceOrderService struct {
	db            *gorm.DB
	idGen         IDGenerator
	redisClient   *redis.Client
	producer      *producer.OrderProducer
	delayProducer *producer.DelayProducer
}

func NewPlaceOrderService(db *gorm.DB, idGen IDGenerator, p *producer.OrderProducer, delayProducer *producer.DelayProducer, redisCli *redis.Client) *PlaceOrderService {
	return &PlaceOrderService{
		db:            db,
		idGen:         idGen,
		producer:      p,
		delayProducer: delayProducer,
		redisClient:   redisCli,
	}
}

func (s *PlaceOrderService) PlaceOrder(ctx context.Context, req *order.PlaceOrderReq) (resp *order.PlaceOrderResp, err error) {
	if len(req.OrderItems) == 0 {
		return nil, bizInvalidArgument("order_items empty")
	}

	itemsByShop := make(map[int64][]*order.OrderItem)
	for _, oi := range req.OrderItems {
		if oi == nil || oi.Item == nil {
			return nil, bizInvalidArgument("invalid order item")
		}
		shopID := oi.Item.ShopId
		itemsByShop[shopID] = append(itemsByShop[shopID], oi)
	}

	err = s.db.Transaction(func(tx *gorm.DB) error {
		parentOrder := &model.Order{
			OrderId:      s.idGen.NextID(),
			OrderType:    model.OrderTypeParent,
			OrderState:   model.OrderStatePlaced,
			UserId:       req.UserId,
			UserCurrency: req.UserCurrency,
			Consignee: model.Consignee{
				Email: req.Email,
			},
		}
		if req.Address != nil {
			a := req.Address
			parentOrder.Consignee.Street = a.Street
			parentOrder.Consignee.District = a.District
			parentOrder.Consignee.City = a.City
			parentOrder.Consignee.Province = a.Province
			parentOrder.Consignee.ZipCode = a.ZipCode
		}
		if err := tx.Create(parentOrder).Error; err != nil {
			return err
		}

		for shopID, shopItems := range itemsByShop {
			childOrder := &model.Order{
				OrderId:       s.idGen.NextID(),
				ParentOrderId: parentOrder.OrderId,
				OrderType:     model.OrderTypeChild,
				ShopId:        shopID,
				OrderState:    model.OrderStatePlaced,
				UserId:        req.UserId,
				UserCurrency:  req.UserCurrency,
				Consignee:     parentOrder.Consignee,
			}
			if err := tx.Create(childOrder).Error; err != nil {
				return err
			}

			itemList := make([]*model.OrderItem, 0, len(shopItems))
			for _, it := range shopItems {
				itemList = append(itemList, &model.OrderItem{
					OrderIdRefer: childOrder.OrderId,
					ProductId:    it.Item.ProductId,
					ShopId:       it.Item.ShopId,
					Quantity:     it.Item.Quantity,
					Cost:         it.Cost,
				})
			}
			if err := tx.Create(&itemList).Error; err != nil {
				return err
			}
		}

		resp = &order.PlaceOrderResp{OrderId: parentOrder.OrderId}
		return nil
	})

	return resp, err
}

func (s *PlaceOrderService) PlaceOrderFromMessage(ctx context.Context, evt mq.OrderCreateEvent) error {
	orderID := s.idGen.NextID()
	idempotentKey := fmt.Sprintf("order:msg:%d", evt.MessageId)

	ok, err := s.redisClient.SetNX(ctx, idempotentKey, orderID, 24*time.Hour).Result()
	if err != nil {
		return fmt.Errorf("redis setnx failed: %w", err)
	}
	if !ok {
		klog.Infof("message_id=%d already processed (redis), skip", evt.MessageId)
		return nil
	}

	err = s.db.Transaction(func(tx *gorm.DB) error {
		o := &model.Order{
			OrderId:      orderID,
			OrderType:    model.OrderTypeParent,
			OrderState:   model.OrderStatePlaced,
			ShopId:       evt.ShopId,
			UserId:       evt.UserId,
			UserCurrency: "USD",
			Consignee: model.Consignee{
				Email:    evt.Consignee.Email,
				Street:   evt.Consignee.Street,
				ZipCode:  evt.Consignee.ZipCode,
				Province: evt.Consignee.Province,
				City:     evt.Consignee.City,
				District: evt.Consignee.District,
			},
			OrderItems: []model.OrderItem{
				{
					ProductId:    evt.ProductId,
					Quantity:     evt.Quantity,
					Cost:         evt.Amount,
					OrderIdRefer: orderID,
					ShopId:       evt.ShopId,
				},
			},
		}
		if err := tx.Create(o).Error; err != nil {
			return fmt.Errorf("create order failed: %w", err)
		}
		return nil
	})
	if err != nil {
		s.redisClient.Del(ctx, idempotentKey)
		return err
	}

	s.producer.PublishOrderCreatedEvent(ctx, &mq.OrderCreatedEvent{OrderId: orderID, MessageId: evt.MessageId})

	timeoutEvent := &rocketmq1.OrderTimeout{OrderId: orderID}
	bytes, err := json.Marshal(timeoutEvent)
	if err != nil {
		klog.Errorf("marshal order timeout event failed: %v", err)
		return fmt.Errorf("marshal order timeout event failed: %w", err)
	}
	s.delayProducer.SendOrderTimeout(ctx, bytes)
	return nil
}
