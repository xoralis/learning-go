package main

/*
	go get *** 下载第三方包，并通过gomod进行管理
例如	go get github.com/shopspring/decimal
*/
import (
	"encoding/json"
	"fmt"
	"github.com/shopspring/decimal"
	"math"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"
)

var wg sync.WaitGroup

func main() {
	fmt.Println("--------------------------------0、第三方依赖的使用---------------------------------")
	// go get github.com/shopspring/decimal
	fmt.Println(decimal.New(2, 16))            // 2后面16个0
	fmt.Println(decimal.NewFromFloat(2.01859)) // decimal运算，避免精度丢失

	fmt.Println("--------------------------------1、变量和常量定义---------------------------------")
	// 自动推导变量类型
	var username = "zhangsan"

	// 显示声明变量类型
	var username1 string = "lisi"
	fmt.Println(username, username1)

	// 多变量隐式赋值同时定义
	var username2, username3, age, flag = "wangwu", "zhaoliu", 18, true
	fmt.Println(username2, username3, age, flag)

	// 多变量不赋值声明,也可以赋值
	var (
		username4, username5 string
		birthday             int
		flag1                = false
	)
	username4 = "xiaoming"
	username5 = "xiaohong"
	birthday = 1990
	fmt.Println(username4, username5, birthday, flag1)

	// 变量区分大小写
	var name string = "小写name"
	var Name string = "大写Name"
	fmt.Println(name, Name)

	// 局部变量另一种声明方式，只能局部，不能全局
	username6 := "rex"
	fmt.Println(username6)

	// 匿名变量，占位作用，用于忽略某个变量,不会分配内存 ---->  "_"
	_, username7 := getInfo()
	fmt.Println(username7)

	// 常量声明，值不可变
	const (
		username8 string = "常量声明，为固定值，不可变。"
		num1             = 10
		num2             = 20
		pi               = math.Pi
	)
	fmt.Println(username8, num1, num2, pi)

	// unsafe.Sizeof()返回变量所占字节数
	var num3 int64
	num3 = 123
	fmt.Printf("值:%v   类型%T \n", num3, num3)
	fmt.Println(unsafe.Sizeof(num3))

	// 不同进制
	var num4 int = 0b10                                                            // 0b二进制
	var num5 int = 0o10                                                            // 0o八进制 (0开头也表示八进制，避免混淆，最好不要用)
	var num6 int = 0x10                                                            // 0x十六进制
	fmt.Println(num4, num5, num6)                                                  // 十进制下的值
	fmt.Printf("num4占位符:%b  num5占位符:%o  num6占位符:%x \n", num4, num5, num6) // 二进制、八进制、十六进制下的值

	// 科学计数法
	var num7 float64 = 1.2345e3
	fmt.Println(num7)

	fmt.Println("--------------------------------2、字符串---------------------------------")

	// go中字符串为基本类型，字符串底层是一个byte数组，按utf-8进行编码，注意使用转义字符
	fmt.Println("str := \"c:\\Code\\demo\\go.exe\"")
	// 多行字符串，反引号间 换行将被作为字符串中的换行，但是所有的转义字符均无效，文本将会原样输出。
	s1 := `开始
		第一行
		第二行
		换行视为字符串中的换行
		\n转义字符无效，原样输出
		`
	fmt.Println(s1)

	// 字符串的一些操作
	s2 := "hello-world-hi-golang"
	s3 := "今天-天气-真好"
	s4 := s2 + s3                             // 字符串拼接
	var s2Len = len(s2)                       // 求字符串长度
	var s2Split = strings.Split(s2, "-")      // 返回分割后的字符串数组
	var f = strings.Contains(s2, "world")     // 判断字符串中是否包含某个子串
	prefix := strings.HasPrefix(s2, "hel")    // 判断字符串是否以某个子串开头
	suffix := strings.HasSuffix(s2, "golang") // 判断字符串是否以某个子串结尾
	idx := strings.Index(s2, "world")         // 返回子串在字符串中首次出现的位置
	idxlast := strings.LastIndex(s2, "world") // 返回子串在字符串中最后一次出现的位置

	var s2join = strings.Join(s2Split, "*") // 将字符串数组拼接成字符串 hello*world*hi*golang

	fmt.Println(s2Split, s2Len, s4, f, prefix, suffix, idx, idxlast, s2join)

	// 单个字符
	var c1 = 'a'
	c2 := '2'
	c3 := '中'
	fmt.Println(c1, c2, c3)                               // 直接输出字符的时候输出的是这个字符对应的码值
	fmt.Printf("c1为：%c, c2为：%c, c3为：%c\n", c1, c2, c3) // 要输出这个字符，需要格式化输出,%c表示相应Unicode码点所表示的字符

	/*
		 Go 语言的字符有以下两种：
		1. uint8 类型，或者叫 byte 型，代表了ASCII码的一个字符。
		2. rune 类型，代表一个 UTF-8字符。
			** 当需要处理中文、日文或者其他复合字符时，则需要用到rune类型。rune类型实际是一个int32。
			** Go 使用了特殊的 rune 类型来处理 Unicode，让基于 Unicode 的文本处理更为方便，也可
			以使用 byte 型进行默认字符串处理，性能和扩展性都有照顾。
		3. rune和byte就是类型别名，他们的底层定义如下：
			type byte = uint8
			type rune = int32
	*/
	s := "hello 张三"
	// 按字节遍历
	for i := 0; i < len(s); i++ { //byte
		fmt.Printf("%v(%c) ", s[i], s[i])
		// 输出： 104(h) 101(e) 108(l) 108(l) 111(o) 32( ) 229(å) 188(¼) 160( ) 228(ä) 184(¸) 137()
	}
	// 因为UTF8编码下一个中文汉字由3个字节组成，所以我们不能简单的按照字节去遍历一个
	// 包含中文的字符串，否则就会出现上面输出中的结果。
	fmt.Println()
	// 按字符遍历
	for _, r := range s { //rune
		fmt.Printf("%v(%c) ", r, r)
		// 输出： 104(h) 101(e) 108(l) 108(l) 111(o) 32( ) 24352(张) 19977(三)
	}
	fmt.Println()

	c4 := "营"
	c5 := '营'
	fmt.Printf("C4 的类型%T--C5 的类型%T \n", c4, c5) //C4 的类型 string--C5 的类型 int32

	/*
		要修改字符串，需要先将其转换成[]rune或[]byte，完成后再转换为string。
		无论哪种转换，都会重新分配内存，并复制字节数组。
	*/
	s5 := "big"
	// 强制类型转换
	byteS5 := []byte(s5) // 将字符串转换成[]byte数组，按字节处理，中文每个字符占多个字节
	byteS5[0] = 'p'
	fmt.Println(string(byteS5)) // 将[]byte转换成字符串
	s6 := "白萝卜"
	runeS6 := []rune(s6) // 将字符串转换成[]rune数组，按字符处理，每个字符（包括中文）占一个元素
	runeS6[0] = '红'
	fmt.Println(string(runeS6)) // 将[]rune转换成字符串

	fmt.Println("--------------------------------3、类型转换---------------------------------")

	// 类型转换，go中没有隐式类型转换，数值类型和布尔类型之间不能直接相互转换
	var t1 int = 10
	var t2 float64 = 1145.14
	// 1. 使用fmt.Sprintf()
	st1 := fmt.Sprintf("%d", t1)
	st2 := fmt.Sprintf("%f", t2)
	fmt.Printf("st1类型 = %T, st1值为 = %v \n", st1, st1)
	fmt.Printf("st2类型 = %T, st2值为 = %v \n", st2, st2)

	// 2. 使用strconv.Itoa()
	st3 := strconv.Itoa(t1)
	st4 := strconv.FormatFloat(t2, 'f', 2, 64)
	fmt.Printf("st3类型 = %T, st3值为 = %v \n", st3, st3)
	fmt.Printf("st4类型 = %T, st4值为 = %v \n", st4, st4)

	var t3 int64 = 66
	st5 := strconv.FormatInt(t3, 16) // 进制转换，第二个参数为进制
	fmt.Printf("st5类型 = %T, st5值为 = %v \n", st5, st5)

	// 3. 字符串转数值
	s7 := "686"
	v1, _ := strconv.ParseInt(s7, 10, 64)
	fmt.Printf("v1类型 = %T, v1值为 = %v \n", v1, v1)

	fmt.Println("--------------------------------4、运算符和流程控制语句---------------------------------")
	// ++和--只能独立使用，也没有前++和前--
	// & | ^ 分别表示逻辑与、逻辑或、异或

	// if条件判断特殊写法
	if score := 56; score >= 90 { // 这里score是局部作用域，if结束后就不能使用了
		fmt.Println("A")
	} else if score > 75 {
		fmt.Println("B")
	} else {
		fmt.Println("C")
	}
	score := 6 // 如果上述if中的score能使用，那么此处会报错，没报错，说明的确是上述所说的那样
	fmt.Println(score)

	// go中没有while循环，只能用for来代替

	/*
		 Go语言中可以使用for range遍历数组、切片、字符串、map及通道（channel）。通过for
		 range遍历的返回值有以下规律：
		1.数组、切片、字符串返回索引和值。
		2. map返回键和值。
		3.通道（channel）只返回通道内的值。
	*/
	example := "abc上海" // 底层utf-8编码，一个中文字占3个字节
	for index, val := range example {
		fmt.Printf("index=%d, val=%c \n", index, val)
	}
	for _, val := range example {
		fmt.Printf("val=%c \n", val)
	}

	// 在多重循环中，可以用标号label标出想break的循环
lable2:
	for i := 0; i < 2; i++ {
		for j := 0; j < 10; j++ {
			if j == 2 {
				break lable2
			}
			fmt.Println("i j的值", i, "-", j)
		}
	}
	fmt.Println()
	// 在continue语句后添加标签时，表示开始标签对应的循环
here:
	for i := 0; i < 2; i++ {
		for j := 0; j < 4; j++ {
			if j == 2 {
				continue here
			}
			fmt.Println("i j的值", i, "-", j)
		}
	}
	// goto 快速跳到指定位置
	var n int = 30
	fmt.Println("ok1")
	if n > 20 {
		goto label1
	}
	fmt.Println("ok2")
	fmt.Println("ok3")
	fmt.Println("ok4")
label1:
	fmt.Println("ok5")
	fmt.Println("ok6")
	fmt.Println("ok7")

	fmt.Println("--------------------------------5、数组---------------------------------")
	// 数组是值类型，赋值和传参会复制整个数组。因此改变副本的值，不会改变本身的值。
	// 长度也是数组类型的一部分

	var arr1 [5]int                    // 默认初始化
	var arr2 = [3]int{0, 1, 2}         // 赋值初始化
	var arr3 = [3]int{1, 2}            // 指定长度，赋值数量不够长度，自动默认值填充
	var arr4 = [...]int{1, 2, 3, 4, 5} // 编译器自动推断长度
	arr5 := [5]int{1: 11, 3: 33}       // 指定索引处初始化，索引从0开始
	fmt.Println(arr1, arr2, arr3, arr4, arr5)

	// 二维数组初始化注意点
	a := [3][2]string{
		{"北京", "上海"},
		{"广州", "深圳"},
		{"成都", "重庆"}, // 这里必须叫逗号','，不加的话就必须把后括号放在这里即'}}'
	}
	fmt.Println(a)       //[[北京 上海] [广州 深圳] [成都 重庆]]
	fmt.Println(a[2][1]) //支持索引取值:重庆
	// 二维数组遍历,多维数组只有第一层可以使用...来让编译器推导数组长度
	for _, v1 := range a {
		for _, v2 := range v1 {
			fmt.Printf("%s\t", v2)
		}
		fmt.Println()
	}
	for i := 0; i < len(a); i++ {
		for j := 0; j < len(a[i]); j++ {
			fmt.Printf("%s\t", a[i][j])
		}
		fmt.Println()
	}

	arr6 := [5]int{1, 2, 3, 4, 5}
	arr7 := [...]int{11, 22, 33}
	arr8 := [3]int{9, 8, 7}
	// ... 将切片展开，相当于传递 1, 2, 3, 4, 5 这5个参数，arr7[:]将数组转为切片
	fmt.Println(sum1(arr6[:]...), sum2(arr7[:]), sum3(arr8))

	fmt.Println("--------------------------------6、切片---------------------------------")
	/* 切片有三个重要属性：
	长度(len)：切片中元素的个数
	容量(cap)：从切片的第一个元素开始，到其底层数组末尾的元素个数
	指向底层数组的指针：切片是对底层数组的引用
	*/
	// 当只声明切片而不初始化时，Go会自动将其设置为该类型的零值，对于切片类型来说，零值就是 nil。

	var bnil []string        //声明一个字符串切片，未初始化，即未分配内存空间，写入时会报错assignment to entry in nil slice
	fmt.Println(bnil == nil) //true 只是声明了，但是还未初始化
	fmt.Printf("bnil: pointer=%p, len=%d, cap=%d, isNil=%t\n",
		bnil, len(bnil), cap(bnil), bnil == nil)
	var b = []int{}       //声明一个整型切片并初始化，分配了内存空间
	fmt.Println(b == nil) //false
	fmt.Printf("b: pointer=%p, len=%d, cap=%d, isNil=%t\n",
		b, len(b), cap(b), b == nil)
	// fmt.Println( bnil == b) 切片类型不支持两个切片进行比较，只允许和nil进行比较

	// 切片的重新切片操作 b[start:end] 需要满足0 <= start <= end <= cap(b)  而不是 0 <= start <= end <= len(b)
	a1 := [...]string{"北京", "上海", "广州", "深圳", "成都", "重庆"}
	fmt.Printf("a1:%v type:%T len:%d cap:%d a1[1]地址:%x\n", a1, a1, len(a1), cap(a1), &a1[1])
	a2 := a1[1:3]
	fmt.Printf("a2:%v type:%T len:%d cap:%d a2[1]地址:%x\n", a2, a2, len(a2), cap(a2), &a2[1])
	a3 := a2[1:5] // 从切片在底层数组中的起始位置开始，到该数组末尾的元素个数。所以a2的容量为从上海到数组末尾重庆个数，故此处不会报错
	fmt.Printf("a3:%v type:%T len:%d cap:%d a3[1]地址:%x\n", a3, a3, len(a3), cap(a3), &a3[1])

	original := []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9"}
	newslice := original[2:5]
	// ：从切片在底层数组中的起始位置开始，到该数组末尾的元素个数。
	fmt.Printf("original:%v type:%T len:%d cap:%d original[2]地址:%x\n", original, original, len(original), cap(original), &original[2])
	fmt.Printf("newslice:%v type:%T len:%d cap:%d newslice[0]地址:%x\n", newslice, newslice, len(newslice), cap(newslice), &newslice[0])

	// 使用make方法创建切片
	slicemake := make([]int, 2, 10)
	fmt.Println(slicemake)      //[0 0]
	fmt.Println(len(slicemake)) //2
	fmt.Println(cap(slicemake)) //10

	slicemake = append(slicemake, 1, 2, 3)
	fmt.Println(slicemake)

	a4 := []string{"a", "c", "b"}
	// 升序
	sort.Strings(a4)
	fmt.Println(a4)
	// 降序
	sort.Sort(sort.Reverse(sort.StringSlice(a4)))
	fmt.Println(a4)

	fmt.Println("--------------------------------7、Map---------------------------------")
	m1 := map[string]int{}
	var m2 map[string]int // 未初始化分配内存，写入时会报错assignment to entry in nil map
	fmt.Println(m1, m2)

	var sliceMap = make(map[string][]string, 3)
	fmt.Println(sliceMap)
	fmt.Println("after init")
	key := "中国"
	value, ok := sliceMap[key]
	if !ok {
		value = make([]string, 0, 2)
	}
	value = append(value, "北京", "上海")
	sliceMap[key] = value
	fmt.Println(sliceMap)

	fmt.Println("--------------------------------8、函数---------------------------------")

	ret1 := sum1()
	ret2 := sum1(10)
	ret3 := sum1(10, 20)
	ret4 := sum1(10, 20, 30)
	fmt.Println(ret1, ret2, ret3, ret4)

	/*函数类型----使用type关键字来定义一个函数类型*/
	// 语句定义了一个calculation类型，它是一种函数类型，这种函数接收两个int类型的参数并且返回一个int类型的返回值。
	// 简单来说，凡是满足这个条件的函数都是calculation类型的函数
	type calculation func(int, int) int
	var c calculation
	c = add
	fmt.Printf("type of c:%T, value of c:%d\n", c, c(5, 6)) // type of c:main.calculation, value of c:11
	d := sub
	fmt.Printf("type of d:%T, value of d:%d\n", d, d(6, 5)) // type of d:func(int, int) int, value of d:1

	/*函数作为参数*/
	result := calc(66, 88, add)
	fmt.Println(result)

	/*函数作为返回值*/
	compete := domath("+")
	result1 := compete(66, 88)
	fmt.Println(result1)

	/*匿名函数*/
	// 1. 用变量暂存
	lambda := func(x, y int) {
		fmt.Println("用变量暂存调用", x+y)
	}
	lambda(55, 66)

	// 2. 定义匿名函数后立即使用
	func(x, y int) {
		fmt.Println("立即调用", x+y)
	}(55, 66)

	/*闭包，局部变量可能逃逸进而分配到堆上*/
	// adder()执行结束后，由于返回的匿名函数中还持有adder()的局部变量x，故x逃逸出了adder(), 此时x会分配到堆上，直到没有引用x的函数调用结束，x才会被回收
	// 变量f是一个函数并且它引用了其外部作用域中的x变量，此时f就是一个闭包。在f的生命周期内，变量x也一直有效。
	f1 := adder() // x为int，默认初始化为0
	fmt.Println(f1(1))
	fmt.Println(f1(2))
	fmt.Println(f1(6))
	fmt.Println("新调用一个adder()")
	// 新建一个adder()，会在堆上重新分配一个x给f2
	f2 := adder()
	fmt.Println(f2(9))
	fmt.Println(f2(10))
	fmt.Println(f2(11))

	fmt.Println("--------------------------------9、时间函数---------------------------------")
	now := time.Now()
	year := now.Year()
	month := now.Month()
	day := now.Day()
	hour := now.Hour()
	minute := now.Minute()
	second := now.Second()
	weekday := now.Weekday()
	fmt.Println(now, "\n", year, month, day, hour, minute, second, weekday)
	// %：格式化占位符开始  0：填充字符（用0填充） 2：最小宽度为2位  d：十进制整数
	fmt.Printf("%d-%02d-%02d %02d:%02d:%02d\n", year, month, day, hour, minute, second)

	fmt.Println("--------时间格式化--------")
	/*时间格式化*/
	//格式化的模板为Go的出生时间 2006年 1月 2号 15(03)点 04分 05秒 Mon(Monday) Jan(January) 年月日必须固定为这个，其他随意
	fmt.Println(now.Format("今天是2006年1月15号, 时分秒是15点04分05秒 Monday,January")) // 自己定义格式化模板
	//24小时制
	fmt.Println(now.Format("2006-01-02 15:04:05"))
	//12小时制
	fmt.Println(now.Format("2006-01-02 03:04:05"))
	fmt.Println(now.Format("2006/01/02 15:04"))
	fmt.Println(now.Format("15:04 2006/01/02"))
	fmt.Println(now.Format("2006/01/02"))
	fmt.Println("--------时间戳--------")
	fmt.Println("时间戳：", time.Now().Unix())
	fmt.Println("时间戳转为日期：", time.Unix(time.Now().Unix(), 0))
	fmt.Println("--------日期字符串转标准日期对象--------")
	timeStr := "2025-08-23 21:24:00"
	timeStamp, _ := time.ParseInLocation("2006-01-02 15:04:05", timeStr, time.Local)
	fmt.Println("日期字符串转标准日期对象：", timeStamp, "\n时间戳", timeStamp.Unix())
	fmt.Println("--------时间间隔--------")
	duration_ns := time.Duration(15) // 默认ns
	fmt.Println("纳秒时间间隔：", duration_ns)
	// 当前时间上添加额外的时间
	fmt.Println("当前时间上添加额外的时间 ", (time.Now().AddDate(0, 0, 1)))

	fmt.Println("--------定时器--------")
	ticker := time.NewTicker(time.Millisecond * 50) //定义一个 1 秒间隔的定时器
	n1 := 0
	/*
		ticker.C的底层出处
		type Ticker struct {
			C          <-chan Time // The channel on which the ticks are delivered. 只读通道
			initTicker bool
		}
	*/
	for i := range ticker.C {
		fmt.Println(i) //每秒都会执行的任务
		n1++
		if n1 > 1 {
			ticker.Stop()
			break
		}
	}

	fmt.Println("--------------------------------10、指针和结构体---------------------------------")
	// Go语言中对于引用类型的变量，我们在使用的时候不仅要声明它，还要为它分配内存空间
	var pint *int   // 错误，没有分配内存空间
	pint = new(int) // 加个new进行初始化就没问题了
	*pint = 100
	fmt.Println(*pint) // 报空指针,加了pint = new(int)就不会报错了

	/*make函数分配内存*/
	/*
		make 也是用于内存分配的，区别于new，它只用于slice、map以及channel的内存创建，
		而且它返回的类型就是这三个类型本身，而不是他们的指针类型，因为这三种类型就是引用类型，
		所以就没有必要返回他们的指针了
	*/
	/*********************/
	//类型定义	非本地类型不能定义方法，也就是说我们不能给别的包的类型定义方法。
	// 比如不能func (i int) MyMethod() {}，但是可以先 type newInt int 再 func (i newInt) MyMethod() {}
	type newInt int
	//类型别名
	type myInt = int

	var typea newInt
	var typeb myInt
	fmt.Printf("type of typea:%T\n", typea) //type of a:main.newInt 自定义类型的底层就是一个新的类型
	fmt.Printf("type of typeb:%T\n", typeb) //type of b:int	别名的底层还是原类型

	/*
		结构体首字母可以大写也可以小写，大写表示这个结构体是公有的，在其他的包里面可以使用。小写表示这个结构体是私有的，只有这个包里面才能使用。
		只有当结构体实例化时，才会真正地分配内存
	*/
	type person struct {
		name string
		city string
		age  int
	}
	fmt.Println("------结构体实例化一： var(得到的是值对象)------")
	person01 := person{
		name: "张6", // 声明时不写字段，可以写一部分，也可以全写。但是要注意这里的 "," 号，如果右括号不在末尾而是在下一行，则一定不能省略逗号
	}
	fmt.Printf("person01.name=%v\n", person01.name)

	person02 := person{"老王", "北京", 66} // 声明时可以只写值，不写键，但是这是必须全部字段都写上值且顺序对应
	fmt.Printf("person02=%v\n", person02)

	var person1 person
	person1.name = "张三"
	person1.city = "上海"
	person1.age = 18
	fmt.Printf("person1=%v\n", person1)  // person1={张三 上海 18}
	fmt.Printf("person1=%#v\n", person1) // person1=main.person{name:"张三", city:"上海", age:18}

	fmt.Println("------结构体实例化二：new（得到的是结构体的地址）和 &(相当于进行了一次new实例化操作)------")
	// 使用&对结构体进行取地址操作相当于对该结构体类型进行了一次new实例化操作。
	person2 := new(person)
	// 底层是(*person2).name="张三"
	person2.name = "张三"
	person2.city = "上海"
	person2.age = 18
	fmt.Printf("person2=%T\n", person2)  // person2=*main.person
	fmt.Printf("person2=%#v\n", person2) // person2=&main.person{name:"张三", city:"上海", age:18}
	// 由于其底层是(*person2).city，故指针类型也可以直接使用这样来修改值
	(*person2).city = "广州"
	fmt.Printf("person2.city=%#v\n", person2.city)

	person3 := &person{}
	person3.name = "张三"
	person3.city = "上海"
	person3.age = 18
	fmt.Printf("person3=%T\n", person3)  // person3=*main.person
	fmt.Printf("person3=%#v\n", person3) // person3=&main.person{name:"张三", city:"上海", age:18}

	/*
		 1、值类型的接收者
			当方法作用于值类型接收者时，Go语言会在代码运行时将接收者的值复制一份。
			在值类型接收者的方法中可以获取接收者的成员值，但修改操作只是针对副本，无法修改接收者变量本身。

		 2、指针类型的接收者
			指针类型的接收者由一个结构体的指针组成，由于指针的特性，调用方法时修改接收者指针的任意成员变量，
			在方法结束后，修改都是有效的。这种方式就十分接近于其他语言中面向对象中的this或者self。
	*/
	pvalue := Person{
		name: "小王子",
		age:  25,
	}

	fmt.Println("------值类型的接收者------")
	pvalue.printInfo()
	fmt.Println("------指针类型的接收者------")
	pvalue.setInfo("张三", 20)
	pvalue.printInfo()
	fmt.Println("------结构体的匿名字段------")
	/*
		1. 结构体允许其成员字段在声明时没有字段名而只有类型，这种没有名字的字段就称为匿名字段。
		2. 匿名字段 默认采用 *类型名* 作为 字段名 ，结构体要求字段名称必须唯一，因此一个结构体中同种类型的匿名字段只能有一个。
		3. 当访问结构体成员时会先在结构体中查找该字段，找不到再去匿名结构体中查找。
	*/
	type objStruct struct {
		name string
		age  int
		int
	}
	objStruct1 := objStruct{"张三", 18, 99}
	fmt.Printf("匿名字段结构体objStruct1类型 %T, 匿名字段结构体objStruct1值 %v\n", objStruct1, objStruct1)

	fmt.Println("------结构体嵌套（同时也是实现继承的途径）------")
	userstruct := User{
		"赵六",
		"男",
		Address{"中国", "广州"},
	}
	/*
		%v vs %#v 的区别
			1. %v - 默认格式
				输出值的默认格式
				对于结构体，只显示字段值，不显示字段名和类型信息
				%v 输出：{赵六 男 {中国 广州}}
			2. %#v - Go语法格式
				输出值的Go语法表示形式
				对于结构体，显示完整的类型名和字段名及其对应的值
				输出格式可以被Go编译器直接识别
				%#v 输出：main.User{Name:"赵六", Gender:"男", Address:main.Address{Province:"中国", City:"广州"}}
	*/
	fmt.Printf("结构体嵌套userstruct类型 %T, 结构体嵌套userstruct值 %#v\n", userstruct, userstruct)

	fmt.Println("------结构体的继承------")

	d1 := &Dog{
		Age: 4,
		Animal: &Animal{ //注意嵌套的是结构体指针
			name: "阿奇",
		},
	}
	/*
		这是Go语言的一个重要特性：当结构体嵌套匿名字段时，外层结构体可以直接访问内层结构体的字段和方法，
		就像这些字段和方法是外层结构体自己的一样。这就是Go语言实现"继承"的方式

		d1.wang()执行过程：
			调用Dog结构体的wang方法
			在wang方法中，通过d.name访问name字段
			由于Dog结构体嵌套了Animal匿名字段，Go会自动提升字段访问
			d.name等价于d.Animal.name，所以访问的是Animal中的name字段"阿奇"
			输出："阿奇 会汪汪汪~"
		d1.run()执行过程：
			调用Animal结构体的run方法（通过嵌套继承获得）
			在run方法中，通过a.name访问name字段
			a是Animal的指针，直接访问其name字段"阿奇"
			输出："阿奇会运动！"

		注意：如果继承了多个结构体，那么访问字段时，会按照继承顺序从左到右进行查找，找到第一个有该字段的 struct，并访问该字段。
			 所以，如果继承的多个结构体定义了同一个字段，我们查找了要显示指定是哪个结构体的字段
		比如：a 按顺序继承了 b 和 c 结构体且他们有同一字段name，我们要访问 c 的name，那么要显示指定 a.c.name，不然就会访问到 a.name
	*/
	d1.wang()
	d1.run()
	/*
		这里将 Animal 和 Dog 指针类型换成值类型两者的区别
			1. 内存位置
				指针类型：Animal 结构体分配在堆上，Dog 结构体持有指向它的指针
				值类型：Animal 结构体作为 Dog 的一部分直接嵌入在栈上
			2. 内存使用效率
				指针类型：
					需要额外的指针间接访问
					可能产生额外的内存分配
					更适合大型结构体以避免复制开销
				值类型：
					直接访问，无需指针间接
					避免了堆分配，减少GC压力
					适合小型结构体
			3. 语义差异
				指针类型：
					允许多个结构体共享同一个 Animal 实例
					可以独立修改被引用的 Animal 实例
				值类型：
					每个 Dog 实例都拥有独立的 Animal 副本
					修改一个实例不会影响其他实例
			4. 方法接收者的影响
				指针类型接收者不会复制整个结构体，但是值类型会创建副本
				其中指针类型：
					调用 d1.wang() 时：
					d1 本身就是一个指针（*Dog 类型），方法接收者也是指针类型 *Dog
					不会发生结构体复制，直接将指针传递给方法，方法内部直接操作原始对
				值类型：
					调用 d1.wang() 时：
					d1 是 *Dog 类型，但方法需要 Dog 类型，Go 会解引用指针获取 Dog 值：(*d1)
					然后将这个 Dog 值复制给方法的接收者参数，这时才会发生复制
			5. 关键点
				值接收者：
					如果结构体中的方法是值接收者，那么实例化后的结构体值类型和结构体指针类型都可以赋 值给接口变量
				指针接收者：
					如果结构体中的方法是指针接收者，那么实例化后结构体指针类型都可以赋值给接口变量， 结构体值类型没法赋值给接口变量。

				指针变量 调用 指针接收者方法 → 不复制
				指针变量 调用 值接收者方法 → 复制
				值变量   调用 指针接收者方法 → 不复制（Go 会自动取地址）
				值变量   调用 值接收者方法 → 复制

	*/
	fmt.Println("--------------------------------11、序列化和反序列化---------------------------------")

	var objtojson = Student{
		ID:     1,
		Gender: "男",
		name:   "李四", // 私有变量，故不能被外部包encoding.json访问，序列化是就会忽略掉,首字母大写，外部包就可以访问了
		Sno:    "s0001",
	}
	fmt.Printf("%#v\n", objtojson)           // main.Student{ID:1, Gender:"男", name:"李四", Sno:"s0001"}
	var jsonstr, _ = json.Marshal(objtojson) // 序列化： 返回 []byte， 字节切片，可以修改

	// 在 Go 的 fmt 包中，%s 格式化动词对字节切片有特殊处理： 当应用于 []byte 时，它会将字节切片解释为 UTF-8 编码的文本
	// 直接输出jsonobj:  [123 34 73 68 34 58 49 44 34 71 101 110 100 101 114 34 58 34 231 154 179 34 44 34 83 110 111 34 58 34 115 48 48 48 49 34 125]
	fmt.Printf("序列化后： jsonstr类型是：%T  jsonstr值是：%v\n,  jsonstr使用百分号s后使得字节切片转为可读字符型%s\n", jsonstr, jsonstr, jsonstr)
	Str := string(jsonstr) // 将 []byte 转换为 string， 字符串，不可变
	fmt.Println(Str)       // {"ID":1,"Gender":"男","Sno":"s0001"}；少了name: "李四"，因为不能被访问到，故序列化时忽略掉了

	var jsontoobj Student
	err := json.Unmarshal(jsonstr, &jsontoobj)
	if err != nil {
		fmt.Println("json.Unmarshal failed:", err)
	}
	fmt.Printf("反序列化后： jsontoobj=%#v sontoobj.name=%v\n", jsontoobj, jsontoobj.name) // 反序列化

	fmt.Println("--------------------------------12、接口---------------------------------")
	//定义一个空接口x, x变量**可以接收任意类型**的数据
	var x interface{}
	stri1 := "你好golang"
	x = stri1
	fmt.Printf("type:%T value:%v\n", x, x)
	i := 100
	x = i
	fmt.Printf("type:%T value:%v\n", x, x)
	stri2 := true
	x = stri2
	fmt.Printf("type:%T value:%v\n", x, x)

	fmt.Println("------空接口的作用------")
	// 使用空接口实现可以接收任意类型的函数参数。
	// 使用空接口实现可以保存任意值的字典map。
	var studentInfo = make(map[string]interface{})
	studentInfo["name"] = "张三"   // value是string
	studentInfo["age"] = 18        // value是int
	studentInfo["married"] = false // value是bool
	fmt.Println(studentInfo)
	// 切片实现空接口,可以保存任意类型的数据
	var slice = []interface{}{"张三", 20, true, 32.2}
	fmt.Println(slice)

	fmt.Println("------接口断言------")
	/*
		一个接口的值（简称接口值）是由一个具体类型和具体类型的值两部分组成的。这两部分分别称为接口的动态类型和动态值。
		如果我们想要判断空接口中值的类型，那么这个时候就可以使用类型断言
	*/
	for _, v := range slice {
		/*
			v.(type) 是专门用于类型选择语句（type switch）中的语法，它会：
				在 switch 语句中使用
				自动检查接口值的实际类型
				根据匹配的类型执行相应的 case 分支\
				不能在普通代码中使用
		*/
		switch v.(type) {
		case string:
			fmt.Println("字符串：", v)
		case int:
			fmt.Println("整数：", v)
		case bool:
			fmt.Println("布尔：", v)
		case float64:
			fmt.Println("浮点数：", v)
		default:
			fmt.Println("未知类型")
		}
	}

	x = "gdut"
	// 单个类型断言
	str, ok := x.(string) // 第一个返回值是转换为断言类型后的值，第二个返回值是bool，判断断言是否成功
	if ok {
		fmt.Println("字符串：", str)
	}

	// 直接断言（如果类型不匹配会panic）
	judge := x.(string)
	fmt.Println("直接断言：", judge)
	fmt.Println("------接口的接收者对象------")

	var people = People{
		Name: "张三",
		Age:  20,
	}
	//people实现了AInterface和BInterface
	var p1 AInterface = people
	var p2 BInterface = &people

	fmt.Println(people)       // {张三 20}
	fmt.Println(p1.GetInfo()) // 姓名:张三年龄:20
	p2.SetInfo("李四", 30)
	fmt.Println(p1.GetInfo()) // 姓名:张三年龄:20	因为	var p1 AInterface = people传的是people的拷贝，如果var p1 AInterface = &people则姓名:李四年龄:30
	fmt.Println(people)       // {李四 30}

	fmt.Println("--------------------------------13、goroutine、channel---------------------------------")
	fmt.Println("------协程------")
	// 主线程执行完毕就会停止程序，此时协程未执行完毕会被强行终止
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
	// 当管道被关闭时，再往该管道发送值会引发panic
	// 关闭一个已经关闭的管道会导致panic
	// 从关闭管道取值的操作会先取完管道中的值，再然后取到的值一直都是对应类型的零值
	ch1 := make(chan int, 1)
	ch1 <- 10
	close(ch1)
	fmt.Println("发送成功" + strconv.Itoa(<-ch1))

	// 空管道 --> 声明了但是没有初始化，即没有分配内存（nil channel）
	// 如果非空管道，则获取值直到为空；
	// 如果没有关闭空管道就获取值，会阻塞（如果在同一个线程里面既发送又接收就会报错死锁），如果关闭了空管道再获取值，会获取到管道对应类型的零值；
	// 关闭空管道会pannic
	fmt.Println(<-ch1)

	ch2 := make(chan int, 5)
	for i := 0; i < 5; i++ {
		ch2 <- i + 10
	}
	close(ch2)
	/*	// 取完管道值后获取对应类型的零值
		for i := 0; i < 10; i++ {
			fmt.Println(<-ch2)
		}
	*/
	// for range在取完管道的值后就自动结束了，注意管道要已经关闭，不然取完值后会报错死锁（因为读写管道在同一个线程）
	for v := range ch2 {
		fmt.Println(v)
	}

	// 声明 只写 管道
	var ch3 chan<- int
	// 必须初始化，未初始化的通道值为 nil ，向 nil 通道发送或接收数据都会导致永久阻塞
	ch3 = make(chan int, 10)
	ch3 <- 10

	// 声明 只读 管道
	var ch4 <-chan int
	// 必须初始化，未初始化的通道值为 nil ，向 nil 通道发送或接收数据都会导致永久阻塞
	ch4 = make(chan int, 10)
	go func(c <-chan int) { fmt.Println(<-c) }(ch4)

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

	fmt.Println("--------------------------------15、反射---------------------------------")

	fmt.Println("--------------------------------16、锁和错误处理等等其他杂例---------------------------------")
	/*
		互斥锁：sync.Mutex的Lock()和Unlock()方法分别表示加锁和解锁
		读写锁：sync.RWMutex
				Lock()和Unlock()方法分别表示写锁的加锁和解锁
				RLock()和RUnlock()方法分别表示读锁的加锁和解锁
	*/
	/*
		recover可以捕获panic，必须配和defer使用
		使用defer + recover 在程序返回前进行异常的捕获
	*/

}

