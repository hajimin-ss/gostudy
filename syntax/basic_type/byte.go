package main

import (
	"fmt"
)

func Byte() {
	var a byte = 'a'
	println(a) //97
	println(fmt.Sprintf("%c", a))
	var str string = "i want to be a "
	bs := []byte(str)
	println(bs)
}
