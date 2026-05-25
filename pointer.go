package main

// import (
// 	"fmt"
// )

// func main() {
// 	var a = 10
// 	var b = 20

// 	fmt.Println("Before swapping: a =", a, "b =", b)

// 	swap(&a, &b)

// 	fmt.Println("After swapping: a =", a, "b =", b)

// 	// 二级指针
// 	c := 30
// 	var p *int = &c
// 	fmt.Println(p)
// 	// p 是一个一级指针，指向c
// 	var pp **int = &p
// 	// pp 是个二级指针，指向指针P
// 	fmt.Println(&p)
// 	fmt.Println(pp)
// }

// func swap(x *int, y *int) {
// 	temp := *x
// 	// temp 存储 x 的内存地址中的值
// 	*x = *y
// 	// 将内存地址 y 中的值赋值给内存地址 x 中的值
// 	*y = temp
// 	// 最后将temp的值赋值给内存地址 y 中的值
// 	// 这种写法内存地址没有变动，但是里边的值有变动
// }
