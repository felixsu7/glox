package main

type Stack[T any] struct {
	Items []T
}

func NewStack[T any]() Stack[T] {
	return Stack[T]{
		Items: make([]T, 0),
	}
}

func (s *Stack[T]) Push(item T) {
	s.Items = append(s.Items, item)
}

func (s *Stack[T]) Pop() T {
	if s.IsEmpty() {
		return getZero[T]()
	}

	top := len(s.Items) - 1
	item := s.Items[top]

	if top == -1 {
		s.Items = []T{}
	} else {
		s.Items = s.Items[:top]
	}

	return item
}

func (s *Stack[T]) Peek() T {
	if s.IsEmpty() {
		return getZero[T]()
	}

	return s.Items[len(s.Items)-1]
}

func (s *Stack[T]) IsEmpty() bool {
	return len(s.Items) == 0
}
