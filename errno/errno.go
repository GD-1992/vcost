package errno

// 错误码定义（共6位：1位错误类型 + 5位具体编码）
const (
	// 通用错误
	Success       = 0      // 成功
	ParamError    = 100001 // 参数错误
	DBError       = 100002 // 数据库错误
	BusinessError = 100003 // 业务逻辑错误
	TokenError    = 100004 // Token错误
	PermissionErr = 100005 // 权限不足

	// 用户模块错误（2开头）
	UserNotFound  = 200001 // 用户不存在
	PasswordError = 200002 // 密码错误
	UserExist     = 200003 // 用户已存在
	MemberExpired = 200004 // 会员已过期

	// 账本模块错误（3开头）
	LedgerNotFound = 300001 // 账本不存在
	LedgerNoPerm   = 300002 // 无账本操作权限

	// 账单模块错误（4开头）
	BillNotFound     = 400001 // 账单不存在
	AccountNotFound  = 400002 // 账户不存在
	CategoryNotFound = 400003 // 分类不存在
	BalanceNotEnough = 400004 // 账户余额不足

	// 预算模块错误（5开头）
	BudgetNotFound = 500001 // 预算不存在
	BudgetOverFlow = 500002 // 预算超支

	// 标签模块错误（6开头）
	TagNotFound = 600001 // 标签不存在
	TagExists   = 600002 // 标签已存在
)

// ErrMsg 错误信息映射
var ErrMsg = map[int]string{
	Success:       "成功",
	ParamError:    "参数错误",
	DBError:       "数据库操作失败",
	BusinessError: "业务逻辑错误",
	TokenError:    "Token无效或已过期",
	PermissionErr: "权限不足",

	UserNotFound:  "用户不存在",
	PasswordError: "密码错误",
	UserExist:     "用户已存在",
	MemberExpired: "会员已过期",

	LedgerNotFound: "账本不存在",
	LedgerNoPerm:   "无账本操作权限",

	BillNotFound:     "账单不存在",
	AccountNotFound:  "账户不存在",
	CategoryNotFound: "分类不存在",
	BalanceNotEnough: "账户余额不足",

	BudgetNotFound: "预算不存在",
	BudgetOverFlow: "预算超支",

	TagNotFound: "标签不存在",
	TagExists:   "标签已存在",
}

// GetMsg 根据错误码获取错误信息
func GetMsg(code int) string {
	if msg, ok := ErrMsg[code]; ok {
		return msg
	}
	return "未知错误"
}
