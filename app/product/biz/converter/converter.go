package converter

import (
	"encoding/json"
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/model"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/product"
)

func ConvertStrings2Categories(strs []string) ([]model.Category, error) {
	ans := make([]model.Category, 0)
	for s := range strs {
		cate := model.Category{}
		err := json.Unmarshal([]byte(strs[s]), &cate)
		if err != nil {
			return nil, err
		}
		ans = append(ans, cate)
	}
	return ans, nil
}

func ConvertEntity2DTO(p *model.Product, shop *model.Shop) *product.Product {
	return &product.Product{
		Id:          uint32(p.ID),
		Title:       p.Title,
		Description: p.Description,
		ShopName:    shop.Name,
		ShopId:      int64(shop.ID),
		Brand:       p.Brand,
		Images:      p.Images,
		Price:       p.Price,
		Procity:     p.Procity,
		RealSales:   int32(p.RealSales),
		Version:     p.Version,
	}
}

func ConvertEntity2DTO1(p *model.Product) *product.Product {
	return &product.Product{
		Id:          uint32(p.ID),
		Title:       p.Title,
		Description: p.Description,
		ShopId:      int64(p.ShopId),
		Brand:       p.Brand,
		Images:      p.Images,
		Price:       p.Price,
		Procity:     p.Procity,
		RealSales:   int32(p.RealSales),
		Version:     p.Version,
	}
}
