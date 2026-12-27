package fulfillmenthttp

import (
	"errors"
	"strings"

	fulfillmentapp "github.com/dujiao-next/internal/modules/fulfillment/application"
	"github.com/dujiao-next/internal/platform/http/ginutil"
	"github.com/dujiao-next/internal/platform/http/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// PublicHandler 处理 UUID 交付页接口。
type PublicHandler struct {
	service *fulfillmentapp.Service
}

func NewPublicHandler(service *fulfillmentapp.Service) *PublicHandler {
	if service == nil {
		panic("fulfillment public handler: service is nil")
	}
	return &PublicHandler{service: service}
}

func (h *PublicHandler) GetDeliveryState(c *gin.Context) {
	token, ok := parseDeliveryToken(c)
	if !ok {
		return
	}
	state, err := h.service.GetDeliveryState(c.Request.Context(), token)
	if err != nil {
		h.respondError(c, err)
		return
	}
	h.noStore(c)
	response.Success(c, state)
}

func (h *PublicHandler) OpenCode(c *gin.Context) {
	token, ok := parseDeliveryToken(c)
	if !ok {
		return
	}
	if err := h.service.OpenDeliveryCode(c.Request.Context(), token); err != nil {
		h.respondError(c, err)
		return
	}
	h.noStore(c)
	response.Success(c, gin.H{"opened": true})
}

func (h *PublicHandler) CloseCode(c *gin.Context) {
	token, ok := parseDeliveryToken(c)
	if !ok {
		return
	}
	if err := h.service.CloseDeliveryCode(c.Request.Context(), token); err != nil {
		h.respondError(c, err)
		return
	}
	h.noStore(c)
	response.Success(c, gin.H{"closed": true})
}

func (h *PublicHandler) DownloadFile(c *gin.Context) {
	token, ok := parseDeliveryToken(c)
	if !ok {
		return
	}
	file, err := h.service.DownloadDeliveryFile(c.Request.Context(), token, c.Query("format"))
	if err != nil {
		h.respondError(c, err)
		return
	}
	h.noStore(c)
	c.Data(200, file.ContentType, file.Body)
}

func (h *PublicHandler) respondError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, fulfillmentapp.ErrDeliveryLinkNotFound):
		ginutil.RespondError(c, response.CodeNotFound, "error.fulfillment_not_found", nil)
	case errors.Is(err, fulfillmentapp.ErrDeliveryDownloadsOff):
		ginutil.RespondError(c, response.CodeForbidden, "error.fulfillment_download_blocked", nil)
	case errors.Is(err, fulfillmentapp.ErrDeliveryFormatInvalid):
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
	default:
		ginutil.RespondError(c, response.CodeInternal, "error.internal_server_error", err)
	}
}

func (h *PublicHandler) noStore(c *gin.Context) {
	c.Header("Cache-Control", "no-store, no-cache, must-revalidate, private")
	c.Header("Pragma", "no-cache")
	c.Header("Referrer-Policy", "no-referrer")
}

func parseDeliveryToken(c *gin.Context) (string, bool) {
	token := strings.TrimSpace(c.Param("token"))
	if _, err := uuid.Parse(token); err != nil {
		ginutil.RespondError(c, response.CodeNotFound, "error.fulfillment_not_found", nil)
		return "", false
	}
	return token, true
}
