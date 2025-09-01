package response

// Result 返回结果结构体
type Result struct {
	// 状态码
	Code int `json:"code"`
	// 提示信息
	Msg string `json:"msg"`
	// 数据
	Data interface{} `json:"data"`
	// 错误信息
	Error interface{} `json:"error"`
}

func NewResult(code int, msg string, data interface{}) *Result {

	return &Result{
		Code: code,
		Msg:  msg,
		Data: data,
	}

}
func (r Result) Success(data interface{}) *Result {
	return NewResult(200, "success", data)
}

func (r Result) Fail(msg string) *Result {
	return NewResult(-1, msg, nil)
}
