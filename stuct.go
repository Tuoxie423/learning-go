package main

// import "fmt"

// // 结构体和接口声明时前面得有 type 关键字
// // 结构体：声明用 struct 关键字，跟C/C++一样
// type Book struct {
// 	title string
// 	auth  string
// }

// // 结构体传参是值传递，想修改实参要传指针
// func changeBook(t *Book) {
// 	t.auth = "li4"
// }

// func main() {
// 	var b Book
// 	b.title = "Golang"
// 	b.auth = "zhang3"

// 	fmt.Printf("b = %v\n", b)

// 	changeBook(&b)

// 	fmt.Printf("after change b = %v", b)
// }
