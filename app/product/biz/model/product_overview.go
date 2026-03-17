package model

type ProductOverview struct {
	Id          uint32   `gorm:"column:id"`
	Title       string   `gorm:"column:title"`
	Description string   `gorm:"column:description"`
	ShopName    string   `gorm:"column:shop_name"`
	Brand       string   `gorm:"column:brand"`
	Images      []string `gorm:"column:images"`
	Price       float32  `gorm:"column:price"`
	Procity     string   `gorm:"column:procity"`
	RealSales   int32    `gorm:"column:real_sales"`
}
