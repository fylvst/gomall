package utils

import (
	"context"
	"fmt"
	"github.com/cloudwego/biz-demo/gomall/app/facade/conf"
	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"time"
)

func BlockJwt(ctx context.Context, client *redis.Client, jti string, exp int64) error {
	now := time.Now().Unix()
	ttl := exp - now
	if ttl <= 0 {
		return nil // token 已过期，不必存
	}
	key := "jwt:blacklist:" + jti
	return client.Set(ctx, key, "1", time.Duration(ttl)*time.Second).Err()
}

func ParseJwt(tokenString string) (jwt.MapClaims, error) {
	if tokenString == "" {
		return nil, fmt.Errorf("token is empty")
	}
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(conf.GetConf().Hertz.SecretKey), nil
	})
	if err != nil || !token.Valid {
		return nil, fmt.Errorf("token is invalid")
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("Token 解析失败")
	}
	return claims, nil
}

func IsTokenBlacklisted(
	ctx context.Context,
	client *redis.Client,
	jti string,
) (bool, error) {
	key := "jwt:blacklist:" + jti
	res, err := client.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return res == 1, nil
}

func GenerateJWT(id int32) (string, error) {
	token := jwt.New(jwt.GetSigningMethod("HS256"))
	claims := token.Claims.(jwt.MapClaims)
	claims["user_id"] = id
	claims["jti"] = uuid.NewString()

	expire := time.Now().Add(time.Duration(conf.GetConf().Hertz.TokenMaxAge) * time.Second)
	claims["exp"] = expire.Unix()
	claims["iat"] = time.Now().Unix()
	return token.SignedString([]byte(conf.GetConf().Hertz.SecretKey))
}
