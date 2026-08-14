package httpx

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"
)

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
	TraceID string `json:"traceId"`
}

type errorEnvelope struct {
	Error APIError `json:"error"`
}

func JSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func Error(w http.ResponseWriter, r *http.Request, status int, code, message string, details any) {
	traceID := TraceID(r.Context())
	JSON(w, status, errorEnvelope{Error: APIError{Code: code, Message: message, Details: details, TraceID: traceID}})
}

func Decode(w http.ResponseWriter, r *http.Request, dst any, maxBytes int64) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		Error(w, r, http.StatusBadRequest, "INVALID_JSON", "요청 본문을 확인해 주세요.", err.Error())
		return false
	}
	return true
}

type contextKey string

const traceKey contextKey = "trace-id"

func TraceID(ctx interface{ Value(any) any }) string {
	if value, ok := ctx.Value(traceKey).(string); ok {
		return value
	}
	return "unknown"
}

func RequestContext(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		traceID := strings.TrimSpace(r.Header.Get("X-Request-ID"))
		if traceparent := strings.TrimSpace(r.Header.Get("traceparent")); len(traceparent) >= 55 {
			parts := strings.Split(traceparent, "-")
			if len(parts) >= 4 && len(parts[1]) == 32 {
				traceID = parts[1]
			}
		}
		if len(traceID) != 32 || !isHex(traceID) {
			buf := make([]byte, 16)
			_, _ = rand.Read(buf)
			traceID = hex.EncodeToString(buf)
		}
		ctx := context.WithValue(r.Context(), traceKey, traceID)
		w.Header().Set("X-Request-ID", traceID)
		w.Header().Set("traceparent", "00-"+traceID+"-0000000000000000-01")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func isHex(value string) bool { _, err := hex.DecodeString(value); return err == nil }

func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				slog.Error("request panic", "panic", recovered, "trace_id", TraceID(r.Context()), "stack", string(debug.Stack()))
				Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "요청 처리 중 오류가 발생했습니다.", nil)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func IsNotFound(err error) bool { return errors.Is(err, ErrNotFound) }

var ErrNotFound = errors.New("not found")
