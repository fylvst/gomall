package model

type ProductCategory struct {
	ProductId  int    `json:"product_id"`
	CategoryId int    `json:"category_id"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
	DeletedAt  string `json:"deleted_at"`
}

func (p *ProductCategory) TableName() string {
	return "product_category"
}
