package scheduler

import (
	"log"
	"time"

	"flipkart_minutes/internal/service"
)

const defaultAutoCancelAfter = 30 * time.Minute

type AutoCancelScheduler struct {
	orderService *service.OrderService
	interval     time.Duration
	maxAge       time.Duration
	stopCh       chan struct{}
}

func NewAutoCancelScheduler(orderService *service.OrderService) *AutoCancelScheduler {
	return &AutoCancelScheduler{
		orderService: orderService,
		interval:     time.Minute,
		maxAge:       defaultAutoCancelAfter,
		stopCh:       make(chan struct{}),
	}
}

func (s *AutoCancelScheduler) Start() {
	go s.run()
	log.Printf("[SCHEDULER] auto-cancel started (max age=%s, tick=%s)", s.maxAge, s.interval)
}

func (s *AutoCancelScheduler) Stop() {
	close(s.stopCh)
}

func (s *AutoCancelScheduler) run() {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			n, err := s.orderService.CancelStaleOrders(s.maxAge)
			if err != nil {
				log.Printf("[SCHEDULER] auto-cancel error: %v", err)
				continue
			}
			if n > 0 {
				log.Printf("[SCHEDULER] auto-cancelled %d stale order(s)", n)
			}
		case <-s.stopCh:
			return
		}
	}
}
