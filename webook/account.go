package main

import (
	"gitee.com/geekbang/basic-go/webook/account/repository"
	"gitee.com/geekbang/basic-go/webook/account/repository/dao"
	"gitee.com/geekbang/basic-go/webook/account/service"
	"gitee.com/geekbang/basic-go/webook/internal/client"
	"github.com/google/wire"
	"gorm.io/gorm"
)

var accountSet = wire.NewSet(
	initAccountDAO,
	repository.NewAccountRepository,
	service.NewAccountService,
	client.NewLocalAccountServiceAdapter,
)

func initAccountDAO(db *gorm.DB) dao.AccountDAO {
	err := dao.InitTables(db)
	if err != nil {
		panic(err)
	}
	return dao.NewCreditGORMDAO(db)
}
