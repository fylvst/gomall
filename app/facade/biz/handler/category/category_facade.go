package category

import (
	"context"
	"github.com/cloudwego/biz-demo/gomall/app/facade/biz/model"
	"github.com/cloudwego/biz-demo/gomall/app/facade/biz/model/facade/category"
	"github.com/cloudwego/biz-demo/gomall/app/facade/biz/service"
	"github.com/cloudwego/hertz/pkg/app"
)

func Category(ctx context.Context, c *app.RequestContext) {
	var err error
	var req category.CategoryReq
	err = c.BindAndValidate(&req)
	if err != nil {
		model.SendResponse(c, err.Error(), nil)
		return
	}
	resp, err := service.NewCategoryService(ctx, c).Category(&req)
	if err != nil {
		model.SendResponse(c, err.Error(), nil)
		return
	}
	model.SendResponse(c, "", resp)
}
