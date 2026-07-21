package middleware

type contextKey string

const (
	UserContextKey    contextKey = "user"
	PathContextKey    contextKey = "path"
	CounterContextKey contextKey = "counter"
)
