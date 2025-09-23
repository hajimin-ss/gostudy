package main

import (
	"gitee.com/geekbang/basic-go/webook/internal/client"
	"gitee.com/geekbang/basic-go/webook/reward/repository"
	"gitee.com/geekbang/basic-go/webook/reward/repository/cache"
	"gitee.com/geekbang/basic-go/webook/reward/repository/dao"
	"gitee.com/geekbang/basic-go/webook/reward/service"
	"github.com/google/wire"
)

var rewardSvcSet = wire.NewSet(
	cache.NewRewardRedisCache,
	dao.NewRewardGORMDAO,
	repository.NewRewardRepository,
	service.NewWechatNativeRewardService,
	client.NewLocalRewardServiceAdapter,
)
