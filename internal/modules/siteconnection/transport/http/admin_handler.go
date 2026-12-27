package siteconnectionhttp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	ginutil "github.com/dujiao-next/internal/platform/http/ginutil"

	siteconnectionapp "github.com/dujiao-next/internal/modules/siteconnection/application"
	siteconnectioncontract "github.com/dujiao-next/internal/modules/siteconnection/contract"
	siteconnectiondomain "github.com/dujiao-next/internal/modules/siteconnection/domain"
	"github.com/dujiao-next/internal/platform/http/response"

	"github.com/gin-gonic/gin"
)

// AdminService 是后台站点对接连接端口。
type AdminService interface {
	List(filter siteconnectioncontract.ListFilter) ([]siteconnectiondomain.Connection, int64, error)
	GetByID(id uint) (*siteconnectiondomain.Connection, error)
	Create(input siteconnectionapp.CreateInput) (*siteconnectiondomain.Connection, error)
	Update(id uint, input siteconnectionapp.UpdateInput) (*siteconnectiondomain.Connection, error)
	Delete(id uint) error
	Ping(id uint) (*siteconnectionapp.PingResult, error)
	RefreshExchangeRate(id uint, quoteCurrency string) (*siteconnectionapp.ExchangeRateResult, error)
	SetStatus(id uint, status string) error
}

// MarkupReapplier 对连接已映射商品重新应用加价。
type MarkupReapplier interface {
	ReapplyMarkup(connectionID uint) (int, error)
}

// FastAccsService 提供 Fast accs 受限 API 操作。
type FastAccsService interface {
	FastAccsRequest(ctx context.Context, id uint, input siteconnectionapp.FastAccsRequest) (*siteconnectionapp.FastAccsResponse, error)
}

type updateStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

// AdminHandler 处理后台站点对接连接请求。
type AdminHandler struct {
	connections AdminService
	markup      MarkupReapplier
	fastAccs    FastAccsService
}

func NewAdminHandler(connections AdminService, markup MarkupReapplier) *AdminHandler {
	if connections == nil {
		panic("siteconnection admin handler: connections is nil")
	}
	if markup == nil {
		panic("siteconnection admin handler: markup is nil")
	}
	fastAccs, _ := connections.(FastAccsService)
	return &AdminHandler{connections: connections, markup: markup, fastAccs: fastAccs}
}

// GetSiteConnections 获取对接连接列表
func (h *AdminHandler) GetSiteConnections(c *gin.Context) {
	page, pageSize := ginutil.ParsePagination(c)

	conns, total, err := h.connections.List(siteconnectioncontract.ListFilter{
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.connection_fetch_failed", err)
		return
	}

	pagination := response.BuildPagination(page, pageSize, total)
	response.SuccessWithPage(c, conns, pagination)
}

// GetSiteConnection 获取对接连接详情
func (h *AdminHandler) GetSiteConnection(c *gin.Context) {
	id, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", err)
		return
	}

	conn, err := h.connections.GetByID(id)
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.connection_fetch_failed", err)
		return
	}
	if conn == nil {
		ginutil.RespondError(c, response.CodeNotFound, "error.connection_not_found", nil)
		return
	}

	response.Success(c, conn)
}

// CreateSiteConnection 创建对接连接
func (h *AdminHandler) CreateSiteConnection(c *gin.Context) {
	var input siteconnectionapp.CreateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", err)
		return
	}

	conn, err := h.connections.Create(input)
	if err != nil {
		if errors.Is(err, siteconnectioncontract.ErrInvalid) {
			ginutil.RespondError(c, response.CodeBadRequest, "error.connection_invalid", nil)
			return
		}
		ginutil.RespondError(c, response.CodeInternal, "error.connection_create_failed", err)
		return
	}

	response.Success(c, conn)
}

// UpdateSiteConnection 更新对接连接
func (h *AdminHandler) UpdateSiteConnection(c *gin.Context) {
	id, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", err)
		return
	}

	var input siteconnectionapp.UpdateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", err)
		return
	}

	conn, err := h.connections.Update(id, input)
	if err != nil {
		if errors.Is(err, siteconnectioncontract.ErrNotFound) {
			ginutil.RespondError(c, response.CodeNotFound, "error.connection_not_found", nil)
			return
		}
		ginutil.RespondError(c, response.CodeInternal, "error.connection_update_failed", err)
		return
	}

	response.Success(c, conn)
}

