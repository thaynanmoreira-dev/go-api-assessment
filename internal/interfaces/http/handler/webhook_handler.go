package handler

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"mundoinvest/internal/domain/apperr"
	"mundoinvest/internal/usecase"
)

// WebhookHandler exposes Pipefy webhook endpoints.
type WebhookHandler struct {
	processWebhook *usecase.ProcessWebhookUseCase
}

// NewWebhookHandler wires the handler dependencies.
func NewWebhookHandler(processWebhook *usecase.ProcessWebhookUseCase) *WebhookHandler {
	return &WebhookHandler{processWebhook: processWebhook}
}

// CardUpdated handles POST /webhooks/pipefy/card-updated.
func (h *WebhookHandler) CardUpdated(c *gin.Context) {
	var in usecase.ProcessWebhookInput
	if err := c.ShouldBindJSON(&in); err != nil {
		_ = c.Error(fmt.Errorf("%w: %v", apperr.ErrValidation, err))
		return
	}

	out, err := h.processWebhook.Execute(c.Request.Context(), in)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, out)
}
