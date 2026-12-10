//go:build ignore

// Data structures: linked list, stack, and queue.
package main

import (
	"fmt"
)

type Node struct {
	Value int
	Next  *Node
}

type Stack[T any] []T

func (s *Stack[T]) Push(v T) { *s = append(*s, v) }
func (s *Stack[T]) Pop() (v T, ok bool) {
	if len(*s) == 0 {
		return v, false
	}
	v = (*s)[len(*s)-1]
	*s = (*s)[:len(*s)-1]
	return v, true
}

func main() {
	var head *Node
	for i := 1; i <= 3; i++ {
		head = &Node{i, head}
	}
	for n := head; n != nil; n = n.Next {
		fmt.Print(n.Value, " ")
	}
	fmt.Println()

	var s Stack[string]
	s.Push("a")
	fmt.Println(s.Pop())
	fmt.Println(s.Pop())

	queue := []int{1, 2, 3}
	first := queue[0]
	queue = queue[1:]
	fmt.Println(first, queue)
}
