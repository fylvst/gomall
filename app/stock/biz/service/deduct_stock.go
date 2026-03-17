package service

import (
	"context"
	"errors"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/model"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/stock"
)

type DeductStockService struct {
	inventoryService *InventoryService
}

func NewDeductStockService(inventoryService *InventoryService) *DeductStockService {
	return &DeductStockService{
		inventoryService: inventoryService,
	}
}

func (s *DeductStockService) Deduct(ctx context.Context, req *stock.PreDeductStockReq) (*stock.PreDeductStockResp, error) {
	res, err := s.inventoryService.PreDeductStock(ctx, &model.DeductRequest{
		ProductStockItem: model.ProductStockItem{
			ProductId: req.ProductItem.ProductId,
			Quantity:  int64(req.ProductItem.StockNum),
		},
	})
	if err != nil {
		return nil, err
	}
	if !res.Success {
		return nil, errors.New(res.Message)
	}
	return &stock.PreDeductStockResp{}, err
}

func (s *DeductStockService) BatchDeduct(ctx context.Context, req *stock.BatchPreDeductStockReq) (*stock.BatchPreDeductStockResp, error) {
	items := make([]*model.ProductStockItem, 0)
	for _, v := range req.ProductItems {
		items = append(items, &model.ProductStockItem{
			ProductId: v.ProductId,
			Quantity:  int64(v.StockNum),
		})
	}
	res, err := s.inventoryService.BatchPreDeductStock(ctx, &model.BatchDeductRequest{
		ProductStockItems: items,
		OrderId:           req.OrderId,
	})
	if err != nil {
		return nil, err
	}
	if !res.Success {
		return nil, errors.New(res.Message)
	}
	return &stock.BatchPreDeductStockResp{}, err
}
