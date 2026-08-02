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
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/cloudwego/biz-demo/gomall/app/checkout/infra/mq"
	"github.com/cloudwego/biz-demo/gomall/app/checkout/infra/mq/producer"
	"github.com/cloudwego/biz-demo/gomall/app/checkout/infra/rpc"
	"github.com/cloudwego/biz-demo/gomall/common/idgen"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/cart"
	checkout "github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/checkout"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/email"
	mq1 "github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/mq"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/order"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/payment"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/product"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/stock"
	"github.com/cloudwego/kitex/pkg/klog"
	"github.com/nats-io/nats.go"
	"github.com/redis/go-redis/v9"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"gorm.io/gorm"
)

const (
	UserProductOrderKey = "seckill:user:%d:product:%d"
	OrderRecordTTL      = 24 * time.Hour
	flashSaleLockTTL    = 30 * time.Second
	productCachePrefix  = "cloudwego_shop"
)

type CheckoutService struct {
	redisClient   *redis.Client
	kafkaProducer *producer.CheckoutProducer
	idGen         *idgen.Snowflake
	db            *gorm.DB
}

type logicalExpireValue[T any] struct {
	Data     T     `json:"data"`
	ExpireAt int64 `json:"expire_at"`
}

type cachedProduct struct {
	ShopId int     `json:"shop_id"`
	Price  float32 `json:"price"`
}

func NewCheckoutService(redisClient *redis.Client, producer *producer.CheckoutProducer, idGen *idgen.Snowflake, db *gorm.DB) *CheckoutService {
	return &CheckoutService{redisClient: redisClient, kafkaProducer: producer, idGen: idGen, db: db}
}

func (s *CheckoutService) Checkout(ctx context.Context, req *checkout.CheckoutReq) (resp *checkout.CheckoutResp, err error) {
	if req == nil || req.UserId == 0 || req.Email == "" {
		return nil, errors.New("invalid checkout request")
	}

	cartResult, err := rpc.CartClient.GetCart(ctx, &cart.GetCartReq{UserId: req.UserId})
	if err != nil {
		return nil, fmt.Errorf("get cart failed: %w", err)
	}
	if cartResult == nil || cartResult.Cart == nil || len(cartResult.Cart.Items) == 0 {
		return nil, errors.New("cart is empty")
	}

	ids := make([]uint32, 0, len(cartResult.Cart.Items))
	productQuantity := make(map[uint32]int32, len(cartResult.Cart.Items))
	productStock := make([]*stock.ProductStockItem, 0, len(cartResult.Cart.Items))
	for _, item := range cartResult.Cart.Items {
		ids = append(ids, item.ProductId)
		productQuantity[item.ProductId] = item.Quantity
		productStock = append(productStock, &stock.ProductStockItem{ProductId: item.ProductId, StockNum: item.Quantity})
	}

	productResp, err := rpc.ProductClient.BatchGetProduct(ctx, &product.BatchGetProductReq{Ids: ids})
	if err != nil {
		return nil, fmt.Errorf("batch get product failed: %w", err)
	}
	if productResp == nil || len(productResp.Products) == 0 {
		return nil, errors.New("product not found")
	}

	oi := make([]*order.OrderItem, 0, len(productResp.Products))
	total := float32(0)
	for _, p := range productResp.Products {
		if p == nil {
			continue
		}
		qty, ok := productQuantity[p.Id]
		if !ok || qty <= 0 {
			continue
		}
		cost := p.Price * float32(qty)
		total += cost
		oi = append(oi, &order.OrderItem{
			Item: &cart.CartItem{ProductId: p.Id, Quantity: qty, ShopId: p.ShopId},
			Cost: cost,
		})
	}
	if len(oi) == 0 {
		return nil, errors.New("no valid order items")
	}

	orderReq := &order.PlaceOrderReq{
		UserId:       req.UserId,
		UserCurrency: "USD",
		OrderItems:   oi,
		Email:        req.Email,
		Address:      req.Address,
	}
	placeOrderResp, err := rpc.OrderClient.PlaceOrder(ctx, orderReq)
	if err != nil {
		return nil, fmt.Errorf("place order failed: %w", err)
	}
	if placeOrderResp == nil || placeOrderResp.OrderId == 0 {
		return nil, errors.New("place order returned empty order id")
	}

	orderID := placeOrderResp.OrderId
	if _, err = rpc.StockClient.BatchDecrStock(ctx, &stock.BatchPreDeductStockReq{ProductItems: productStock, OrderId: orderID}); err != nil {
		_ = s.kafkaProducer.PublishOrderCancelEvent(ctx, &mq1.OrderCancelEvent{OrderId: orderID})
		return nil, fmt.Errorf("batch deduct stock failed: %w", err)
	}

	paymentResp, err := rpc.PaymentClient.Charge(ctx, &payment.ChargeReq{
		UserId:  req.UserId,
		OrderId: orderID,
		Amount:  total,
		Subject: fmt.Sprintf("order %d with %d items", orderID, len(oi)),
	})
	if err != nil || paymentResp == nil || paymentResp.State != "pending" {
		_ = s.kafkaProducer.PublishOrderCancelEvent(ctx, &mq1.OrderCancelEvent{OrderId: orderID})
		_ = s.kafkaProducer.PublishRollbackDeductEvent(ctx, &mq1.RollbackDeductEvent{OrderId: orderID, ProductItems: productStock})
		if err != nil {
			return nil, fmt.Errorf("payment failed: %w", err)
		}
		return nil, errors.New("payment state is not pending")
	}

	if _, err = rpc.CartClient.EmptyCart(ctx, &cart.EmptyCartReq{UserId: req.UserId}); err != nil {
		klog.Warnf("empty cart failed after checkout, user=%d err=%v", req.UserId, err)
	}

	emailReq := email.EmailReq{
		From:        "from@example.com",
		To:          req.Email,
		ContentType: "text/plain",
		Subject:     "You just created an order in CloudWeGo shop",
		Content:     "You just created an order in CloudWeGo shop",
	}
	data, _ := emailReq.Marshal([]byte{})
	msg := &nats.Msg{Subject: "email", Data: data, Header: make(nats.Header)}
	otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(msg.Header))
	_ = mq.Nc.PublishMsg(msg)

	return &checkout.CheckoutResp{Url: paymentResp.Url}, nil
}

