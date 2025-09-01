package middleware

import (
	"context"
	"github.com/gin-gonic/gin"
	"github.com/mica369/MicaAdmin/internal/response"
	"github.com/mica369/MicaAdmin/pkg/util"
	"net/http"
	"time"
)

func Jwt() gin.HandlerFunc {

	return func(g *gin.Context) {
		token := g.GetHeader("Authorization")
		if token == "" {
			g.JSON(http.StatusUnauthorized, response.Result{}.Fail("请先登录"))
			g.Abort()
		}
		claims, err := util.ParseToken(token)
		if err != nil {
			g.JSON(http.StatusUnauthorized, response.Result{}.Fail("token错误"))
			g.Abort()
		}
		if claims.RegisteredClaims.ExpiresAt.Time.Unix() < time.Now().Unix() {
			g.JSON(http.StatusUnauthorized, response.Result{}.Fail("token过期，请重新登录"))
			g.Abort()
		}
		g.Request = g.Request.WithContext(context.WithValue(g.Request.Context(), "userId", claims.UserId))
		g.Next()
	}

}
