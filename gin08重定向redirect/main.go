package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/demo", func(context *gin.Context) {
		//重定向
		context.Redirect(301, "https://www.baidu.com")
	})

	r.GET("/a", func(context *gin.Context) {
		context.JSON(http.StatusOK, gin.H{
			"message": "/a",
		})
	})

	r.GET("/b", func(context *gin.Context) {
		//重定向到路由/a
		context.Redirect(302, "/a")
	})

	err := r.Run(":8080")
	if err != nil {
		return
	}
}
