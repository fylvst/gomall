package main

import (
	"context"
	"fmt"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/service"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/stock"
	"testing"
)

func TestStockServiceImpl_BatchDeduct(t *testing.T) {
	ctx := context.Background()
	items := []*stock.ProductStockItem{
		&stock.ProductStockItem{ProductId: 45, StockNum: 5},
		&stock.ProductStockItem{ProductId: 46, StockNum: 5},
		&stock.ProductStockItem{ProductId: 47, StockNum: 5},
	}
	res, err := service.NewDeductStockService(ctx).BatchDeduct(&stock.BatchPreDeductStockReq{
		OrderId:      12412412,
		ProductItems: items,
	})
	if err != nil {
		t.Error(err)
	}
	fmt.Printf("res:%+v\n", res)
}
func TestStockServiceImpl_BatchConfirmDeduct(t *testing.T) {
	ctx := context.Background()
	items := []*stock.ProductStockItem{
		&stock.ProductStockItem{ProductId: 45, StockNum: 5},
		&stock.ProductStockItem{ProductId: 46, StockNum: 5},
		&stock.ProductStockItem{ProductId: 47, StockNum: 5},
	}
	res, err := service.NewConfirmDeductService(ctx).BatchConfirm(&stock.BatchConfirmDeductReq{
		OrderId:      12412412,
		ProductItems: items,
	})
	if err != nil {
		t.Error(err)
	}
	fmt.Printf("res:%+v\n", res)
}

func TestStockServiceImpl_BatchRollback(t *testing.T) {
	ctx := context.Background()
	items := []*stock.ProductStockItem{
		&stock.ProductStockItem{ProductId: 45, StockNum: 5},
		&stock.ProductStockItem{ProductId: 46, StockNum: 5},
		&stock.ProductStockItem{ProductId: 47, StockNum: 5},
	}
	res, err := service.NewRollbackDeductService(ctx).BatchRollbackDeduct(&stock.BatchRollbackDeductReq{
		OrderId:      12412412,
		ProductItems: items,
	})
	if err != nil {
		t.Error(err)
	}
	fmt.Printf("res:%+v\n", res)
}
