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

type PaymentState string

const (
	PaymentStatePaid     PaymentState = "paid"
	PaymentStateCanceled PaymentState = "canceled"
	PaymentStateFailed   PaymentState = "failed"
	PaymentStateExpired  PaymentState = "expired"
	PaymentStatePending  PaymentState = "pending"
)

type PaymentLog struct {
	Base
	UserId     uint32       `json:"user_id"`
	CheckoutId string       `json:"checkout_id"`
	Amount     float32      `json:"amount"`
	State      PaymentState `json:"state"`
}

func (p PaymentLog) TableName() string {
	return "payment"
}

func CreatePaymentLog(db *gorm.DB, ctx context.Context, payment *PaymentLog) error {
	return db.WithContext(ctx).Model(&PaymentLog{}).Create(payment).Error
}

func GetPaymentLog(db *gorm.DB, ctx context.Context, checkoutId string) (*PaymentLog, error) {
	payLog := PaymentLog{}
	err := db.WithContext(ctx).Model(&PaymentLog{}).Where("checkout_id = ?", checkoutId).First(&payLog).Error
	if err != nil {
		return nil, err
	}
	return &payLog, nil
}

func UpdatePaymentLog(db *gorm.DB, ctx context.Context, checkoutId string, state PaymentState) error {
	return db.WithContext(ctx).Model(PaymentLog{}).Where("checkout_id = ?", checkoutId).Update("state", state).Error
}
