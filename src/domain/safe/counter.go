package safe

import "sync"

type Counter struct {
	m     *sync.RWMutex
	count int
}

func NewCounter() *Counter {
	return &Counter{
		m:     new(sync.RWMutex),
		count: 0,
	}
}

func (c *Counter) Add() {
	c.m.Lock()
	defer c.m.Unlock()
	c.count++
}
func (c *Counter) Del() {
	c.m.Lock()
	defer c.m.Unlock()
	c.count--
}
func (c *Counter) Get() int {
	c.m.RLock()
	defer c.m.RUnlock()
	return c.count
}
