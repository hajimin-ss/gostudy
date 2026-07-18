package main

import "unicode/utf8"

func String() {
	println("Hello World")
	println("hello")
	//he said : "ni hao" goland会自动转义
	println("he said : \"ni hao\"")
	println("hello" + "go")
	println(len("hello"))
	println(len("你好"))                    //6
	println(utf8.RuneCountInString("你好")) // 2
}
