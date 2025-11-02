package utils

import "github.com/gin-gonic/gin"

func Success(message string, data interface{}) gin.H {
	return gin.H{
		"status":  "success",
		"message": message,
		"data":    data,
	}
}
