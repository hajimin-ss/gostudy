package main

import "fmt"

func Map() {
	m1 := map[string]int{"a": 1, "b": 2}
	m1["c"] = 3
	m1["a"] = 3
	//预估容量为12，不传容量为16
	m := make(map[int]string, 12)
	value, ok := m[1]
	if ok {
		fmt.Println(value)
	} else {
		fmt.Println("not ok")
	}
	delete(m1, "b")

	//map遍历是随机的
	//comparable：go编译，运行时候能够判断元素是否相等
	//switch 的值必须可比较，map里的key也必须可比较
	//基本类型和string都是可比较的
}
