package middleware

import (
	"context"
	"errors"
	"net/http"

	"connectrpc.com/connect"
	"github.com/bufbuild/protovalidate-go"
	"github.com/opticoder/ctx-log/go/ctx_log"
	"google.golang.org/protobuf/proto"
)

var logging = ctx_log.GetLogger(nil)

// LoggingInterceptor logs incoming ConnectRPC requests.
type LoggingInterceptor struct{}

func NewLoggingInterceptor() *LoggingInterceptor { return &LoggingInterceptor{} }

func (l *LoggingInterceptor) WrapUnary(next connect.UnaryFunc) connect.UnaryFunc {
	return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
		spec := req.Spec()
		peer := req.Peer()
		logger := logging.WithCtxFields(ctx)
		ctx = logger.SetCtxField(ctx, "method", spec.Procedure)
		logger.Debugf("Incoming request from: %s, protocol: %s", peer.Addr, peer.Protocol)
		return next(ctx, req)
	}
}

func (l *LoggingInterceptor) WrapStreamingHandler(next connect.StreamingHandlerFunc) connect.StreamingHandlerFunc {
	return func(ctx context.Context, conn connect.StreamingHandlerConn) error {
		spec := conn.Spec()
		peer := conn.Peer()
		logger := logging.WithCtxFields(ctx)
		ctx = logger.SetCtxField(ctx, "method", spec.Procedure)
		logger.Debugf("Incoming stream from: %s, protocol: %s", peer.Addr, peer.Protocol)
		return next(ctx, conn)
	}
}

func (l *LoggingInterceptor) WrapStreamingClient(next connect.StreamingClientFunc) connect.StreamingClientFunc {
	return next
}

// ValidateInterceptor validates incoming messages with protovalidate.
type ValidateInterceptor struct{}

func NewValidateInterceptor() *ValidateInterceptor { return &ValidateInterceptor{} }

func (v *ValidateInterceptor) WrapUnary(next connect.UnaryFunc) connect.UnaryFunc {
	return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
		if err := validateMsg(ctx, req.Any()); err != nil {
			return nil, err
		}
		return next(ctx, req)
	}
}

func (v *ValidateInterceptor) WrapStreamingHandler(next connect.StreamingHandlerFunc) connect.StreamingHandlerFunc {
	return func(ctx context.Context, conn connect.StreamingHandlerConn) error {
		return next(ctx, &validatingConn{ctx: ctx, StreamingHandlerConn: conn})
	}
}

func (v *ValidateInterceptor) WrapStreamingClient(next connect.StreamingClientFunc) connect.StreamingClientFunc {
	return next
}

type validatingConn struct {
	ctx context.Context
	connect.StreamingHandlerConn
}

func (c *validatingConn) Receive(m any) error {
	if err := c.StreamingHandlerConn.Receive(m); err != nil {
		return err
	}
	return validateMsg(c.ctx, m)
}

func validateMsg(ctx context.Context, m any) error {
	msg, ok := m.(proto.Message)
	if !ok {
		return errors.New("failed to assert proto.Message")
	}
	if err := protovalidate.Validate(msg); err != nil {
		logging.WithCtxFields(ctx).WithError(err).Warn("Request validation failed")
		return connect.NewError(connect.CodeInvalidArgument, err)
	}
	return nil
}

// NewContentTypeHandler strips charset from Content-Type headers for ConnectRPC compatibility.
func NewContentTypeHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(&contentTypeWriter{ResponseWriter: w}, r)
	})
}

type contentTypeWriter struct {
	http.ResponseWriter
	wroteHeader bool
}

func (w *contentTypeWriter) WriteHeader(statusCode int) {
	if w.wroteHeader {
		return
	}
	w.wroteHeader = true
	if ct := w.Header().Get("Content-Type"); ct != "" {
		if i := len(ct); i > 0 {
			for j := 0; j < i; j++ {
				if ct[j] == ';' {
					w.Header().Set("Content-Type", ct[:j])
					break
				}
			}
		}
	}
	w.ResponseWriter.WriteHeader(statusCode)
}

func (w *contentTypeWriter) Write(b []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}

func (w *contentTypeWriter) Flush() {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}
