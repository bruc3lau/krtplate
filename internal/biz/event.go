package biz

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
)

type EventRepo interface {
	Send(context.Context, string, string) error
}

type EventUsecase struct {
	repo EventRepo
	log  *log.Helper
}

func NewEventUsecase(repo EventRepo, logger log.Logger) *EventUsecase {
	return &EventUsecase{repo: repo, log: log.NewHelper(logger)}
}

func (uc *EventUsecase) Send(ctx context.Context, topic, msg string) error {
	return uc.repo.Send(ctx, topic, msg)
}
