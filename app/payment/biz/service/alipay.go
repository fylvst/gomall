package service

import (
	"context"
	"errors"
	"fmt"
	"github.com/cloudwego/biz-demo/gomall/app/payment/biz/model"
	config_contract "github.com/cloudwego/biz-demo/gomall/common/config-contract"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/payment"
	"github.com/smartwalle/alipay/v3"
	"gorm.io/gorm"
	"strconv"
)

type AliPayService struct {
	db           *gorm.DB
	aliPayClient *alipay.Client
} // NewAliPayService new AliPayService
func NewAliPayService(db *gorm.DB, aliPayClient *alipay.Client) *AliPayService {
	return &AliPayService{db: db, aliPayClient: aliPayClient}
}

func (s *AliPayService) Pay(ctx context.Context, req *payment.ChargeReq) (resp *payment.ChargeResp, err error) {
	paymentRecord, err := model.GetPaymentLog(ctx, s.db, req.OrderId)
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
			UserId:  req.UserId,
			OrderId: req.OrderId,
			Amount:  req.Amount,
		}
		model.CreatePaymentLog(s.db, ctx, paymentRecord)
	}

	p := alipay.TradePagePay{
		Trade: alipay.Trade{
			Subject:     req.Subject,
			TotalAmount: strconv.FormatFloat(float64(req.Amount), 'f', -1, 32),
			OutTradeNo:  strconv.FormatInt(req.OrderId, 10),
			ProductCode: "FAST_INSTANT_TRADE_PAY",
			NotifyURL:   config_contract.GetConf().AliPay.NotifyUrl,
			ReturnURL:   fmt.Sprintf(config_contract.GetConf().AliPay.ReturnUrl, req.OrderId),
		},
		QRPayMode: "2",
	}
	url, err := s.aliPayClient.TradePagePay(p)
	if err != nil {
		paymentRecord.State = model.PaymentStateFailed
		model.UpdatePaymentLog(ctx, s.db, req.OrderId, model.PaymentStateFailed)
		return &payment.ChargeResp{State: string(model.PaymentStateFailed)}, err
	}
	model.UpdatePaymentLog(ctx, s.db, req.OrderId, model.PaymentStatePending)
	return &payment.ChargeResp{Url: url.String(), State: string(model.PaymentStatePending)}, nil
}
