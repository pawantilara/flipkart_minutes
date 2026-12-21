package flipkartminutes

import (
	"time"

	"flipkart_minutes/internal/domain"
	"flipkart_minutes/internal/repository"
	"flipkart_minutes/internal/scheduler"
	"flipkart_minutes/internal/service"
)

// Service is the main Flipkart Minutes application facade.
type Service struct {
	customers  *service.CustomerService
	partners   *service.PartnerService
	orders     *service.OrderService
	assignment *service.AssignmentService
	scheduler  *scheduler.AutoCancelScheduler
}

// NewService constructs a fully wired in-memory Flipkart Minutes system.
func NewService() *Service {
	customerRepo := repository.NewCustomerRepository()
	partnerRepo := repository.NewPartnerRepository()
	orderRepo := repository.NewOrderRepository()
	notifier := service.NewNotificationService()

	assignment := service.NewAssignmentService(orderRepo, partnerRepo, notifier)
	customers := service.NewCustomerService(customerRepo, notifier)
	partners := service.NewPartnerService(partnerRepo, notifier)
	orders := service.NewOrderService(orderRepo, customerRepo, partnerRepo, assignment, notifier)
	autoCancel := scheduler.NewAutoCancelScheduler(orders)

	return &Service{
		customers:  customers,
		partners:   partners,
		orders:     orders,
		assignment: assignment,
		scheduler:  autoCancel,
	}
}

func (s *Service) StartBackgroundWorkers() {
	s.scheduler.Start()
}

func (s *Service) StopBackgroundWorkers() {
	s.scheduler.Stop()
}

func (s *Service) OnboardCustomer(id, name string) (*domain.Customer, error) {
	return s.customers.Onboard(id, name)
}

func (s *Service) OnboardPartner(id, name string) (*domain.DeliveryPartner, error) {
	partner, err := s.partners.Onboard(id, name)
	if err != nil {
		return nil, err
	}
	// New partner may drain queued orders immediately.
	s.assignment.ProcessQueue()
	return partner, nil
}

func (s *Service) CreateOrder(customerID, itemName string) (*domain.Order, error) {
	return s.orders.CreateOrder(customerID, itemName)
}

func (s *Service) CancelOrder(orderID string) (*domain.Order, error) {
	return s.orders.CancelOrder(orderID)
}

func (s *Service) GetOrderStatus(orderID string) (*domain.Order, error) {
	return s.orders.GetStatus(orderID)
}

func (s *Service) GetPartnerStatus(partnerID string) (*domain.DeliveryPartner, error) {
	return s.partners.Get(partnerID)
}

func (s *Service) PickUpOrder(partnerID, orderID string) (*domain.Order, error) {
	return s.orders.PickUpOrder(partnerID, orderID)
}

func (s *Service) CompleteOrder(partnerID, orderID string) (*domain.Order, error) {
	return s.orders.CompleteOrder(partnerID, orderID)
}

func (s *Service) QueueLength() int {
	return s.assignment.QueueLength()
}

// CancelStaleOrders exposes auto-cancel for tests without waiting 30 minutes.
func (s *Service) CancelStaleOrders(maxAge time.Duration) (int, error) {
	return s.orders.CancelStaleOrders(maxAge)
}
