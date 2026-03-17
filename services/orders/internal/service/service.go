package service

import (
	"LyceumGo/pkg/logger"
	"LyceumGo/services/orders/internal/models"
	"LyceumGo/services/orders/internal/repository"
	"context"
	"errors"
	"fmt"
)

type OrderService interface {
	CreateOrder(ctx context.Context, item string, quantity int32) (*models.Order, error)
	GetOrder(ctx context.Context, id string) (*models.Order, error)
	UpdateOrder(ctx context.Context, id string, item string, quantity int32) (*models.Order, error)
	DeleteOrder(ctx context.Context, id string) error
	ListOrders(ctx context.Context) ([]*models.Order, error)
}

type orderService struct {
	repo *repository.Database
}

func NewOrderService(repo *repository.Database) OrderService {
	return &orderService{
		repo: repo,
	}
}

func (s *orderService) CreateOrder(ctx context.Context, item string, quantity int32) (*models.Order, error) {
	log := logger.FromLogger(ctx)
	if item == "" {
		return nil, errors.New("item is empty")
	}

	if quantity <= 0 {
		return nil, errors.New("quantity is zero or negative")
	}

	order := &models.Order{
		Item:     item,
		Quantity: quantity,
	}

	err := s.repo.Create(ctx, order)
	if err != nil {
		log.Info("CreateOrder err in service")
		return nil, fmt.Errorf("sERVICE - CreateOrder error: %w", err)
	}

	return order, nil
}

func (s *orderService) GetOrder(ctx context.Context, id string) (*models.Order, error) {
	log := logger.FromLogger(ctx)
	log.Info("create order in function CreateOrder() -- service.go")
	order := &models.Order{
		Item: id,
	}
	err := s.repo.Get(ctx, id)

	if err != nil {
		return nil, errors.New("GetOrder(): order not found")
	}
	return order, nil
}

func (s *orderService) UpdateOrder(ctx context.Context, id string, item string, quantity int32) (*models.Order, error) {
	if quantity <= 0 {
		return nil, errors.New("quantity is zero or negative")
	}
	if item == "" {
		return nil, errors.New("item is empty")
	}
	order := &models.Order{
		Id:       id,
		Item:     item,
		Quantity: quantity,
	}

	err := s.repo.Update(ctx, order)
	if err != nil {
		return nil, errors.New("UpdateOrder(): order not found")
	}
	return order, nil
}

func (s *orderService) DeleteOrder(ctx context.Context, id string) error {
	err := s.repo.Delete(ctx, id)
	if err != nil {
		return errors.New("DeleteOrder(): order not found")
	}

	return nil
}

func (s *orderService) ListOrders(ctx context.Context) ([]*models.Order, error) {
	orders, err := s.repo.List(ctx)
	if err != nil {
		return nil, errors.New("ListOrders(): order not found")
	}
	return orders, nil
}
