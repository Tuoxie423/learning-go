package main

// import "fmt"

// // 定义1. func 函数名(参数1  参数1类型, 参数2 参数2类型) 返回值类型 {}
// func f(a int, b string) int {
// 	fmt.Println("a = ", a)
// 	fmt.Println("b = ", b)
// 	c := 200
// 	return c
// }

// // 定义2. func 函数名(参数1  参数1类型, 参数2 参数2类型) (返回值1类型, 返回值2类型) {
// //  return 返回值1, 返回值2 }
// // 多个返回值，但都是匿名，就是没有变量名
// func f_2(a int, b string) (int, int) {
// 	fmt.Println("a = ", a)
// 	fmt.Println("b = ", b)
// 	c := 200
// 	d := 300
// 	return c, d
// }

// // 定义3. func 函数名(参数1  参数1类型, 参数2 参数2类型) (返回值1 返回值1类型, 返回值2 返回值2类型) {}

// // func f_3(a int, b string) (ret1 int, ret2 int) {
// // 	ret1 = 10000
// // 	ret2 = 20000
// // 	return // 返回的是ret1, ret2
// // }
// // 返回值不是匿名，有形参名称

// // 调用函数
// func main() {
// 	fmt.Println("=========== fool 1 ==========")
// 	r1 := f(10, "Hello")
// 	fmt.Println("r1 = ", r1)

// 	fmt.Println("=========== fool 2 ========")
// 	r2, r3 := f_2(20, "golang")
// 	fmt.Println("r2 = ", r2, " r3 = ", r3)
// }
