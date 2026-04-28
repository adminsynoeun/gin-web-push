package services

import (
	"context"
	"gin-web-push/app/Models"
	"gin-web-push/app/Repositories"
)

type ChannelService interface {
	CreateChannel(ctx context.Context, req *CreateChannelRequest) (*models.Channel, error)
	GetChannel(ctx context.Context, id uint) (*models.Channel, error)
	ListChannels(ctx context.Context) ([]models.Channel, error)
}

type CreateChannelRequest struct {
	Name                 string `json:"name" binding:"required"`
	Description          string `json:"description"`
	Cluster              string `json:"cluster" binding:"required"`
	MultipleEnvironments bool   `json:"multiple_environments"`
	FrontendStack        string `json:"frontend_stack" binding:"required"`
	BackendStack         string `json:"backend_stack" binding:"required"`
	CreatedBy            uint   `json:"-"`
}

type channelService struct {
	repo repositories.ChannelRepository
}

func NewChannelService(repo repositories.ChannelRepository) ChannelService {
	return &channelService{repo: repo}
}

func (s *channelService) CreateChannel(ctx context.Context, req *CreateChannelRequest) (*models.Channel, error) {
	channel := &models.Channel{
		Name:                 req.Name,
		Description:          req.Description,
		Cluster:              req.Cluster,
		MultipleEnvironments: req.MultipleEnvironments,
		FrontendStack:        req.FrontendStack,
		BackendStack:         req.BackendStack,
		CreatedBy:            req.CreatedBy,
	}

	if err := s.repo.Create(ctx, channel); err != nil {
		return nil, err
	}

	return channel, nil
}

func (s *channelService) GetChannel(ctx context.Context, id uint) (*models.Channel, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *channelService) ListChannels(ctx context.Context) ([]models.Channel, error) {
	return s.repo.FindAll(ctx)
}
