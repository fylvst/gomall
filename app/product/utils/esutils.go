package utils

import (
	"github.com/bytedance/sonic"
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/model"
	"time"
)

func GetEntityFromSource(source string) *model.Product {
	sourceMap := make(map[string]interface{})
	_ = sonic.UnmarshalString(source, &sourceMap)
	categories := make([]model.Category, 0)
	for _, v := range sourceMap["category"].([]map[string]interface{}) {
		categories = append(categories, model.Category{
			Base: model.Base{
				ID: v["id"].(int),
			},
			Name:        v["name"].(string),
			Description: v["description"].(string),
		})
	}
	created_at, _ := time.Parse(time.RFC3339Nano, sourceMap["created_at"].(string))
	updated_at, _ := time.Parse(time.RFC3339Nano, sourceMap["updated_at"].(string))
	ret := &model.Product{
		Base:        model.Base{ID: sourceMap["id"].(int), CreatedAt: created_at, UpdatedAt: updated_at},
		Name:        sourceMap["name"].(string),
		Description: sourceMap["description"].(string),
		Picture:     sourceMap["picture"].(string),
		Price:       float32(sourceMap["price"].(float64)),
		Categories:  categories,
	}
	return ret
}

func GetDocFromEntity(e *model.Product) map[string]interface{} {
	categories := make([]map[string]interface{}, 0)
	for _, v := range e.Categories {
		categories = append(categories, map[string]interface{}{
			"id":          v.ID,
			"name":        v.Name,
			"description": v.Description,
		})
	}
	ret := map[string]interface{}{
		"id":          e.Base.ID,
		"created_at":  e.Base.CreatedAt,
		"updated_at":  e.Base.UpdatedAt,
		"name":        e.Name,
		"description": e.Description,
		"picture":     e.Picture,
		"price":       e.Price,
		"categories":  categories,
	}
	return ret
}
