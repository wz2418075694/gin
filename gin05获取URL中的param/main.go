package main

import (
	"github.com/gin-gonic/gin"
)

//获取URL路径上的参数。

func main() {

	r := gin.Default()

	r.GET("/param/:name/:age", func(context *gin.Context) {
		//使用Param获取URL路径上的参数。
		name := context.Param("name")
		age := context.Param("age")
		context.JSON(200, gin.H{
			"name": name,
			"age":  age,
		})
	})

	err := r.Run()
	if err != nil {
		return
	}

}
