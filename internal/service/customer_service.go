package service

import (
	"time"

	"flipkart_minutes/internal/domain"
	"flipkart_minutes/internal/repository"
)

type CustomerService struct {
	repo     *repository.CustomerRepository
	notifier Notifier
}

func NewCustomerService(repo *repository.CustomerRepository, notifier Notifier) *CustomerService {
	return &CustomerService{repo: repo, notifier: notifier}
}

func (s *CustomerService) Onboard(id, name string) (*domain.Customer, error) {
	customer := &domain.Customer{
		ID:        id,
		Name:      name,
		CreatedAt: time.Now(),
	}
	if err := s.repo.Save(customer); err != nil {
		return nil, err
	}
	return customer, nil
}

func (s *CustomerService) Get(id string) (*domain.Customer, error) {
	return s.repo.Get(id)
}