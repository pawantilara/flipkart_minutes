package service

import (
	"fmt"
	"sync"
	"time"

	"flipkart_minutes/internal/domain"
	"flipkart_minutes/internal/repository"
)

type Notifier interface {
	NotifyOrderStatus(order *domain.Order, message string)
	NotifyPartner(partner *domain.DeliveryPartner, message string)
}

type AssignmentService struct {
	mu           sync.Mutex
	orderRepo    *repository.OrderRepository
	partnerRepo  *repository.PartnerRepository
	queue        []string 
	notifier Notifier
}

func NewAssignmentService(
	orderRepo *repository.OrderRepository,
	partnerRepo *repository.PartnerRepository,
	notifier Notifier,
) *AssignmentService {
	return &AssignmentService{
		orderRepo:   orderRepo,
		partnerRepo: partnerRepo,
		queue:       make([]string, 0),
		notifier:    notifier,
	}
}

func (s *AssignmentService) TryAssign(orderID string) (assigned bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	order, err := s.orderRepo.Get(orderID)
	if err != nil {
		return false, err
	}
	if !order.CanAssign() {
		return false, nil
	}

	partner, err := s.partnerRepo.FindAvilablePartner()
	if err != nil {
		s.queue = append(s.queue, orderID)
		return false, nil
	}

	if err := s.assignLocked(order, partner); err != nil {
		return false, err
	}
	return true, nil
}

func (s *AssignmentService) assignLocked(order *domain.Order, partner *domain.DeliveryPartner) error {
	now := time.Now()
	order.Status = domain.OrderAssigned
	order.PartnerID = partner.ID
	order.AssignedAt = now

	partner.Status = domain.PartnerBusy
	partner.CurrentOrderID = order.ID

	if err := s.orderRepo.Update(order); err != nil {
		return err
	}
	if err := s.partnerRepo.Update(partner); err != nil {
		return err
	}

	if s.notifier != nil {
		s.notifier.NotifyOrderStatus(order, fmt.Sprintf("assigned to partner %s", partner.ID))
		s.notifier.NotifyPartner(partner, fmt.Sprintf("new order %s assigned", order.ID))
	}
	return nil
}

func (s *AssignmentService) ProcessQueue() {
	s.mu.Lock()
	defer s.mu.Unlock()

	for len(s.queue) > 0 {
		partner, err := s.partnerRepo.FindAvilablePartner()
		if err != nil {
			return
		}

		orderID := s.queue[0]
		s.queue = s.queue[1:]

		order, err := s.orderRepo.Get(orderID)
		if err != nil || !order.CanAssign() {
			continue
		}

		if err := s.assignLocked(order, partner); err != nil {
			continue
		}
	}
}

func (s *AssignmentService) QueueLength() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.queue)
}

func (s *AssignmentService) ReleasePartner(partnerID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	partner, err := s.partnerRepo.Get(partnerID)
	if err != nil {
		return err
	}

	partner.Status = domain.PartnerAvailable
	partner.CurrentOrderID = ""

	if err := s.partnerRepo.Update(partner); err != nil {
		return err
	}

	if s.notifier != nil {
		s.notifier.NotifyPartner(partner, "is now available")
	}
	return nil
}