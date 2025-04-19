package bags

type Bag[T comparable] struct {
	items []T
}

func New[T comparable]() *Bag[T] {
	return &Bag[T]{}
}

func (that *Bag[T]) Items(yield func(i int, item T) bool) {
	for i, item := range that.items {
		if !yield(i, item) {
			break
		}
	}
}

func (that *Bag[T]) Count() int {
	return len(that.items)
}

func (that *Bag[T]) Clear() {
	that.items = nil
}

func (that *Bag[T]) Append(items ...T) *Bag[T] {
	for _, item := range items {
		if that.IndexOf(item) == -1 {
			that.items = append(that.items, item)
		}
	}
	return that
}

func (that *Bag[T]) Add(item T) bool {
	index := that.IndexOf(item)
	if index != -1 {
		return false
	}
	that.items = append(that.items, item)
	return true
}

func (that *Bag[T]) Remove(item T) bool {
	index := that.IndexOf(item)
	if index == -1 {
		return false
	}

	that.items = append(that.items[:index], that.items[index+1:]...)
	return true
}

func (that *Bag[T]) IndexOf(item T) int {
	for i, it := range that.items {
		if it == item {
			return i
		}
	}
	return -1
}

func (that *Bag[T]) Contains(item T) bool {
	return that.IndexOf(item) != -1
}

func (that *Bag[T]) Find(criteria func(T) bool) (res T) {
	for _, item := range that.items {
		if criteria(item) {
			return item
		}
	}
	return
}

func (that *Bag[T]) FindAll(criteria func(T) bool) []T {
	var items []T
	for _, item := range that.items {
		if criteria(item) {
			items = append(items, item)
		}
	}
	return items
}

func (that *Bag[T]) FirstOrDefault(defVal T) T {
	if len(that.items) == 0 {
		return defVal
	}
	return that.items[0]
}

func (that *Bag[T]) LastOrDefault(defVal T) T {
	if len(that.items) == 0 {
		return defVal
	}
	return that.items[len(that.items)-1]
}
