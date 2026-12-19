package main

import (
	"fmt"
	"os"
	"strings"
)

// Value is a single number in the computation graph.
// prev holds the Values it was computed from (empty for inputs).
// op is the operation that produced it (e.g. "+", "*"), empty for inputs.
// label is a name for the Value, used when drawing the graph.
// grad is how much L changes when this Value is bumped up (dL/dValue).
type Value struct {
	data  float64
	prev  []*Value
	op    string
	label string
	grad  float64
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

// trace returns root and every Value it was computed from.
func trace(root *Value) []*Value {
	visited := map[*Value]bool{}
	var nodes []*Value

	var build func(v *Value)
	build = func(v *Value) {
		if visited[v] {
			return
		}
		visited[v] = true
		nodes = append(nodes, v)
		for _, child := range v.prev {
			build(child)
		}
	}
	build(root)
	return nodes
}

// drawDot returns the graph behind root as Graphviz DOT text.
func drawDot(root *Value) string {
	var sb strings.Builder
	sb.WriteString("digraph G {\n")
	sb.WriteString("    rankdir=LR;\n")

	for _, n := range trace(root) {
		id := fmt.Sprintf("%p", n)

		// box for n
		fmt.Fprintf(&sb, `    "%s" [shape=record, label="{ %s | data %.4f | grad %.4f }"];`+"\n",
			id, n.label, n.data, n.grad)

		// op node and edge from op to n (only for computed Values)
		if n.op != "" {
			fmt.Fprintf(&sb, `    "%s" [label="%s"];`+"\n",
				id+"_op", n.op)
			fmt.Fprintf(&sb, `    "%s" -> "%s";`+"\n",
				id+"_op", id)
		}
		// edges from each child to n's op node
		for _, child := range n.prev {
			childID := fmt.Sprintf("%p", child)
			fmt.Fprintf(&sb, `    "%s" -> "%s";`+"\n",
				childID, id+"_op")
		}
	}

	sb.WriteString("}\n")
	return sb.String()
}

func main() {
	a := NewValue(2.0)
	a.label = "a"
	b := NewValue(-3.0)
	b.label = "b"
	c := NewValue(10.0)
	c.label = "c"
	e := a.Mul(b)
	e.label = "e"
	d := e.Add(c)
	d.label = "d"
	f := NewValue(-2.0)
	f.label = "f"
	L := d.Mul(f)
	L.label = "L"
	fmt.Println(L)
	fmt.Println(L.label, L.op, L.prev)
	fmt.Println(a.grad, L.grad)
	for _, n := range trace(L) {
		fmt.Print(n.label, " ")
	}
	fmt.Println()
	err := os.WriteFile("graph.dot", []byte(drawDot(L)), 0644)
	if err != nil {
		fmt.Println(err)
	}
}
