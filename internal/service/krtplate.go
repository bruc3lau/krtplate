package service

import (
	"context"

	v1 "krtplate/api/krtplate/v1"
	"krtplate/internal/biz"
)

type KrtplateService struct {
	v1.UnimplementedKrtplateServer

	uc  *biz.UserUsecase
	euc *biz.EventUsecase
}

func NewKrtplateService(uc *biz.UserUsecase, euc *biz.EventUsecase) *KrtplateService {
	return &KrtplateService{uc: uc, euc: euc}
}

func (s *KrtplateService) CreateUser(ctx context.Context, req *v1.CreateUserRequest) (*v1.CreateUserReply, error) {
	u, err := s.uc.Create(ctx, &biz.User{
		Username: req.Username,
		Email:    req.Email,
	})
	if err != nil {
		return nil, err
	}
	return &v1.CreateUserReply{
		Id:       u.ID,
		Username: u.Username,
	}, nil
}

func (s *KrtplateService) GetUser(ctx context.Context, req *v1.GetUserRequest) (*v1.GetUserReply, error) {
	u, err := s.uc.Get(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &v1.GetUserReply{
		Id:       u.ID,
		Username: u.Username,
		Email:    u.Email,
	}, nil
}

func (s *KrtplateService) SendEvent(ctx context.Context, req *v1.SendEventRequest) (*v1.SendEventReply, error) {
	err := s.euc.Send(ctx, req.Topic, req.Message)
	if err != nil {
		return nil, err
	}
	return &v1.SendEventReply{Success: true}, nil
}
