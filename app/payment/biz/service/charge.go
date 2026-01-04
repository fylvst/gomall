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
)

type ChargeService struct {
	ctx context.Context
} // NewChargeService new ChargeService
func NewChargeService(ctx context.Context) *ChargeService {
	return &ChargeService{ctx: ctx}
}

// GetByCheckoutId create note info
/*func (s *ChargeService) GetByCheckoutId(req *payment.ChargeReq) (resp *payment.ChargeResp, err error) {
	n := rand.Intn(100)
	if n < 5 {
		s.kafkaProducer.PublishPaymentFailedEvent(s.ctx, &mq.PaymentFailedEvent{OrderId: req.OrderId, UserId: req.UserId})
		return nil, fmt.Errorf("payment failed")
	} else if n < 100 {
		s.kafkaProducer.PublishPaymentTimeoutEvent(s.ctx, &mq.PaymentTimeoutEvent{OrderId: req.OrderId, UserId: req.UserId})
		return nil, fmt.Errorf("payment timeout")
	}
	card := creditcard.Card{
		Number: req.CreditCard.CreditCardNumber,
		Cvv:    strconv.Itoa(int(req.CreditCard.CreditCardCvv)),
		Month:  strconv.Itoa(int(req.CreditCard.CreditCardExpirationMonth)),
		Year:   strconv.Itoa(int(req.CreditCard.CreditCardExpirationYear)),
	}

	err = card.Validate(true)
	if err != nil {
		return nil, kerrors.NewBizStatusError(400, err.Error())
	}

	transactionId, err := uuid.NewRandom()
	if err != nil {
		return nil, err
	}
	err = model.CreatePaymentLog(mysql.DB, s.ctx, &model.PaymentLog{
		UserId:        req.UserId,
		OrderId:       req.OrderId,
		TransactionId: transactionId.String(),
		Amount:        req.Amount,
		PayAt:         time.Now(),
	})
	if err != nil {
		return nil, err
	}

	s.kafkaProducer.PublishOrderPaidEvent(s.ctx, &mq.OrderPaidEvent{OrderId: req.OrderId, UserId: req.UserId})
	return &payment.ChargeResp{TransactionId: transactionId.String()}, nil
}*/
