package service

import (
	"context"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/payment"
)

type PayService interface {
	Pay(ctx context.Context, req *payment.ChargeReq) (resp *payment.ChargeResp, err error)
}
