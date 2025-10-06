package server

import (
	"context"
	"fmt"
	"strings"

	grpclogging "github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/logging"
	"github.com/sirupsen/logrus"
)

func getLoggerOpts() []grpclogging.Option {
	switch logrus.StandardLogger().GetLevel() {
	case logrus.DebugLevel, logrus.TraceLevel:
		return []grpclogging.Option{
			grpclogging.WithLogOnEvents(
				grpclogging.StartCall,
				grpclogging.FinishCall,
				grpclogging.PayloadReceived,
				grpclogging.PayloadSent,
			),
		}
	default:
		return nil
	}
}

// interceptorLogger adapts logrus logger to interceptor logger.
// This code is simple enough to be copied and not imported.
//
// TODO romanegunkov: interceptorLogger should be placed in the common area.
func interceptorLogger(l logrus.FieldLogger) grpclogging.Logger {
	return grpclogging.LoggerFunc(func(_ context.Context, lvl grpclogging.Level, msg string, fields ...any) {
		f := make(map[string]any, len(fields)/2)
		i := grpclogging.Fields(fields).Iterator()
		for i.Next() {
			k, v := i.At()
			f[k] = v

			if k == "grpc.request.content" || k == "grpc.response.content" {
				vString := strings.ToLower(fmt.Sprint(v))
				if strings.Contains(vString, "password") || strings.Contains(vString, "token") {
					f[k] = "** masked **"
				}
			}
		}
		l := l.WithFields(f)

		switch lvl {
		case grpclogging.LevelDebug:
			l.Debug(msg)
		case grpclogging.LevelInfo:
			l.Info(msg)
		case grpclogging.LevelWarn:
			l.Warn(msg)
		case grpclogging.LevelError:
			l.Error(msg)
		default:
			l.Errorf("unknown level %v, %v", lvl, msg)
		}
	})
}
