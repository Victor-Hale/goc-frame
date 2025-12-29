package zh

import "goc/internal/constants"

var Messages = map[constants.ErrorCode]string{
	// system error
	constants.ErrInternalServer:   "服务器内部错误",
	constants.ErrValidationFailed: "请求参数验证失败",
	constants.ErrNotFound:         "资源不存在",
	constants.ErrUnauthorized:     "未授权访问",
	constants.ErrForbidden:        "禁止访问",
	constants.ErrDBError:          "数据库操作错误",
	constants.ErrServiceError:     "服务调用错误",
	constants.ErrInvalidParameter: "无效的参数",

	// Verification error
	constants.ErrValidationRequired:  "{field}是必填的",
	constants.ErrValidationEmail:     "{field}必须是有效的邮箱地址",
	constants.ErrValidationMin:       "{field}不能小于{param}",
	constants.ErrValidationMax:       "{field}不能大于{param}",
	constants.ErrValidationEqField:   "{field}必须与{param}相同",
	constants.ErrValidationIn:        "{field}必须是{param}中的一个",
	constants.ErrValidationInteger:   "{field}必须是整数",
	constants.ErrValidationStringMin: "{field}长度不能少于{param}个字符",
	constants.ErrValidationNumberMin: "{field}不能小于{param}",
	constants.ErrValidationArrayMin:  "{field}至少需要{param}个元素",
	constants.ErrValidationLen:       "{field}长度必须是{param}",
}
