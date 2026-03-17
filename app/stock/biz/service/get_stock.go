package service

import (
	"context"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/stock"
)

type GetStockService struct {
	inventoryService *InventoryService
}

func NewGetStockService(inventoryService *InventoryService) *GetStockService {
	return &GetStockService{
		inventoryService: inventoryService,
	}
}

func (s *GetStockService) Run(ctx context.Context, req *stock.GetStockReq) (*stock.GetStockResp, error) {
	res, err := s.inventoryService.GetInventory(ctx, req.ProductId)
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
