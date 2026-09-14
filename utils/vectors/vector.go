package vectors

import "C"
import (
	"runtime"
	"unsafe"
)

// Vector is a representation of ImVector from Dear ImGui.
type Vector[T any] struct {
	Size     int
	Capacity int
	Data     *T
	pinner   *runtime.Pinner
	toSlice  func(int) []T
}

func NewVectorFromC[T any, CINT ~int32](size, capacity CINT, data *T) Vector[T] {
	return Vector[T]{Size: int(size), Capacity: int(capacity), Data: data, pinner: &runtime.Pinner{}}
}

// NewVectorFromCWithConverter creates a Vector whose C elements need to be
// converted to their Go representation. convert receives a pointer to one C
// element and must return the corresponding Go value.
func NewVectorFromCWithConverter[T any, CINT ~int32](
	size, capacity CINT,
	data unsafe.Pointer,
	elementSize uintptr,
	convert func(unsafe.Pointer) *T,
) Vector[T] {
	first := new(T)
	if data != nil {
		first = convert(data)
	}

	vector := Vector[T]{
		Size:     int(size),
		Capacity: int(capacity),
		Data:     first,
		pinner:   &runtime.Pinner{},
	}

	vector.toSlice = func(size int) []T {
		if size > 0 && data == nil {
			panic("vectors: cannot slice a non-empty Vector with nil data")
		}
		if size > 1 && elementSize == 0 {
			panic("vectors: cannot slice a Vector whose C element size is unknown")
		}

		result := make([]T, size)
		for i := range result {
			result[i] = *convert(unsafe.Add(data, uintptr(i)*elementSize))
		}
		return result
	}

	return vector
}

func (v *Vector[T]) Pinner() *runtime.Pinner {
	return v.pinner
}

// Slice converts a Vector to a slice []T.
func (v Vector[T]) Slice() []T {
	if v.toSlice != nil {
		return v.toSlice(v.Size)
	}

	// v.Data points to the first element of a slice []T of size v.Size.
	return unsafe.Slice(v.Data, v.Size)
}
