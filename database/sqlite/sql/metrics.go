package sql

import (
	"sync"
	"time"
)

type Metric struct {
	sync.Mutex
	quantity int
	duration time.Duration
}

func (that *Metric) Add(duration time.Duration) {
	that.Lock()
	defer that.Unlock()

	that.quantity++
	that.duration += duration
}

func (that *Metric) Average() time.Duration {
	that.Lock()
	defer that.Unlock()

	if that.quantity == 0 {
		return 0
	}

	return that.duration / time.Duration(that.quantity)
}

func (that *Metric) Quantity() int {
	that.Lock()
	defer that.Unlock()

	return that.quantity
}

func (that *Metric) Duration() time.Duration {
	that.Lock()
	defer that.Unlock()

	return that.duration
}
