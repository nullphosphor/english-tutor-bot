package telegram

import (
	"sync"
	"time"
)

const dialogTTL = 30 * time.Minute

type dialogEntry[T any] struct {
	state     T
	updatedAt time.Time
}

type dialogStore[T any] struct {
	mu     sync.Mutex
	states map[int64]dialogEntry[T]
	ttl    time.Duration
	now    func() time.Time
}

func newDialogStore[T any]() *dialogStore[T] {
	return newDialogStoreWithClock[T](dialogTTL, time.Now)
}

func newDialogStoreWithClock[T any](ttl time.Duration, now func() time.Time) *dialogStore[T] {
	return &dialogStore[T]{
		states: make(map[int64]dialogEntry[T]),
		ttl:    ttl,
		now:    now,
	}
}

func (s *dialogStore[T]) Start(id int64, state T) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.states[id] = dialogEntry[T]{state: state, updatedAt: s.now()}
}

func (s *dialogStore[T]) Get(id int64) (T, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.states[id]
	if !ok {
		var zero T
		return zero, ErrDialogNotFound
	}
	if s.expired(entry) {
		delete(s.states, id)
		var zero T
		return zero, ErrDialogNotFound
	}
	return entry.state, nil
}

func (s *dialogStore[T]) Update(id int64, update func(T) (T, error)) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.states[id]
	if !ok || s.expired(entry) {
		delete(s.states, id)
		return ErrDialogNotFound
	}

	state, err := update(entry.state)
	if err != nil {
		return err
	}
	s.states[id] = dialogEntry[T]{state: state, updatedAt: s.now()}
	return nil
}

func (s *dialogStore[T]) Delete(id int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.states, id)
}

func (s *dialogStore[T]) DeleteIf(id int64, validate func(T) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.states[id]
	if !ok || s.expired(entry) {
		delete(s.states, id)
		return ErrDialogNotFound
	}
	if err := validate(entry.state); err != nil {
		return err
	}
	delete(s.states, id)
	return nil
}

func (s *dialogStore[T]) IsActive(id int64) bool {
	_, err := s.Get(id)
	return err == nil
}

func (s *dialogStore[T]) expired(entry dialogEntry[T]) bool {
	return s.ttl > 0 && s.now().Sub(entry.updatedAt) >= s.ttl
}
