package jap

import (
	"fmt"
	"errors"
)

var ErrEmptyJap = errors.New("stack is empty")

type Jap[T any] struct {
	items []T
}

func New[T any]() *Jap[T] {
	return &Jap[T] {
		items: make([]T, 0),
	}
}


// Push は要素をスタックの先頭（スライスの末尾）に追加します。
func (s *Jap[T]) Push(v T) {
	s.items = append(s.items, v)
}

// Pop はスタックの先頭要素を取り出して返します。
func (s *Jap[T]) Pop() (T, error) {
	var zero T
	if len(s.items) == 0 {
		return zero, ErrEmptyJap
	}
	idx := len(s.items) - 1
	val := s.items[idx]

	// ポインタ型や参照を含む型の場合、参照を断ってGCの対象にできるようにする
	s.items[idx] = zero
	s.items = s.items[:idx]
	return val, nil
}

func (s *Jap[T]) PopInt() (int, error) {
	result, err := s.Pop()
	if err != nil {
		return 0, err
	}
	v, ok := any(result).(int)
	if !ok {
		return 0, fmt.Errorf("cannot convert %T to int", result)
	}
	return v, nil
}
// Peek は要素を削除せずに先頭要素を返します。
func (s *Jap[T]) Peek() (T, error) {
	var zero T
	if len(s.items) == 0 {
		return zero, ErrEmptyJap
	}
	return s.items[len(s.items)-1], nil
}

func (s *Jap[T]) IsEmpty() bool {
	return len(s.items) == 0
}

func (s *Jap[T]) Len() int {
	return len(s.items)
}
