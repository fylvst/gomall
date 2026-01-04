package service

import (
	"context"
	"errors"
	"fmt"
	"github.com/cloudwego/biz-demo/gomall/app/payment/biz/dal/mysql"
	"github.com/cloudwego/biz-demo/gomall/app/payment/biz/dal/pay"
	"github.com/cloudwego/biz-demo/gomall/app/payment/biz/model"
	config_contract "github.com/cloudwego/biz-demo/gomall/common/config-contract"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/payment"
	"github.com/smartwalle/alipay/v3"
	"gorm.io/gorm"
	"strconv"
)

type AliPayService struct {
	ctx context.Context
} // NewAliPayService new AliPayService
func NewAliPayService(ctx context.Context) *AliPayService {
	return &AliPayService{ctx: ctx}
}

func (s *AliPayService) Run(req *payment.ChargeReq) (resp *payment.ChargeResp, err error) {
	paymentRecord, err := model.GetPaymentLog(mysql.DB, s.ctx, req.CheckoutId)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if paymentRecord != nil && paymentRecord.State == model.PaymentStatePaid {
		resp = &payment.ChargeResp{
			State: string(model.PaymentStatePaid),
		}
		return resp, nil
	}
	if paymentRecord == nil {
		paymentRecord = &model.PaymentLog{
			UserId:     req.UserId,
			CheckoutId: req.CheckoutId,
			Amount:     req.Amount,
		}
		model.CreatePaymentLog(mysql.DB, s.ctx, paymentRecord)
	}

	p := alipay.TradePagePay{
		Trade: alipay.Trade{
			Subject:     req.Subject,
			TotalAmount: strconv.FormatFloat(float64(req.Amount), 'f', -1, 32),
			OutTradeNo:  req.CheckoutId,
			ProductCode: "FAST_INSTANT_TRADE_PAY",
			NotifyURL:   config_contract.GetConf().AliPay.NotifyUrl,
			ReturnURL:   fmt.Sprintf(config_contract.GetConf().AliPay.ReturnUrl, req.CheckoutId),
		},
		QRPayMode: "2",
	}
	url, err := pay.AliPayClient.TradePagePay(p)
	if err != nil {
		paymentRecord.State = model.PaymentStateFailed
		model.UpdatePaymentLog(mysql.DB, s.ctx, req.CheckoutId, model.PaymentStateFailed)
		return &payment.ChargeResp{State: string(model.PaymentStateFailed)}, err
	}
	model.UpdatePaymentLog(mysql.DB, s.ctx, req.CheckoutId, model.PaymentStatePending)
	return &payment.ChargeResp{Url: url.String(), State: string(model.PaymentStatePending)}, nil
}
