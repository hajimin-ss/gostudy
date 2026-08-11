package tencent

import (
	"context"

	sms "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/sms/v20210111"
)

type Service struct {
	appId   *string
	sigName *string
	client  *sms.Client
}

func (s *Service) Send(ctx context.Context, tpl string, args []string) *sms.Client {
	return &sms.Client{}
}
