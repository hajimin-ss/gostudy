package client

import (
	"context"
	rewardv1 "gitee.com/geekbang/basic-go/webook/api/proto/gen/reward/v1"
	"gitee.com/geekbang/basic-go/webook/reward/domain"
	"gitee.com/geekbang/basic-go/webook/reward/service"
	"google.golang.org/grpc"
)

type LocalRewardServiceAdapter struct {
	svc service.RewardService
}

func NewLocalRewardServiceAdapter(svc service.RewardService) rewardv1.RewardServiceClient {
	return &LocalRewardServiceAdapter{svc: svc}
}

func (l *LocalRewardServiceAdapter) PreReward(ctx context.Context, in *rewardv1.PreRewardRequest, opts ...grpc.CallOption) (*rewardv1.PreRewardResponse, error) {
	resp, err := l.svc.PreReward(ctx, domain.Reward{
		Uid: in.Uid,
		Target: domain.Target{
			Biz:     in.Biz,
			BizId:   in.BizId,
			BizName: in.BizName,
			Uid:     in.TargetUid,
		},
		Amt: in.Amt,
	})
	if err != nil {
		return nil, err
	}
	return &rewardv1.PreRewardResponse{
		CodeUrl: resp.URL,
		Rid:     resp.Rid,
	}, nil
}

func (l *LocalRewardServiceAdapter) GetReward(ctx context.Context, in *rewardv1.GetRewardRequest, opts ...grpc.CallOption) (*rewardv1.GetRewardResponse, error) {
	re, err := l.svc.GetReward(ctx, in.GetRid(), in.GetUid())
	if err != nil {
		return nil, err
	}
	return &rewardv1.GetRewardResponse{
		Status: rewardv1.RewardStatus(re.Status),
	}, nil
}
