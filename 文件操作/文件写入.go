package main

import (
	"fmt"
	"os"
)

func main() {
	// 1.
	// f, err := os.OpenFile("文件操作\\w.txt", os.O_CREATE|os.O_RDONLY, 0777)
	// // 文件操作语法跟python差不多
	// if err != nil {
	// 	panic(err)
	// }
	// defer f.Close()
	// f.Write([]byte("你好！"))

	// 2.
	err1 := os.WriteFile("w1.txt", []byte("我是txg"), 0666)
	fmt.Println(err1)

	// 还有文件复制，目录操作等
}
