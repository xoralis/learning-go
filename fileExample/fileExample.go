package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

func main() {
	fmt.Println("------------------普通文件操作------------------")
	// 只读方式打开文件func Open(name string) (*File, error)
	f, err := os.Open("./main.go") // 以项目为当前目录
	defer f.Close()
	if err != nil {
		panic(err)
		return
	}
	// 读取文件func (f *File) Read(b []byte) (n int, err error)
	b := make([]byte, 1024)
	content := []byte{}
	for {
		len, err := f.Read(b)
		if err == io.EOF {
			break
		}
		if err != nil {
			panic(err)
			return
		}
		// 注意append的用法：func append(slice []Type, elems ...Type) []Type，
		// 故要b[:]...，"..."是用来解引用的，即把b[:]的元素一个个拿出来传进去
		content = append(content, b[:len]...)
	}
	fmt.Println("内容:", string(content))

	/*---------------写------------------*/
	// os.OpenFile()函数能够以指定模式打开文件，从而实现文件写入相关功能 func OpenFile(name string, flag int, permFileMode) (*File, error)
	fr, err := os.OpenFile("./test1", os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		panic(err)
		return
	}
	fr.Write([]byte("写入字节---你好呀 golang\n"))
	fr.WriteString("写入字符---你好呀 golang") // 直接写入字符

	fr.Close()

	fmt.Println("------------------bufio------------------")
	// bufio是在file的基础上封装了一层API，支持更多的功能
	f1, err := os.Open("./main.go")
	defer f1.Close()
	reader := bufio.NewReader(f1)
	for {
		line, err := reader.ReadString('\n')
		//line, _, err := reader.ReadLine()
		if err == io.EOF {
			break
		}
		if err != nil {
			panic(err)
			return
		}
		fmt.Println(line)
		//fmt.Println(string(line))
	}

	/*---------------写------------------*/
	fr1, err := os.OpenFile("./test2", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0644)
	defer fr1.Close()
	if err != nil {
		panic(err)
		return
	}
	writer1 := bufio.NewWriter(fr1)
	// 写到缓存
	writer1.Write([]byte("bufio写入字节---你好呀 golang\n"))
	writer1.WriteString("bufio写入字符---你好呀 golang")
	// 刷到磁盘中去
	writer1.Flush()

	fmt.Println("------------------ioutil------------------")
	// io/ioutil包的ReadFile方法能够读取完整的文件，只需要将文件名作为参数传入
	content1, err := os.ReadFile("./main.go")
	//content1, err := ioutil.ReadFile("./main.go") // 弃用了
	if err != nil {
		panic(err)
		return
	}
	fmt.Println("内容:", string(content1))

	/*---------------写------------------*/
	str := "ioutil直接写入---你好呀 golang"
	err = os.WriteFile("./test3", []byte(str), 0644)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("------------------创建文件目录------------------")
	// 创建一个目录(只能创建目录，不能创建文件)
	err = os.Mkdir("./test4", 0644)
	if err != nil {
		fmt.Println(err)
		return
	}
	// 创建多级目录(只能创建目录，不能创建文件)
	err = os.MkdirAll("./test5/test6", 0644)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("------------------删除目录或者文件------------------")
	// 只能删除一个目录或者文件，如果是多级目录会报错
	err = os.Remove("./test4")
	if err != nil {
		fmt.Println(err)
		return
	}
	// 删除多个目录或者文件
	err = os.RemoveAll("./test5")
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("------------------文件重命名------------------")
	// 重命名或者移到，同一目录下重命名，不同目录下移到
	err = os.Rename("./test1", "D:/test1")
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("------------------复制文件------------------")
	/*
		自己手动实现：创建目标文件，打开源文件，读取源文件，写入目标文件，关闭文件
	*/

}
