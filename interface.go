package main

// import (
// 	"fmt"
// )

// // 声明接口Player ，这个接口的函数Play()下面的结构体都能用，只要在函数声明时写个Play()
// type Player interface {
// 	Play()
// }

// type Basketball struct {
// 	color string
// }

// type Football struct {
// 	color string
// }

// // 这个函数传入的参数是结构体Basketball， 但是要实现Play()方法
// func (this *Basketball) Play() {
// 	fmt.Printf("playing %s basket...\n", this.color)
// }

// func (this *Football) Play() {
// 	fmt.Printf("playing %s football...\n", this.color)
// }

// // 也可以写一个接受接口的函数，函数里调用接口的方法
// func Ply(this Player) {
// 	this.Play()
// }

// func main() {
// 	// 使用时先定义一个类对象
// 	var p Player
// 	p = &Football{"white"}
// 	p.Play()

// 	var p2 Player
// 	p2 = &Basketball{"Orange"}
// 	p2.Play()
// 	fmt.Println(p2)

// 	// 再创建一个对象，把这个对象（p3）放进去，让这个结构体对象（p3）实现函数（Ply）里的方法
// 	p3 := Basketball{"Black"}
// 	Ply(&p3)
// }
