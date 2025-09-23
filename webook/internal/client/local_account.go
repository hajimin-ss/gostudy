package client

import (
	"context"
	"gitee.com/geekbang/basic-go/webook/account/domain"
	"gitee.com/geekbang/basic-go/webook/account/service"
	accountv1 "gitee.com/geekbang/basic-go/webook/api/proto/gen/account/v1"
	"github.com/ecodeclub/ekit/slice"
	"google.golang.org/grpc"
)

type LocalAccountServiceAdapter struct {
	svc service.AccountService
}
func NewLocalAccountServiceAdapter(svc service.AccountService) accountv1.AccountServiceClient {
	return &LocalAccountServiceAdapter{svc: svc}
}

func (l *LocalAccountServiceAdapter) Credit(ctx context.Context, in *accountv1.CreditRequest, opts ...grpc.CallOption) (*accountv1.CreditResponse, error) {
	err := l.svc.Credit(ctx, domain.Credit{
		BizId: in.BizId,
		Biz:   in.Biz,
		Items: slice.Map(in.Items, func(idx int, src *accountv1.CreditItem) domain.CreditItem {
			return domain.CreditItem{
				Uid:         src.Uid,
				Account:     src.Account,
				AccountType: domain.AccountType(src.AccountType.Number()),
				Amt:         src.Amt,
				Currency:    src.Currency,
			}
		}),
	})
	return &accountv1.CreditResponse{}, err
}
