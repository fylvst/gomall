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
	"errors"
	"fmt"
	"github.com/cloudwego/biz-demo/gomall/app/checkout/infra/mq"
	"github.com/cloudwego/biz-demo/gomall/app/checkout/infra/mq/producer"
	"github.com/cloudwego/biz-demo/gomall/app/checkout/infra/rpc"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/cart"
	checkout "github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/checkout"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/email"
	mq1 "github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/mq"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/order"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/payment"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/product"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/stock"
	"github.com/cloudwego/kitex/pkg/klog"
	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
)

type CheckoutService struct {
	ctx           context.Context
	kafkaProducer *producer.CheckoutProducer
} // NewCheckoutService new CheckoutService
func NewCheckoutService(ctx context.Context) *CheckoutService {
	return &CheckoutService{ctx: ctx, kafkaProducer: producer.NewCheckoutProducer(mq.Brokers)}
}

/*
	GetByCheckoutId

1. get cart
2. calculate cart
3. create order
4. empty cart
5. pay
6. change order result
7. finish
*/
func (s *CheckoutService) AsyncRun(req *checkout.CheckoutReq) (resp *checkout.CheckoutResp, err error) {
	// Finish your business logic.
	// Idempotent
	// get cart
	cartResult, err := rpc.CartClient.GetCart(s.ctx, &cart.GetCartReq{UserId: req.UserId})
	if err != nil {
		klog.Error(err)
		err = fmt.Errorf("GetCart.err:%v", err)
		return
	}
	if cartResult == nil || cartResult.Cart == nil || len(cartResult.Cart.Items) == 0 {
		err = errors.New("cart is empty")
		return
	}
	var (
		oi    []*order.OrderItem
		total float32
	)
	for _, cartItem := range cartResult.Cart.Items {
		productResp, resultErr := rpc.ProductClient.GetProduct(s.ctx, &product.GetProductReq{Id: cartItem.ProductId})
		if resultErr != nil {
			klog.Error(resultErr)
			err = resultErr
			return
		}
		if productResp.Product == nil {
			continue
		}
		p := productResp.Product
		cost := p.Price * float32(cartItem.Quantity)
		total += cost
		oi = append(oi, &order.OrderItem{
			Item: &cart.CartItem{ProductId: cartItem.ProductId, Quantity: cartItem.Quantity},
			Cost: cost,
		})
	}
	//prededuct stock
	checkoutId, _ := uuid.NewUUID()
	for index, item := range oi {
		_, err := rpc.StockClient.DecrStock(s.ctx, &stock.PreDeductStockReq{ProductId: item.Item.ProductId, StockNum: int64(item.Item.Quantity), CheckoutId: checkoutId.String()})
		if err != nil {
			err = fmt.Errorf("Charge.err:%v", err)
			for i := 0; i < index; i++ {
				rpc.StockClient.IncrStock(s.ctx, &stock.RollbackStockReq{ProductId: oi[i].Item.ProductId, StockNum: int64(oi[i].Item.Quantity), CheckoutId: checkoutId.String()})
			}
			return nil, err
		}
	}

	// async create order
	orderEvent := &mq1.OrderCreateEvent{
		UserId:       req.UserId,
		UserCurrency: "USD",
		OrderItems:   oi,
		Email:        req.Email,
		CheckoutId:   checkoutId.String(),
	}
	if req.Address != nil {
		addr := req.Address
		orderEvent.Address = &order.Address{
			Street:   addr.Street,
			City:     addr.City,
			District: addr.District,
			Province: addr.Province,
			ZipCode:  addr.ZipCode,
		}
	}
	err = s.kafkaProducer.PublishOrderCreateEvent(s.ctx, orderEvent)
	if err != nil {
		err = fmt.Errorf("PlaceOrder.err:%v", err)
		return
	}

	//payment
	paymentResp, err := rpc.PaymentClient.Charge(s.ctx, &payment.ChargeReq{UserId: req.UserId,
		CheckoutId: checkoutId.String(),
		Amount:     total,
		Subject:    fmt.Sprintf("%s共%d件商品", checkoutId, len(oi))})
	if err != nil || paymentResp.State != "pending" {
		err = fmt.Errorf("payment failed:%v", err)
		return
	}

	// async empty cart
	err = s.kafkaProducer.PublishEmptyCartEvent(s.ctx, &mq1.EmptyCartEvent{UserId: req.UserId})
	if err != nil {
		err = fmt.Errorf("SendEmptyCartMessage.err:%v", err)
		return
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

	// otel inject
	otel.GetTextMapPropagator().Inject(s.ctx, propagation.HeaderCarrier(msg.Header))

	_ = mq.Nc.PublishMsg(msg)

	resp = &checkout.CheckoutResp{Url: paymentResp.Url}
	return
}

/*func (s *CheckoutService) GetByCheckoutId(req *checkout.CheckoutReq) (resp *checkout.CheckoutResp, err error) {
	// Finish your business logic.
	// Idempotent
	// get cart
	cartResult, err := rpc.CartClient.GetCart(s.ctx, &cart.GetCartReq{UserId: req.UserId})
	if err != nil {
		klog.Error(err)
		err = fmt.Errorf("GetCart.err:%v", err)
		return
	}
	if cartResult == nil || cartResult.Cart == nil || len(cartResult.Cart.Items) == 0 {
		err = errors.New("cart is empty")
		return
	}
	var (
		oi    []*order.OrderItem
		total float32
	)
	for _, cartItem := range cartResult.Cart.Items {
		productResp, resultErr := rpc.ProductClient.GetProduct(s.ctx, &product.GetProductReq{Id: cartItem.ProductId})
		if resultErr != nil {
			klog.Error(resultErr)
			err = resultErr
			return
		}
		if productResp.Product == nil {
			continue
		}
		p := productResp.Product
		cost := p.Price * float32(cartItem.Quantity)
		total += cost
		oi = append(oi, &order.OrderItem{
			Item: &cart.CartItem{ProductId: cartItem.ProductId, Quantity: cartItem.Quantity},
			Cost: cost,
		})
	}
	//prededuct stock
	freezeId, _ := uuid.NewUUID()
	for index, item := range oi {
		_, err := rpc.StockClient.DecrStock(s.ctx, &stock.PreDeductStockReq{ProductId: item.Item.ProductId, StockNum: int64(item.Item.Quantity), FreezeId: freezeId.String()})
		if err != nil {
			err = fmt.Errorf("Charge.err:%v", err)
			for i := 0; i < index; i++ {
				rpc.StockClient.IncrStock(s.ctx, &stock.RollbackStockReq{ProductId: oi[i].Item.ProductId, StockNum: int64(oi[i].Item.Quantity), FreezeId: freezeId.String()})
			}
			return nil, err
		}
	}

	// create order
	orderReq := &order.PlaceOrderReq{
		UserId:       req.UserId,
		UserCurrency: "USD",
		OrderItems:   oi,
		Email:        req.Email,
		FreezeId:     freezeId.String(),
	}
	if req.Address != nil {
		addr := req.Address
		zipCodeInt, _ := strconv.Atoi(addr.ZipCode)
		orderReq.Address = &order.Address{
			StreetAddress: addr.StreetAddress,
			City:          addr.City,
			Country:       addr.Country,
			State:         addr.State,
			ZipCode:       int32(zipCodeInt),
		}
	}
	orderResult, err := rpc.OrderClient.PlaceOrder(s.ctx, orderReq)
	if err != nil {
		err = fmt.Errorf("PlaceOrder.err:%v", err)
		return
	}
	klog.Info("orderResult", orderResult)

	// empty cart
	emptyResult, err := rpc.CartClient.EmptyCart(s.ctx, &cart.EmptyCartReq{UserId: req.UserId})
	if err != nil {
		err = fmt.Errorf("EmptyCart.err:%v", err)
		return
	}
	klog.Info(emptyResult)
	// charge
	var orderId string
	if orderResult != nil || orderResult.Order != nil {
		orderId = orderResult.Order.OrderId
	}
	payReq := &payment.ChargeReq{
		UserId:  req.UserId,
		OrderId: orderId,
		Amount:  total,
		CreditCard: &payment.CreditCardInfo{
			CreditCardNumber:          req.CreditCard.CreditCardNumber,
			CreditCardExpirationYear:  req.CreditCard.CreditCardExpirationYear,
			CreditCardExpirationMonth: req.CreditCard.CreditCardExpirationMonth,
			CreditCardCvv:             req.CreditCard.CreditCardCvv,
		},
	}
	paymentResult, err := rpc.PaymentClient.Charge(s.ctx, payReq)
	if err != nil {
		err = fmt.Errorf("Charge.err:%v", err)
		//rollback deduct stock
		for _, item := range oi {
			rpc.StockClient.IncrStock(s.ctx, &stock.RollbackStockReq{ProductId: item.Item.ProductId, StockNum: int64(item.Item.Quantity), OrderId: orderResult.Order.OrderId})
		}
		return nil, err
	}
	//confirm deduct stock
	for _, item := range oi {
		rpc.StockClient.ConfirmDeduct(s.ctx, &stock.ConfirmDeductReq{ProductId: item.Item.ProductId, StockNum: int64(item.Item.Quantity), OrderId: orderResult.Order.OrderId})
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

	// otel inject
	otel.GetTextMapPropagator().Inject(s.ctx, propagation.HeaderCarrier(msg.Header))

	_ = mq.Nc.PublishMsg(msg)

	klog.Info(paymentResult)
	// change order state
	klog.Info(orderResult)
	_, err = rpc.OrderClient.MarkOrderPaid(s.ctx, &order.MarkOrderPaidReq{UserId: req.UserId, OrderId: orderId})
	if err != nil {
		klog.Error(err)
		return
	}

	resp = &checkout.CheckoutResp{
		OrderId:       orderId,
		TransactionId: paymentResult.TransactionId,
	}
	return
}*/
