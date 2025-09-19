package api

import "context"

type ctxKey string

const reqIDKey ctxKey = "req_id"

func NewCtxWithReqID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, reqIDKey, id)
}
func GetReqID(ctx context.Context) string {
	if v, ok := ctx.Value(reqIDKey).(string); ok { return v }
	return ""
}
