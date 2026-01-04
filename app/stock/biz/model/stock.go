package model

import "gorm.io/gorm"

type Inventory struct {
	gorm.Model
	ProductId      uint32 `json:"product_id"`
	TotalStock     int64  `json:"total_stock"`
	AvailableStock int64  `json:"available_stock"`
	LockedStock    int64  `json:"locked_stock"`
	SoldStock      int64  `json:"sold_stock"`
}

func (i Inventory) TableName() string {
	return "inventory"
}
