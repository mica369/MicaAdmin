package config

import (
	"fmt"
	"gopkg.in/ini.v1"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB
var err error

func MySQLInit() {

	cfg, err := ini.Load("./configs/application.ini")
	if err != nil {
		fmt.Println("数据库配置加载失败", err)
	}
	section := cfg.Section("mysql")
	host := section.Key("host").String()
	port := section.Key("port").String()
	dbName := section.Key("dbName").String()
	username := section.Key("username").String()
	password := section.Key("password").String()
	dsn := username + ":" + password + "@tcp(" + host + ":" + port + ")/" + dbName + "?charset=utf8&parseTime=True&loc=Local"
	//fmt.Println("数据库连接地址信息：", dsn)
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		QueryFields: true,
		Logger:      logger.Default.LogMode(logger.Info),
	})
	DB.Debug()
	if err != nil {
		fmt.Println("数据库连接失败")
	}

}
