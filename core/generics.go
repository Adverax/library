package core

import "reflect"

var NULL interface{}

type FLOAT interface {
	~float64 | ~float32
}

type INTEGER interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

type NUMERIC interface {
	FLOAT | INTEGER
}

type ORDERED interface {
	NUMERIC | ~string
}

func Max[T NUMERIC](a, b T) T {
	if a > b {
		return a
	}
	return b
}

func Min[T NUMERIC](a, b T) T {
	if a < b {
		return a
	}
	return b
}

func If[T any](cond bool, a, b T) T {
	if cond {
		return a
	}
	return b
}

func Coalesce[T any](vals ...T) T {
	for _, val := range vals {
		if !IsZeroValue(val) {
			return val
		}
	}
	var v T
	return v
}

func IndexOf[T comparable](vals []T, val T) int {
	for i, v := range vals {
		if v == val {
			return i
		}
	}
	return -1
}

func Append[T comparable](vals []T, val T) []T {
	if IndexOf(vals, val) != -1 {
		return vals
	}
	return append(vals, val)
}

func Compare[T ORDERED](a, b T) int {
	if a == b {
		return 0
	}
	if a < b {
		return -1
	}
	return 1
}

func Must[T any](val T, err error) T {
	if err != nil {
		panic(err)
	}
	return val
}

// IsNil check if a value is nil
func IsNil(v interface{}) bool {
	if v == nil {
		return true
	}
	val := reflect.ValueOf(v)
	switch val.Kind() {
	case reflect.Chan, reflect.Func, reflect.Map, reflect.Pointer, reflect.UnsafePointer, reflect.Interface, reflect.Slice:
		return val.IsNil()
	}
	return false
}

// IsZeroVal check if any type is its zero value
func IsZeroVal(x interface{}) bool {
	return x == nil || reflect.DeepEqual(x, reflect.Zero(reflect.TypeOf(x)).Interface())
}

// ValueByRef dereference a pointer to a value
func ValueByRef[T any](val *T) (res T) {
	if val == nil {
		return res
	}
	return *val
}
