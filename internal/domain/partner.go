package domain

import "time"

type PartnerStatus string

const (
	PartnerAvailable PartnerStatus = "AVAILABLE"
	PartnerBusy PartnerStatus = "BUSY"
)

type DeliveryPartner struct {
	ID string
	Name string
	Phone string
	CurrentOrderID string
	TotalDeliveries int
	RatingCount int
	TotalRatingScore int
	Status PartnerStatus
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (p *DeliveryPartner) CanAssign() bool{
	return p.Status == PartnerAvailable
}

func (p *DeliveryPartner) AverageRating() float64{
	if p.RatingCount ==0 {
		return 0
	}
	return float64(p.TotalRatingScore)/float64(p.RatingCount)
}