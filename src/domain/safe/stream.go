package safe

import "sync"

type Stream[T any] struct {
	mu      sync.Mutex
	viewers map[chan T]struct{}
	closed  bool
}

func NewStream[T any]() *Stream[T] {
	return &Stream[T]{
		viewers: map[chan T]struct{}{},
	}
}

func (s *Stream[T]) Subscribe() (<-chan T, func()) {
	viewer := make(chan T, 1)

	s.mu.Lock()
	if s.closed {
		close(viewer)
	} else {
		s.viewers[viewer] = struct{}{}
	}
	s.mu.Unlock()

	return viewer, func() {
		s.mu.Lock()
		delete(s.viewers, viewer)
		s.mu.Unlock()
	}
}

func (s *Stream[T]) Publish(frame T) {

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}

	for viewer := range s.viewers {
		select {
		case viewer <- frame:
		default:
			select {
			case <-viewer:
			default:
			}
			select {
			case viewer <- frame:
			default:
			}
		}
	}
}

func (s *Stream[T]) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}

	s.closed = true
	for viewer := range s.viewers {
		close(viewer)
	}
	s.viewers = map[chan T]struct{}{}
}
