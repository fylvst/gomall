package service

import (
	"context"
	"errors"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/dal"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/dal/mysql"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/dal/redis"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/model"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/stock"
)

type DeductStockService struct {
	ctx context.Context
}

func NewDeductStockService(ctx context.Context) *DeductStockService {
	return &DeductStockService{ctx: ctx}
}

func (s *DeductStockService) Run(req *stock.PreDeductStockReq) (*stock.PreDeductStockResp, error) {
	d := dal.NewInventoryService(s.ctx, mysql.DB, redis.RedisClient)
	res, err := d.PreDeductStock(&model.DeductRequest{
		ProductId:  req.ProductId,
		Quantity:   req.StockNum,
		CheckoutId: req.CheckoutId,
	})
	if err != nil {
		return nil, err
	}
	if !res.Success {
		return nil, errors.New(res.Message)
	}
	return &stock.PreDeductStockResp{}, err
}
