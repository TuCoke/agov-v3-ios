// Package console writes messages to the script's standard output.
package console

import "fmt"

type Console struct{}

func New() *Console { return &Console{} }

func (c *Console) Println(values ...any) { fmt.Println(values...) }
