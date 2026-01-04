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

package model

import (
	"context"
	"gorm.io/gorm"
)

type Consignee struct {
	Email    string
	Street   string
	District string
	City     string
	Province string
	ZipCode  int32
}

type OrderState string

const (
	OrderStatePlaced   OrderState = "placed"
	OrderStatePaid     OrderState = "paid"
	OrderStateCanceled OrderState = "canceled"
)

type Order struct {
	Base
	OrderId      string `gorm:"uniqueIndex;size:256"`
	CheckoutId   string `gorm:"size:256"`
	UserId       uint32
	UserCurrency string
	TradeNo      string
	Consignee    Consignee   `gorm:"embedded"`
	OrderItems   []OrderItem `gorm:"foreignKey:OrderIdRefer;references:OrderId"`
	OrderState   OrderState
}

func (o Order) TableName() string {
	return "order"
}

func CreateOrder(db *gorm.DB, ctx context.Context, o *Order) error {
	return db.WithContext(ctx).Create(o).Error
}

func ListOrder(db *gorm.DB, ctx context.Context, userId uint32, page, pageSize int) (orders []Order, total int64, err error) {
	err = db.Model(&Order{}).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * pageSize
	err = db.WithContext(ctx).
		Model(&Order{}).
		Where(&Order{UserId: userId}).
		Preload("OrderItems").Offset(offset).Limit(pageSize).Find(&orders).Error
	return
}

func GetOrder(db *gorm.DB, ctx context.Context, orderId string) (order *Order, err error) {
	err = db.WithContext(ctx).Where(&Order{OrderId: orderId}).Preload("OrderItems").First(&order).Error
	return
}

func GetOrderByCheckoutId(db *gorm.DB, ctx context.Context, checkoutId string) (order *Order, err error) {
	if err := db.WithContext(ctx).Model(&Order{}).Where("checkout_id = ?", checkoutId).Preload("OrderItems").First(&order).Error; err != nil {
		return order, err
	}
	return order, nil
}

func OrderPaid(db *gorm.DB, ctx context.Context, checkoutId string, tradeNo string) error {
	m := map[string]interface{}{
		"order_state": OrderStatePaid,
		"trade_no":    tradeNo,
	}
	return db.WithContext(ctx).Model(&Order{}).Where("checkout_id = ?", checkoutId).Updates(m).Error
}

func CancelOrder(db *gorm.DB, ctx context.Context, checkoutId string) error {
	return db.WithContext(ctx).Model(&Order{}).Where("checkout_id = ?", checkoutId).Update("order_state", OrderStateCanceled).Error
}
