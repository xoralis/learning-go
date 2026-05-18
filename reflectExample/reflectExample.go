package main

import (
	"fmt"
	"reflect"
	"strconv"
)

// 反射的一些方法练习
func main() {

	// reflect.TypeOf(arg)用来获取名称信息
	// reflect.ValueOf() 才是实际进行操作的方法，比如获取字段进行修改，获取方法进行执行
	/*
		TypeOf().Elem() 用于获取类型信息（元数据），获取指针指向的类型
		ValueOf().Elem() 用于获取和操作实际数据值，取指针指向的实际值
		在需要修改结构体字段时，必须使用 ValueOf().Elem()
	*/

	/*
		reflect.TypeOf()中每个字段都是StructField结构体存储的
		StructField类型用来描述结构体中的一个字段的信息。StructField的定义如下

		type StructField struct {
			Name string 		//Name是字段的名字
			PkgPath string 		//PkgPath是非导出字段的包路径，对导出字段该字段为""
			Type Type 			//字段的类型
			Tag StructTag 		//字段的标签
			Offset uintptr 		//字段在结构体中的字节偏移量
			Index []int 		//用于Type.FieldByIndex时的索引切片
			Anonymous bool 		//是否匿名字段
		}

	*/
	fmt.Println("reflect.TypeOf(arg)用来获取名称信息\nreflect.ValueOf() 才是实际进行操作的方法，比如获取字段进行修改，获取方法进行执行\n")
	stu := &Student{"rex", 25, "男", 99.99}
	fmt.Println("stu的字段信息", stu.GetInfo())
	fmt.Println("stu的方法信息", stu.GetMethods())
	stu.SetInfo("李宁一", 25, "女", 100.90)
	fmt.Println("stu的字段信息", stu.GetInfo())

	//  reflect.ValueOf(stu).Elem()，这是结构体值本身
	// reflect.ValueOf(stu) 获取的是指针类型
	// 反射获取方法再使用，用reflect.ValueOf(stu)
	class := reflect.ValueOf(stu)
	class.MethodByName("SetInfo").Call(
		[]reflect.Value{
			reflect.ValueOf("rex"),
			reflect.ValueOf(25),
			reflect.ValueOf("男"),
			reflect.ValueOf(100.90),
		},
	)
	fmt.Println("stu的字段信息", stu.GetInfo())

	reflect.TypeOf(stu).Elem()

}

// 定义学生结构体
type Student struct {
	Name  string  `json:"name"`
	Age   int     `json:"age"`
	Sex   string  `json:"sex"`
	Score float64 `json:"score"`
}

// 给学生实现方法
func (stu Student) GetInfo() []interface{} {
	// 用反射获取结构体的字段和字段值

	// 返回值
	info := []interface{}{}

	// 取出结构体类型
	class := reflect.TypeOf(stu)
	v := reflect.ValueOf(stu)
	for i := 0; i < class.NumField(); i++ {
		fieldName := class.Field(i).Name
		// v.Field(i)是reflect.Value类型，value.Interface() 方法将 reflect.Value 类型转换回其对应的 interface{} 值
		fieldValue := v.Field(i).Interface()

		// 格式化为 "k=v" 形式的字符串
		var valueStr string
		switch val := fieldValue.(type) {
		case string:
			valueStr = val
		case int:
			valueStr = strconv.Itoa(val)
		case float64:
			valueStr = strconv.FormatFloat(val, 'f', -1, 64)
		default:
			valueStr = fmt.Sprintf("%v", val)
		}

		info = append(info, fieldName+"="+valueStr)
	}
	return info

}

// 获取学生类的方法
func (stu *Student) GetMethods() []interface{} {
	methods := []interface{}{}
	class := reflect.TypeOf(stu)
	for i := 0; i < class.NumMethod(); i++ {
		methodName := class.Method(i).Name
		methods = append(methods, methodName)
	}
	return methods

}

// 设置学生类的字段
func (stu *Student) SetInfo(name string, age int, sex string, score float64) {
	/*	stu.Name = name
		stu.Age = age
		stu.Sex = sex
		stu.Score = score
	*/
	// 通过反射修改
	// 想要在函数中通过反射修改变量的值，必须传递变量地址才能修改变量值。
	// 而反射中使用专有的Elem()方法来获取指针对应的值。 reflect.ValueOf(stu).Elem() 获取结构体的首地址
	// 注意 reflect.TypeOf(stu).Elem()不行，必须是ValueOf(stu)
	v := reflect.ValueOf(stu).Elem()
	// 根据地址和字段名找到字段对应的内存地址，然后修改字段值
	v.FieldByName("Name").SetString(name)
	v.FieldByName("Age").SetInt(int64(age))
	v.FieldByName("Sex").SetString(sex)
	v.FieldByName("Score").SetFloat(score)

}
