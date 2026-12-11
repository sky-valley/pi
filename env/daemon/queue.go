package daemon

import "sync"

// queue is an unbounded queue written in arrival order by one writer, so
// queueing never holds up the goroutine that reads frames: the input of a
// terminal or a process (queue[input]), and the frames for a kept terminal's
// holder (queue[frame.Frame]).
type queue[T any] struct {
	mu     sync.Mutex
	items  []T
	closed bool
	ready  chan struct{}
}

func newQueue[T any]() *queue[T] { return &queue[T]{ready: make(chan struct{}, 1)} }

// push queues an item; false once the writer has stopped.
func (q *queue[T]) push(item T) bool {
	q.mu.Lock()
	if q.closed {
		q.mu.Unlock()
		return false
	}
	q.items = append(q.items, item)
	q.mu.Unlock()
	select {
	case q.ready <- struct{}{}:
	default:
	}
	return true
}

// pop waits for the next item; false once closed.
func (q *queue[T]) pop() (T, bool) {
	var zero T
	for {
		q.mu.Lock()
		if q.closed {
			q.mu.Unlock()
			return zero, false
		}
		if len(q.items) > 0 {
			next := q.items[0]
			q.items[0] = zero
			q.items = q.items[1:]
			q.mu.Unlock()
			return next, true
		}
		q.mu.Unlock()
		<-q.ready
	}
}

// close stops the writer; items still queued are dropped.
func (q *queue[T]) close() {
	q.mu.Lock()
	q.closed = true
	q.items = nil
	q.mu.Unlock()
	select {
	case q.ready <- struct{}{}:
	default:
	}
}
