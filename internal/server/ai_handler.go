package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/hkjang/ssak/internal/httpx"
)

func (s *Server) aiChat(w http.ResponseWriter, r *http.Request) {
	bundle, err := s.settings.Get(r.Context())
	if err != nil || !bundle.AI.Enabled {
		httpx.Error(w, r, 422, "AI_DISABLED", "관리자 설정에서 AI 연동을 활성화해 주세요.", nil)
		return
	}
	var req struct {
		Messages    []map[string]any `json:"messages"`
		MaxTokens   int              `json:"maxTokens"`
		Temperature *float64         `json:"temperature,omitempty"`
	}
	if !httpx.Decode(w, r, &req, 4<<20) {
		return
	}
	if req.MaxTokens <= 0 {
		req.MaxTokens = bundle.AI.MaxTokens
	}
	if req.MaxTokens > bundle.AI.MaxTokens || req.MaxTokens > 262144 {
		httpx.Error(w, r, 422, "MAX_TOKENS_EXCEEDED", fmt.Sprintf("maxTokens는 %d 이하여야 합니다.", bundle.AI.MaxTokens), nil)
		return
	}
	messages := req.Messages
	if bundle.AI.SystemPrompt != "" {
		messages = append([]map[string]any{{"role": "system", "content": bundle.AI.SystemPrompt}}, messages...)
	}
	payload := map[string]any{"model": bundle.AI.Model, "messages": messages, "stream": true, "max_tokens": req.MaxTokens}
	if req.Temperature != nil {
		payload["temperature"] = *req.Temperature
	}
	body, _ := json.Marshal(payload)
	endpoint := strings.TrimRight(bundle.AI.BaseURL, "/") + "/chat/completions"
	requestCtx, cancel := context.WithTimeout(r.Context(), time.Duration(bundle.AI.RequestTimeoutSec)*time.Second)
	defer cancel()
	upstreamReq, err := http.NewRequestWithContext(requestCtx, "POST", endpoint, bytes.NewReader(body))
	if err != nil {
		serverError(w, r, err)
		return
	}
	secret, err := s.settings.AISecret(r.Context())
	if err != nil {
		serverError(w, r, err)
		return
	}
	upstreamReq.Header.Set("Content-Type", "application/json")
	upstreamReq.Header.Set("Accept", "text/event-stream")
	if secret != "" {
		upstreamReq.Header.Set("Authorization", "Bearer "+secret)
	}
	client := &http.Client{Timeout: 0}
	resp, err := client.Do(upstreamReq)
	if err != nil {
		httpx.Error(w, r, 502, "AI_UPSTREAM_ERROR", "AI 서비스에 연결하지 못했습니다.", err.Error())
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 65536))
		httpx.Error(w, r, 502, "AI_UPSTREAM_ERROR", fmt.Sprintf("AI 서비스가 %d 응답을 반환했습니다.", resp.StatusCode), string(data))
		return
	}
	w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
	if w.Header().Get("Content-Type") == "" {
		w.Header().Set("Content-Type", "text/event-stream")
	}
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(200)
	flusher, _ := w.(http.Flusher)
	buffer := make([]byte, 32*1024)
	for {
		n, readErr := resp.Body.Read(buffer)
		if n > 0 {
			if _, err := w.Write(buffer[:n]); err != nil {
				return
			}
			if flusher != nil {
				flusher.Flush()
			}
		}
		if readErr != nil {
			return
		}
	}
}