func getInfo() (int, string) {
	return 10, "前面占位符"
}

// ...表示可变参数，接收任意数量的int; 当定义可变参数如下 x ...int 时，底层会将将传入的参数如 10, 20, 30 自动包装成一个 []int 切片
func sum1(arr ...int) int {
	fmt.Println(arr) //x是一个切片
	fmt.Printf("%T\n", arr)
	res := 0
	for _, v := range arr {
		res += v
	}
	return res
}

// 接受切片类型
func sum2(arr []int) int {
	res := 0
	for _, v := range arr {
		res += v
	}
	return res
}

// 接受数组类型
func sum3(arr [3]int) int {
	res := 0
	for _, v := range arr {
		res += v
	}
	return res
}

func add(x, y int) (sum int) {
	sum = x + y
	return
}

func sub(x, y int) (dif int) {
	dif = x - y
	return
}

// 函数作为参数
func calc(x, y int, op func(int, int) int) int {
	return op(x, y)
}

// 返回值作为参数
func domath(operator string) func(int, int) int {
	switch operator {
	case "+":
		return add
	case "-":
		return sub
	default:
		return nil
	}

}

// 闭包，由于x被外部匿名函数持有了，故x逃逸出了adder的范围，会被移到到堆上
func adder() func(int) int {
	var x int
	return func(y int) int {
		x += y
		return x
	}
}

