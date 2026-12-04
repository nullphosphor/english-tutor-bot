package telegram

import "sync"

// dialogStateStore centralizes the synchronized map operations shared by
// the lesson, homework, and invitation creation managers.
type dialogStateStore[T any] struct {
	mu     sync.Mutex
	states map[int64]T
}

func newDialogStateStore[T any]() dialogStateStore[T] {
	return dialogStateStore[T]{states: make(map[int64]T)}
}

func (s *dialogStateStore[T]) start(id int64, state T) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.states == nil {
		s.states = make(map[int64]T)
	}
	s.states[id] = state
}

func (s *dialogStateStore[T]) get(id int64) (T, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	state, ok := s.states[id]
	if !ok {
		var zero T
		return zero, ErrDialogNotFound
	}
	return state, nil
}

func (s *dialogStateStore[T]) update(id int64, update func(*T) error) (T, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	state, ok := s.states[id]
	if !ok {
		var zero T
		return zero, ErrDialogNotFound
	}
	if err := update(&state); err != nil {
		var zero T
		return zero, err
	}
	s.states[id] = state
	return state, nil
}

func (s *dialogStateStore[T]) cancel(id int64, allowed func(T) bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	state, ok := s.states[id]
	if !ok {
		return ErrDialogNotFound
	}
	if !allowed(state) {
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
	_, ok := s.states[id]
	return ok
}
