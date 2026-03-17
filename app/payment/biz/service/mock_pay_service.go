package service

import (
	"context"
	"github.com/cloudwego/biz-demo/gomall/app/payment/biz/model"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/payment"
)

type MockPayService struct {
	ctx context.Context
}

func NewMockPayService(ctx context.Context) *MockPayService {
	return &MockPayService{ctx: ctx}
}

func (s *MockPayService) Run(req *payment.ChargeReq) (resp *payment.ChargeResp, err error) {
	return &payment.ChargeResp{Url: "http://localhost/8080/payment_mock", State: string(model.PaymentStatePending)}, nil
}
