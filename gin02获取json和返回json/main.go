package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Person struct {
	Name   string `json:"name"`
	Age    int    `json:"age"`
	Gender string `json:"xingbie"`
}

func main() {
	r := gin.Default()
	r.GET("/json", func(context *gin.Context) {
		wangzhao := Person{
			Name:   "王召",
			Age:    19,
			Gender: "男",
		}
		zhangsan := map[string]interface{}{
			"name":   "张三",
			"age":    19,
			"gender": "女",
		}
		data := gin.H{
			"data1": zhangsan,
			"data2": wangzhao,
		}
		context.JSON(200, data)
	})

	//post提交json数据，获取json。
	r.POST("/json", func(context *gin.Context) {
		//读取数据
		b, _ := context.GetRawData()
		//创建结构体或者Map。
		//var my map[string]interface{}
		var my Person
		//反序列化
		err := json.Unmarshal(b, &my)
		if err != nil {
			log.Println("反序列化失败:", err)
			return
		}
		log.Println(my) //打印看看
		//返回给客户端消息
		context.JSON(http.StatusOK, gin.H{
			"message": "ok",
		})
	})

	//启动引擎
	err := r.Run(":8080")
	if err != nil {
		log.Println("启动引擎失败:", err)
		return
	}
}
