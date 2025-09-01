package main

import (
	"github.com/mica369/MicaAdmin/internal/config"
	"github.com/mica369/MicaAdmin/routes"
)

// @title MicaAdmin API
// @version 1.0
// @description This is a todo list application.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8081
// @BasePath /api/
func main() {
	//连接数据库
	config.MySQLInit()
	//web初始化
	routes.WebInit()

}
