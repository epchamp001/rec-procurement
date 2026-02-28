package helpers

import (
	"google.golang.org/grpc"
)

func FilterUnaryNil(xs []grpc.UnaryServerInterceptor) []grpc.UnaryServerInterceptor {
	out := xs[:0]
	for _, x := range xs {
		if x != nil {
			out = append(out, x)
		}
	}
	return out
}

func FilterStreamNil(xs []grpc.StreamServerInterceptor) []grpc.StreamServerInterceptor {
	out := xs[:0]
	for _, x := range xs {
		if x != nil {
			out = append(out, x)
		}
	}
	return out
}
