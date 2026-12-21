package domain

import "time"

type OrderStatus string

const (
	OrderCreated OrderStatus = "CREATED"
	OrderAssigned OrderStatus = "ASSIGNED"
	OrderPickedUp OrderStatus = "PICKED_UP"
	OrderDelivered OrderStatus = "DELIVERED"
	OrderCancelled OrderStatus = "CANCELLED"
	OrderFailed OrderStatus = "FAILED"
)


type Order struct {
	ID        string
	CustomerID string
	ItemName string
	Status OrderStatus
	PartnerID string
	CreatedAt time.Time
	UpdatedAt time.Time
	CancelledAt time.Time
	PickedUpAt time.Time
	AssignedAt time.Time
	DeliveredAt time.Time
}

func (o *Order) CanCancel() bool{
	return o.Status == OrderCreated || o.Status == OrderAssigned
}
func (o *Order) CanPickUp() bool{
	return o.Status == OrderAssigned
}
func (o *Order) CanAssign() bool{
	return o.Status == OrderCreated
}
func (o *Order) CanDeliver() bool{
	return o.Status == OrderPickedUp
}