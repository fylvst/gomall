package service

import (
	"context"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/dal"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/dal/mysql"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/dal/redis"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/model"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/stock"
)

type ConfirmDeductService struct {
	ctx context.Context
}

func NewConfirmDeductService(ctx context.Context) *ConfirmDeductService {
	return &ConfirmDeductService{ctx: ctx}
}
func (s *ConfirmDeductService) Run(req *stock.ConfirmDeductReq) (*stock.ConfirmDeductResp, error) {
	d := dal.NewInventoryService(s.ctx, mysql.DB, redis.RedisClient)
	err := d.ConfirmDeduct(&model.ConfirmRequest{
		ProductId:  req.ProductId,
		Quantity:   req.StockNum,
		CheckoutId: req.CheckoutId,
	})
	if err != nil {
		return nil, err
	}
	return &stock.ConfirmDeductResp{}, nil
}
