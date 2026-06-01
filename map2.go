package main

// import (
// 	"fmt"
// )

// // map是引用传递，实参会变
// func changeMap(m map[string]string) {
// 	m["England"] = "London"
// }

// func main() {
// 	// map是引用传递，实参会变
// 	citymap := make(map[string]string)

// 	citymap["China"] = "Beijing"
// 	citymap["Japan"] = "Tokyo"
// 	citymap["USA"] = "Newyork"

// 	for k, v := range citymap {
// 		fmt.Println(k, v)
// 	}

// 	// 删除：delete关键字
// 	delete(citymap, "China")

// 	// 修改：跟python一样
// 	citymap["USA"] = "DC"

// 	fmt.Println("===================")
// 	for k, v := range citymap {
// 		fmt.Println(k, v)
// 	}

// 	// map是引用传递，实参会变
// 	changeMap(citymap)
// 	fmt.Println("==========changeMap=========")
// 	for k, v := range citymap {
// 		fmt.Println(k, v)
// 	}

// }
