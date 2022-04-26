package logging


import (
        "context"
        "github.com/gin-gonic/gin"
        "github.com/google/uuid"
        "github.com/rs/zerolog"
)

const traceId = "traceId"
const spanId = "spanId"
var traceIdKeys = []string{"X-B3-Traceid", "X-Request-ID"}

type traceLogger struct {
        logger zerolog.Logger
        ctx    context.Context
}

func Trace() gin.HandlerFunc {
        return func(ctx *gin.Context) {
                // 从header里面拿 trace-id
                var traceId string
                for _, headKey := range traceIdKeys {
                        traceId = ctx.GetHeader(headKey)
                        if traceId != "" {
                                break
                        }
                }

                if traceId == "" {
                        // 没有则创建
                        traceId = uuid.New().String()
                }
                ctx.Set(traceId, traceId)
                ctx.Header(traceId, traceId)
                ctx.Next()
        }
}

func (l *traceLogger) Debug() *zerolog.Event {
        traceID := traceIdFromCtx(l.ctx)
        spanID := spanIdFromCtx(l.ctx)
        return logger.Debug().Caller().Str(goroutineId, GetGoroutineId()).
                Str(traceId, traceID).Str(spanId, spanID)
}

func (l *traceLogger) Info() *zerolog.Event {
        traceID := traceIdFromCtx(l.ctx)
        spanID := spanIdFromCtx(l.ctx)
        return logger.Info().Caller().Str(goroutineId, GetGoroutineId()).
                Str(traceId, traceID).Str(spanId, spanID)
}

func (l *traceLogger) Warn() *zerolog.Event {
        traceID := traceIdFromCtx(l.ctx)
        spanID := spanIdFromCtx(l.ctx)
        return logger.Warn().Caller().Str(goroutineId, GetGoroutineId()).
                Str(traceId, traceID).Str(spanId, spanID)
}

func (l *traceLogger) Error(err error) *zerolog.Event {
        traceID := traceIdFromCtx(l.ctx)
        spanID := spanIdFromCtx(l.ctx)

        return logger.Err(err).Caller().Str(goroutineId, GetGoroutineId()).
                Str(traceId, traceID).Str(spanId, spanID)
}

func (l *traceLogger) Fatal() *zerolog.Event {
        traceID := traceIdFromCtx(l.ctx)
        spanID := spanIdFromCtx(l.ctx)

        return logger.Fatal().Caller().Str(goroutineId, GetGoroutineId()).
                Str(traceId, traceID).Str(spanId, spanID)
}

func WithContext(ctx context.Context) *traceLogger {
        return &traceLogger{
                logger: logger,
                ctx:    ctx,
        }
}

func spanIdFromCtx(ctx context.Context) string {
        xTraceId, ok := ctx.Value(spanId).(string)
        if ok {
                return xTraceId
        }

        return ""
}

func traceIdFromCtx(ctx context.Context) string {
        xSpanId, ok := ctx.Value(traceId).(string)
        if ok {
                return xSpanId
        }

        return ""
}

