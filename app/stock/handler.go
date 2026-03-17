package main

import (
	"context"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/service"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/stock"
)

type StockServiceImpl struct {
	getStockService       *service.GetStockService
	deductStockService    *service.DeductStockService
	confirmDeductService  *service.ConfirmDeductService
	rollbackDeductService *service.RollbackDeductService
}

func (i *StockServiceImpl) GetStock(ctx context.Context, req *stock.GetStockReq) (*stock.GetStockResp, error) {
	return i.getStockService.Run(ctx, req)
}

func (i *StockServiceImpl) DecrStock(ctx context.Context, req *stock.PreDeductStockReq) (*stock.PreDeductStockResp, error) {
	return i.deductStockService.Deduct(ctx, req)
}

func (i *StockServiceImpl) IncrStock(ctx context.Context, req *stock.RollbackStockReq) (*stock.RollbackStockResp, error) {
	return i.rollbackDeductService.RollbackDeduct(ctx, req)
}

func (i *StockServiceImpl) ConfirmDeduct(ctx context.Context, req *stock.ConfirmDeductReq) (*stock.ConfirmDeductResp, error) {
	return i.confirmDeductService.Confirm(ctx, req)
}

func (i *StockServiceImpl) BatchDecrStock(ctx context.Context, req *stock.BatchPreDeductStockReq) (*stock.BatchPreDeductStockResp, error) {
	return i.deductStockService.BatchDeduct(ctx, req)
}

func (i *StockServiceImpl) BatchConfirmDeduct(ctx context.Context, req *stock.BatchConfirmDeductReq) (*stock.BatchConfirmDeductResp, error) {
	return i.confirmDeductService.BatchConfirm(ctx, req)
}

func (i *StockServiceImpl) BatchRollback(ctx context.Context, req *stock.BatchRollbackDeductReq) (*stock.BatchRollbackDeductResp, error) {
	return i.rollbackDeductService.BatchRollbackDeduct(ctx, req)
}
