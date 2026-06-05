package main

// import (
// 	"fmt"
// )

// func main() {

// 	c := make(chan int)
// 	// 管道初 c 始化

// 	go func() {
// 		for i := 0; i < 5; i++ {
// 			c <- i
// 		}

// 		close(c)
// 	}()
// 	// 在定义完的函数后面加上一个括号可以直接运行，而不需要再下面额外调用

// 	// for {
// 	// 	if data, ok := <-c; ok {
// 	// 		fmt.Println(data)
// 	// 	} else {
// 	// 		break
// 	// 	}
// 	// }
// 	// 或者用range函数也可以，golang的range函数数读两个数据，像python的enumerate

// 	for data := range c {
// 		fmt.Println(data)
// 	}

// 	fmt.Println("Main Finished...")
// }
