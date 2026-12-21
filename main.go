// Flipkart Minutes — Quick Commerce Demo Driver
// Runs a standalone in-memory quick-commerce system (no HTTP, no DB).
// Customers place orders; delivery partners are auto-assigned or orders queue.
//
// KEY STRATEGIES:
//  1. Facade       — one Service type for all operations
//  2. Repository   — maps + RWMutex per entity
//  3. State machine — order/partner status guards every transition
//  4. FIFO queue   — when all partners busy, orders wait; drained on partner free
//  5. Mutex on AssignmentService — prevents double-assign under concurrency
//  6. Observer     — NotificationService logs status changes
//
// ASSUMPTIONS:
//   - All items always in stock
//   - No travel time; pickup/delivery are instant state changes
//   - Partners available 24x7
//   - Order IDs auto-generated (ORD-1, ORD-2, ...); customer/partner IDs from caller
package main

import (
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"flipkart_minutes/internal/domain"
	"flipkart_minutes/internal/flipkartminutes"
)

func main() {
	log.Println("=== Flipkart Minutes — Quick Commerce System ===")

	svc := flipkartminutes.NewService()
	svc.StartBackgroundWorkers()
	defer svc.StopBackgroundWorkers()

	runDemo("1. Basic happy path", testBasicFlow, svc)
	runDemo("2. Order queue (3 orders, 2 partners)", testOrderQueue, svc)
	runDemo("3. Cancel before pickup frees partner", testCancelBeforePickup, svc)
	runDemo("4. Cancel after pickup fails", testCancelAfterPickup, svc)
	runDemo("5. Concurrent order placement", testConcurrentOrders, svc)
	runDemo("7. Auto-cancel stale orders", testAutoCancel, svc)

	fmt.Println("\n=== All demos completed ===")
}

func runDemo(title string, fn func(*flipkartminutes.Service) error, svc *flipkartminutes.Service) {
	fmt.Printf("\n--- %s ---\n", title)
	if err := fn(svc); err != nil {
		log.Printf("FAILED: %v", err)
	} else {
		log.Println("PASSED")
	}
}

func testBasicFlow(svc *flipkartminutes.Service) error {
	_, err := svc.OnboardCustomer("C1", "Alice")
	if err != nil {
		return err
	}
	_, err = svc.OnboardPartner("P1", "Ravi")
	if err != nil {
		return err
	}

	order, err := svc.CreateOrder("C1", "Milk 1L")
	if err != nil {
		return err
	}
	printOrder(order)

	if order.Status != domain.OrderAssigned {
		return fmt.Errorf("expected ASSIGNED, got %s", order.Status)
	}

	order, err = svc.PickUpOrder("P1", order.ID)
	if err != nil {
		return err
	}
	printOrder(order)

	order, err = svc.CompleteOrder("P1", order.ID)
	if err != nil {
		return err
	}
	printOrder(order)

	partner, _ := svc.GetPartnerStatus("P1")
	fmt.Printf("Partner P1: status=%s deliveries=%d\n", partner.Status, partner.TotalDeliveries)
	return nil
}

func testOrderQueue(svc *flipkartminutes.Service) error {
	fresh := flipkartminutes.NewService()

	_, _ = fresh.OnboardCustomer("C2", "Bob")
	_, _ = fresh.OnboardPartner("P2", "Partner-A")
	_, _ = fresh.OnboardPartner("P3", "Partner-B")

	o1, _ := fresh.CreateOrder("C2", "Bread")
	o2, _ := fresh.CreateOrder("C2", "Eggs")
	o3, _ := fresh.CreateOrder("C2", "Butter")

	fmt.Printf("Orders: %s=%s %s=%s %s=%s | queue=%d\n",
		o1.ID, o1.Status, o2.ID, o2.Status, o3.ID, o3.Status, fresh.QueueLength())

	assigned := 0
	for _, o := range []*domain.Order{o1, o2, o3} {
		if o.Status == domain.OrderAssigned {
			assigned++
		}
	}
	if assigned != 2 {
		return fmt.Errorf("expected 2 assigned, got %d", assigned)
	}
	if fresh.QueueLength() != 1 {
		return fmt.Errorf("expected queue length 1, got %d", fresh.QueueLength())
	}
	return nil
}

