package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	r.GET("/demo", func(context *gin.Context) {
		context.JSON(http.StatusOK, gin.H{
			"message": "GET",
		})
	})

	r.POST("/demo", func(context *gin.Context) {
		context.JSON(http.StatusOK, gin.H{
			"message": "POST",
		})
	})

	r.PUT("/demo", func(context *gin.Context) {
		context.JSON(http.StatusOK, gin.H{
			"message": "PUT",
		})
	})

	r.DELETE("/demo", func(context *gin.Context) {
		context.JSON(http.StatusOK, gin.H{
			"message": "DELETE",
		})
	})

	//没有配置路由就使用这个函数
	r.NoRoute(func(context *gin.Context) {
		context.JSON(http.StatusNotFound, gin.H{
			"message": 404,
			"sorry":   "请输入正确的网址或使用正确的方法",
		})
	})

	//路由组
	helloGroup := r.Group("/hello")
	{
		helloGroup.GET("/wangzhao", func(context *gin.Context) {
			context.JSON(http.StatusOK, gin.H{
				"message": "你好,王召",
			})
		})
		helloGroup.GET("/zhangsan", func(context *gin.Context) {
			context.JSON(http.StatusOK, gin.H{
				"message": "你好,张三",
			})
		})
		helloGroup.GET("/lisi", func(context *gin.Context) {
			context.JSON(http.StatusOK, gin.H{
				"message": "你好,李四",
			})
		})
		helloGroup.POST("/wangwu", func(context *gin.Context) {
			context.JSON(200, gin.H{
				"message": "你好，王五，感谢使用POST方法",
			})
		})
	}

	err := r.Run()
	if err != nil {
		return
	}
}
