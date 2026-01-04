package service

import (
	"context"
	"github.com/cloudwego/biz-demo/gomall/app/facade/biz/dal"
	"github.com/cloudwego/biz-demo/gomall/app/facade/biz/model/facade/auth"
	"github.com/cloudwego/biz-demo/gomall/app/facade/biz/model/facade/common"
	"github.com/cloudwego/biz-demo/gomall/app/facade/conf"
	"github.com/cloudwego/biz-demo/gomall/app/facade/infra/rpc"
	"github.com/cloudwego/biz-demo/gomall/app/facade/utils"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/user"
	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol"
	"github.com/cloudwego/kitex/pkg/klog"
	"github.com/hertz-contrib/sessions"
)

type UserService struct {
	ctx            context.Context
	requestContext *app.RequestContext
}

func NewUserService(ctx context.Context, reqContext *app.RequestContext) *UserService {
	return &UserService{ctx, reqContext}
}

func (s *UserService) Register(req *auth.RegisterReq) (int32, error) {
	res, err := rpc.UserClient.Register(s.ctx, &user.RegisterReq{
		Email:           req.Email,
		Password:        req.Password,
		ConfirmPassword: req.ConfirmPassword,
	})
	if err != nil {
		return 0, err
	}

	session := sessions.Default(s.requestContext)
	session.Set("user_id", res.UserId)
	err = session.Save()
	if err != nil {
		return 0, err
	}
	return res.UserId, nil
}

func (s *UserService) Login(req *auth.LoginReq) (int32, error) {
	loginReq := &user.LoginReq{
		Email:    req.Email,
		Password: req.Password,
	}
	res, err := rpc.UserClient.Login(s.ctx, loginReq)
	klog.Infof("userClientResp:%+v", res)
	if err != nil {
		return 0, err
	}
	//redis记录session
	/*session := sessions.Default(s.requestContext)
	session.Set("user_id", res.UserId)
	err = session.Save()
	if err != nil {
		return 0, err
	}*/
	//创建token
	tokenString, err := utils.GenerateJWT(res.UserId)
	if err != nil {
		return 0, err
	}
	s.requestContext.SetCookie("jwt", tokenString, conf.GetConf().Hertz.CookieMaxAge, "/", "", protocol.CookieSameSiteLaxMode, false, false)
	return res.UserId, nil
}

func (s *UserService) Logout(req *common.Empty) {
	// 清除redis session
	session := sessions.Default(s.requestContext)
	session.Clear()
	session.Save()
	// 设置cookie为过期
	s.requestContext.SetCookie("jwt", "", -1, "/", "", protocol.CookieSameSiteLaxMode, true, true)
	// 将jwt加入黑名单
	tokenString := string(s.requestContext.Cookie("jwt"))
	claims, _ := utils.ParseJwt(tokenString)
	jti := claims["jti"].(string)
	exp := int64(claims["exp"].(float64))

	_ = utils.BlockJwt(s.ctx, dal.RedisClient, jti, exp)
	return
}
