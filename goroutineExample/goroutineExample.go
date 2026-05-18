package main

import (
	"fmt"
	"runtime"
	"strconv"
	"sync"
	"time"
)

var wg sync.WaitGroup
var wg1 sync.WaitGroup
var ch = make(chan int, 10)
var mutex sync.Mutex

/* 协程和管道 */
func main() {

	// z主线程执行完毕就会停止程序，此时协程未执行完毕会被强行终止
	// sync.WaitGroup 可以实现主线程等待协程执行完毕
	// 开启一个协程，将其放入WaitGroup组中
	wg.Add(1)
	go test()
	for i := 0; i < 10; i++ {
		fmt.Println("main执行第" + strconv.Itoa(i) + "次")
		//time.Sleep(time.Second)
	}
	// 等待WaitGroup组中的线程执行完毕再继续往下执行
	wg.Wait()
	fmt.Println("WaitGroup组任务执行完毕...")
	// 获取本机cpu核心数量
	cpuNum := runtime.NumCPU()
	fmt.Println("cpuNum:", cpuNum)

	// 设置并发时使用的核心数
	//runtime.GOMAXPROCS(cpuNum - 1)

	fmt.Println("------管道------")
	wg1.Add(2)
	go write()
	go read()
	wg1.Wait()
	fmt.Println("write、 read任务执行完毕...")

	// 声明 只写 管道
	var ch1 chan<- int
	// 必须初始化，未初始化的通道值为 nil ，向 nil 通道发送或接收数据都会导致永久阻塞
	ch1 = make(chan int, 10)
	ch1 <- 10

	// 声明 只读 管道
	var ch2 <-chan int
	// 必须初始化，未初始化的通道值为 nil ，向 nil 通道发送或接收数据都会导致永久阻塞
	ch2 = make(chan int, 10)
	go func(c <-chan int) { fmt.Println(<-c) }(ch2)

	fmt.Println("------select选择channel------")
	wg2 := sync.WaitGroup{}
	ch5 := make(chan int, 5)
	ch6 := make(chan string, 5)

	wg2.Add(1)
	go func(c1 chan int, c2 chan string) {
		defer wg2.Done()
		for {
			// select 语句会随机选择一个case执行,只会执行一次，故要在外层加个循环
			// select会一直等待，直到某个case的通信操作完成时，就会执行case分支对应的语句
			select {
			case v := <-c1:
				fmt.Println("从c1中获取值：", v)
			case v := <-c2:
				fmt.Println("从c2中获取值：", v)
			default:
				fmt.Println("没有可用的管道")
				time.Sleep(time.Second)
				return
			}
		}

	}(ch5, ch6)

	for i := 0; i < 5; i++ {
		ch5 <- i + 88
	}
	for i := 0; i < 5; i++ {
		ch6 <- fmt.Sprintf("hello - %d\n", i+66)
	}
	wg2.Wait()

}
func test() {
	for i := 0; i < 10; i++ {
		fmt.Println("test执行第" + strconv.Itoa(i) + "次")
		//time.Sleep(time.Second)
	}
	// WaitGroup组中协程执行完毕，调用Done()方法使得等待执行完毕的数量-1
	wg.Done()
}
func write() {
	for i := 0; i < 5; i++ {
		ch <- i + 9
		fmt.Println("write执行第" + strconv.Itoa(i) + "次")
		time.Sleep(time.Millisecond * 50)

	}
	wg1.Done()
	// 读写不在同一个线程，如果不关，没有值时则会阻塞，读写在同一个线程，如果不关，没有值会报错死锁
	//close(ch)
}
func read() {
	for i := 0; i < 5; i++ {
		fmt.Println("read执行第" + strconv.Itoa(i) + "次")
		fmt.Printf("read读到值：%v\n", <-ch)
	}
	wg1.Done()
}
