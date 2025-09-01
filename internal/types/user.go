package types

// 用户登录请求
type LoginRequest struct {
	UserName string `json:"userName" validate:"required" msg:"用户名不能为空"` // 用户名
	Password string `json:"password" validate:"required" msg:"密码不能为空"`  // 密码
}
