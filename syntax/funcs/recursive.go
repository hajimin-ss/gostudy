package main

func Recursive() {
	Recursive()
}

func A() {
	B()
}

func B() {
	A()
}
func C() {
	A()
}
