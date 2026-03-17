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
	"errors"

	"gorm.io/gorm"
)

var (
	ErrOrderNotFound     = errors.New("order not found")
	ErrOrderUserMismatch = errors.New("order does not belong to user")
	ErrOrderShopMismatch = errors.New("order does not belong to shop")
)

type Consignee struct {
	Email    string
	Street   string
	District string
	City     string
	Province string
	ZipCode  int32
}

type OrderState int8

type OrderType int8

const (
	OrderStateUnknown  OrderState = 0
	OrderStatePlaced   OrderState = 1
	OrderStatePaid     OrderState = 2
	OrderStateCanceled OrderState = 3
	OrderStateTimeout  OrderState = 4

	OrderTypeUnknown OrderType = 0
	OrderTypeParent  OrderType = 1
	OrderTypeChild   OrderType = 2
)

type Order struct {
	Base
	OrderId       int64     `gorm:"uniqueIndex"` // still keep unique index
	ParentOrderId int64     `gorm:"index;default:0"`
	OrderType     OrderType `gorm:"type:tinyint;default:0"`
	ShopId        int64     `gorm:"index;default:0"`
	UserId        uint32
	UserCurrency  string
	TradeNo       string
	Consignee     Consignee   `gorm:"embedded"`
	OrderItems    []OrderItem `gorm:"foreignKey:OrderIdRefer;references:OrderId"`
	OrderState    OrderState  `gorm:"type:tinyint;default:0"`
}

func (o Order) TableName() string {
	return "order"
}

func (o Order) IsParent() bool {
	if o.ParentOrderId != 0 {
		return false
	}
	if o.OrderType == OrderTypeUnknown {
		return true
	}
	return o.OrderType == OrderTypeParent
}

func OrderStateString(state OrderState) string {
	switch state {
	case OrderStatePlaced:
		return "placed"
	case OrderStatePaid:
		return "paid"
	case OrderStateCanceled:
		return "canceled"
	case OrderStateTimeout:
		return "timeout"
	default:
		return "unknown"
	}
}

func CreateOrder(db *gorm.DB, ctx context.Context, o *Order) error {
	return db.WithContext(ctx).Create(o).Error
}

func ListOrder(db *gorm.DB, ctx context.Context, userId uint32, page, pageSize int) (orders []Order, total int64, err error) {
	q := db.WithContext(ctx).Model(&Order{}).Where("user_id = ? AND parent_order_id = ?", userId, 0)
	if err = q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * pageSize
	if offset < 0 {
		offset = 0
	}
	err = q.Preload("OrderItems").Offset(offset).Limit(pageSize).Find(&orders).Error
	if err != nil {
		return nil, 0, err
	}

	for i := range orders {
		if err = fillParentOrderItems(db, ctx, &orders[i]); err != nil {
			return nil, 0, err
		}
	}
	return
}

func ListOrderByUserAndShop(db *gorm.DB, ctx context.Context, userId uint32, shopId int64, page, pageSize int) (orders []Order, total int64, err error) {
	childParentIDs := make([]int64, 0)
	if err = db.WithContext(ctx).
		Model(&Order{}).
		Where("user_id = ? AND parent_order_id <> 0 AND shop_id = ?", userId, shopId).
		Distinct().
		Pluck("parent_order_id", &childParentIDs).Error; err != nil {
		return nil, 0, err
	}

	directParentIDs := make([]int64, 0)
	if err = db.WithContext(ctx).
		Model(&Order{}).
		Where("user_id = ? AND parent_order_id = 0 AND shop_id = ?", userId, shopId).
		Distinct().
		Pluck("order_id", &directParentIDs).Error; err != nil {
		return nil, 0, err
	}

	parentIDSet := make(map[int64]struct{}, len(childParentIDs)+len(directParentIDs))
	for _, id := range childParentIDs {
		parentIDSet[id] = struct{}{}
	}
	for _, id := range directParentIDs {
		parentIDSet[id] = struct{}{}
	}
	if len(parentIDSet) == 0 {
		return []Order{}, 0, nil
	}

	parentIDs := make([]int64, 0, len(parentIDSet))
	for id := range parentIDSet {
		parentIDs = append(parentIDs, id)
	}

	q := db.WithContext(ctx).Model(&Order{}).Where("parent_order_id = 0 AND order_id IN ?", parentIDs)
	if err = q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * pageSize
	if offset < 0 {
		offset = 0
	}
	err = q.Preload("OrderItems").Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&orders).Error
	if err != nil {
		return nil, 0, err
	}

	for i := range orders {
		if err = fillParentOrderItems(db, ctx, &orders[i]); err != nil {
			return nil, 0, err
		}
	}
	return orders, total, nil
}

