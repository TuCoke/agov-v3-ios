// Code generated from Android ARM64 Go export data. DO NOT EDIT.
package vectors

import pkg0 "runtime"

func NewVectorFromC[T any, CINT ~int32](size CINT, capacity CINT, data *T) Vector[T] {
	panic("Android SDK")
}

type Vector[T any] struct {
	Size     int ""
	Capacity int ""
	Data     *T  ""
}

func (*Vector[T]) Pinner() *pkg0.Pinner { panic("Android SDK") }
func (Vector[T]) Slice() []T            { panic("Android SDK") }
