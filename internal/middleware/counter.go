package middleware

import (
	"context"
	"net/http"
	"sync/atomic"
)

func CounterMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var counter uint64 = 0
		ctx := context.WithValue(r.Context(), CounterContextKey, &counter)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func GetNextCount(ctx context.Context) uint64 {
	val := ctx.Value(CounterContextKey)
	if val == nil {
		panic("counter is nil")
	}
	counter, ok := val.(*uint64)
	if !ok {
		panic("counter is not *uint64")
	}
	return atomic.AddUint64(counter, 1)
}
