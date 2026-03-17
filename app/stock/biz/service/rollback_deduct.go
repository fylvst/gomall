package service

import (
	"context"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/model"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/stock"
)

type RollbackDeductService struct {
	inventoryService *InventoryService
}

func NewRollbackDeductService(inventoryService *InventoryService) *RollbackDeductService {
	return &RollbackDeductService{
		inventoryService: inventoryService,
	}
}

func (s *RollbackDeductService) RollbackDeduct(ctx context.Context, req *stock.RollbackStockReq) (*stock.RollbackStockResp, error) {
	err := s.inventoryService.RollbackDeduct(ctx, &model.RollbackRequest{
		ProductStockItem: model.ProductStockItem{
			ProductId: req.ProductItem.ProductId,
			Quantity:  int64(req.ProductItem.StockNum),
		},
	})
	if err != nil {
		return nil, err
	}
	return &stock.RollbackStockResp{}, nil
}

func (s *RollbackDeductService) BatchRollbackDeduct(ctx context.Context, req *stock.BatchRollbackDeductReq) (*stock.BatchRollbackDeductResp, error) {
	items := make([]*model.ProductStockItem, 0)
	for _, v := range req.ProductItems {
		items = append(items, &model.ProductStockItem{
			ProductId: v.ProductId,
			Quantity:  int64(v.StockNum),
		})
	}
	err := s.inventoryService.BatchRollBackDeduct(ctx, &model.BatchRollbackRequest{
		ProductStockItems: items,
		OrderId:           req.OrderId,
	})
	if err != nil {
		return nil, err
	}
	return &stock.BatchRollbackDeductResp{}, nil
}
