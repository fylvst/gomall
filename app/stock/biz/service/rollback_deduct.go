package service

import (
	"context"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/dal"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/dal/mysql"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/dal/redis"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/model"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/stock"
)

type RollbackDeductService struct {
	ctx context.Context
}

func NewRollbackDeductService(ctx context.Context) *RollbackDeductService {
	return &RollbackDeductService{ctx: ctx}
}

func (s *RollbackDeductService) Run(req *stock.RollbackStockReq) (*stock.RollbackStockResp, error) {
	d := dal.NewInventoryService(s.ctx, mysql.DB, redis.RedisClient)
	err := d.RollbackDeduct(&model.RollbackRequest{
		ProductId:  req.ProductId,
		Quantity:   req.StockNum,
		CheckoutId: req.CheckoutId,
	})
	if err != nil {
		return nil, err
	}
	return &stock.RollbackStockResp{}, nil
}
