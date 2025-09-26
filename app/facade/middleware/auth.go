package middleware

import (
	"context"
	"fmt"
	"github.com/cloudwego/biz-demo/gomall/app/facade/biz/model"
	"github.com/cloudwego/biz-demo/gomall/app/facade/conf"
	"github.com/cloudwego/biz-demo/gomall/app/facade/utils"
	"github.com/cloudwego/hertz/pkg/app"
	"github.com/golang-jwt/jwt/v4"
	"github.com/hertz-contrib/sessions"
	"time"
)

func LoginAuthMiddleware() app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		tokenString := string(c.Cookie("jwt"))
		if tokenString == "" {
			model.UnAuthorized(c, "未登录")
			c.Abort()
			return
		}
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(conf.GetConf().Hertz.SecretKey), nil
		})
		if err != nil || token.Valid {
			model.UnAuthorized(c, "Token 无效")
			c.Abort()
			return
		}
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			model.UnAuthorized(c, "Token 解析失败")
			c.Abort()
			return
		}

		if exp, ok := claims["exp"].(float64); ok {
			if int64(exp) < time.Now().Unix() {
				model.UnAuthorized(c, "Token 已过期")
				c.Abort()
				return
			}
		}

		if user_id, ok := claims["user_id"].(string); ok {
			c.Set("user_id", user_id)
		}
		c.Next(ctx)
	}
}

func GlobalAuth() app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		session := sessions.Default(c)
		userId := session.Get("user_id")
		if userId == nil {
			c.Next(ctx)
			return
		}
		ctx = context.WithValue(ctx, utils.UserIdKey, userId)
		c.Next(ctx)
	}
}

func Auth() app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		session := sessions.Default(c)
		userId := session.Get("user_id")
		if userId == nil {
			byteRef := c.GetHeader("Referer")
			ref := string(byteRef)
			next := "/sign-in"
			if ref != "" {
				if utils.ValidateNext(ref) {
					next = fmt.Sprintf("%s?next=%s", next, ref)
				}
			}
			c.Redirect(302, []byte(next))
			c.Abort()
			c.Next(ctx)
			return
		}
		ctx = context.WithValue(ctx, utils.UserIdKey, userId)
		c.Next(ctx)
	}
}
