package main

import "github.com/gin-gonic/gin"

func main() {
	r := gin.Default()
	//加载HTML.
	r.LoadHTMLFiles("./form.html")
	r.GET("/form", func(context *gin.Context) {
		//返回HTML表单。
		context.HTML(200, "form.html", nil)
	})

	r.POST("/form", func(context *gin.Context) {
		//1.获取表单中的标签
		//username := context.PostForm("username")
		//password := context.PostForm("password")

		//2.表单中没有username标签的时候返回默然的值。
		//username := context.DefaultPostForm("username", "2418075694")
		//password := context.DefaultPostForm("password", "123456")

		//3.表单中没有username标签的时候，返回布尔值false
		username, ok := context.GetPostForm("username")
		if !ok {
			username = "wz2418075694"
		}
		password, ok := context.GetPostForm("password")
		if !ok {
			password = "123456"
		}

		context.JSON(200, gin.H{
			"username": username,
			"password": password,
		})
	})

	err := r.Run(":8080")
	if err != nil {
		return
	}
}
