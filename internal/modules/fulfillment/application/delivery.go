package application

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	fulfillmentdomain "github.com/dujiao-next/internal/modules/fulfillment/domain"
	"github.com/dujiao-next/internal/shared/jsonmap"

	"github.com/google/uuid"
)

var (
	ErrDeliveryLinkNotFound  = errors.New("delivery link not found")
	ErrDeliveryDownloadsOff  = errors.New("delivery downloads disabled")
	ErrDeliveryFormatInvalid = errors.New("delivery file format invalid")
	ErrDeliveryGateway       = errors.New("delivery gateway failed")
)

var deliveryAccountIDPattern = regexp.MustCompile(`^[1-9][0-9]{0,18}$`)

// DeliveryGateway 是交付页访问上游验证码与文件的最小端口。
// API key 只存在实现端，浏览器不会接触上游凭证。
type DeliveryGateway interface {
	Request(ctx context.Context, connectionID uint, action, resourceID string, query map[string]string) (body []byte, contentType string, err error)
}

// DeliveryState 是公开交付页允许返回的内容，故意不包含手机号和账号 ID。
type DeliveryState struct {
	HasTwoFA       bool           `json:"has_twofa"`
	TwoFA          string         `json:"twofa,omitempty"`
	Phase          string         `json:"phase,omitempty"`
	SecondsLeft    int            `json:"seconds_left,omitempty"`
	Codes          []DeliveryCode `json:"codes"`
	AllowDownloads bool           `json:"allow_downloads"`
}

type DeliveryCode struct {
	Code       string `json:"code"`
	ReceivedAt string `json:"received_at,omitempty"`
}

// DeliveryFile 是在线下载接口的二进制响应。
type DeliveryFile struct {
	Body        []byte
	ContentType string
}

// CreateDeliveryLinks 从上游账号交付数据生成 UUID 交付入口，并把完整“手机号----API 地址”保存到订单交付内容。
func (s *Service) CreateDeliveryLinks(orderID, connectionID, upstreamOrderID uint) error {
	if orderID == 0 || connectionID == 0 || upstreamOrderID == 0 {
		return ErrFulfillmentInvalid
	}
	fulfillment, err := s.fulfillmentRepo.GetByOrderID(orderID)
	if err != nil {
		return fmt.Errorf("load fulfillment: %w", err)
	}
	if fulfillment == nil || len(fulfillment.LogisticsJSON) == 0 {
		return nil
	}

	accounts, defaultDownloads := extractDeliveryAccounts(fulfillment.LogisticsJSON)
	if len(accounts) == 0 {
		if hasRawDeliveryAccountRows(fulfillment.LogisticsJSON) {
			return fmt.Errorf("%w: account rows are missing a valid account ID or phone", ErrDeliveryGateway)
		}
		return nil
	}
	// 回调重试时不重复生成新的地址。
	if strings.Contains(fulfillment.Payload, "/2fa/") {
		return nil
	}

	lines := make([]string, 0, len(accounts))
	baseURL, err := s.deliveryBaseURL()
	if err != nil {
		return err
	}
	now := time.Now()
	for _, account := range accounts {
		if !deliveryAccountIDPattern.MatchString(account.ID) || strings.TrimSpace(account.Phone) == "" {
			continue
		}
		link := &fulfillmentdomain.DeliveryLink{
			FulfillmentID:   fulfillment.ID,
			Token:           uuid.NewString(),
			ConnectionID:    connectionID,
			UpstreamOrderID: upstreamOrderID,
			AccountID:       account.ID,
			Phone:           account.Phone,
			TwoFA:           account.TwoFA,
			Code:            account.Code,
			AllowDownloads:  account.AllowDownloads || defaultDownloads,
			CreatedAt:       now,
		}
		if err := s.fulfillmentRepo.CreateDeliveryLink(link); err != nil {
			return fmt.Errorf("create delivery link: %w", err)
		}
		deliveryURL := "/2fa/" + link.Token
		if baseURL != "" {
			deliveryURL = baseURL + deliveryURL
		}
		lines = append(lines, account.Phone+"----"+deliveryURL)
	}
	if len(lines) == 0 {
		return fmt.Errorf("%w: no account rows could be linked", ErrDeliveryGateway)
	}
	if err := s.fulfillmentRepo.UpdatePayload(fulfillment.ID, strings.Join(lines, "\n")); err != nil {
		return fmt.Errorf("update delivery payload: %w", err)
	}
	return nil
}

