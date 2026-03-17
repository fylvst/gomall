package service

import (
	"context"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/model"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/stock"
)

type ConfirmDeductService struct {
	inventoryService *InventoryService
}

func NewConfirmDeductService(inventoryService *InventoryService) *ConfirmDeductService {
	return &ConfirmDeductService{
		inventoryService: inventoryService,
	}
}
func (s *ConfirmDeductService) Confirm(ctx context.Context, req *stock.ConfirmDeductReq) (*stock.ConfirmDeductResp, error) {
	err := s.inventoryService.ConfirmDeduct(ctx, &model.ConfirmRequest{
		ProductStockItem: model.ProductStockItem{
			ProductId: req.ProductItem.ProductId,
			Quantity:  int64(req.ProductItem.StockNum),
		},
	})
	if err != nil {
		return nil, err
	}
	return &stock.ConfirmDeductResp{}, nil
}

func (s *ConfirmDeductService) BatchConfirm(ctx context.Context, req *stock.BatchConfirmDeductReq) (*stock.BatchConfirmDeductResp, error) {
	item := make([]*model.ProductStockItem, 0)
	for _, v := range req.ProductItems {
		item = append(item, &model.ProductStockItem{
			ProductId: v.ProductId,
			Quantity:  int64(v.StockNum),
		})
	}
	err := s.inventoryService.BatchConfirmDeduct(ctx, &model.BatchConfirmRequest{item, req.OrderId})
	if err != nil {
		return nil, err
	}
	return &stock.BatchConfirmDeductResp{}, nil
}
