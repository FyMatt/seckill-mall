package middleware

import (
	// "seckill-mall/pkg/logger"
	// "time"

	"github.com/gin-gonic/gin"
	// "go.uber.org/zap"
)

func Logger() gin.HandlerFunc {
    return func(c *gin.Context) {
        // 压测环境注释掉以下代码，减少I/O开销
        /*
        start := time.Now()
        path := c.Request.URL.Path
        method := c.Request.Method
        clientIP := c.ClientIP()

        c.Next()

        cost := time.Since(start)
        statusCode := c.Writer.Status()
        logger.Info("request",
            zap.String("method", method),
            zap.String("path", path),
            zap.Int("status", statusCode),
            zap.String("ip", clientIP),
            zap.Duration("cost", cost),
        )
        */
        c.Next()
    }
}