func (s *Service) deliveryBaseURL() (string, error) {
	if s.settingService == nil {
		return "", nil
	}
	brand, err := s.settingService.GetSiteBrand()
	if err != nil {
		return "", fmt.Errorf("load site URL: %w", err)
	}
	return strings.TrimRight(strings.TrimSpace(brand.SiteURL), "/"), nil
}

type deliveryAccount struct {
	ID             string
	Phone          string
	TwoFA          string
	Code           string
	AllowDownloads bool
}

func hasRawDeliveryAccountRows(data jsonmap.JSON) bool {
	for _, key := range []string{"accounts", "items"} {
		value := data[key]
		switch rows := value.(type) {
		case []interface{}:
			if len(rows) > 0 {
				return true
			}
		case []map[string]interface{}:
			if len(rows) > 0 {
				return true
			}
		case []jsonmap.JSON:
			if len(rows) > 0 {
				return true
			}
		}
	}
	return false
}

func extractDeliveryAccounts(data jsonmap.JSON) ([]deliveryAccount, bool) {
	defaultDownloads := boolValue(data["allow_downloads"])
	raw := data["accounts"]
	if raw == nil {
		raw = data["items"]
	}
	var rows []interface{}
	switch value := raw.(type) {
	case []interface{}:
		rows = value
	case []map[string]interface{}:
		for _, item := range value {
			rows = append(rows, item)
		}
	case []jsonmap.JSON:
		for _, item := range value {
			rows = append(rows, item)
		}
	default:
		return nil, defaultDownloads
	}
	accounts := make([]deliveryAccount, 0, len(rows))
	for _, row := range rows {
		object, ok := row.(map[string]interface{})
		if !ok {
			if typed, ok := row.(jsonmap.JSON); ok {
				object = map[string]interface{}(typed)
			} else {
				continue
			}
		}
		id := firstString(object, "account_id", "id")
		phone := firstString(object, "phone", "mobile", "number")
		twofa := firstString(object, "twofa", "two_fa", "2fa")
		code := firstString(object, "code", "login_code_value", "login_code")
		if id == "" || phone == "" {
			continue
		}
		accounts = append(accounts, deliveryAccount{
			ID: id, Phone: phone, TwoFA: twofa, Code: code,
			AllowDownloads: boolValue(object["allow_downloads"]),
		})
	}
	return accounts, defaultDownloads
}

func firstString(values map[string]interface{}, keys ...string) string {
	for _, key := range keys {
		value, ok := values[key]
		if !ok {
			continue
		}
		// login_code 在上游订单响应中可能只是“是否支持”的布尔标记，
		// 不能把 true 当成买家的验证码展示。
		if _, isBool := value.(bool); isBool {
			continue
		}
		var text string
		switch number := value.(type) {
		case json.Number:
			text = number.String()
		case float64:
			// GORM 的通用 JSON map 解码会把整数变成 float64；固定格式可避免
			// fmt.Sprint 产出 1.23e+14，导致合法上游账号 ID 无法匹配。
			if math.IsNaN(number) || math.IsInf(number, 0) || math.Trunc(number) != number || math.Abs(number) > 1<<53-1 {
				continue
			}
			text = strconv.FormatFloat(number, 'f', 0, 64)
		case float32:
			if math.IsNaN(float64(number)) || math.IsInf(float64(number), 0) || math.Trunc(float64(number)) != float64(number) {
				continue
			}
			text = strconv.FormatFloat(float64(number), 'f', 0, 32)
		default:
			text = fmt.Sprint(value)
		}
		if text = strings.TrimSpace(text); text != "" && text != "<nil>" {
			return text
		}
	}
	return ""
}

func boolValue(value interface{}) bool {
	switch typed := value.(type) {
	case bool:
		return typed
	case string:
		return strings.EqualFold(strings.TrimSpace(typed), "true") || strings.TrimSpace(typed) == "1"
	default:
		return false
	}
}

func (s *Service) getDeliveryLink(token string) (*fulfillmentdomain.DeliveryLink, error) {
	link, err := s.fulfillmentRepo.GetDeliveryLinkByToken(strings.TrimSpace(token))
	if err != nil {
		return nil, err
	}
	if link == nil || link.RevokedAt != nil {
		return nil, ErrDeliveryLinkNotFound
	}
	return link, nil
}

