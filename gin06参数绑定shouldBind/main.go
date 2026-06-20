package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Person struct {
	Name string `form:"name" json:"name"`
	Age  int    `form:"age" json:"age"`
}

// 使用context.shouldBind()进行参数绑定
//这个方法非常智能，它会根据请求的Content-Type自动选择绑定器

func main() {

	r := gin.Default()
	//当使用post方法上传的时候，
	//Content-type:application/json 会自动选择json绑定器绑定
	r.POST("/demo", func(context *gin.Context) {
		//创建结构体变量
		var p Person
		//使用shouldBind()
		err := context.ShouldBind(&p)
		if err != nil {
			context.JSON(http.StatusBadRequest, gin.H{
				"err": err.Error(),
			})
		} else {
			//成功收到，打印看一下
			log.Printf("%#v", p)
			//返回个客户端一个响应
			context.JSON(http.StatusOK, gin.H{
				"status": "ok",
				"name":   p.Name,
				"age":    p.Age,
			})
		}
	})

	//URL参数的时候，context.ShouldBind(&p)也能进行智能绑定。

	r.GET("/demo", func(context *gin.Context) {
		//创建结构体变量
		var p Person
		//使用shouldBind()
		err := context.ShouldBind(&p)
		if err != nil {
			context.JSON(http.StatusBadRequest, gin.H{
				"err": err.Error(),
			})
		} else {
			log.Printf("%#v", p)
			context.JSON(http.StatusOK, gin.H{
				"status": "ok",
				"name":   p.Name,
				"age":    p.Age,
			})
		}
	})

	err := r.Run()
	if err != nil {
		return
	}

}
