package interceptor

import (
	"context"
	"strings"

	authv1 "github.com/kurnhyalcantara/koer-base-protobuf/gen/go/auth-service/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// AuthInterceptor validates bearer tokens by calling the AuthService via gRPC.
// Cross-service coupling is limited to the shared proto contract — no shared code.
type AuthInterceptor struct {
	authClient    authv1.AuthServiceClient
	publicMethods map[string]bool // full method paths that skip auth
}

func NewAuthInterceptor(authClient authv1.AuthServiceClient, publicMethods []string) *AuthInterceptor {
	pm := make(map[string]bool, len(publicMethods))
	for _, m := range publicMethods {
		if m != "" {
			pm[m] = true
		}
	}
	return &AuthInterceptor{
		authClient:    authClient,
		publicMethods: pm,
	}
}

// Unary returns a unary server interceptor that enforces auth.
func (a *AuthInterceptor) Unary() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if a.publicMethods[info.FullMethod] {
			return handler(ctx, req)
		}
		if err := a.authorize(ctx); err != nil {
			return nil, err
		}
		return handler(ctx, req)
	}
}

// Stream returns a stream server interceptor that enforces auth.
func (a *AuthInterceptor) Stream() grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		if a.publicMethods[info.FullMethod] {
			return handler(srv, ss)
		}
		if err := a.authorize(ss.Context()); err != nil {
			return err
		}
		return handler(srv, ss)
	}
}

func (a *AuthInterceptor) authorize(ctx context.Context) error {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return status.Error(codes.Unauthenticated, "missing metadata")
	}

	values := md.Get("authorization")
	if len(values) == 0 {
		return status.Error(codes.Unauthenticated, "missing authorization header")
	}

	token := strings.TrimPrefix(values[0], "Bearer ")

	resp, err := a.authClient.ValidateToken(ctx, &authv1.ValidateTokenRequest{Token: token})
	if err != nil {
		return status.Errorf(codes.Unauthenticated, "token validation failed: %v", err)
	}
	if !resp.IsValid {
		return status.Error(codes.Unauthenticated, "invalid token")
	}

	return nil
}