func (s *Service) GetDeliveryState(ctx context.Context, token string) (*DeliveryState, error) {
	link, err := s.getDeliveryLink(token)
	if err != nil {
		return nil, err
	}
	state := &DeliveryState{
		HasTwoFA:       strings.TrimSpace(link.TwoFA) != "",
		TwoFA:          link.TwoFA,
		Codes:          []DeliveryCode{},
		AllowDownloads: link.AllowDownloads,
	}
	if s.deliveryGateway == nil || link.ConnectionID == 0 {
		if strings.TrimSpace(link.Code) != "" {
			state.Codes = []DeliveryCode{{Code: link.Code}}
		}
		return state, nil
	}
	body, _, err := s.deliveryGateway.Request(ctx, link.ConnectionID, "code_poll", link.AccountID, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrDeliveryGateway, err)
	}
	applyCodeResponse(state, body)
	return state, nil
}

func (s *Service) OpenDeliveryCode(ctx context.Context, token string) error {
	link, err := s.getDeliveryLink(token)
	if err != nil {
		return err
	}
	if s.deliveryGateway == nil || link.ConnectionID == 0 {
		return nil
	}
	if _, _, err := s.deliveryGateway.Request(ctx, link.ConnectionID, "code_open", link.AccountID, nil); err != nil {
		return fmt.Errorf("%w: %v", ErrDeliveryGateway, err)
	}
	return nil
}

func (s *Service) CloseDeliveryCode(ctx context.Context, token string) error {
	link, err := s.getDeliveryLink(token)
	if err != nil {
		return err
	}
	if s.deliveryGateway == nil || link.ConnectionID == 0 {
		return nil
	}
	if _, _, err := s.deliveryGateway.Request(ctx, link.ConnectionID, "code_close", link.AccountID, nil); err != nil {
		return fmt.Errorf("%w: %v", ErrDeliveryGateway, err)
	}
	return nil
}

func (s *Service) DownloadDeliveryFile(ctx context.Context, token, format string) (*DeliveryFile, error) {
	link, err := s.getDeliveryLink(token)
	if err != nil {
		return nil, err
	}
	format = strings.ToLower(strings.TrimSpace(format))
	switch format {
	case "tdata", "telethon", "pyrogram", "txt":
	default:
		return nil, ErrDeliveryFormatInvalid
	}
	if !link.AllowDownloads {
		return nil, ErrDeliveryDownloadsOff
	}
	if s.deliveryGateway == nil {
		return nil, fmt.Errorf("%w: gateway unavailable", ErrDeliveryGateway)
	}
	body, contentType, err := s.deliveryGateway.Request(ctx, link.ConnectionID, "account_files", link.AccountID, map[string]string{"format": format})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrDeliveryGateway, err)
	}
	if strings.TrimSpace(contentType) == "" {
		contentType = http.DetectContentType(body)
	}
	return &DeliveryFile{Body: body, ContentType: contentType}, nil
}

func applyCodeResponse(state *DeliveryState, body []byte) {
	var payload struct {
		Phase       string `json:"phase"`
		SecondsLeft int    `json:"seconds_left"`
		Codes       []struct {
			Code       interface{} `json:"code"`
			ReceivedAt string      `json:"received_at"`
		} `json:"codes"`
	}
	if json.Unmarshal(body, &payload) != nil {
		return
	}
	state.Phase = payload.Phase
	state.SecondsLeft = payload.SecondsLeft
	state.Codes = make([]DeliveryCode, 0, len(payload.Codes))
	for _, item := range payload.Codes {
		code := normalizeDeliveryCode(item.Code)
		if code == "" {
			continue
		}
		state.Codes = append(state.Codes, DeliveryCode{Code: code, ReceivedAt: item.ReceivedAt})
	}
}

func normalizeDeliveryCode(value interface{}) string {
	var code string
	switch typed := value.(type) {
	case nil, bool:
		return ""
	case json.Number:
		code = typed.String()
	case float64:
		if math.IsNaN(typed) || math.IsInf(typed, 0) {
			return ""
		}
		if math.Trunc(typed) == typed {
			code = strconv.FormatInt(int64(typed), 10)
		} else {
			code = strconv.FormatFloat(typed, 'f', -1, 64)
		}
	default:
		code = fmt.Sprint(value)
	}

	code = strings.TrimSpace(code)
	switch strings.ToLower(code) {
	case "", "<nil>", "null", "true", "false", "undefined":
		return ""
	default:
		return code
	}
}
