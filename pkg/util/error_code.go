package util

const (
	CodeParamError   = 1001
	CodeSystemError  = 1002
	CodeNoPermission = 1003
	CodeTokenInvalid = 1004
	CodeTokenExpired = 1005
)

const (
	CodeUserNotExist     = 2001
	CodePasswordError    = 2002
	CodeUserAlreadyExist = 2003
	CodeUserDisabled     = 2004
)

const (
	CodeProductNotExist = 3001
	CodeProductOffline  = 3002
)

const (
	CodeActivityNotExist  = 4001
	CodeActivityNotStart  = 4002
	CodeActivityEnded     = 4003
	CodeStockNotEnough    = 4004
	CodeAlreadyBought     = 4005
	CodeSeckillSystemBusy = 4006
	CodeSeckillFail       = 4007
)

const (
	CodeOrderNotExist    = 5001
	CodeOrderStatusError = 5002
	CodePayTimeout       = 5003
)

var ErrorMsgMap = map[int]string{
	CodeParamError:   "参数错误",
	CodeSystemError:  "系统异常，请稍后重试",
	CodeNoPermission: "无权访问",
	CodeTokenInvalid: "无效的令牌",
	CodeTokenExpired: "令牌已过期",

	CodeUserNotExist:     "用户不存在",
	CodePasswordError:    "密码错误",
	CodeUserAlreadyExist: "用户已存在",
	CodeUserDisabled:     "账号已禁用",

	CodeProductNotExist: "商品不存在",
	CodeProductOffline:  "商品已下架",

	CodeActivityNotExist:  "活动不存在",
	CodeActivityNotStart:  "活动未开始",
	CodeActivityEnded:     "活动已结束",
	CodeStockNotEnough:    "手慢了，库存已抢光",
	CodeAlreadyBought:     "您已参与过本场秒杀",
	CodeSeckillSystemBusy: "当前活动太火爆，请稍后再试",
	CodeSeckillFail:       "秒杀失败，请重试",

	CodeOrderNotExist:    "订单不存在",
	CodeOrderStatusError: "订单状态异常",
	CodePayTimeout:       "支付超时，订单已取消",
}

func GetErrorMsg(code int) string {
	if msg, ok := ErrorMsgMap[code]; ok {
		return msg
	}
	return "未知错误"
}
