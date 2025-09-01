package middleware

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

// Cors 跨域
func Cors() gin.HandlerFunc {
	return func(g *gin.Context) {
		// 获取请求方法
		method := g.Request.Method
		//请求头 获取当前请求的域名
		origin := g.Request.Header.Get("Origin")
		if origin != "" {
			g.Writer.Header().Set("Access-Control-Allow-Origin", origin)
			// 设置允许的域名
			g.Header("Access-Control-Allow-Origin", "*")
			// 设置允许的方法
			g.Header("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE, UPDATE")
			// 允许携带cookie
			g.Header("Access-Control-Allow-Credentials", "true")
			// 设置允许的请求头
			g.Header("Access-Control-Allow-Headers", "Authorization, Content-Length, X-CSRF-Token, Token,session")

		}
		if method == "OPTIONS" {
			g.JSON(http.StatusOK, "ok")
		}
		g.Next()

	}

}
