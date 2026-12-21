package service

import (
	"time"

	"flipkart_minutes/internal/domain"
	"flipkart_minutes/internal/repository"
)

type PartnerService struct {
	repo     *repository.PartnerRepository
	notifier Notifier
}

func NewPartnerService(repo *repository.PartnerRepository, notifier Notifier) *PartnerService {
	return &PartnerService{repo: repo, notifier: notifier}
}

func (s *PartnerService) Onboard(id, name string) (*domain.DeliveryPartner, error) {
	partner := &domain.DeliveryPartner{
		ID:        id,
		Name:      name,
		Status:    domain.PartnerAvailable,
		CreatedAt: time.Now(),
	}
	if err := s.repo.Save(partner); err != nil {
		return nil, err
	}
	return partner, nil
}

func (s *PartnerService) Get(id string) (*domain.DeliveryPartner, error) {
	return s.repo.Get(id)
}

func (s *PartnerService) ListAll() []*domain.DeliveryPartner {
	return s.repo.ListAll()
}
