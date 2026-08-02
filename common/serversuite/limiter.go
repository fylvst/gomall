package serversuite

import (
	"context"
	"golang.org/x/time/rate"
	"sync"
	"time"

	"github.com/cloudwego/kitex/pkg/rpcinfo"
)

type qpsLimiter struct {
	mu       sync.Mutex
	limiters map[string]*rate.Limiter // 每个 method 一个桶
	r        rate.Limit               // 速率（tokens/sec）
	burst    int                      // 桶容量
}

func newQPSLimiter(r rate.Limit, burst int) *qpsLimiter {
	return &qpsLimiter{
		limiters: make(map[string]*rate.Limiter),
		r:        r,
		burst:    burst,
	}
}

func (l *qpsLimiter) getLimiter(method string) *rate.Limiter {
	l.mu.Lock()
	defer l.mu.Unlock()

	limiter, ok := l.limiters[method]
	if !ok {
		limiter = rate.NewLimiter(l.r, l.burst)
		l.limiters[method] = limiter
	}
	return limiter
}

func (l *qpsLimiter) Acquire(ctx context.Context) bool {
	ri := rpcinfo.GetRPCInfo(ctx)
	md := ri.From().Method()

	limiter := l.getLimiter(md)

	// 不阻塞，直接判断是否允许
	return limiter.Allow()
}

func (l *qpsLimiter) Status(ctx context.Context) (max, current int, interval time.Duration) {
	ri := rpcinfo.GetRPCInfo(ctx)
	md := ri.From().Method()

	limiter := l.getLimiter(md)

	return int(limiter.Limit()), limiter.Burst(), time.Second
}

type connectionLimiter struct {
	mu       sync.Mutex
	limit    int
	current  map[string]int // 每个地址连接数
	totalCnt int            // 当前总连接数
}

func newConnectionLimiter(limit int) *connectionLimiter {
	return &connectionLimiter{
		limit:   limit,
		current: make(map[string]int),
	}
}

func (l *connectionLimiter) Acquire(ctx context.Context) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.totalCnt >= l.limit {
		return false
	}

	ri := rpcinfo.GetRPCInfo(ctx)
	addr := ri.From().Address().String()

	l.current[addr]++
	l.totalCnt++

	return true
}

func (l *connectionLimiter) Release(ctx context.Context) {
	l.mu.Lock()
	defer l.mu.Unlock()

	ri := rpcinfo.GetRPCInfo(ctx)
	addr := ri.From().Address().String()

	if l.current[addr] > 0 {
		l.current[addr]--
		l.totalCnt--
	}

	if l.current[addr] == 0 {
		delete(l.current, addr)
	}
}

func (l *connectionLimiter) Status(ctx context.Context) (limit, occupied int) {
	l.mu.Lock()
	defer l.mu.Unlock()

	return l.limit, l.totalCnt
}
