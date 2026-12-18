package main

import (
	"fmt"
)

// Value is a single number in the computation graph.
// prev holds the Values it was computed from (empty for inputs).
// op is the operation that produced it (e.g. "+", "*"), empty for inputs.
type Value struct {
	data float64
	prev []*Value
	op   string
}

// NewValue creates a Value holding data.
// children are the Values it was computed from, if any.
func NewValue(data float64, children ...*Value) *Value {
	return &Value{data: data, prev: children}
}

// String makes fmt.Println print a Value nicely (like __repr__ in Python).
func (v *Value) String() string {
	return fmt.Sprintf("Value(data=%v)", v.data)
}

// Add returns a new Value with v.data + other.data.
func (v *Value) Add(other *Value) *Value {
	out := NewValue(v.data+other.data, v, other)
	out.op = "+"
	return out
}

// Mul returns a new Value with v.data * other.data.
func (v *Value) Mul(other *Value) *Value {
	out := NewValue(v.data*other.data, v, other)
	out.op = "*"
	return out
}

func main() {
	a := NewValue(2.0)
	b := NewValue(-3.0)
	c := NewValue(10.0)
	d := a.Mul(b).Add(c)
	fmt.Println(d)
	fmt.Println(d.prev)
	fmt.Println(d.op)
	fmt.Println(d.prev[0].op)
}
