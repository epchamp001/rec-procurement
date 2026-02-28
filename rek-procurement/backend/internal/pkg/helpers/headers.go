package helpers

import (
	"strings"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
)

func IncomingHeaderMatcher(key string) (string, bool) {
	switch strings.ToLower(key) {
	case "authorization":
		return "authorization", true
	default:
		return runtime.DefaultHeaderMatcher(key)
	}
}

func First(v []string) string {
	if len(v) > 0 {
		return v[0]
	}
	return ""
}

func ParseBearer(h string) (string, bool) {
	s := strings.TrimSpace(h)
	if s == "" {
		return "", false
	}
	parts := strings.Fields(s)
	if len(parts) == 1 {
		return parts[0], true
	}
	if strings.EqualFold(parts[0], "Bearer") && len(parts) > 1 && parts[1] != "" {
		return parts[1], true
	}
	return "", false
}
