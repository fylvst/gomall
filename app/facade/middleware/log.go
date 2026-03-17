package middleware

import (
	"bytes"
	"context"
	"fmt"
	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/kitex/pkg/klog"
)

func RequestLoggerMiddleware() app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		// 1. 读取并备份 Body
		var bodyBytes []byte
		if c.Request.Header.ContentLength() > 0 {
			bodyBytes = c.GetRawData()
			// 重新设置 Body，以便后续 handler 能正常读取
			c.Request.SetBodyStream(bytes.NewReader(bodyBytes), len(bodyBytes))
		}

		// 2. 记录请求基本信息
		method := string(c.Request.Method())
		url := fmt.Sprintf("%s://%s%s", "http", c.Request.Host(), c.Request.URI().String())
		clientIP := c.ClientIP()

		// 3. 获取 Headers（可选：过滤敏感头）
		headers := make(map[string]string)
		c.Request.Header.VisitAll(func(key, value []byte) {
			headers[string(key)] = string(value)
		})

		// 4. 获取 Query 参数
		queryParams := make(map[string][]string)
		c.Request.URI().QueryArgs().VisitAll(func(key, value []byte) {
			k := string(key)
			v := string(value)
			queryParams[k] = append(queryParams[k], v)
		})

		// 5. 构造日志内容（注意：对 Body 做长度限制和脱敏）
		bodyStr := string(bodyBytes)
		if len(bodyStr) > 1024 {
			bodyStr = bodyStr[:1024] + " ... (truncated)"
		}

		// 6. 打印日志
		klog.CtxInfof(ctx,
			"RequestLog | IP=%s | Method=%s | URL=%s | Headers=%+v | Query=%+v | Body=%s",
			clientIP, method, url, headers, queryParams, bodyStr,
		)

		// 7. 继续处理请求
		c.Next(ctx)
	}
}