// FlashSale handles seckill requests and publishes order creation to Kafka.
func (s *CheckoutService) FlashSale(ctx context.Context, req *checkout.FlashSaleReq) (resp *checkout.FlashSaleResp, err error) {
	if req == nil || req.UserId == 0 || req.ProductId == 0 || req.Email == "" || req.Address == nil {
		return nil, errors.New("invalid flash sale request")
	}

	key := fmt.Sprintf(UserProductOrderKey, req.UserId, req.ProductId)

	lockToken := fmt.Sprintf("%d", s.idGen.NextID())
	success, err := s.redisClient.SetNX(ctx, key, lockToken, flashSaleLockTTL).Result()
	if err != nil {
		klog.Errorf("redis setnx failed: %v", err)
		return nil, errors.New("system busy")
	}
	if !success {
		return nil, errors.New("already ordered or request in progress")
	}
	defer s.releaseFlashSaleLock(context.Background(), key, lockToken)

	cached, err := s.getProductFromCache(ctx, req.ProductId)
	if err != nil {
		_ = s.redisClient.Del(ctx, key).Err()
		return nil, err
	}

	rollbackStock := func() {
		_, rbErr := rpc.StockClient.IncrStock(ctx, &stock.RollbackStockReq{ProductItem: &stock.ProductStockItem{ProductId: req.ProductId, StockNum: 1}})
		if rbErr != nil {
			klog.Errorf("rollback stock failed, user=%d product=%d err=%v", req.UserId, req.ProductId, rbErr)
		}
	}

	if _, err = rpc.StockClient.DecrStock(ctx, &stock.PreDeductStockReq{ProductItem: &stock.ProductStockItem{ProductId: req.ProductId, StockNum: 1}}); err != nil {
		_ = s.redisClient.Del(ctx, key).Err()
		return nil, fmt.Errorf("pre-deduct stock failed: %w", err)
	}

	/*event := mq1.OrderCreateEvent{
		MessageId: s.idGen.NextID(),
		UserId:    req.UserId,
		ProductId: req.ProductId,
		Quantity:  1,
		ShopId:    int64(cached.ShopId),
		Amount:    cached.Price,
		Consignee: &mq1.Consignee{
			Email:    req.Email,
			Street:   req.Address.Street,
			ZipCode:  req.Address.ZipCode,
			District: req.Address.District,
			City:     req.Address.City,
			Province: req.Address.Province,
		},
	}

	// Directly publish to Kafka (at-least-once with retry on producer side).
	err = s.kafkaProducer.PublishOrderCreateEvent(ctx, &event)
	if err != nil {
		klog.Errorf("publish kafka message failed, err=%s", err.Error())
		rollbackStock()
		_ = s.redisClient.Del(ctx, key).Err()
		return nil, fmt.Errorf("publish kafka message failed: %w", err)
	}*/

	//直接rpc调用
	_, err = rpc.OrderClient.PlaceOrder(ctx, &order.PlaceOrderReq{
		UserId:  req.UserId,
		Address: req.Address,
		Email:   req.Email,
		OrderItems: []*order.OrderItem{
			{
				Cost: cached.Price,
				Item: &cart.CartItem{
					ProductId: req.ProductId,
					Quantity:  1,
					ShopId:    int64(cached.ShopId),
				},
			},
		},
	})
	if err != nil {
		rollbackStock()
		klog.Errorf("place order failed:", err.Error())
		return nil, err
	}

	//CDC方案的实现
	/*payloadBytes, err := json.Marshal(event)
	if err != nil {
		rollbackStock()
		_ = s.redisClient.Del(ctx, key).Err()
		return nil, fmt.Errorf("marshal outbox payload failed: %w", err)
	}

	outbox := &model.OrderOutbox{
		MessageID:  event.MessageId,
		BizType:    "ORDER_CREATE",
		BizKey:     fmt.Sprintf("%d_%d", req.UserId, req.ProductId),
		Topic:      "ORDER_CREATE",
		Payload:    datatypes.JSONB{Data: json.RawMessage(payloadBytes)},
		Status:     model.PENDING,
		RetryCount: 0,
	}
	if err = dal.CreateOrderOutbox(ctx, s.db, outbox); err != nil {
		rollbackStock()
		return nil, fmt.Errorf("create order outbox failed: %w", err)
	}*/

	return &checkout.FlashSaleResp{Result: "SUCCESS"}, nil
}

