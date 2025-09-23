package client

import (
	"context"
	pmtv1 "gitee.com/geekbang/basic-go/webook/api/proto/gen/payment/v1"
	"gitee.com/geekbang/basic-go/webook/payment/domain"
	"gitee.com/geekbang/basic-go/webook/payment/service/wechat"
	"google.golang.org/grpc"
)

type LocalPaymentServiceAdapter struct {
	svc *wechat.NativePaymentService
}
func NewLocalPaymentServiceAdapter(svc *wechat.NativePaymentService) pmtv1.WechatPaymentServiceClient{
	return &LocalPaymentServiceAdapter{
		svc: svc,
	}
}

func (l *LocalPaymentServiceAdapter) NativePrePay(ctx context.Context, in *pmtv1.PrePayRequest, opts ...grpc.CallOption) (*pmtv1.NativePrePayResponse, error) {
	url, err := l.svc.Prepay(ctx, domain.Payment{
		Amt: domain.Amount{
			Currency: in.Amt.Currency,
			Total:    in.Amt.Total,
		},
		BizTradeNO:  in.BizTradeNo,
		Description: in.Description,
	})
	if err != nil {
		return nil, err
	}
	return &pmtv1.NativePrePayResponse{
		CodeUrl: url,
	}, nil

}

func (l *LocalPaymentServiceAdapter) GetPayment(ctx context.Context, in *pmtv1.GetPaymentRequest, opts ...grpc.CallOption) (*pmtv1.GetPaymentResponse, error) {
	pay, err := l.svc.GetPayment(ctx, in.GetBizTradeNo())
	if err != nil {
		return nil, err
	}
	return &pmtv1.GetPaymentResponse{
		Status: pmtv1.PaymentStatus(pay.Status),
	}, nil
}
