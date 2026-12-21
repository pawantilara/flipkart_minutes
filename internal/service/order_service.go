package service

import (
	"fmt"
	"sync/atomic"
	"time"

	"flipkart_minutes/internal/domain"
	"flipkart_minutes/internal/repository"
)

// OrderService manages order lifecycle: create, cancel, pickup, deliver.
type OrderService struct {
	orderRepo    *repository.OrderRepository
	customerRepo *repository.CustomerRepository
	partnerRepo  *repository.PartnerRepository
	assignment   *AssignmentService
	notifier     Notifier
	orderSeq     atomic.Uint64
}

func NewOrderService(
	orderRepo *repository.OrderRepository,
	customerRepo *repository.CustomerRepository,
	partnerRepo *repository.PartnerRepository,
	assignment *AssignmentService,
	notifier Notifier,
) *OrderService {
	return &OrderService{
		orderRepo:    orderRepo,
		customerRepo: customerRepo,
		partnerRepo:  partnerRepo,
		assignment:   assignment,
		notifier:     notifier,
	}
}

func (s *OrderService) nextOrderID() string {
	n := s.orderSeq.Add(1)
	return fmt.Sprintf("ORD-%d", n)
}

func (s *OrderService) CreateOrder(customerID, itemName string) (*domain.Order, error) {
	if _, err := s.customerRepo.Get(customerID); err != nil {
		return nil, err
	}

	order := &domain.Order{
		ID:         s.nextOrderID(),
		CustomerID: customerID,
		ItemName:   itemName,
		Status:     domain.OrderCreated,
		CreatedAt:  time.Now(),
	}

	if err := s.orderRepo.Save(order); err != nil {
		return nil, err
	}

	if s.notifier != nil {
		s.notifier.NotifyOrderStatus(order, "created")
	}

	assigned, err := s.assignment.TryAssign(order.ID)
	if err != nil {
		return nil, err
	}
	if !assigned && s.notifier != nil {
		s.notifier.NotifyOrderStatus(order, "queued — waiting for available partner")
	}

	return s.orderRepo.Get(order.ID)
}

func (s *OrderService) CancelOrder(orderID string) (*domain.Order, error) {
	order, err := s.orderRepo.Get(orderID)
	if err != nil {
		return nil, err
	}

	if !order.CanCancel() {
		return nil, domain.ErrOrderNotCancellable
	}

	partnerID := order.PartnerID
	order.Status = domain.OrderCancelled
	order.CancelledAt = time.Now()

	if err := s.orderRepo.Update(order); err != nil {
		return nil, err
	}

	if s.notifier != nil {
		s.notifier.NotifyOrderStatus(order, "cancelled")
	}

	if partnerID != "" {
		if err := s.assignment.ReleasePartner(partnerID); err != nil {
			return nil, err
		}
		s.assignment.ProcessQueue()
	}

	return order, nil
}

func (s *OrderService) PickUpOrder(partnerID, orderID string) (*domain.Order, error) {
	order, err := s.orderRepo.Get(orderID)
	if err != nil {
		return nil, err
	}

	if order.PartnerID != partnerID {
		return nil, domain.ErrPartnerOrderMismatch
	}
	if !order.CanPickUp() {
		return nil, domain.ErrInvalidOrderStatus
	}

	order.Status = domain.OrderPickedUp
	order.PickedUpAt = time.Now()

	if err := s.orderRepo.Update(order); err != nil {
		return nil, err
	}

	if s.notifier != nil {
		s.notifier.NotifyOrderStatus(order, fmt.Sprintf("picked up by partner %s", partnerID))
	}

	return order, nil
}

func (s *OrderService) CompleteOrder(partnerID, orderID string) (*domain.Order, error) {
	order, err := s.orderRepo.Get(orderID)
	if err != nil {
		return nil, err
	}

	if order.PartnerID != partnerID {
		return nil, domain.ErrPartnerOrderMismatch
	}
	if !order.CanDeliver() {
		return nil, domain.ErrInvalidOrderStatus
	}

	partner, err := s.partnerRepo.Get(partnerID)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	order.Status = domain.OrderDelivered
	order.DeliveredAt = now
	partner.TotalDeliveries++
	partner.Status = domain.PartnerAvailable
	partner.CurrentOrderID = ""

	if err := s.orderRepo.Update(order); err != nil {
		return nil, err
	}
	if err := s.partnerRepo.Update(partner); err != nil {
		return nil, err
	}

	if s.notifier != nil {
		s.notifier.NotifyOrderStatus(order, "delivered")
		s.notifier.NotifyPartner(partner, fmt.Sprintf("completed delivery of order %s", orderID))
	}

	s.assignment.ProcessQueue()
	return order, nil
}

func (s *OrderService) GetStatus(orderID string) (*domain.Order, error) {
	return s.orderRepo.Get(orderID)
}

func (s *OrderService) CancelStaleOrders(maxAge time.Duration) (int, error) {
	cutoff := time.Now().Add(-maxAge)
	stale := s.orderRepo.ListStaleOrders(cutoff)

	cancelled := 0
	for _, o := range stale {
		if _, err := s.CancelOrder(o.ID); err == nil {
			cancelled++
		}
	}
	return cancelled, nil
}
