package middleware

import (
	"context"
	"fmt"
	"github.com/cloudwego/biz-demo/gomall/app/facade/biz/dal"
	"github.com/cloudwego/biz-demo/gomall/app/facade/biz/model"
	"github.com/cloudwego/biz-demo/gomall/app/facade/conf"
	"github.com/cloudwego/biz-demo/gomall/app/facade/utils"
	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol"
	"github.com/cloudwego/kitex/pkg/klog"
	"github.com/golang-jwt/jwt/v4"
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
		if err != nil || !token.Valid {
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
		//检查token是否在黑名单中
		blackListed, err := utils.IsTokenBlacklisted(ctx, dal.RedisClient, claims["jti"].(string))
		if err != nil || blackListed {
			model.UnAuthorized(c, "Token 已失效")
			c.Abort()
			return
		}

		userId := int32(claims["user_id"].(float64))

		/*//从session中获取user_id并注入ctx
		session := sessions.Default(c)
		userId := session.Get("user_id")
		if userId == nil {
			c.Next(ctx)
			return
		}*/
		ctx = context.WithValue(ctx, utils.UserIdKey, userId)

		c.Next(ctx)

		if !c.IsAborted() {
			// 生成新 Token
			newToken, err := utils.GenerateJWT(userId) // 你需要实现这个函数
			if err != nil {
				// 日志记录，但不要中断响应
				klog.Errorf("Failed to generate new JWT: %v", err)
				return
			}

			// 将旧 Token 加入黑名单（可选，防止旧 Token 被继续使用）
			oldExp, _ := claims["exp"].(float64)
			ttl := time.Until(time.Unix(int64(oldExp), 0)).Seconds()
			if ttl > 0 {
				if err := utils.BlockJwt(ctx, dal.RedisClient, claims["jti"].(string), int64(ttl)); err != nil {
					klog.Errorf("Failed to block JWT: %v", err)
				}
			}

			// 设置新 Cookie（覆盖旧 jwt）
			c.SetCookie("jwt", newToken, conf.GetConf().Hertz.CookieMaxAge, "/", "", protocol.CookieSameSiteLaxMode, false, false)
		}
	}
}

func Auth() app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		// session := sessions.Default(c)
		// userId := session.Get("user_id")
		// if userId == nil {
		// 	byteRef := c.GetHeader("Referer")
		// 	ref := string(byteRef)
		// 	next := "/sign-in"
		// 	if ref != "" {
		// 		if utils.ValidateNext(ref) {
		// 			next = fmt.Sprintf("%s?next=%s", next, ref)
		// 		}
		// 	}
		// 	c.Redirect(302, []byte(next))
		// 	c.Abort()
		// 	c.Next(ctx)
		// 	return
		// }
		// ctx = context.WithValue(ctx, utils.UserIdKey, userId)
		c.Next(ctx)
	}
}
