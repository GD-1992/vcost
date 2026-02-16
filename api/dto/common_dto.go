package dto

// Response 通用API响应结构体
type Response struct {
	Code int         `json:"code"` // 错误码 0-成功 其他-失败
	Msg  string      `json:"msg"`  // 提示信息
	Data interface{} `json:"data"` // 业务数据
}

// PageReq 通用分页请求参数
type PageReq struct {
	Page     int `json:"page" form:"page" validate:"required,min=1"`           // 页码
	PageSize int `json:"page_size" form:"page_size" validate:"required,min=1"` // 页大小
}

// PageResp 通用分页响应
type PageResp struct {
	Total    int64       `json:"total"`     // 总条数
	Page     int         `json:"page"`      // 当前页码
	PageSize int         `json:"page_size"` // 页大小
	List     interface{} `json:"list"`      // 数据列表
}
