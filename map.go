package main

// import (
// 	"fmt"
// )

// func main() {
// 	// map 就是一个哈希表

// 	// 前面的string是key的类型，后面的string是value的类型
// 	// 第一种声明
// 	var mymap1 map[string]string
// 	// 声明以后必须用make分配空间
// 	if mymap1 == nil {
// 		fmt.Println("mymap1 是个空项目")
// 	}
// 	mymap1 = make(map[string]string)
// 	mymap1["1"] = "python"
// 	mymap1["2"] = "java"
// 	mymap1["3"] = "Cpp"

// 	fmt.Println(mymap1)

// 	// 第二种声明
// 	mymap2 := make(map[int]string)
// 	mymap2[1] = "python"
// 	mymap2[2] = "java"

// 	fmt.Println("==========================")
// 	fmt.Println(mymap2)

// 	// 第三种
// 	mymap3 := map[string]string{
// 		"one": "python",
// 		"two": "java",
// 	}
// 	fmt.Println("==================================")
// 	fmt.Println(mymap3)
// }
