package main

import "fmt"

/*
defer语句会将其后面跟随的语句进行延迟处理。在defer归属的函数即将返回时，
将延迟处理的语句按defer定义的逆序进行执行，也就是说，先被defer的语句最后被执行，
最后被defer的语句，最先被执行。

由于defer 语句延迟调用的特性，所以defer语句能非常方便的处理资源释放问题。比如：资源清理、文件关闭、解锁及记录时间等。

在Go语言的函数中return语句在底层并不是原子操作，它分为给  返回值赋值  和  RET指令  两步。
而defer语句执行的时机就在返回值赋值操作后，RET指令执行前。
*/
func main() {

	fmt.Println(f1())
	fmt.Println(f2())
	fmt.Println(f3())
	fmt.Println(f4())
	fmt.Println("-------------------------------------")
	defer fmt.Println(f1())
	defer fmt.Println(f2())
	defer fmt.Println(f3())
	defer fmt.Println(f4())

	fmt.Println("------------------defer语句的赋值时机是立即赋值-------------------")

	// defer注册要延迟执行的函数时该函数所有的参数都需要立即确定其值

	x := 10
	fmt.Println("x =", x)             // 输出: x = 10
	defer fmt.Println("defer中x =", x) // x立即求值为10，只是defer语句的执行是放在 返回值赋值后ret指令执行前
	x = 20
	fmt.Println("x =", x) // 输出: x = 20

	/*
			参数立即求值：每个defer语句定义时，所有参数立即确定
			函数立即执行：defer语句中的函数调用立即执行（如calc("A", m, n)）
			注册延迟执行：只有defer后面的函数调用被注册为延迟执行
			逆序执行：defer按后进先出顺序执行
		故以下部分输出顺序为：
			A...
			B...
			BB...
			AA...
	*/
	m := 1
	n := 2
	defer calc("AA", m, calc("A", m, n)) // 每个defer语句定义时，所有参数立即确定，故会直接计算内部calc得出defer语句的参数值
	m = 10
	defer calc("BB", m, calc("B", m, n)) // 每个defer语句定义时，所有参数立即确定，故会直接计算内部calc得出defer语句的参数值
	n = 20

}
func f1() (int, string) {
	fmt.Println("f1开始执行...")
	x := 5
	defer func() {
		x++
		fmt.Println("f1开始执行defer语句...")
	}()
	// 返回值赋值为5，再执行defer，此时x=6，由于没有设置返回变量，故返回值就是5
	return x, "f1开始执行ret指令..."
}
func f2() (x int, s string) {
	fmt.Println("f2开始执行...")

	defer func() {
		x++
		fmt.Println("f2开始执行defer语句...")
	}()
	// 函数返回值x赋值为5，再执行defer，此时x=6，由于有返回变量x，故返回值就是x的值
	return 5, "f2开始执行ret指令..."
}
func f3() (y int, s string) {
	fmt.Println("f3开始执行...")

	x := 5
	defer func() {
		x++
		fmt.Println("f3开始执行defer语句...")
	}()
	// 函数返回值y赋值为x的值5，再执行defer，此时x=6，由于有返回变量y，故返回值就是y的值
	return x, "f3开始执行ret指令..."
}
func f4() (x int, s string) {
	fmt.Println("f4开始执行...")

	defer func(x int) { // 这是一个带参数的匿名函数
		x++ // 这里修改的是参数x的副本，不影响命名返回值x
		fmt.Println("f4开始执行defer语句...")
	}(x) // 关键：这里的 x 立即求值，值为 0(0，因为x还未被赋值)
	return 5, "f4开始执行ret指令..."
}

func calc(index string, a, b int) int {
	ret := a + b
	fmt.Println(index, a, b, ret)
	return ret
}
