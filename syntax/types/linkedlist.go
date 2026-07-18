package main

type LinkedList struct {
	head *node
	tail *node
}

// 方法接收器

func (l *LinkedList) Add(idx int, val any) error {
	//TODO implement me
	panic("implement me")
}

func (l *LinkedList) Append(val any) error {
	//TODO implement me
	panic("implement me")
}

func (l *LinkedList) Delete(idx int) error {
	//TODO implement me
	panic("implement me")
}

func (l *LinkedList) toSlices() (any, error) {
	//TODO implement me
	panic("implement me")
}

type node struct {
	prev *node
	next *node
}

// 衍生类型
type Integer int

func UseInt() {
	i1 := 10
	i2 := Integer(i1)
	var i3 Integer = 11
	println(i1, i2, i3)

}
