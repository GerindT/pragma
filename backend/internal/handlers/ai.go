package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	ai2 "github.com/pyramid-backstage/backend/internal/ai"
	"github.com/pyramid-backstage/backend/internal/middleware"
)

type AIHandler struct{ db *pgxpool.Pool }

func RegisterAIRoutes(r *gin.RouterGroup, db *pgxpool.Pool) {
	h := &AIHandler{db: db}
	// Generous defaults for demos; override with AI_STAFF_RATE_LIMIT / AI_CUSTOMER_RATE_LIMIT.
	// Set AI_RATE_LIMIT_DISABLED=true to turn off AI throttling entirely.
	r.POST("/ai/chat", middleware.OptionalRateLimit("ai-staff", 120, time.Minute, "AI_STAFF_RATE_LIMIT"), h.HandleStaffChat)
	r.POST("/ai/customer/chat", middleware.OptionalRateLimit("ai-customer", 120, time.Minute, "AI_CUSTOMER_RATE_LIMIT"), h.HandleCustomerChat)
}

type AIChatRequest struct {
	Message string `json:"message" binding:"required"`
	Context string `json:"context"`
}

type CustomerAIChatRequest struct {
	Message string            `json:"message" binding:"required"`
	History []ai2.ChatMessage `json:"history"`
	Context ai2.BookingContext `json:"context"`
}

const maxAIMessageLen = 2000
const maxHistoryTurns = 10

func (h *AIHandler) HandleStaffChat(c *gin.Context) {
	var req AIChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "message required"})
		return
	}
	if len(req.Message) > maxAIMessageLen {
		c.JSON(http.StatusBadRequest, gin.H{"error": "message too long"})
		return
	}

	systemPrompt := ai2.StaffSystemPrompt(req.Context)
	messages := []map[string]string{
		{"role": "system", "content": systemPrompt},
		{"role": "user", "content": req.Message},
	}

	reply, err := callDeepSeek(messages, 500, false)
	if err != nil {
		respondAIError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": gin.H{"reply": reply}})
}

func (h *AIHandler) HandleCustomerChat(c *gin.Context) {
	var req CustomerAIChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "message required"})
		return
	}
	if len(req.Message) > maxAIMessageLen {
		c.JSON(http.StatusBadRequest, gin.H{"error": "message too long"})
		return
	}

	enriched, availJSON := ai2.EnrichBookingContext(c.Request.Context(), h.db, req.Context)
	systemPrompt := ai2.CustomerSystemPrompt(req.Context, enriched)

	messages := []map[string]string{
		{"role": "system", "content": systemPrompt},
	}

	history := req.History
	if len(history) > maxHistoryTurns {
		history = history[len(history)-maxHistoryTurns:]
	}
	for _, m := range history {
		role := strings.TrimSpace(m.Role)
		if role != "user" && role != "assistant" {
			continue
		}
		if strings.TrimSpace(m.Content) == "" {
			continue
		}
		messages = append(messages, map[string]string{"role": role, "content": m.Content})
	}
	messages = append(messages, map[string]string{"role": "user", "content": req.Message})

	maxTokens := 800
	if v := os.Getenv("DEEPSEEK_CUSTOMER_MAX_TOKENS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			maxTokens = n
		}
	}

	raw, err := callDeepSeek(messages, maxTokens, true)
	if err != nil {
		respondAIError(c, err)
		return
	}

	resp := parseCustomerResponse(raw)
	log.Printf("AI customer chat ip=%s stage=%s space=%d", c.ClientIP(), req.Context.Stage, req.Context.SpaceID)

	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"reply":        resp.Reply,
			"actions":      resp.Actions,
			"availability": json.RawMessage(availJSON),
		},
	})
}

func respondAIError(c *gin.Context, err error) {
	msg := err.Error()
	if strings.Contains(msg, "not configured") {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": msg})
		return
	}
	c.JSON(http.StatusInternalServerError, gin.H{"error": msg})
}

func parseCustomerResponse(raw string) ai2.CustomerChatResponse {
	raw = strings.TrimSpace(raw)
	// Strip markdown fences if model wraps JSON
	if strings.HasPrefix(raw, "```") {
		if idx := strings.Index(raw, "\n"); idx >= 0 {
			raw = raw[idx+1:]
		}
		raw = strings.TrimPrefix(raw, "json")
		raw = strings.TrimSpace(raw)
		if end := strings.LastIndex(raw, "```"); end >= 0 {
			raw = raw[:end]
		}
	}

	var parsed ai2.CustomerChatResponse
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return ai2.CustomerChatResponse{Reply: raw, Actions: []ai2.Action{}}
	}
	if parsed.Actions == nil {
		parsed.Actions = []ai2.Action{}
	}
	if parsed.Reply == "" {
		parsed.Reply = raw
	}
	return parsed
}

func callDeepSeek(messages []map[string]string, maxTokens int, jsonMode bool) (string, error) {
	apiKey := os.Getenv("DEEPSEEK_API_KEY")
	if apiKey == "" {
		return "", fmt.Errorf("AI helper not configured. Set DEEPSEEK_API_KEY in .env.")
	}

	body := map[string]interface{}{
		"model":       "deepseek-chat",
		"messages":    messages,
		"max_tokens":  maxTokens,
		"temperature": 0.7,
	}
	if jsonMode {
		body["response_format"] = map[string]string{"type": "json_object"}
	}

	jsonBody, _ := json.Marshal(body)
	client := &http.Client{Timeout: 30 * time.Second}
	httpReq, err := http.NewRequest("POST", "https://api.deepseek.com/v1/chat/completions", bytes.NewReader(jsonBody))
	if err != nil {
		return "", fmt.Errorf("AI service unavailable")
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := client.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("AI service unavailable. Please try again.")
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("AI response error. Please try again.")
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil || len(result.Choices) == 0 {
		return "", fmt.Errorf("AI response error. Please try again.")
	}
	return result.Choices[0].Message.Content, nil
}
