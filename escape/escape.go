package escape

import "fmt"

// 逃逸分析的操作：go build -gcflags="-m -l" escape.go
// -m：打印逃逸分析和内联决策
// -l：禁止内联（避免干扰分析）

// 注意：Go 的逃逸分析输出有时会说 “x escapes to heap”，有时说 “moved to heap: x”，这两者含义略有不同：
// moved to heap: x：变量 x 本身的存储位置从栈移到了堆。
// x escapes to heap：x 的值或地址被传递到可能超出当前作用域的地方，可能导致堆分配（不一定是变量本身移动）。
func main() {

	// fmt.Println的函数签名：func Println(a ...interface{}) (n int, err error)
	// interface{} 在 Go 内部是一个包含 类型信息 和 值指针 的结构体（即 (type, value)，其中 value 是一个指针）
	// 当传入 z（类型为 int）时，Go 会：
	// 创建一个 interface{}；把 z 的值复制到堆上（或直接引用）；interface{} 中的 value 字段指向该内存。
	// z 是 值被用于 interface{}，导致其“逃逸”语义成立，但 z 本身可能并未“移动”，只是它的值被复制到堆上供 interface{} 使用。
	z := 2
	fmt.Println(z)

	f := adder()
	f(2)
}

// 闭包，由于x被外部匿名函数持有了，故x逃逸出了adder的范围，会被移到到堆上
func adder() func(int) int {
	var x int
	return func(y int) int {
		x += y
		return x
	}
}
