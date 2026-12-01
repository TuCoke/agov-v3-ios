package vectors

import (
	"runtime"
)

// Vector is a representation of ImVector from Dear ImGui.
type Vector[T any] struct {
	Size     int
	Capacity int
	Data     *T
	pinner   *runtime.Pinner
}

func NewVectorFromC[T any, CINT ~int32](size, capacity CINT, data *T) Vector[T] {
	var r0 Vector[T]
	return r0
}

func (v *Vector[T]) Pinner() *runtime.Pinner { var r0 *runtime.Pinner; return r0 }

// Slice converts a Vector to a slice []T.
func (v Vector[T]) Slice() []T { var r0 []T; return r0 }

// We consider v.Data a pointer to 1st element of a slice []T
// of size v.Size and capacity v.Capacity
