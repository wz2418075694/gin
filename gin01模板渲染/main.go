package main

import (
	"html/template"

	"github.com/gin-gonic/gin"
)

//模板渲染：指的是将数据填充到HTML模板文件中，然后将HTML文件返回给客户端

func main() {
	r := gin.Default()

	//加载静态文件：静态文件就是css、图片、js
	r.Static("/xxx", "./static")

	//定义函数要在解析模板前面进行,返回一个被定义安全的数据
	r.SetFuncMap(template.FuncMap{
		"safe": func(str string) template.HTML {
			return template.HTML(str)
		},
	})

	//解析模板
	//r.LoadHTMLFiles("./template/demo1.html")

	//加载多个模板
	r.LoadHTMLGlob("./template/*")
	r.GET("/demo1", func(context *gin.Context) {
		//渲染模板
		context.HTML(200, "demo1.html", gin.H{
			"str1": "你好中国",
			"str2": "你好世界",
		})
	})

	r.GET("/demo2", func(context *gin.Context) {
		//渲染模板
		context.HTML(200, "demo2.html", gin.H{
			"num1": "<a href=\"https://www.baidu.com\">百度地址</a>",
			"num2": 19,
		})
	})

	//启动引擎
	err := r.Run(":8080")
	if err != nil {
		return
	}
}
