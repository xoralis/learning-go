package main

import (
	"fmt"
	"math/rand"
	"os"
	"sync"
	"time"
)

// once 用于并发情况下确保某个方法（操作）只会执行一次
/*
type Once struct {
    done atomic.Uint32
    m    Mutex
}
它的原理就是在执行前先加锁，然后更新done，执行完毕后解锁。
func (o *Once) Do(f func()) {
	if o.done.Load() == 0 {
		o.doSlow(f)
	}
}

func (o *Once) doSlow(f func()) {
	o.m.Lock()
	defer o.m.Unlock()
	if o.done.Load() == 0 {
		defer o.done.Store(1)
		f()
	}
}
*/
func main() {
	// ====== 新增：重定向 stdout 到文件（追加模式） ======
	logFile := "./once/my_output.log" // 你指定的文件名
	file, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "无法打开日志文件 %s: %v\n", logFile, err)
		return
	}
	defer file.Close()

	// 保存原来的 os.Stdout
	originalStdout := os.Stdout
	// 将标准输出重定向到文件
	os.Stdout = file
	// 程序退出前恢复 stdout（可选，但推荐）
	defer func() {
		os.Stdout = originalStdout
	}()

	for i := 0; i < 100; i++ {
		once()
	}
}

/*
一：
Go 调度器（尤其在单 P 情况下）倾向于 从 run queue 尾部取任务（LIFO：后进先出），以提高缓存局部性。
所以 id=9 最可能第一个被调度 → 它进入 once.Do → 获取内部锁 → 开始 sleep。
二：
在 sleep 期间，其他 goroutine 才陆续被调度
当 id=9 在 time.Sleep(100 * time.Microsecond) 时，Go 调度器会切换去运行其他 goroutine。
但此时它们执行到 once.Do 时发现：
Once 已被标记为“正在执行”（内部状态已变）；
它们会阻塞等待 id=9 执行完，不会执行函数体。
✅ 所以：只有第一个进入 once.Do 的 goroutine 会执行函数体，其他即使在 sleep 期间到达，也只是“排队等待结束”，不会执行。
*/
func once() {
	var wg sync.WaitGroup
	var once sync.Once
	for i := 0; i < 10; i++ {
		// 开启10个协程
		wg.Add(1)
		go func(i int) {
			time.Sleep(time.Duration(rand.Intn(10)) * time.Microsecond)
			defer wg.Done()
			fmt.Println("第", i, "个协程开启")
			// 该方法只会执行一次，但是具体哪个协程执行并不能确定
			once.Do(func() {
				// time.Sleep(100 * time.Microsecond) 这个睡眠没有用，因为进来 时候就会把once结构里面的标志位置位当前协程，这样，切换到其他协程进入once会由于不满足条件而直接退出
				fmt.Println("第", i, "个协程执行了操作")
			})
		}(i)
	}
	wg.Wait()
	fmt.Println("执行结束")
}
