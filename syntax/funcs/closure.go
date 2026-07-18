package main

func Closure(name string) func() string {
	return func() string {
		return "hello" + "   " + name
	}
}

// 闭包就是：
//
// > **函数加上它所引用的外部变量。**
//
// 即使外层函数已经执行结束，闭包仍然可以继续访问和修改这些变量。
//
// 例如计数器：
func newCounter() func() int {
	count := 0

	return func() int {
		count++
		return count
	}
}

//```
//
//`newCounter()` 执行结束后，局部变量 `count` 按普通理解应该消失。但返回的匿名函数引用了 `count`，因此 Go 会让它继续存活。
//
//这里的闭包由两部分组成：
//
//```text
//匿名函数 + 被捕获的 count 变量
//```