func testCancelBeforePickup(svc *flipkartminutes.Service) error {
	fresh := flipkartminutes.NewService()

	_, _ = fresh.OnboardCustomer("C3", "Carol")
	_, _ = fresh.OnboardPartner("P4", "Partner-C")

	order, _ := fresh.CreateOrder("C3", "Snacks")
	if order.Status != domain.OrderAssigned {
		return fmt.Errorf("expected assigned order")
	}

	cancelled, err := fresh.CancelOrder(order.ID)
	if err != nil {
		return err
	}
	if cancelled.Status != domain.OrderCancelled {
		return fmt.Errorf("expected CANCELLED")
	}

	partner, _ := fresh.GetPartnerStatus("P4")
	if partner.Status != domain.PartnerAvailable {
		return fmt.Errorf("partner should be available after cancel")
	}
	fmt.Printf("Order %s cancelled; partner P4 is %s\n", order.ID, partner.Status)
	return nil
}

func testCancelAfterPickup(svc *flipkartminutes.Service) error {
	fresh := flipkartminutes.NewService()

	_, _ = fresh.OnboardCustomer("C4", "Dan")
	_, _ = fresh.OnboardPartner("P5", "Partner-D")

	order, _ := fresh.CreateOrder("C4", "Coffee")
	_, _ = fresh.PickUpOrder("P5", order.ID)

	_, err := fresh.CancelOrder(order.ID)
	if !errors.Is(err, domain.ErrOrderNotCancellable) {
		return fmt.Errorf("expected ErrOrderNotCancellable, got %v", err)
	}
	fmt.Println("Correctly rejected cancel after pickup")
	return nil
}

func testConcurrentOrders(svc *flipkartminutes.Service) error {
	fresh := flipkartminutes.NewService()

	_, _ = fresh.OnboardCustomer("C5", "Eve")
	for i := 1; i <= 5; i++ {
		id := fmt.Sprintf("PX%d", i)
		_, _ = fresh.OnboardPartner(id, fmt.Sprintf("Partner-%d", i))
	}

	const n = 20
	var wg sync.WaitGroup
	errCh := make(chan error, n)

	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, err := fresh.CreateOrder("C5", fmt.Sprintf("Item-%d", idx))
			if err != nil {
				errCh <- err
			}
		}(i)
	}
	wg.Wait()
	close(errCh)

	for err := range errCh {
		return err
	}

	fmt.Printf("Created %d concurrent orders; queue=%d\n", n, fresh.QueueLength())
	return nil
}

func testAutoCancel(svc *flipkartminutes.Service) error {
	fresh := flipkartminutes.NewService()

	_, _ = fresh.OnboardCustomer("C7", "Grace")

	order, _ := fresh.CreateOrder("C7", "Old Item")
	time.Sleep(10 * time.Millisecond)

	n, err := fresh.CancelStaleOrders(0)
	if err != nil {
		return err
	}
	if n < 1 {
		return fmt.Errorf("expected at least 1 auto-cancelled order")
	}

	updated, _ := fresh.GetOrderStatus(order.ID)
	fmt.Printf("Order %s after auto-cancel: %s\n", order.ID, updated.Status)
	if updated.Status != domain.OrderCancelled {
		return fmt.Errorf("expected CANCELLED after auto-cancel")
	}
	return nil
}

func printOrder(o *domain.Order) {
	fmt.Printf("Order %s | item=%s | status=%s | partner=%s\n",
		o.ID, o.ItemName, o.Status, o.PartnerID)
}
