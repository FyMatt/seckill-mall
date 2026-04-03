package middleware

import (
	"seckill-mall/pkg/jwt"
	"seckill-mall/pkg/util"
	"strings"

	"github.com/gin-gonic/gin"
)

func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.Request.Header.Get("Authorization")
		if authHeader == "" {
			util.Fail(c, util.CodeTokenInvalid, util.GetErrorMsg(util.CodeTokenInvalid))
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			util.Fail(c, util.CodeTokenInvalid, "令牌格式错误")
			c.Abort()
			return
		}

		claims, err := jwt.ParseToken(parts[1])
		if err != nil {
			util.Fail(c, util.CodeTokenInvalid, util.GetErrorMsg(util.CodeTokenInvalid))
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("role", claims.Role)

		c.Next()
	}
}

func AdminAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		if !exists || role.(int) != 1 {
			util.Fail(c, util.CodeNoPermission, util.GetErrorMsg(util.CodeNoPermission))
			c.Abort()
			return
		}
		c.Next()
	}
}
