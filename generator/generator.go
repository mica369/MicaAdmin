package main

import (
	"github.com/iancoleman/strcase"
	"gorm.io/driver/mysql"
	"gorm.io/gen"
	"gorm.io/gorm"
)

func main() {
	url := "root:123456@tcp(127.0.0.1:3306)/gin?charset=utf8mb4&parseTime=True&loc=Local"
	g := gen.NewGenerator(gen.Config{
		OutPath: "./dao",
		Mode:    gen.WithDefaultQuery,
		// 字段配置
		FieldNullable:     true, // 生成可为空字段
		FieldWithIndexTag: true, // 生成索引标签
		FieldWithTypeTag:  true, // 生成类型标签

	})
	//序列化是小驼峰
	g.WithJSONTagNameStrategy(func(columnName string) string {
		return strcase.ToLowerCamel(columnName) // menu_name -> menuName
	})

	//g.WithModelNameStrategy(func(columnName string) string {
	//	return strcase.ToCamel(columnName) // menu_name -> MenuName
	//})
	//g.WithFileNameStrategy(func(columnName string) string {
	//	return strcase.ToCamel(columnName) // menu_name -> MenuName
	//})

	db, _ := gorm.Open(mysql.Open(url))
	g.UseDB(db)
	// 生成全部表
	//g.ApplyBasic(g.GenerateAllTable()...)

	// 或者指定表
	g.ApplyBasic(g.GenerateModel("user"),
		g.GenerateModel("role"),
		g.GenerateModel("user_role"),
		g.GenerateModel("menu"),
		g.GenerateModel("role_menu"),
	)

	g.Execute()
}
