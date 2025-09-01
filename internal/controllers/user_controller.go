package controllers

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/mica369/MicaAdmin/internal/config"
	"github.com/mica369/MicaAdmin/internal/model"
	"github.com/mica369/MicaAdmin/internal/response"
	"github.com/mica369/MicaAdmin/internal/types"
	"github.com/mica369/MicaAdmin/pkg/util"
	"net/http"
)

type UserController struct{}

// GetAllUserInfo
// @Tags 用户
// @Summary 获取所有用户信息
// @Description 获取所有用户的信息列表
// @Accept json
// @Produce json
// @Success 200 {array} model.User
// @Router /GetAllUserInfo [get]
func (c UserController) GetAllUserInfo(g *gin.Context) {
	//users := []model.User{}
	//// 获取第一条记录（主键升序）
	//config.DB.Find(&users) // SELECT `user`.`id`,`user`.`user_name`,`user`.`create_time`,`user`.`update_time`,`user`.`deleted` FROM `user
	//fmt.Printf("用户信息列表:", users[0])
	// 获取一条记录，没有指定排序字段
	//config.DB.Take(&users) //  SELECT `user`.`id`,`user`.`user_name`,`user`.`create_time`,`user`.`update_time`,`user`.`deleted` FROM `user` LIMIT 1

	// 获取最后一条记录（主键降序）
	//result := config.DB.Last(&users) //  SELECT `user`.`id`,`user`.`user_name`,`user`.`create_time`,`user`.`update_time`,`user`.`deleted` FROM `user` ORDER BY `user`.`id` DESC LIMIT 1
	//fmt.Println(result.RowsAffected) // 返回找到的记录数
	// 检查 ErrRecordNotFound 错误
	//errors.Is(result.Error, gorm.ErrRecordNotFound)

	//result := map[string]interface{}{}

	//config.DB.Model(&model.User{}).First(&result)
	//fmt.Printf("map存储查询结果:%v", result)

	//config.DB.Table("user").Take(&result)
	//fmt.Printf("map存储查询结果:%v", result)

	//user := model.User{}

	//config.DB.First(&user, 1)
	// SELECT * FROM users WHERE id = 10;
	//fmt.Println("查询结果:", user)

	//config.DB.First(&users, "1")
	// SELECT * FROM users WHERE id = 10;

	//config.DB.Find(&users, []int{1, 2, 3})
	// SELECT * FROM users WHERE id IN (1,2,3);

	//config.DB.First(&users, "user_name = ?", "wangfeng")
	//  SELECT `user`.`id`,`user`.`user_name`,`user`.`create_time`,`user`.`update_time`,`user`.`deleted` FROM `user` WHERE user_name = 'wangfeng' ORDER BY `user`.`id` LIMIT 1

	//var user = model.User{ID: 1}
	//config.DB.First(&user)
	//
	//fmt.Println("查询结果:", user)
	//  SELECT `user`.`id`,`user`.`user_name`,`user`.`create_time`,`user`.`update_time`,`user`.`deleted` FROM `user` WHERE `user`.`id` = 1 ORDER BY `user`.`id` LIMIT 1

	user := model.User{}
	config.DB.Where("user_name=? and deleted=?", "wangfeng", 0).Find(&user)
	//SELECT `user`.`id`,`user`.`user_name`,`user`.`create_time`,`user`.`update_time`,`user`.`deleted` FROM `user` WHERE user_name='wangfeng' and deleted=0

	g.JSON(http.StatusOK, response.Result{}.Success(user))

}

// GetUserInfoById
// @Tags 用户
// @Summary 通过id获取单个用户信息
// @Description 根据用户ID获取特定用户信息
// @Accept json
// @Produce json
// @Param id path int true "用户ID"
// @Success 200 {object} model.User
// @Router /GetUserInfoById/{id} [get]
func (c UserController) GetUserInfoById(g *gin.Context) {
	user := model.User{}
	id := g.Param("id")
	config.DB.Where("id = ?", id).First(&user)
	g.JSON(http.StatusOK, response.Result{}.Success(user))
}

