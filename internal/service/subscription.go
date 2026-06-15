package service

import (
	"context"
	"log/slog"

	"github.com/Darllowin/subscription-service/internal/model"
	"github.com/Darllowin/subscription-service/internal/repository"
)

type SubscriptionService struct {
	repo *repository.SubscriptionRepository
	log  *slog.Logger
}

func NewSubscriptionService(repo *repository.SubscriptionRepository, log *slog.Logger) *SubscriptionService {
	return &SubscriptionService{repo: repo, log: log}
}

func (s *SubscriptionService) Create(ctx context.Context, req *model.CreateSubscriptionRequest) (*model.Subscription, error) {
	s.log.InfoContext(ctx, "creating subscription", "service_name", req.ServiceName, "user_id", req.UserID)
	return s.repo.Create(ctx, req)
}

func (s *SubscriptionService) GetByID(ctx context.Context, id string) (*model.Subscription, error) {
	s.log.InfoContext(ctx, "getting subscription by id", "id", id)
	return s.repo.GetByID(ctx, id)
}

func (s *SubscriptionService) List(ctx context.Context, q *model.ListSubscriptionsQuery) ([]*model.Subscription, error) {
	s.log.InfoContext(ctx, "listing subscriptions", "user_id", q.UserID, "service_name", q.ServiceName)
	return s.repo.List(ctx, q)
}

func (s *SubscriptionService) Update(ctx context.Context, id string, req *model.UpdateSubscriptionRequest) (*model.Subscription, error) {
	s.log.InfoContext(ctx, "updating subscription", "id", id)
	return s.repo.Update(ctx, id, req)
}

func (s *SubscriptionService) Delete(ctx context.Context, id string) error {
	s.log.InfoContext(ctx, "deleting subscription", "id", id)
	return s.repo.Delete(ctx, id)
}

func (s *SubscriptionService) CalculateTotalCost(ctx context.Context, q *model.TotalCostQuery) (*model.TotalCostResponse, error) {
	s.log.InfoContext(ctx, "calculating total cost",
		"start_month", q.StartMonth,
		"end_month", q.EndMonth,
		"user_id", q.UserID,
		"service_name", q.ServiceName,
	)
	return s.repo.CalculateTotalCost(ctx, q)
}
