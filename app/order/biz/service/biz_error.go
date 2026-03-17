package service

import (
	"errors"

	"github.com/cloudwego/biz-demo/gomall/app/order/biz/model"
	"github.com/cloudwego/kitex/pkg/kerrors"
)

const (
	CodeInvalidArgument  int32 = 40001
	CodePermissionDenied int32 = 40003
	CodeOrderNotFound    int32 = 40401
	CodeOrderStateError  int32 = 40901
)

func bizInvalidArgument(msg string) error {
	return kerrors.NewBizStatusError(CodeInvalidArgument, msg)
}

func bizPermissionDenied(msg string) error {
	return kerrors.NewBizStatusError(CodePermissionDenied, msg)
}

func bizOrderNotFound(msg string) error {
	return kerrors.NewBizStatusError(CodeOrderNotFound, msg)
}

func bizOrderStateError(msg string) error {
	return kerrors.NewBizStatusError(CodeOrderStateError, msg)
}

func convertOrderBizError(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, model.ErrOrderNotFound):
		return bizOrderNotFound(err.Error())
	case errors.Is(err, model.ErrOrderUserMismatch), errors.Is(err, model.ErrOrderShopMismatch):
		return bizPermissionDenied(err.Error())
	default:
		return err
	}
}
