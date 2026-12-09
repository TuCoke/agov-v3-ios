package vectors

import (
	runtime "runtime"
)

type Vector[T any] struct {
	Size     int
	Capacity int
	Data     *T
}

func NewVectorFromC[T any, CINT ~int32](size, capacity CINT, data *T) (r0 Vector[T]) { return }

func (v *Vector[T]) Pinner() (r0 *runtime.Pinner) { return }

func (v Vector[T]) Slice() (r0 []T) { return }
