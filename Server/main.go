package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func main() {

	gin.SetMode(gin.DebugMode)

	router := gin.Default()

	router.GET("/hello", func(c *gin.Context) { //c is gin context
		c.JSON(200, gin.H{
			"message": "hello world",
		})
	})

	// run server after routes defined
	if err := router.Run(":8080"); err != nil {
		fmt.Println(err)
	}
}
