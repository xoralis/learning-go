package main

import (
	"fmt"
	"sync"
)

func main() {
	/*
		当 main 函数返回时，整个程序立即退出，不管其他 goroutine 是否还在运行
		故需要WaitGroup
	*/
	var wg sync.WaitGroup
	chan1 := make(chan int, 1)
	chan2 := make(chan int, 1)
	chan3 := make(chan int, 1)
	chan1 <- 1
	/* 第一种
	wg.Add(3)
	go func() {
		loopPrint123(chan1, chan2, 2)
		wg.Done()
	}()
	go func() {
		loopPrint123(chan2, chan3, 3)
		wg.Done()
	}()
	go func() {
		loopPrint123(chan3, chan1, 1)
		wg.Done()
	}()
	*/
	// 第二种，用select
	wg.Add(1)
	go func() {
		loopPrint123select(chan1, chan2, chan3)
		wg.Done()
	}()
	wg.Wait()

}
func loopPrint123(cur chan int, next chan int, nextnumber int) {
	for i := 0; i < 3; i++ {
		fmt.Println("打印", <-cur)
		next <- nextnumber
	}
}
func loopPrint123select(c1 chan int, c2 chan int, c3 chan int) {
	for i := 0; i < 9; i++ {
		select {
		case <-c1:
			fmt.Println("打印 1")
			c2 <- 2
		case <-c2:
			fmt.Println("打印 2")
			c3 <- 3
		case <-c3:
			fmt.Println("打印 3")
			c1 <- 1
		}
	}
	// 最后一轮把 1 放进chan1了，把这个 1 清理掉
	<-c1
}
