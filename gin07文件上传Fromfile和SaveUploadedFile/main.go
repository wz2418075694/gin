package main

import (
	"fmt"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	//返回上传的HTML页面。
	//加载HTML文件
	r.LoadHTMLFiles("./upload.html", "./uploads.html")
	r.GET("/upload", func(context *gin.Context) {
		context.HTML(http.StatusOK, "upload.html", nil)
	})
	r.GET("/uploads", func(context *gin.Context) {
		context.HTML(http.StatusOK, "uploads.html", nil)
	})

	//接受单个文件
	r.POST("/upload", func(context *gin.Context) {
		//读取文件
		file, err := context.FormFile("file")
		if err != nil {
			context.JSON(400, gin.H{
				"err": err.Error(),
			})
			return
		}
		//保存文件
		dst := filepath.Join("./", file.Filename)
		err = context.SaveUploadedFile(file, dst)
		//处理错误
		if err != nil {
			context.JSON(500, gin.H{
				"err": "保存文件失败",
			})
			return
		}
		//返回成功信息
		context.JSON(200, gin.H{
			"message":  "上传成功",
			"filename": file.Filename,
			"filesize": file.Size,
		})
	})

	//上传多个文件
	r.POST("/uploads", func(context *gin.Context) {
		//读取文件,上传多个文件使用这个函数,此函数没有入参,
		//该函数的作用是获取整个表单的数据，文件字段(上传的文件)File,和普通字段(文本框，下拉框)Value
		form, err := context.MultipartForm()
		if err != nil {
			context.JSON(400, gin.H{
				"err": err.Error(),
			})
			return
		}
		//获取文件组
		files := form.File["files"]

		//遍历文件组,一个一个保存
		var uploadfiles []string
		for _, file := range files {
			//i := strconv.Itoa(index)
			dst := filepath.Join("./", file.Filename)
			err := context.SaveUploadedFile(file, dst)
			if err != nil {
				context.JSON(500, gin.H{
					"err": "保存文件失败",
				})
				return
			}
			uploadfiles = append(uploadfiles, file.Filename)
		}
		//返回正确信息
		context.JSON(200, gin.H{
			"message": fmt.Sprintf("成功上传%d个文件", len(files)),
			"files":   uploadfiles,
		})

	})

	err := r.Run()
	if err != nil {
		return
	}
}
