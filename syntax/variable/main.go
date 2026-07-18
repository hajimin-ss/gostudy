package variable

// 包变量基本不需要用
// 首字符大小写：大写包外可访问
// 默认类型推断，整数int类型，浮点数float64
var Global = "全局变量"
var internal = "包内私有变量"

func main() {
	var a int = 100
	println(a)

	var b = 100
	println(b)

	var c uint = 111
	println(c)

	d := 1
	println(d)
}
