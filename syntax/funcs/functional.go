package main

func Functional4() {
	println("hello functional 4")
}

func UseFunctional4() {
	myfun := Functional4
	myfun()
	s := abc()
	println(s)
}

var abc = func() string {
	return "abc"
}

func functional6() {
	//定义一个没有名字的方法，赋值给fn
	fn := func() string {
		return "fn"
	}
	fn()
}

func functional7() {
	//匿名函数立刻调用
	fn := func() string {
		return "fn"
	}()
	println(fn)
}

// 返回一个没有参数的返回string的匿名函数
func functional() func() string {
	return func() string {
		return "fn"
	}
}
