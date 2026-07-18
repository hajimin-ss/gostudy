package main

// 不定参数指的是最后一个参数，可以传多个任意值
// 不定参数可以当切片使用
func YourName(name string, aliases ...string) {

}

func CallYourName() {
	YourName("xx")
	YourName("xxxx", "xxx")
	YourName("xxxx", "xxx", "feixx")
	aliases := []string{"ss", "bb", "ccc"}
	YourName("xxxx", aliases...)

}
