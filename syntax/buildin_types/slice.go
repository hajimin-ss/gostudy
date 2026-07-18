package main

import "fmt"

func Slice() {

	s1 := []int{1, 2, 3}
	//fmt.Println("arr:", s1, "len:", len(s1), "cap:", cap(s1))?
	fmt.Println("s1:", s1, "len:", len(s1), "cap:", cap(s1))
	s2 := []int{5, 6}
	//fmt.Println("arr1:", s2, "len:", len(arr1), "cap:", cap(arr1))
	fmt.Println("s2:", s2, "len:", len(s2), "cap:", cap(s2))
	//数组不支持append
	//数组语法【cap】type{}
	s1 = append(s1, 10)
	//make([]int ,len ,cap)
	fmt.Println("s1:追加了10:", s1, "len:", len(s1), "cap:", cap(s1))
	s3 := make([]int, 3, 10)
	//fmt.Println("arr2:", arr2, "len:", len(arr2), "cap:", cap(arr2)
	fmt.Println("s3:", s3, "len:", len(s3), "cap:", cap(s3))
	s4 := make([]int, 4)
	fmt.Println("s4:", s4, "len:", len(s4), "cap:", cap(s4))

}

func SubSlice() {
	s1 := []int{2, 4, 6, 8, 10}
	// 左闭右开，3不包括
	s2 := s1[1:3]
	fmt.Printf("s2: %v, len=%d, cap=%d \n", s2, len(s2), cap(s2))

	// 容量就是 start 开始往后，包括原本 s1 的底层数组的元素个数
	s3 := s1[2:]
	fmt.Printf("s3: %v, len=%d, cap=%d \n", s3, len(s3), cap(s3))
	s4 := s1[:3]
	fmt.Printf("s4: %v, len=%d, cap=%d \n", s4, len(s4), cap(s4))
}

func printSlice(name string, s []int) {
	fmt.Printf("%-2s = %-15v len=%d cap=%d\n",
		name, s, len(s), cap(s))
}

func ShareSlice() {
	s1 := []int{1, 2, 3, 4}
	s2 := s1[2:3]

	fmt.Println("1. 创建子切片")
	printSlice("s1", s1)
	printSlice("s2", s2)
	fmt.Printf("是否共享元素：%v\n\n", &s1[2] == &s2[0])

	fmt.Println("2. 修改子切片元素")
	s2[0] = 100
	printSlice("s1", s1)
	printSlice("s2", s2)

	fmt.Println("\n3. append 未超过 cap，不会分配新底层数组")
	s2 = append(s2, 10)
	printSlice("s1", s1)
	printSlice("s2", s2)
	fmt.Printf("是否仍然共享：%v\n", &s1[2] == &s2[0])

	fmt.Println("\n4. append 超过 cap，分配新底层数组")
	s2 = append(s2, 20)
	printSlice("s1", s1)
	printSlice("s2", s2)
	fmt.Printf("是否仍然共享：%v\n", &s1[2] == &s2[0])

	fmt.Println("\n5. 扩容后修改 s2，不再影响 s1")
	s2[0] = 200
	printSlice("s1", s1)
	printSlice("s2", s2)
}
