package validate

/**
 *
 *  User: xuqing
 *  Date: 2025/8/11 09:19
 *  Email: 544730126@qq.com
 *  Project: api
 *  Action: 验证器
 *
 */

import (
	"errors"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// ParseAndValidate 解析并验证请求体
func ParseAndValidate[T any](c *gin.Context) (*T, error) {
	var req T
	if err := c.ShouldBind(&req); err != nil {
		// 判断是否是验证错误
		var verrs validator.ValidationErrors
		if errors.As(err, &verrs) {
			return nil, fmt.Errorf(formatValidationErrors(verrs))
		}
		return nil, err
	}
	return &req, nil
}

func formatValidationErrors(errs validator.ValidationErrors) string {
	var msgList []string
	for _, e := range errs {
		msgList = append(msgList, fmt.Sprintf("%s: %s", e.Field(), e.Tag()))
	}
	return strings.Join(msgList, ", ")
}
