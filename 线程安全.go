package main

// 多线程处理同一个数据时会出现操作冲突，也就是吃操作
// 线程锁就像排队进厕所，谁先抢到就算谁的，抢到就锁上，等运行完才解锁

import (
	"fmt"
	"sync"
)

var sum int
var wait sync.WaitGroup

// 定义一个锁
var lock sync.Mutex

func add() {
	for i := 0; i < 100000; i++ {
		// 加锁
		lock.Lock()
		sum++
		// 解锁
		lock.Unlock()
	}
	wait.Done()
}

func sub() {
	for i := 0; i < 100000; i++ {
		lock.Lock()
		sum--
		lock.Unlock()
	}
	wait.Done()
}

func main() {
	wait.Add(2)
	go add()
	go sub()
	wait.Wait()
	fmt.Println(sum)
}
