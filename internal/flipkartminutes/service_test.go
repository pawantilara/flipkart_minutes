
package flipkartminutes_test

import (
	"errors"
	"sync"
	"testing"

	"flipkart_minutes/internal/domain"
	"flipkart_minutes/internal/flipkartminutes"
)

func TestBasicOrderLifecycle(t *testing.T) {
	svc := flipkartminutes.NewService()

	if _, err := svc.OnboardCustomer("c1", "Test User"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.OnboardPartner("p1", "Test Partner"); err != nil {
		t.Fatal(err)
	}

	order, err := svc.CreateOrder("c1", "Water Bottle")
	if err != nil {
		t.Fatal(err)
	}
	if order.Status != domain.OrderAssigned {
		t.Fatalf("want ASSIGNED, got %s", order.Status)
	}

	order, err = svc.PickUpOrder("p1", order.ID)
	if err != nil {
		t.Fatal(err)
	}
	if order.Status != domain.OrderPickedUp {
		t.Fatalf("want PICKED_UP, got %s", order.Status)
	}

	order, err = svc.CompleteOrder("p1", order.ID)
	if err != nil {
		t.Fatal(err)
	}
	if order.Status != domain.OrderDelivered {
		t.Fatalf("want DELIVERED, got %s", order.Status)
	}

	partner, _ := svc.GetPartnerStatus("p1")
	if partner.Status != domain.PartnerAvailable {
		t.Fatalf("partner should be available, got %s", partner.Status)
	}
}

func TestCancelBeforePickup(t *testing.T) {
	svc := flipkartminutes.NewService()
	_, _ = svc.OnboardCustomer("c1", "User")
	_, _ = svc.OnboardPartner("p1", "Partner")

	order, _ := svc.CreateOrder("c1", "Item")
	cancelled, err := svc.CancelOrder(order.ID)
	if err != nil {
		t.Fatal(err)
	}
	if cancelled.Status != domain.OrderCancelled {
		t.Fatalf("want CANCELLED, got %s", cancelled.Status)
	}
}

func TestCancelAfterPickupRejected(t *testing.T) {
	svc := flipkartminutes.NewService()
	_, _ = svc.OnboardCustomer("c1", "User")
	_, _ = svc.OnboardPartner("p1", "Partner")

	order, _ := svc.CreateOrder("c1", "Item")
	_, _ = svc.PickUpOrder("p1", order.ID)

	_, err := svc.CancelOrder(order.ID)
	if !errors.Is(err, domain.ErrOrderNotCancellable) {
		t.Fatalf("want ErrOrderNotCancellable, got %v", err)
	}
}

func TestConcurrentCreateOrders(t *testing.T) {
	svc := flipkartminutes.NewService()
	_, _ = svc.OnboardCustomer("c1", "User")
	_, _ = svc.OnboardPartner("p1", "P1")
	_, _ = svc.OnboardPartner("p2", "P2")

	const n = 50
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			if _, err := svc.CreateOrder("c1", "item"); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
}