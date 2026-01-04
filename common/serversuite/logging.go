package serversuite

import (
	"context"
	"encoding/json"
	"github.com/cloudwego/kitex/pkg/endpoint"
	"github.com/cloudwego/kitex/pkg/klog"
	"github.com/cloudwego/kitex/pkg/rpcinfo"
)

func LoggingMiddleware() endpoint.Middleware {
	return func(next endpoint.Endpoint) endpoint.Endpoint {
		return func(ctx context.Context, req, resp interface{}) (err error) {
			// 获取 RPC 方法名
			ri := rpcinfo.GetRPCInfo(ctx)
			method := ri.Invocation().MethodName()

			// 序列化请求体（req 是你的 *pb.XXXRequest）
			reqBytes, _ := json.Marshal(req)

			// 记录日志（可替换为 zap/slog 等）
			klog.Infof("RPC Request - Method: %s, Request: %s", method, string(reqBytes))

			// 继续执行后续逻辑（包括业务 handler）
			err = next(ctx, req, resp)

			// 可选：记录响应
			// respBytes, _ := json.Marshal(resp)
			// klog.Infof("RPC Response - Method: %s, Response: %s", method, string(respBytes))

			return err
		}
	}
}