type Person struct {
	name string
	city string
	age  int
}

// 值类型接受者
func (p Person) printInfo() {
	fmt.Printf("姓名:%v 年龄:%v\n", p.name, p.age)
}

// 指针类型接收者
func (p *Person) setInfo(name string, age int) {
	p.name = name
	p.age = age
}

// Address地址结构体
type Address struct {
	Province string
	City     string
}

// User用户结构体
type User struct {
	Name    string
	Gender  string
	Address Address
}

// 动物类
type Animal struct {
	name string
}

func (a *Animal) run() {
	fmt.Printf("%s会运动！\n", a.name)
}

// Dog狗
type Dog struct {
	Age     int8
	*Animal //通过嵌套匿名结构体实现继承
}

func (d *Dog) wang() {
	fmt.Printf("%s 会汪汪汪~\n", d.name)
}

// 供序列化与反序列化使用
type Student struct {
	ID     int `json:"id"` // 通过指定tag实现json序列化该字段时的key
	Gender string
	name   string //私有属性不能被json包访问
	Sno    string
}

// 空接口作为函数参数
func show(a interface{}) {
	fmt.Printf("type:%T value:%v\n", a, a)
}

// ------接口的接收者对象------
type AInterface interface {
	GetInfo() string
}
type BInterface interface {
	SetInfo(string, int)
}
type People struct {
	Name string
	Age  int
}

func (peo People) GetInfo() string {
	return fmt.Sprintf("姓名:%v年龄:%d", peo.Name, peo.Age)
}
func (peo *People) SetInfo(name string, age int) {
	peo.Name = name
	peo.Age = age
}

// 协程
func test() {
	for i := 0; i < 10; i++ {
		fmt.Println("test执行第" + strconv.Itoa(i) + "次")
		//time.Sleep(time.Second)
	}
	// WaitGroup组中协程执行完毕，调用Done()方法使得等待执行完毕的数量-1
	wg.Done()
}
