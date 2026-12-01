// Package console writes messages to the script's standard output.
package console

type Console struct{}

func New() *Console { var r0 *Console; return r0 }

func (c *Console) Println(values ...any) {}
