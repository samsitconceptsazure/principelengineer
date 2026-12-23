package platform

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"log/slog"
	"net"
	"os"
	"regexp"
	"strings"
	"time"
)

var skuRE = regexp.MustCompile("^[A-Z0-9][A-Z0-9_-]{2,31}$")
var keyRE = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9_-]{7,63}$")
var idRE = regexp.MustCompile("^[a-f0-9]{24}$")

type requestIDKey struct{}

func SKU(s string) (string, error) {
	s = strings.ToUpper(strings.TrimSpace(s))
	if !skuRE.MatchString(s) {
		return "", status.Error(codes.InvalidArgument, "invalid SKU (3–32 ASCII letters, numbers, hyphen or underscore)")
	}
	return s, nil
}
func Key(s string) (string, error) {
	s = strings.TrimSpace(s)
	if !keyRE.MatchString(s) {
		return "", status.Error(codes.InvalidArgument, "order_key must have 8–64 ASCII letters, numbers, hyphen or underscore")
	}
	return s, nil
}
func Quantity(q int32) error {
	if q < 1 || q > 1000 {
		return status.Error(codes.InvalidArgument, "quantity must be 1–1000")
	}
	return nil
}
func Limit(q int32) (int32, error) {
	if q == 0 {
		return 50, nil
	}
	if q < 1 || q > 100 {
		return 0, status.Error(codes.InvalidArgument, "limit must be 1–100")
	}
	return q, nil
}
func NewID() string {
	var b [12]byte
	if _, e := rand.Read(b[:]); e != nil {
		panic("random source unavailable")
	}
	return hex.EncodeToString(b[:])
}
func WithID(ctx context.Context, id string) context.Context {
	if !idRE.MatchString(id) {
		id = NewID()
	}
	return context.WithValue(ctx, requestIDKey{}, id)
}
func ID(ctx context.Context) string {
	v, _ := ctx.Value(requestIDKey{}).(string)
	if v == "" {
		return NewID()
	}
	return v
}
func EqualToken(header, token string) bool {
	return subtle.ConstantTimeCompare([]byte(header), []byte("Bearer "+token)) == 1
}
func Env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
func RequireToken(k string) (string, error) {
	v := os.Getenv(k)
	if len(v) < 16 || len(v) > 128 || strings.ContainsAny(v, " \r\n\t") {
		return "", fmt.Errorf("%s must contain 16–128 non-whitespace local-only characters", k)
	}
	return v, nil
}
func DB(ctx context.Context, url string) (*pgxpool.Pool, error) {
	if url == "" {
		return nil, errors.New("DATABASE_URL required")
	}
	cfg, e := pgxpool.ParseConfig(url)
	if e != nil {
		return nil, errors.New("invalid DATABASE_URL")
	}
	cfg.MaxConns = 12
	cfg.MinConns = 0
	cfg.ConnConfig.ConnectTimeout = 3 * time.Second
	return pgxpool.NewWithConfig(ctx, cfg)
}
func DataError(ctx context.Context, e error) error {
	if errors.Is(e, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return status.Error(codes.DeadlineExceeded, "database operation timed out")
	}
	if errors.Is(e, context.Canceled) || errors.Is(ctx.Err(), context.Canceled) {
		return status.Error(codes.Canceled, "operation canceled")
	}
	slog.Warn("data_error", "request_id", ID(ctx), "type", fmt.Sprintf("%T", e))
	return status.Error(codes.Unavailable, "service database unavailable")
}
func UpstreamError(e error) error {
	switch status.Code(e) {
	case codes.DeadlineExceeded:
		return status.Error(codes.DeadlineExceeded, "dependency deadline exceeded; retry same order key")
	case codes.Canceled:
		return status.Error(codes.Canceled, "dependency canceled; query order by key")
	default:
		return status.Error(codes.Unavailable, "dependency unavailable; retry same order key")
	}
}
func Server(token string) *grpc.Server {
	return grpc.NewServer(grpc.MaxRecvMsgSize(64*1024), grpc.MaxSendMsgSize(1024*1024), grpc.UnaryInterceptor(func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		md, _ := metadata.FromIncomingContext(ctx)
		id := ""
		if v := md.Get("x-request-id"); len(v) == 1 {
			id = v[0]
		}
		ctx = WithID(ctx, id)
		_ = grpc.SetHeader(ctx, metadata.Pairs("x-request-id", ID(ctx)))
		start := time.Now()
		defer func() {
			if recover() != nil {
				err = status.Error(codes.Internal, "internal error")
				resp = nil
			}
			slog.Info("grpc_request", "request_id", ID(ctx), "method", info.FullMethod, "code", status.Code(err).String(), "duration_ms", time.Since(start).Milliseconds())
		}()
		// Health checks disclose serving status only; all business unary methods authenticate.
		if info.FullMethod != "/grpc.health.v1.Health/Check" {
			v := md.Get("authorization")
			if len(v) != 1 || !EqualToken(v[0], token) {
				return nil, status.Error(codes.Unauthenticated, "missing or invalid internal bearer token")
			}
		}
		ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
		defer cancel()
		return handler(ctx, req)
	}))
}
func Client(target, token string) (*grpc.ClientConn, error) {
	// Deliberate plaintext transport for loopback/local bridge only; no production security claim.
	return grpc.NewClient(target, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(1024*1024)), grpc.WithUnaryInterceptor(func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoke grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		md, _ := metadata.FromOutgoingContext(ctx)
		md = md.Copy()
		md.Set("authorization", "Bearer "+token)
		md.Set("x-request-id", ID(ctx))
		ctx = metadata.NewOutgoingContext(ctx, md)
		return invoke(ctx, method, req, reply, cc, opts...)
	}))
}

type DBHealth struct {
	healthpb.UnimplementedHealthServer
	Pool  *pgxpool.Pool
	Table string
}

func (h DBHealth) Check(ctx context.Context, _ *healthpb.HealthCheckRequest) (*healthpb.HealthCheckResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 1200*time.Millisecond)
	defer cancel()
	var ready bool
	e := h.Pool.QueryRow(ctx, "SELECT to_regclass($1) IS NOT NULL", h.Table).Scan(&ready)
	state := healthpb.HealthCheckResponse_NOT_SERVING
	if e == nil && ready {
		state = healthpb.HealthCheckResponse_SERVING
	}
	return &healthpb.HealthCheckResponse{Status: state}, nil
}
func Serve(ctx context.Context, addr string, s *grpc.Server) error {
	l, e := net.Listen("tcp", addr)
	if e != nil {
		return e
	}
	errc := make(chan error, 1)
	go func() { slog.Info("grpc_listening", "address", addr); errc <- s.Serve(l) }()
	select {
	case e = <-errc:
		if !errors.Is(e, grpc.ErrServerStopped) {
			return e
		}
		return nil
	case <-ctx.Done():
		done := make(chan struct{})
		go func() { s.GracefulStop(); close(done) }()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			s.Stop()
			<-done
		}
		return nil
	}
}
