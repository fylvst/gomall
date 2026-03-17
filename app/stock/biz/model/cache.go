package model

type ProductStockItem struct {
	ProductId uint32 `json:"product_id"`
	Quantity  int64  `json:"quantity"`
}
type DeductRequest struct {
	ProductStockItem ProductStockItem `json:"product_stock_item"`
}

type BatchDeductRequest struct {
	ProductStockItems []*ProductStockItem `json:"product_stock_item"`
	OrderId           int64               `json:"order_id"`
}

type ConfirmRequest struct {
	ProductStockItem ProductStockItem `json:"product_stock_item"`
}

type BatchConfirmRequest struct {
	ProductStockItems []*ProductStockItem `json:"product_stock_item"`
	OrderId           int64               `json:"order_id"`
}

type RollbackRequest struct {
	ProductStockItem ProductStockItem `json:"product_stock_item"`
}

type BatchRollbackRequest struct {
	ProductStockItems []*ProductStockItem `json:"product_stock_item"`
	OrderId           int64               `json:"order_id"`
}

type DeductResult struct {
	Success        bool   `json:"success"`
	Message        string `json:"message"`
	AvailableAfter int64  `json:"available_after"` // 扣减后的可用库存
}

type InventoryInfo struct {
	ProductId   uint32 `json:"product_id"`
	Stock       int64  `json:"stock"`
	LockedStock int64  `json:"locked_stock"`
	Available   int64  `json:"available"`
	Version     int    `json:"version"`
}
