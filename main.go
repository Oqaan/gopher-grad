package main

import (
	"fmt"
)

// Value is a single number in the computation graph.
type Value struct {
	data float64
}

// NewValue creates a Value holding data.
func NewValue(data float64) *Value {
	return &Value{data: data}
}

// String makes fmt.Println print a Value nicely (like __repr__ in Python).
func (v *Value) String() string {
	return fmt.Sprintf("Value(data=%v)", v.data)
}

// Add returns a new Value with v.data + other.data.
func (v *Value) Add(other *Value) *Value {
	out := NewValue(v.data + other.data)
	return out
}

// Mul returns a new Value with v.data * other.data.
func (v *Value) Mul(other *Value) *Value {
	out := NewValue(v.data * other.data)
	return out
}

func main() {
	a := NewValue(2.0)
	b := NewValue(-3.0)
	c := NewValue(10.0)
	d := a.Mul(b).Add(c)
	fmt.Println(d)
}
