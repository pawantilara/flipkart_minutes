package repository

import (
	"flipkart_minutes/internal/domain"
	"sync"
	"time"
)
type OrderRepository struct {
	mu sync.RWMutex
	orders map[string]*domain.Order
}

func NewOrderRepository() *OrderRepository {
	return &OrderRepository{
		orders: make(map[string]*domain.Order),
	}
}
func (r *OrderRepository) Save(o *domain.Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.orders[o.ID] = o
	return nil
}

func (r *OrderRepository) Get(id string)(*domain.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	o, ok := r.orders[id]
	if !ok {
		return nil, domain.ErrOrderNotFound
	}
	return o, nil
}

func (r *OrderRepository) Update(o *domain.Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _,ok := r.orders[o.ID]; !ok {
		return domain.ErrOrderNotFound
	}
	r.orders[o.ID] = o
	return nil
}

func (r *OrderRepository) ListStaleOrders(cutoff time.Time) []*domain.Order {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result []*domain.Order
	for _, o :=range r.orders {
		if(o.Status == domain.OrderCreated || o.Status ==domain.OrderAssigned) && o.CreatedAt.Before(cutoff) {
			result = append(result, o)
		}
	}
	return result
}

