package telegram

import (
	"sync"
	"time"
)

const dialogStateTTL = 30 * time.Minute

type dialogStateEntry[T any] struct {
	state        T
	lastActivity time.Time
}

// dialogStateStore centralizes synchronized state storage and expires abandoned
// creation flows so an unfinished dialog cannot block the tutor indefinitely.
type dialogStateStore[T any] struct {
	mu     sync.Mutex
	states map[int64]dialogStateEntry[T]
	now    func() time.Time
}

func newDialogStateStore[T any]() dialogStateStore[T] {
	return dialogStateStore[T]{
		states: make(map[int64]dialogStateEntry[T]),
		now:    time.Now,
	}
}

func (s *dialogStateStore[T]) expired(entry dialogStateEntry[T]) bool {
	return s.now().Sub(entry.lastActivity) >= dialogStateTTL
}

func (s *dialogStateStore[T]) start(id int64, state T) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.states == nil {
		s.states = make(map[int64]dialogStateEntry[T])
	}
	s.states[id] = dialogStateEntry[T]{state: state, lastActivity: s.now()}
}

func (s *dialogStateStore[T]) get(id int64) (T, error) {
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
	entry.lastActivity = s.now()
	s.states[id] = entry
	return entry.state, nil
}

func (s *dialogStateStore[T]) update(id int64, update func(*T) error) (T, error) {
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
	if err := update(&entry.state); err != nil {
		var zero T
		return zero, err
	}
	entry.lastActivity = s.now()
	s.states[id] = entry
	return entry.state, nil
}

func (s *dialogStateStore[T]) cancel(id int64, allowed func(T) bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.states[id]
	if !ok {
		return ErrDialogNotFound
	}
	if s.expired(entry) {
		delete(s.states, id)
		return ErrDialogNotFound
	}
	if !allowed(entry.state) {
		return ErrInvalidDialogStep
	}
	delete(s.states, id)
	return nil
}

func (s *dialogStateStore[T]) finish(id int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.states, id)
}

func (s *dialogStateStore[T]) active(id int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.states[id]
	if !ok {
		return false
	}
	if s.expired(entry) {
		delete(s.states, id)
		return false
	}
	entry.lastActivity = s.now()
	s.states[id] = entry
	return true
}
