package checkout

type FlashSaleReq struct {
	ProductId uint32 `form:"product_id" json:"product_id"`
	Email     string `form:"email" json:"email"`
	Street    string `form:"street" json:"street"`
	Zipcode   string `form:"zipcode" json:"zipcode"`
	Province  string `form:"province" json:"province"`
	City      string `form:"city" json:"city"`
	District  string `form:"district" json:"district"`
}
