package main

import (
	"context"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/service"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/stock"
)

type StockServiceImpl struct {
}

func (i *StockServiceImpl) GetStock(ctx context.Context, req *stock.GetStockReq) (*stock.GetStockResp, error) {
	return service.NewGetStockService(ctx).Run(req)
}

func (i *StockServiceImpl) DecrStock(ctx context.Context, req *stock.PreDeductStockReq) (*stock.PreDeductStockResp, error) {
	return service.NewDeductStockService(ctx).Run(req)
}

func (i *StockServiceImpl) IncrStock(ctx context.Context, req *stock.RollbackStockReq) (*stock.RollbackStockResp, error) {
	return service.NewRollbackDeductService(ctx).Run(req)
}

func (i *StockServiceImpl) ConfirmDeduct(ctx context.Context, req *stock.ConfirmDeductReq) (*stock.ConfirmDeductResp, error) {
	return service.NewConfirmDeductService(ctx).Run(req)
}
