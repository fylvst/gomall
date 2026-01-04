package utils

import (
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/model"
)

func GetDocFromEntity(e *model.Product) map[string]interface{} {
	ret := map[string]interface{}{
		"id":          e.Base.ID,
		"created_at":  e.Base.CreatedAt,
		"updated_at":  e.Base.UpdatedAt,
		"title":       e.Title,
		"description": e.Description,
		"images":      e.Images,
		"price":       e.Price,
	}
	return ret
}
