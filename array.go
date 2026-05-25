package main

// import (
// 	"fmt"
// )

// func printArr(a [5]int) {
// 	for index, value := range a {
// 		fmt.Println("printArr", index, value)
// 	}
// }

// func main() {
// 	var arr [10]int
// 	myArr := [5]int{1, 2, 3, 4, 5}

// 	for i := 0; i < len(arr); i++ {
// 		fmt.Println(arr[i])
// 	}

// 	// range方法，跟python的enumerate遍历一样
// 	for index, value := range myArr {
// 		fmt.Printf("%d %d\n", index, value)
// 	}
// 	fmt.Println("===================================")

// 	printArr(myArr)
// 	// 传参必须小于函数规定参数
// 	// 长度为10的列表不能传到接受长度为5的函数里，不然会报错

// 	// 注意：golang的数组传参是 值传递 也就是实参不变
// }
