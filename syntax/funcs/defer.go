package main

func Defer() {
	defer func() {
		println("defer1")
	}()

	defer println("defer2")
}
