package threads

import "sync"

type class struct {
	sync.Mutex
	threads  []*Thread
	priority int
	name     string
}

func (that *class) add(thread *Thread) {
	that.Lock()
	defer that.Unlock()

	that.threads = append(that.threads, thread)
}

func (that *class) close() {
	for that.truncate() {
	}
}

func (that *class) truncate() bool {
	that.Lock()
	defer that.Unlock()

	if len(that.threads) == 0 {
		return false
	}

	t := that.threads[0]
	that.threads = that.threads[1:]
	t.Terminate()

	return true
}

func (that *class) remove(t *Thread) {
	that.Lock()
	defer that.Unlock()

	i := that.indexOf(t)
	if i == -1 {
		return
	}

	if len(that.threads) <= 1 {
		that.threads = nil
		return
	}

	that.threads = append(that.threads[0:i], that.threads[i+1:]...)
}

func (that *class) Find(name string) *Thread {
	that.Lock()
	defer that.Unlock()

	for _, t := range that.threads {
		if t.identity.Name == name {
			return t
		}
	}
	return nil
}

func (that *class) indexOf(t *Thread) int {
	for i, tt := range that.threads {
		if t == tt {
			return i
		}
	}
	return -1
}

func (that *class) isEmpty() bool {
	that.Lock()
	defer that.Unlock()

	return len(that.threads) == 0
}
