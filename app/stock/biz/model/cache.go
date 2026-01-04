package model

type DeductRequest struct {
	ProductId  uint32 `json:"product_id"`
	Quantity   int64  `json:"quantity"`
	CheckoutId string `json:"checkout_id"`
}

type ConfirmRequest struct {
	ProductId  uint32 `json:"product_id"`
	Quantity   int64  `json:"quantity"`
	CheckoutId string `json:"checkout_id"`
}

type RollbackRequest struct {
	ProductId  uint32 `json:"product_id"`
	Quantity   int64  `json:"quantity"`
	CheckoutId string `json:"checkout_id"`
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
