package main

import (
	"gitee.com/geekbang/basic-go/webook/internal/client"
	"gitee.com/geekbang/basic-go/webook/payment/ioc"
	"gitee.com/geekbang/basic-go/webook/payment/repository"
	"gitee.com/geekbang/basic-go/webook/payment/repository/dao"
	"github.com/google/wire"
	"gorm.io/gorm"
)

var paymentSet = wire.NewSet(
	initPaymentDAO,
	repository.NewPaymentRepository,
	ioc.InitWechatNativeService,
	ioc.InitProducer,
	ioc.InitWechatConfig,
	ioc.InitWechatClient,
	client.NewLocalPaymentServiceAdapter,
)

func initPaymentDAO(db *gorm.DB) dao.PaymentDAO {
	err := dao.InitTables(db)
	if err != nil {
		panic(err)
	}
	return dao.NewPaymentGORMDAO(db)
}


