package ranges

import "github.com/adverax/library/core"

type Range[T core.ORDERED] struct {
	Min T
	Max T
}

func (r Range[T]) Contains(value T) bool {
	return r.Min <= value && value <= r.Max
}

func (r Range[T]) Overlaps(other Range[T]) bool {
	return r.Min <= other.Max && other.Min <= r.Max
}

func NewRange[T core.ORDERED](min, max T) Range[T] {
	return Range[T]{Min: min, Max: max}
}
