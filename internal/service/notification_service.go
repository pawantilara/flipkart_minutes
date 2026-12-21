package service

import (
	"log"

	"flipkart_minutes/internal/domain"
)

type NotificationService struct{}

func NewNotificationService() *NotificationService {
	return &NotificationService{}
}

func (n *NotificationService) NotifyOrderStatus(order *domain.Order, message string) {
	log.Printf("[NOTIFY][ORDER %s] customer=%s status=%s — %s",
		order.ID, order.CustomerID, order.Status, message)
}

func (n *NotificationService) NotifyPartner(partner *domain.DeliveryPartner, message string) {
	log.Printf("[NOTIFY][PARTNER %s] status=%s — %s",
		partner.ID, partner.Status, message)
}