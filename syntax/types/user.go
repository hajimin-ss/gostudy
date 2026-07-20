package main

import "fmt"

func NewUser() {
	//go语言没有构造器，初始化方法
	u := User{}
	fmt.Println(u)
	fmt.Printf("%v \n", u)
	fmt.Printf("%+v \n", u)
	//取地址有两种方法
	up1 := &User{}
	fmt.Printf("up1 %v \n", up1)
	up2 := new(User)
	fmt.Println(up2)
	fmt.Printf("up2 %v \n", up2)
	fmt.Printf("up2.Name %+v \n", up2.Name)

	u4 := User{Name: "xx", Age: 18}
	fmt.Printf("u4 %v \n", u4)

	u4.Name = "ab"
	fmt.Printf("u4 %v \n", u4)

	up3 := (*User)(nil)
	fmt.Printf("up3 %v \n", up3)

	var up4 *User
	fmt.Printf("up4 %v \n", up4)
	//空指针异常
	//up4.Age = 1
	//fmt.Printf("up4 %v \n", up4)
}

type User struct {
	Name string
	Age  int
}

// 方法都是值传递，如果是指针调用这个方法相当于（（*）p）.ChangeName
func (u User) ChangeName(name string) {
	//复制一份
	fmt.Printf("func (u User) ChangeName +u的地址: %p \n", &u)
	u.Name = name
}

// 如果是结构体调用，相当于（&Struct）
func (u *User) ChangeAge(age int) {
	fmt.Printf("func (u *User) ChangeAge+u的地址 %p \n ", u)
	u.Age = age
}
func ChangeUser() {
	u1 := User{Name: "xx", Age: 18}
	fmt.Printf("u的地址 %p \n ", &u1)
	u1.ChangeName("xx")
	u1.ChangeAge(20)
	fmt.Printf("u1 %v \n", u1)
	u2 := &User{Name: "xxx", Age: 20}
	fmt.Printf("u2 %v  %p \n", u2, u2)
	u2.ChangeName("xx")
	u2.ChangeAge(30)
	fmt.Printf("u2 %v %p \n", u2, u2)
}
