package csrf

import "context"

type ctxKey struct{}

// WithToken stores the request's CSRF token.
func WithToken(ctx context.Context, token string) context.Context {
	return context.WithValue(ctx, ctxKey{}, token)
}

// Token returns the CSRF token stored by WithToken.
func Token(ctx context.Context) string {
	token, _ := ctx.Value(ctxKey{}).(string)
	return token
}
