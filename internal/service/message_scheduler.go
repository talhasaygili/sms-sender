package service

import (
	"time"
)

type Scheduler struct {
	sender   *MessageSender
	interval time.Duration
	ticker   *time.Ticker
	quit     chan struct{}
	running  bool
}

func NewScheduler(sender *MessageSender, interval time.Duration) *Scheduler {
	return &Scheduler{
		sender:   sender,
		interval: interval,
	}
}

func (s *Scheduler) Start() {

	if s.running {
		return
	}

	s.running = true
	s.quit = make(chan struct{}) // stop signal

	s.ticker = time.NewTicker(s.interval) // ticker for intervals

	// Goroutine
	go func() {
		for {
			select {
			case <-s.ticker.C:
				_ = s.sender.SendPendingMessages()

			case <-s.quit:
				s.ticker.Stop()
				return
			}
		}
	}()
}

func (s *Scheduler) Stop() {
	if !s.running {
		return
	}

	s.running = false
	close(s.quit)
}