// CreateUser
// @Tags 用户
// @Summary 创建用户
// @Description 创建用户
// @Accept json
// @Produce json
// @Param user body model.User true "用户信息"
// @Success 200 {object} model.User
// @Router /CreateUser [post]
func (c UserController) CreateUser(g *gin.Context) {
	user := model.User{}
	if err := g.ShouldBindJSON(&user); err == nil {
		config.DB.Create(&user)
		g.JSON(http.StatusOK, response.Result{}.Success("用户创建成功"))
	} else {
		g.JSON(http.StatusOK, response.Result{}.Fail("用户创建失败"))
	}

}

// UpdateUser
// @Tags 用户
// @Summary 更新用户信息
// @Description 更新用户信息
// @Accept json
// @Produce json
// @Param user body model.User true "用户信息"
// @Success 200 {object} model.User
// @Router /UpdateUser [put]
func (c UserController) UpdateUser(g *gin.Context) {
	user := model.User{}
	if err := g.ShouldBindJSON(&user); err == nil {
		//config.DB.Updates(&user)
		config.DB.Exec("update user set user_name=? where id=?", user.UserName, user.ID)
		g.JSON(http.StatusOK, response.Result{}.Success("用户更新成功"))
	} else {
		fmt.Println(err)
		g.JSON(http.StatusOK, response.Result{}.Fail("用户更新失败"))
	}

}

// GetRolesByUserId
// @Tags  用户
// @Summary 通过用户ID获取用户角色
// @Description 通过用户ID获取用户角色
// @Accept json
// @Produce json
// @Param id path int true "用户ID"
// @Success 200 {object} []model.Role
// @Router /GetRolesByUserId/{id} [get]
func (c UserController) GetRolesByUserId(g *gin.Context) {
	roles := []model.Role{}
	id := g.Param("id")
	config.DB.Raw("select * from role where id in (select role_id from user_role where user_id=?)", id).Scan(&roles)
	g.JSON(http.StatusOK, response.Result{}.Success(roles))

}

// GetMenusByUserId
// @Tags  用户
// @Summary 通过用户ID获取用户菜单
// @Description 通过用户ID获取用户菜单
// @Accept json
// @Produce json
// @Param id path int true "用户ID"
// @Success 200 {object} []model.Menu
// @Router /GetMenusByUserId/{id} [get]
func (c UserController) GetMenusByUserId(g *gin.Context) {
	menus := []model.Menu{}
	id := g.Param("id")
	// 增加参数类型校验，防止 SQL 注入风险
	var userID int
	if _, err := fmt.Sscanf(id, "%d", &userID); err != nil {
		g.JSON(http.StatusBadRequest, response.Result{}.Fail("无效的用户ID"))
		return
	}
	// 使用 GORM 的 Joins 或关联查询替代复杂嵌套 SQL
	// 示例使用原生 SQL，但建议后续改为 ORM 关联方式以提升可维护性
	result := config.DB.Raw(`
		SELECT m.* FROM menu m
		INNER JOIN role_menu rm ON m.id = rm.menu_id
		INNER JOIN user_role ur ON rm.role_id = ur.role_id
		WHERE ur.user_id = ?
	`, userID).Scan(&menus)

	if result.Error != nil {
		g.JSON(http.StatusInternalServerError, response.Result{}.Fail("查询菜单失败"))
		return
	}

	g.JSON(http.StatusOK, response.Result{}.Success(menus))
}

// Login
// @Tags 用户登录
// @Description 用户登录
// @Accept json
// @Produce json
// @Param user body types.LoginRequest true "用户登录信息"
// @Success 200 {object}  string "登录成功"
// @Router /Login [post]
func (c UserController) Login(g *gin.Context) {
	loginRequest := types.LoginRequest{}
	if err := g.ShouldBindJSON(&loginRequest); err != nil {
		g.JSON(http.StatusBadRequest, response.Result{}.Fail(err.Error()))
		return
	}

	validate := validator.New()
	if err := validate.Struct(loginRequest); err != nil {
		fmt.Println("用户登录参数验证失败:", err)
		g.JSON(http.StatusBadRequest, response.Result{}.Fail(err.Error()))
		return
	}
	token, err := util.CreateToken(1)
	if err != nil {
		g.JSON(http.StatusInternalServerError, response.Result{}.Fail(err.Error()))
		return
	}

	g.JSON(http.StatusOK, response.Result{}.Success(token))

}
