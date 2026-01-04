package main

import (
	"github.com/cloudwego/biz-demo/gomall/app/facade/biz/handler/auth"
	"github.com/cloudwego/biz-demo/gomall/app/facade/biz/handler/cart"
	"github.com/cloudwego/biz-demo/gomall/app/facade/biz/handler/category"
	"github.com/cloudwego/biz-demo/gomall/app/facade/biz/handler/checkout"
	"github.com/cloudwego/biz-demo/gomall/app/facade/biz/handler/order"
	"github.com/cloudwego/biz-demo/gomall/app/facade/biz/handler/product"
	"github.com/cloudwego/biz-demo/gomall/app/facade/infra/pay"
	"github.com/cloudwego/biz-demo/gomall/app/facade/middleware"
	"github.com/cloudwego/hertz/pkg/app/server"
)

func register(r *server.Hertz) {
	//INSERT_POINT: DO NOT DELETE THIS LINE!
	payGroup := r.Group("/pay")
	{
		payGroup.POST("/alipay/notify", checkout.NotifyHandler(pay.AliPayClient))
		// 未来可加微信支付：payGroup.POST("/wechat/notify", ...)
	}
	v1 := r.Group("/api/v1")
	rOrder := v1.Group("/order").Use(middleware.LoginAuthMiddleware())
	{
		rOrder.GET("/list", order.ListOrders)
		rOrder.GET("/result", order.GetOrderByCheckoutId)
		rOrder.GET("/:id", order.GetOrderById)
	}
	rCheckout := v1.Group("/").Use(middleware.LoginAuthMiddleware())
	{
		rCheckout.GET("/checkout", checkout.Checkout)
		rCheckout.POST("/checkout", checkout.CheckoutWaiting)
	}
	rAuth := v1.Group("/auth")
	{
		rAuth.POST("/login", auth.Login)
		rAuth.POST("/logout", auth.Logout)
		rAuth.POST("/register", auth.Register)
	}
	rCart := v1.Group("/cart").Use(middleware.LoginAuthMiddleware())
	{
		rCart.GET("/region", cart.ListRegion)
		rCart.POST("/add", cart.AddCartItem)
		rCart.GET("/list", cart.GetCart)
		rCart.DELETE("/clear", cart.ClearCart)
	}
	rCategory := v1.Group("/category")
	{
		rCategory.GET("/:category", category.Category)
	}
	rProduct := v1.Group("/product")
	{
		rProduct.GET("/", product.GetProduct)
		rProduct.GET("/list", product.ListProducts)
		rProduct.GET("/search", product.SearchProducts)
		rProduct.POST("/", product.AddProduct)
	}
}
