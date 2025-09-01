package routes

import (
	"github.com/gin-gonic/gin"
	_ "github.com/mica369/MicaAdmin/docs"
	"github.com/mica369/MicaAdmin/internal/controllers"
	"github.com/mica369/MicaAdmin/internal/middleware"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func WebInit() {
	u := controllers.UserController{}
	// swag init -g cmd/main.go -o ./internal/docs

	r := gin.Default()
	//
	r.Use(middleware.Cors())
	// 设置全局时间格式
	gin.EnableJsonDecoderDisallowUnknownFields()

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler,
		//禁用 Swagger UI 缓存
		ginSwagger.DefaultModelsExpandDepth(-1),
		ginSwagger.PersistAuthorization(true),
	))

	api := r.Group("/api")
	{
		api.POST("/Login", u.Login)
		authed := api.Group("/")
		//authed.Use(middleware.Jwt())

		authed.GET("/GetAllUserInfo", u.GetAllUserInfo)
		authed.GET("/GetUserInfoById/:id", u.GetUserInfoById)
		authed.POST("/CreateUser", u.CreateUser)
		authed.PUT("/UpdateUser", u.UpdateUser)
		authed.GET("/GetRolesByUserId/:id", u.GetRolesByUserId)
		authed.GET("/GetMenusByUserId/:id", u.GetMenusByUserId)
	}

	r.Run(":8081")

}
