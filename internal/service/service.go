package service

import (
	"time"

	"example.com/field-observation-hub/internal/store"
)

type Clock interface {
	Now() time.Time
}

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now().UTC() }

type Service struct {
	store *store.Memory
	clock Clock
}

func New(memory *store.Memory) *Service {
	return NewWithClock(memory, systemClock{})
}

func NewWithClock(memory *store.Memory, clock Clock) *Service {
	if memory == nil {
		memory = store.NewMemory()
	}
	if clock == nil {
		clock = systemClock{}
	}
	return &Service{store: memory, clock: clock}
}

func (s *Service) Now() time.Time {
	return s.clock.Now().UTC()
}
