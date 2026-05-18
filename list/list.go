package main

import (
	"container/list"
	"fmt"
)

/*
type Element

	func (e *Element) Next() *Element
	func (e *Element) Prev() *Element

type List

	func New() *List
	func (l *List) Back() *Element
	func (l *List) Front() *Element
	func (l *List) Init() *List
	func (l *List) InsertAfter(v any, mark *Element) *Element
	func (l *List) InsertBefore(v any, mark *Element) *Element
	func (l *List) Len() int
	func (l *List) MoveAfter(e, mark *Element)
	func (l *List) MoveBefore(e, mark *Element)
	func (l *List) MoveToBack(e *Element)
	func (l *List) MoveToFront(e *Element)
	func (l *List) PushBack(v any) *Element
	func (l *List) PushBackList(other *List)
	func (l *List) PushFront(v any) *Element
	func (l *List) PushFrontList(other *List)
	func (l *List) Remove(e *Element) any
*/
func main() {
	l := list.New()

	// 插入元素
	e1 := l.PushBack("a")
	e2 := l.PushFront("b")
	l.InsertAfter("c", e1)
	l.InsertBefore("d", e2)

	fmt.Println("Len:", l.Len()) // 4

	// 遍历
	for e := l.Front(); e != nil; e = e.Next() {
		fmt.Print(e.Value, " ")
	}
	fmt.Println()

	// 删除
	l.Remove(e1)

	// 移动
	l.MoveToBack(e2)

	for e := l.Front(); e != nil; e = e.Next() {
		fmt.Print(e.Value, " ")
	}
}