// DeleteSiteConnection 删除对接连接
func (h *AdminHandler) DeleteSiteConnection(c *gin.Context) {
	id, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", err)
		return
	}

	if err := h.connections.Delete(id); err != nil {
		if errors.Is(err, siteconnectioncontract.ErrNotFound) {
			ginutil.RespondError(c, response.CodeNotFound, "error.connection_not_found", nil)
			return
		}
		ginutil.RespondError(c, response.CodeInternal, "error.connection_delete_failed", err)
		return
	}

	response.Success(c, gin.H{"deleted": true})
}

// PingSiteConnection 测试对接连接
func (h *AdminHandler) PingSiteConnection(c *gin.Context) {
	id, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", err)
		return
	}

	result, err := h.connections.Ping(id)
	if err != nil {
		if errors.Is(err, siteconnectioncontract.ErrNotFound) {
			ginutil.RespondError(c, response.CodeNotFound, "error.connection_not_found", nil)
			return
		}
		ginutil.RespondErrorWithMsg(c, response.CodeBadGateway, err.Error(), err)
		return
	}

	response.Success(c, result)
}

// RefreshExchangeRate 获取上游币种到本地币种的最新汇率，并重算已映射商品价格。
func (h *AdminHandler) RefreshExchangeRate(c *gin.Context) {
	id, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", err)
		return
	}
	quoteCurrency := strings.TrimSpace(c.DefaultQuery("quote", "CNY"))
	result, err := h.connections.RefreshExchangeRate(id, quoteCurrency)
	if err != nil {
		if errors.Is(err, siteconnectioncontract.ErrNotFound) {
			ginutil.RespondError(c, response.CodeNotFound, "error.connection_not_found", nil)
			return
		}
		ginutil.RespondErrorWithMsg(c, response.CodeBadGateway, err.Error(), err)
		return
	}
	response.Success(c, result)
}

// ReapplyConnectionMarkup 对连接的所有映射商品重新应用加价规则
func (h *AdminHandler) ReapplyConnectionMarkup(c *gin.Context) {
	id, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", err)
		return
	}

	count, err := h.markup.ReapplyMarkup(id)
	if err != nil {
		if errors.Is(err, siteconnectioncontract.ErrNotFound) {
			ginutil.RespondError(c, response.CodeNotFound, "error.connection_not_found", nil)
			return
		}
		ginutil.RespondError(c, response.CodeInternal, "error.reapply_markup_failed", err)
		return
	}

	response.Success(c, gin.H{"updated_products": count})
}

// UpdateSiteConnectionStatus 更新连接状态
func (h *AdminHandler) UpdateSiteConnectionStatus(c *gin.Context) {
	id, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", err)
		return
	}

	var req updateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}

	if err := h.connections.SetStatus(id, req.Status); err != nil {
		if errors.Is(err, siteconnectioncontract.ErrNotFound) {
			ginutil.RespondError(c, response.CodeNotFound, "error.connection_not_found", nil)
			return
		}
		ginutil.RespondError(c, response.CodeInternal, "error.connection_update_failed", err)
		return
	}

	response.Success(c, gin.H{"updated": true})
}

// FastAccsAction 执行后台 Fast accs 控制台中的白名单操作。
func (h *AdminHandler) FastAccsAction(c *gin.Context) {
	if h.fastAccs == nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.connection_invalid", nil)
		return
	}
	id, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", err)
		return
	}
	var input siteconnectionapp.FastAccsRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", err)
		return
	}
	result, err := h.fastAccs.FastAccsRequest(c.Request.Context(), id, input)
	if err != nil {
		if errors.Is(err, siteconnectioncontract.ErrNotFound) {
			ginutil.RespondError(c, response.CodeNotFound, "error.connection_not_found", nil)
			return
		}
		if errors.Is(err, siteconnectioncontract.ErrInvalid) {
			ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
			return
		}
		ginutil.RespondErrorWithMsg(c, response.CodeInternal, err.Error(), err)
		return
	}
	if input.Action == "order_files" || input.Action == "account_files" {
		format := strings.TrimSpace(input.Query["format"])
		filename := fmt.Sprintf("fast-accs-%s-%s.zip", input.Action, format)
		if format == "txt" {
			filename = fmt.Sprintf("fast-accs-%s.txt", input.Action)
		}
		c.Header("Content-Disposition", `attachment; filename="`+filename+`"`)
		c.Data(http.StatusOK, result.ContentType, result.Body)
		return
	}
	var body any
	if len(result.Body) > 0 {
		if err := json.Unmarshal(result.Body, &body); err != nil {
			ginutil.RespondErrorWithMsg(c, response.CodeInternal, "Invalid Fast accs JSON response", err)
			return
		}
	}
	response.Success(c, gin.H{"result": body, "test_mode": result.TestMode})
}
