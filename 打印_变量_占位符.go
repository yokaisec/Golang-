package main       // 引入这个包
import "fmt"      // 引入包里面的fmt，有了这个才能输出


func main()  {			//定义一个主函数


	hight := 175			//写:=可以直接不用先声明，直接赋值，他自动识别是字符串型还是整数型
	tizhong := 65


	fmt.Printf("你好我的身高是%dcm,体重是%dkg",hight,tizhong)			//占位符必须小写。%s意思是字符串，%d意思是整数型
	
}

