package main

// import (
// 	"fmt"
// )

// func main() {
// 	// slice声明方式
// 	// 1.
// 	slice1 := []int{1, 2, 3, 4}
// 	fmt.Printf("slice1 = %v", slice1)
// 	fmt.Println()

// 	// 2.
// 	var slice2 []int
// 	slice2 = make([]int, 3)
// 	fmt.Println("=========== slice 2 ==========")
// 	fmt.Printf("slice2 = %v", slice2)
// 	fmt.Println()

// 	// 3.
// 	var slice3 []int = make([]int, 4)
// 	fmt.Println("=========== slice 3 ==========")
// 	fmt.Printf("slice3 = %v", slice3)
// 	fmt.Println()

// 	// 4.
// 	slice4 := make([]int, 5)
// 	fmt.Println("=========== slice 4 ==========")
// 	fmt.Printf("slice4 = %v", slice4)
// 	fmt.Println()

// 	// 5. 判断
// 	var slice5 []int
// 	// 这么定义是不会给切片分配内存的，也就是一个空切片，不能赋值
// 	if slice5 == nil {
// 		fmt.Println("是一个空切片")
// 	} else {
// 		fmt.Println("不是一个空切片")
// 	}
// 	// 写判断的时候大括号必须与 if else 同行，不然会报语法错误
// }
