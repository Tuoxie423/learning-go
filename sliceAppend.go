package main

// import "fmt"

// func main() {
// 	// make 切片 slice的时候可以传两个数，一个是len长度，一个是cap容量
// 	slice := make([]int, 3, 5)
// 	fmt.Printf("len = %d, cap = %d, slice = %v\n", len(slice), cap(slice), slice)

// 	slice = append(slice, 2)
// 	fmt.Printf("len = %d, cap = %d, slice = %v\n", len(slice), cap(slice), slice)

// 	slice = append(slice, 3)
// 	fmt.Printf("len = %d, cap = %d, slice = %v\n", len(slice), cap(slice), slice)

// 	slice = append(slice, 3)
// 	fmt.Printf("len = %d, cap = %d, slice = %v\n", len(slice), cap(slice), slice)
// 	// cap 会自动增值，slice会自动扩容

// 	slice[0] = 100
// 	fmt.Println(slice)

// }
