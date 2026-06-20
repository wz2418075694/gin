package main

import "github.com/gin-gonic/gin"

// URL ?后面的是querystring参数
// 参数是key=val格式,多个键值对使用 & 进行连接
//经常使用的函数是:
//		context.Query()
//		context.DefaultQuery()
//		context.GetQuery()

func main() {
	r := gin.Default()
	r.GET("/web", func(context *gin.Context) {
		//1.当key是query的时候,获取key的val复制给变量name.
		//name := context.Query("query")
		//当key是age的时候，获取它的val,然后复制给变量age
		//age := context.Query("age")

		//2.当有key query的时候就返回它的值，没有key query的时候返回默认值大魔王
		//name := context.DefaultQuery("query", "大魔王")
		age := context.DefaultQuery("age", "90")

		//3.这个函数数返回一个布尔值，如果取不到query的值返回的是false，取到时true
		name, ok := context.GetQuery("query")
		if !ok {
			//取不到,将张三赋值给name
			name = "张三"
		}

		//用json返回给客户端，
		context.JSON(200, gin.H{
			"name": name,
			"age":  age,
		})
	})

	err := r.Run(":8080")
	if err != nil {
		return
	}
}
