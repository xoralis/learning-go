package main

import (
	"errors"
	"fmt"
)

/*
异常处理的问题
1. panic抛出错误并停止查询
2. recover()可以捕获异常让程序继续运行，必须配合defer一起使用并且 defer一定要在可能引发panic的语句之前定义
*/
func main() {

	funcA()
	//funcB() // 会报错并停止程序
	funcBrecover() // 捕获异常并让程序继续运行
	funcC()
	fmt.Println("-----------------------------------")
	fn3()
}
func funcA() {
	fmt.Println("funcA")
}
func funcB() {
	panic("panic inB")
}
func funcBrecover() {
	defer func() {
		err := recover()
		//如果程序出出现了panic错误,可以通过recover恢复过来，做一些错误处理手段，如给管理员发邮件，记录错误日志等行为
		if err != nil {
			fmt.Println("recover inB")
		}
	}()
	panic("panic inB")
}
func funcC() {
	fmt.Println("func C")
}

func readFile(fileName string) error {
	if fileName == "main.go" {
		return nil
	}
	return errors.New("读取文件错误")
}
func fn3() {
	defer func() {
		err := recover()
		if err != nil {
			fmt.Println("抛出异常给管理员发送邮件")
		}
	}()
	var err = readFile("notmain.go")
	if err != nil {
		panic(err)
	}
	fmt.Println("继续执行")
}
