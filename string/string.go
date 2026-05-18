package main

import "fmt"

func main() {
	// 字符串转字节数组
	str := "go go go, 出发了"
	bts := []byte(str)
	fmt.Println(bts)

	// 字节数组转字符串
	bts1 := []byte{'g', 'o', 'g', 'o', 'g', 'o'}
	str1 := string(bts1)
	fmt.Println(str1)

	by := make([]byte, 512)
	by = append(by, 'a')
	fmt.Print(string(by))
	fmt.Println("好")
}