func GetOrder(db *gorm.DB, ctx context.Context, orderId int64) (order *Order, err error) {
	var o Order
	err = db.WithContext(ctx).Where(&Order{OrderId: orderId}).Preload("OrderItems").First(&o).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}
	if err = fillParentOrderItems(db, ctx, &o); err != nil {
		return nil, err
	}
	return &o, nil
}

func CheckOrderUserAndShop(db *gorm.DB, ctx context.Context, orderId int64, userId uint32, shopId int64) (*Order, error) {
	o, err := GetOrder(db, ctx, orderId)
	if err != nil {
		return nil, err
	}
	if o.UserId != userId {
		return nil, ErrOrderUserMismatch
	}
	match, err := isOrderBelongToShop(db, ctx, o, shopId)
	if err != nil {
		return nil, err
	}
	if !match {
		return nil, ErrOrderShopMismatch
	}
	return o, nil
}

func isOrderBelongToShop(db *gorm.DB, ctx context.Context, o *Order, shopId int64) (bool, error) {
	if o == nil {
		return false, nil
	}
	if o.ParentOrderId != 0 {
		return o.ShopId == shopId, nil
	}
	if o.ShopId == shopId {
		return true, nil
	}
	var cnt int64
	err := db.WithContext(ctx).Model(&Order{}).Where("parent_order_id = ? AND shop_id = ?", o.OrderId, shopId).Count(&cnt).Error
	if err != nil {
		return false, err
	}
	return cnt > 0, nil
}

func OrderPaid(db *gorm.DB, ctx context.Context, orderId int64, tradeNo string) error {
	m := map[string]interface{}{
		"order_state": OrderStatePaid,
		"trade_no":    tradeNo,
	}
	return db.WithContext(ctx).Model(&Order{}).Where("order_id = ? OR parent_order_id = ?", orderId, orderId).Updates(m).Error
}

func CancelOrder(db *gorm.DB, ctx context.Context, orderId int64) error {
	return db.WithContext(ctx).Model(&Order{}).Where("order_id = ? OR parent_order_id = ?", orderId, orderId).Update("order_state", OrderStateCanceled).Error
}

func TimeoutOrder(db *gorm.DB, ctx context.Context, orderId int64) error {
	return db.WithContext(ctx).Model(&Order{}).Where("order_id = ? OR parent_order_id = ?", orderId, orderId).Update("order_state", OrderStateTimeout).Error
}

func UpdateOrderAddress(db *gorm.DB, ctx context.Context, orderId int64, consignee Consignee) error {
	updates := map[string]interface{}{
		"street":   consignee.Street,
		"district": consignee.District,
		"city":     consignee.City,
		"province": consignee.Province,
		"zip_code": consignee.ZipCode,
	}
	return db.WithContext(ctx).
		Model(&Order{}).
		Where("order_id = ? OR parent_order_id = ?", orderId, orderId).
		Updates(updates).Error
}

func fillParentOrderItems(db *gorm.DB, ctx context.Context, o *Order) error {
	if o == nil || !o.IsParent() {
		return nil
	}

	var children []Order
	if err := db.WithContext(ctx).
		Select("order_id").
		Where("parent_order_id = ?", o.OrderId).
		Find(&children).Error; err != nil {
		return err
	}
	if len(children) == 0 {
		return nil
	}

	childOrderIDs := make([]int64, 0, len(children))
	for _, child := range children {
		childOrderIDs = append(childOrderIDs, child.OrderId)
	}

	items := make([]OrderItem, 0)
	if err := db.WithContext(ctx).Where("order_id_refer IN ?", childOrderIDs).Find(&items).Error; err != nil {
		return err
	}
	o.OrderItems = items
	return nil
}