func (s *CheckoutService) releaseFlashSaleLock(ctx context.Context, key, token string) {
	const lua = `
if redis.call("get", KEYS[1]) == ARGV[1] then
	return redis.call("del", KEYS[1])
else
	return 0
end`
	if err := s.redisClient.Eval(ctx, lua, []string{key}, token).Err(); err != nil {
		klog.Warnf("release flashsale lock failed, key=%s err=%v", key, err)
	}
}

func (s *CheckoutService) getProductFromCache(ctx context.Context, productId uint32) (*cachedProduct, error) {
	cacheKey := fmt.Sprintf("%s:product_%d", productCachePrefix, productId)
	val, err := s.redisClient.Get(ctx, cacheKey).Bytes()
	if err == nil {
		var wrapper logicalExpireValue[cachedProduct]
		if err := json.Unmarshal(val, &wrapper); err == nil {
			if wrapper.Data.ShopId != 0 && wrapper.Data.Price > 0 {
				if wrapper.ExpireAt <= time.Now().Unix() {
					klog.Warnf("product cache logical expired, product_id=%d", productId)
				}
				return &wrapper.Data, nil
			}
		}
	}

	resp, err := rpc.ProductClient.GetProduct(ctx, &product.GetProductReq{Id: productId})
	if err != nil {
		return nil, fmt.Errorf("get product failed: %w", err)
	}
	if resp == nil || resp.Product == nil {
		return nil, errors.New("product not found")
	}
	if resp.Product.ShopId == 0 || resp.Product.Price <= 0 {
		return nil, errors.New("product data invalid")
	}
	return &cachedProduct{ShopId: int(resp.Product.ShopId), Price: resp.Product.Price}, nil
}

func floatEqual(a, b float32) bool {
	return math.Abs(float64(a-b)) < 1e-5
}
