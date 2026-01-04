package service

import (
	"context"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/dal"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/dal/mysql"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/dal/redis"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/stock"
)

type GetStockService struct {
	ctx context.Context
}

func NewGetStockService(ctx context.Context) *GetStockService {
	return &GetStockService{ctx: ctx}
}

func (s *GetStockService) Run(req *stock.GetStockReq) (*stock.GetStockResp, error) {
	d := dal.NewInventoryService(s.ctx, mysql.DB, redis.RedisClient)
	res, err := d.GetInventory(req.ProductId)
	if err != nil {
		return nil, err
	}
	return &stock.GetStockResp{
		TotalStock:     res.Stock,
		AvailableStock: res.Available,
		LockedStock:    res.LockedStock,
		ProductId:      res.ProductId,
	}, err
}
