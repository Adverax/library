package bags

type Items[T comparable] struct {
	items []T
}

func New[T comparable]() *Items[T] {
	return &Items[T]{}
}

func (that *Items[T]) Items(yield func(i int, item T) bool) {
	for i, item := range that.items {
		if yield(i, item) {
			break
		}
	}
}

func (that *Items[T]) Count() int {
	return len(that.items)
}

func (that *Items[T]) Clear() {
	that.items = nil
}

func (that *Items[T]) Add(item T) bool {
	index := that.IndexOf(item)
	if index != -1 {
		return false
	}
	that.items = append(that.items, item)
	return true
}

func (that *Items[T]) Remove(item T) bool {
	index := that.IndexOf(item)
	if index == -1 {
		return false
	}

	that.items = append(that.items[:index], that.items[index+1:]...)
	return true
}

func (that *Items[T]) IndexOf(item T) int {
	for i, it := range that.items {
		if it == item {
			return i
		}
	}
	return -1
}

func (that *Items[T]) Contains(item T) bool {
	return that.IndexOf(item) != -1
}
