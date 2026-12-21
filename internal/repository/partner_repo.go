package repository

import (
	"flipkart_minutes/internal/domain"
	"sync"
)

type PartnerRepository struct {
	mu       sync.RWMutex
	partners map[string]*domain.DeliveryPartner
}

func NewPartnerRepository() *PartnerRepository {
	return &PartnerRepository{
		partners: make(map[string]*domain.DeliveryPartner),
	}
}

func (r *PartnerRepository) Save(p *domain.DeliveryPartner) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.partners[p.ID]; exists {
		return domain.ErrPartnerNotAvailable
	}
	r.partners[p.ID] = p
	return nil
}

func (r *PartnerRepository) Get(id string) (*domain.DeliveryPartner, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	p, ok := r.partners[id]
	if !ok {
		return nil, domain.ErrPartnerAlreadyExists
	}
	return p, nil
}

func (r *PartnerRepository) Update(p *domain.DeliveryPartner) error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	_, ok := r.partners[p.ID]
	if !ok {
		return domain.ErrPartnerNotFound
	}
	r.partners[p.ID] = p
	return nil
}
	
func (r *PartnerRepository) FindAvilablePartner() (*domain.DeliveryPartner, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, p := range r.partners {
		if p.Status == domain.PartnerAvailable {	
			return p, nil
		}
	}
	return nil, domain.ErrPartnerNotAvailable
}

func (r *PartnerRepository) ListAll() []*domain.DeliveryPartner {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]*domain.DeliveryPartner, 0, len(r.partners))
	for _, p := range r.partners {
		result = append(result, p)
	}
	return result
}
