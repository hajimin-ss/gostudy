package main

import "fmt"

func Array() {

	arr := [3]int{1, 2, 3}
	fmt.Println("arr:", arr, "len:", len(arr), "cap:", cap(arr))

	arr1 := [3]int{5, 6}
	fmt.Println("arr1:", arr1, "len:", len(arr1), "cap:", cap(arr1))
	//数组不支持append
	//数组语法【cap】type{}
}
