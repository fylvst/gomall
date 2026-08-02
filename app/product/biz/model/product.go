package model

import (
	"database/sql/driver"
	"encoding/json"
)

type Product struct {
	Base
	ItemId      string    `json:"item_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	ShopId      int       `json:"shop_id"`
	Brand       string    `json:"brand"`
	Images      JSONSlice `json:"images" gorm:"type:json"`
	Price       float32   `json:"price"`
	Procity     string    `json:"procity"`
	RealSales   int       `json:"real_sales"`
	Rating      float32   `json:"rating"`
	ReviewCount int       `json:"review_count"`
	TopReview   string    `json:"top_review"`
	Features    JSONSlice `json:"features" gorm:"type:json"`
	Tags        JSONSlice `json:"tags" gorm:"type:json"`
	Version     int64     `json:"version" gorm:"not null;default:1"`
}

func (p Product) TableName() string {
	return "product"
}

func (p *Product) String() string {
	res, _ := json.Marshal(p)
	return string(res)
}

// JSONSlice 自定义类型，处理字符串切片到JSON的序列化
type JSONSlice []string

// Scan 实现 sql.Scanner 接口
func (j *JSONSlice) Scan(value interface{}) error {
	if value == nil {
		*j = JSONSlice{}
		return nil
	}

	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return nil
	}

	return json.Unmarshal(bytes, j)
}

// Value 实现 driver.Valuer 接口
func (j JSONSlice) Value() (driver.Value, error) {
	if j == nil {
		return "[]", nil
	}
	return json.Marshal(j)
}

func (j JSONSlice) MarshalJSON() string {
	res, _ := json.Marshal(j)
	return string(res)
}
