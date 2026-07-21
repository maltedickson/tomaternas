package middleware

import (
	"context"
	"net/http"
)

func PathMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), PathContextKey, r.URL.Path)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func GetPath(ctx context.Context) string {
	path, ok := ctx.Value(PathContextKey).(string)
	if !ok {
		panic("expected path in context")
	}
	return path
}
