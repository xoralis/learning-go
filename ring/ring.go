package main

import (
	"container/ring"
	"fmt"
)

/*
	type Ring struct {
		Value any // for use by client; untouched by this library
		// contains filtered or unexported fields
	}

type Ring

	func New(n int) *Ring
	func (r *Ring) Do(f func(any))
	func (r *Ring) Len() int
	func (r *Ring) Link(s *Ring) *Ring
	func (r *Ring) Move(n int) *Ring
	func (r *Ring) Next() *Ring
	func (r *Ring) Prev() *Ring
	func (r *Ring) Unlink(n int) *Ring
*/
func main() {
	// Create two rings, r and s, of size 2
	r := ring.New(2)
	s := ring.New(2)

	// Get the length of the ring
	lr := r.Len()
	ls := s.Len()

	// Initialize r with 0s
	// 1-->2
	for i := 0; i < lr; i++ {
		r.Value = i + 1
		r = r.Next()
	}

	// Initialize s with 1s
	// -1-->0
	for j := 0; j < ls; j++ {
		s.Value = j - 1
		s = s.Next()
	}

	// Link ring r and ring s
	// (r)1-->|(s)-1-->0|-->(rs)2
	rs := r.Link(s) // rs指向插入后 s 中最后一个元素的下一个元素。
	// Iterate through the combined ring and print its contents
	rs.Do(func(p any) {
		fmt.Println(p.(int))
	})
	fmt.Println("r.Link(s)后的返回值指向的位置：", rs.Value)
	fmt.Println("r.Link(s)后的返回值指向的第三个位置：", rs.Next().Next().Value)
	// p指向0
	p := r.Next().Next()
	fmt.Println("p指向的元素：", p.Value)
	// r和p是开区间
	rsp := r.Link(p)
	fmt.Println("连接同一个环后f返回的起点元素为删除的中间元素的第一个：", rsp.Value)
	rs.Do(func(p any) {
		fmt.Println(p.(int))
	})
}
