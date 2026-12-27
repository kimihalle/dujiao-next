package application

import (
	"context"
	"reflect"
	"strconv"
	"strings"
	"time"

	"encoding/json"
	"fmt"
	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/crypto"
	"github.com/dujiao-next/internal/logger"
	siteconnectioncontract "github.com/dujiao-next/internal/modules/siteconnection/contract"
	siteconnectiondomain "github.com/dujiao-next/internal/modules/siteconnection/domain"
	"github.com/dujiao-next/internal/shared/exchangerate"
	"github.com/dujiao-next/internal/shared/jsonmap"
	"github.com/dujiao-next/internal/upstream"
	"math"
	"net/http"
	"net/url"
	"regexp"

	"github.com/shopspring/decimal"
)

// normalizeCategoryMarkups 清洗前端提交的分类加价：键必须是正整数的上游分类 ID，值必须是非负数，
// 其余条目直接丢弃。结果为空时返回 nil，避免库里留下空对象。
func normalizeCategoryMarkups(input map[string]float64) jsonmap.JSON {
	if len(input) == 0 {
		return nil
	}
	result := make(jsonmap.JSON, len(input))
	for key, percent := range input {
		id, err := strconv.ParseUint(strings.TrimSpace(key), 10, 64)
		if err != nil || id == 0 || percent < 0 {
			continue
		}
		result[strconv.FormatUint(id, 10)] = percent
	}
	if len(result) == 0 {
		return nil
	}
	return result
}

// categoryMarkupsEqual 比较两份分类加价是否相同（nil 与空视为相同）。
func categoryMarkupsEqual(a, b jsonmap.JSON) bool {
	if len(a) == 0 && len(b) == 0 {
		return true
	}
	return reflect.DeepEqual(a, b)
}

// MarkupReapplier 在连接定价配置（汇率/加价/取整）变更后，按新配置重算该连接已映射商品的本地售价。
// 由 Catalog Mapping 应用服务实现，通过 setter 注入以避免与本服务的循环依赖。
type MarkupReapplier interface {
	ReapplyMarkup(connectionID uint) (int, error)
	// ReapplyMarkupLocal 只用本地已知数据重算，不访问上游，供保存请求这种必须快速返回的路径使用。
	ReapplyMarkupLocal(connectionID uint) (int, error)
}

// ExchangeRateResult 是从上游币种换算到本地币种的最新参考汇率。
type ExchangeRateResult struct {
	Date            string  `json:"date"`
	Base            string  `json:"base"`
	Quote           string  `json:"quote"`
	Rate            float64 `json:"rate"`
	UpdatedProducts int     `json:"updated_products"`
}

// Service 对接连接服务。
type Service struct {
	connRepo        siteconnectioncontract.Repository
	encryptKey      []byte
	uploadsDir      string
	markupReapplier MarkupReapplier
}

// NewService 创建连接服务。
func NewService(connRepo siteconnectioncontract.Repository, appSecretKey, uploadsDir string) *Service {
	return &Service{
		connRepo:   connRepo,
		encryptKey: crypto.DeriveKey(appSecretKey),
		uploadsDir: uploadsDir,
	}
}

// SetMarkupReapplier 注入定价重算器（容器装配时调用）。
func (s *Service) SetMarkupReapplier(r MarkupReapplier) {
	s.markupReapplier = r
}

// Create 创建连接
func (s *Service) Create(input CreateInput) (*siteconnectiondomain.Connection, error) {
	if strings.TrimSpace(input.Name) == "" || strings.TrimSpace(input.BaseURL) == "" {
		return nil, siteconnectioncontract.ErrInvalid
	}

	protocol := strings.TrimSpace(input.Protocol)
	if protocol == "" {
		protocol = constants.ConnectionProtocolDujiaoNext
	}
	if protocol != constants.ConnectionProtocolDujiaoNext && protocol != constants.ConnectionProtocolFastAccs && protocol != constants.ConnectionProtocolOOEEX {
		return nil, siteconnectioncontract.ErrInvalid
	}
	if strings.TrimSpace(input.ApiSecret) == "" || (protocol == constants.ConnectionProtocolDujiaoNext && strings.TrimSpace(input.ApiKey) == "") {
		return nil, siteconnectioncontract.ErrInvalid
	}
	if protocol == constants.ConnectionProtocolFastAccs || protocol == constants.ConnectionProtocolOOEEX {
		// Fast accs and OOEEX authenticate with one API key. Keep it in the encrypted secret column;
		// ApiKey is only a non-secret protocol marker for the legacy connection schema.
		input.ApiKey = protocol
	}

	encryptedSecret, err := crypto.Encrypt(s.encryptKey, input.ApiSecret)
	if err != nil {
		return nil, err
	}

	retryMax := input.RetryMax
	if retryMax <= 0 {
		retryMax = 5
	}
	retryIntervals := strings.TrimSpace(input.RetryIntervals)
	if retryIntervals == "" {
		retryIntervals = "[30,60,300]"
	}

	roundingMode := strings.TrimSpace(input.PriceRoundingMode)
	if roundingMode == "" {
		roundingMode = "none"
	}

	conn := &siteconnectiondomain.Connection{
		Name:               strings.TrimSpace(input.Name),
		BaseURL:            strings.TrimRight(strings.TrimSpace(input.BaseURL), "/"),
		ApiKey:             strings.TrimSpace(input.ApiKey),
		ApiSecret:          encryptedSecret,
		Protocol:           protocol,
		CallbackURL:        strings.TrimSpace(input.CallbackURL),
		Status:             constants.ConnectionStatusPending,
		RetryMax:           retryMax,
		RetryIntervals:     retryIntervals,
		ExchangeRate:       s.normalizeExchangeRate(input.ExchangeRate),
		PriceMarkupPercent: decimal.NewFromFloat(input.PriceMarkupPercent),
		PriceRoundingMode:  roundingMode,
		CategoryMarkups:    normalizeCategoryMarkups(input.CategoryMarkups),
		AutoSyncPrice:      input.AutoSyncPrice,
	}

	if err := s.connRepo.Create(conn); err != nil {
		return nil, err
	}
	return conn, nil
}

// Update 更新连接
func (s *Service) Update(id uint, input UpdateInput) (*siteconnectiondomain.Connection, error) {
	conn, err := s.connRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if conn == nil {
		return nil, siteconnectioncontract.ErrNotFound
	}

	// 记录定价配置旧值，用于判断本次保存是否需要重算已映射商品的本地售价。
	prevProtocol := conn.Protocol
	protocol := strings.TrimSpace(input.Protocol)
	if protocol != "" && protocol != constants.ConnectionProtocolDujiaoNext && protocol != constants.ConnectionProtocolFastAccs && protocol != constants.ConnectionProtocolOOEEX {
		return nil, siteconnectioncontract.ErrInvalid
	}
	if (protocol == constants.ConnectionProtocolFastAccs || protocol == constants.ConnectionProtocolOOEEX) && prevProtocol != protocol && strings.TrimSpace(input.ApiSecret) == "" {
		return nil, siteconnectioncontract.ErrInvalid
	}
	if protocol == constants.ConnectionProtocolDujiaoNext && (prevProtocol == constants.ConnectionProtocolFastAccs || prevProtocol == constants.ConnectionProtocolOOEEX) && (strings.TrimSpace(input.ApiKey) == "" || strings.TrimSpace(input.ApiSecret) == "") {
		return nil, siteconnectioncontract.ErrInvalid
	}
	prevExchangeRate := conn.ExchangeRate
	prevMarkupPercent := conn.PriceMarkupPercent
	prevRoundingMode := conn.PriceRoundingMode
	prevCategoryMarkups := conn.CategoryMarkups

	if strings.TrimSpace(input.Name) != "" {
		conn.Name = strings.TrimSpace(input.Name)
	}
	if strings.TrimSpace(input.BaseURL) != "" {
		conn.BaseURL = strings.TrimRight(strings.TrimSpace(input.BaseURL), "/")
	}
	if strings.TrimSpace(input.ApiKey) != "" {
		conn.ApiKey = strings.TrimSpace(input.ApiKey)
	}
	if strings.TrimSpace(input.ApiSecret) != "" {
		encrypted, err := crypto.Encrypt(s.encryptKey, input.ApiSecret)
		if err != nil {
			return nil, err
		}
		conn.ApiSecret = encrypted
	}
	if protocol != "" {
		conn.Protocol = protocol
	}
	if conn.Protocol == constants.ConnectionProtocolFastAccs || conn.Protocol == constants.ConnectionProtocolOOEEX {
		conn.ApiKey = conn.Protocol
	}
	if input.CallbackURL != "" {
		conn.CallbackURL = strings.TrimSpace(input.CallbackURL)
	}
	if input.RetryMax > 0 {
		conn.RetryMax = input.RetryMax
	}
	if strings.TrimSpace(input.RetryIntervals) != "" {
		conn.RetryIntervals = strings.TrimSpace(input.RetryIntervals)
	}
	if input.ExchangeRate != nil {
		conn.ExchangeRate = s.normalizeExchangeRate(*input.ExchangeRate)
	}
	if input.PriceMarkupPercent != nil {
		conn.PriceMarkupPercent = decimal.NewFromFloat(*input.PriceMarkupPercent)
	}
	if input.PriceRoundingMode != nil {
		mode := strings.TrimSpace(*input.PriceRoundingMode)
		if mode == "" {
			mode = "none"
		}
		conn.PriceRoundingMode = mode
	}
	if input.CategoryMarkups != nil {
		conn.CategoryMarkups = normalizeCategoryMarkups(input.CategoryMarkups)
	}
	if input.AutoSyncPrice != nil {
		conn.AutoSyncPrice = *input.AutoSyncPrice
	}

	if err := s.connRepo.Update(conn); err != nil {
		return nil, err
	}

	// 定价配置（汇率/加价/取整）发生实际变化时，自动重算该连接已映射商品的本地售价，
	// 避免「改了汇率但已有商品价格不联动」。重算为尽力而为：失败不影响连接保存本身，
	// 仅记录告警，用户仍可通过「重新应用加价」手动补救。
	priceConfigChanged := !conn.ExchangeRate.Equal(prevExchangeRate) ||
		!conn.PriceMarkupPercent.Equal(prevMarkupPercent) ||
		conn.PriceRoundingMode != prevRoundingMode ||
		!categoryMarkupsEqual(conn.CategoryMarkups, prevCategoryMarkups)
	if priceConfigChanged && s.markupReapplier != nil {
		// 保存请求里只能用本地数据重算：完整重算要拉上游全部商品和分类树，
		// 最长可到 5 分钟，会把保存请求拖到反向代理超时、价格只改一半。
		// 需要补齐分类 ID 的场景留给「重新应用加价」按钮。
		if _, err := s.markupReapplier.ReapplyMarkupLocal(conn.ID); err != nil {
			logger.Warnw("reapply_markup_after_connection_update_failed",
				"connection_id", conn.ID, "error", err)
		}
	}

	return conn, nil
}

// Delete 删除连接
func (s *Service) Delete(id uint) error {
	conn, err := s.connRepo.GetByID(id)
	if err != nil {
		return err
	}
	if conn == nil {
		return siteconnectioncontract.ErrNotFound
	}
	return s.connRepo.Delete(id)
}

// GetByID 获取连接
func (s *Service) GetByID(id uint) (*siteconnectiondomain.Connection, error) {
	return s.connRepo.GetByID(id)
}

// List 列表查询
func (s *Service) List(filter siteconnectioncontract.ListFilter) ([]siteconnectiondomain.Connection, int64, error) {
	return s.connRepo.List(filter)
}

// SetStatus 设置连接状态
func (s *Service) SetStatus(id uint, status string) error {
	conn, err := s.connRepo.GetByID(id)
	if err != nil {
		return err
	}
	if conn == nil {
		return siteconnectioncontract.ErrNotFound
	}
	conn.Status = status
	return s.connRepo.Update(conn)
}

// Ping 测试连接
func (s *Service) Ping(id uint) (*PingResult, error) {
	conn, err := s.connRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if conn == nil {
		return nil, siteconnectioncontract.ErrNotFound
	}

	if conn.Protocol == constants.ConnectionProtocolFastAccs {
		return s.pingFastAccs(conn)
	}

	// 解密 secret
	decrypted, err := s.decryptSecret(conn)
	if err != nil {
		return nil, err
	}

	adapter, err := upstream.NewAdapter(&siteconnectiondomain.Connection{
		BaseURL:   conn.BaseURL,
		ApiKey:    conn.ApiKey,
		ApiSecret: decrypted,
		Protocol:  conn.Protocol,
	}, s.uploadsDir)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	result, pingErr := adapter.Ping(ctx)
	now := time.Now()
	conn.LastPingAt = &now
	conn.LastPingOK = pingErr == nil

	if pingErr == nil && conn.Status == constants.ConnectionStatusPending {
		conn.Status = constants.ConnectionStatusActive
	}

	// 更新连接状态（不管 ping 是否成功）
	_ = s.connRepo.Update(conn)

	if pingErr != nil {
		return nil, pingErr
	}
	if result == nil {
		return nil, nil
	}
	return &PingResult{
		SiteName:        result.SiteName,
		ProtocolVersion: result.ProtocolVersion,
		UserID:          result.UserID,
		Balance:         result.Balance,
		Currency:        result.Currency,
		TestMode:        result.TestMode,
		MemberLevel:     result.MemberLevel,
	}, nil
}

// RefreshExchangeRate 从上游 Ping 结果识别币种，获取最新参考汇率并保存到连接。
// 同时立即重算该连接已有映射商品，避免新旧商品出现不同币种价格。
func (s *Service) RefreshExchangeRate(id uint, quoteCurrency string) (*ExchangeRateResult, error) {
	conn, err := s.connRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if conn == nil {
		return nil, siteconnectioncontract.ErrNotFound
	}
	ping, err := s.Ping(id)
	if err != nil {
		return nil, fmt.Errorf("detect upstream currency: %w", err)
	}
	// Ping 更新了连接状态和最后探测时间；重新读取连接，避免后面保存汇率时用旧对象覆盖这些字段。
	conn, err = s.connRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if conn == nil {
		return nil, siteconnectioncontract.ErrNotFound
	}
	baseCurrency := strings.ToUpper(strings.TrimSpace(ping.Currency))
	if baseCurrency == "" {
		baseCurrency = "USD"
	}
	quoteCurrency = strings.ToUpper(strings.TrimSpace(quoteCurrency))
	if quoteCurrency == "" {
		quoteCurrency = "CNY"
	}

	rate, err := exchangerate.Fetch(context.Background(), baseCurrency, quoteCurrency)
	if err != nil {
		return nil, err
	}
	conn.ExchangeRate = decimal.NewFromFloat(rate.Rate)
	if err := s.connRepo.Update(conn); err != nil {
		return nil, fmt.Errorf("save exchange rate: %w", err)
	}

	updatedProducts := 0
	if s.markupReapplier != nil {
		updatedProducts, err = s.markupReapplier.ReapplyMarkupLocal(id)
		if err != nil {
			logger.Warnw("reapply_markup_after_exchange_rate_refresh_failed", "connection_id", id, "error", err)
		}
	}
	return &ExchangeRateResult{
		Date:            rate.Date,
		Base:            rate.Base,
		Quote:           rate.Quote,
		Rate:            rate.Rate,
		UpdatedProducts: updatedProducts,
	}, nil
}

// GetAdapter 获取连接的适配器（解密 secret 后构建）
func (s *Service) GetAdapter(conn *siteconnectiondomain.Connection) (upstream.Adapter, error) {
	decrypted, err := s.decryptSecret(conn)
	if err != nil {
		return nil, err
	}

	return upstream.NewAdapter(&siteconnectiondomain.Connection{
		BaseURL:   conn.BaseURL,
		ApiKey:    conn.ApiKey,
		ApiSecret: decrypted,
		Protocol:  conn.Protocol,
	}, s.uploadsDir)
}

func (s *Service) decryptSecret(conn *siteconnectiondomain.Connection) (string, error) {
	return crypto.Decrypt(s.encryptKey, conn.ApiSecret)
}

// DecryptSecret 解密加密后的 api_secret（公开方法，用于回调签名验证）
func (s *Service) DecryptSecret(encrypted string) (string, error) {
	return crypto.Decrypt(s.encryptKey, encrypted)
}

// normalizeExchangeRate 规范化汇率值，<=0 时返回 1
func (s *Service) normalizeExchangeRate(rate float64) decimal.Decimal {
	if rate <= 0 {
		return decimal.NewFromInt(1)
	}
	return decimal.NewFromFloat(rate)
}

var (
	fastAccsNumericID = regexp.MustCompile(`^[1-9][0-9]{0,18}$`)
	fastAccsCodeID    = regexp.MustCompile(`^[A-Za-z0-9_-]{1,80}$`)
)

func (s *Service) fastAccsClient(id uint) (*upstream.FastAccsClient, bool, error) {
	conn, err := s.connRepo.GetByID(id)
	if err != nil {
		return nil, false, err
	}
	if conn == nil {
		return nil, false, siteconnectioncontract.ErrNotFound
	}
	if conn.Protocol != constants.ConnectionProtocolFastAccs {
		return nil, false, siteconnectioncontract.ErrInvalid
	}
	key, err := s.decryptSecret(conn)
	if err != nil {
		return nil, false, err
	}
	return upstream.NewFastAccsClient(conn.BaseURL, key), strings.HasPrefix(key, "fas_test_"), nil
}

// FastAccsRequest 调用 Fast accs 已知 API 操作，不允许前端指定目标主机或任意路径。
func (s *Service) FastAccsRequest(ctx context.Context, id uint, input FastAccsRequest) (*FastAccsResponse, error) {
	client, testMode, err := s.fastAccsClient(id)
	if err != nil {
		return nil, err
	}
	method, endpoint, query, needsBody, err := buildFastAccsRequest(input)
	if err != nil {
		return nil, err
	}
	if needsBody && (len(input.Payload) == 0 || !json.Valid(input.Payload)) {
		return nil, siteconnectioncontract.ErrInvalid
	}
	if needsBody {
		if err := validateFastAccsPayload(input.Action, input.Payload); err != nil {
			return nil, err
		}
	}
	if !needsBody && len(input.Payload) > 0 {
		return nil, siteconnectioncontract.ErrInvalid
	}

	requestCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	body, contentType, err := client.Request(requestCtx, method, endpoint, query, input.Payload)
	if err != nil {
		return nil, err
	}
	if !strings.Contains(strings.ToLower(contentType), "json") && input.Action != "order_files" && input.Action != "account_files" {
		return nil, fmt.Errorf("unexpected Fast accs response content type: %s", contentType)
	}
	return &FastAccsResponse{Body: body, ContentType: contentType, TestMode: testMode}, nil
}

func buildFastAccsRequest(input FastAccsRequest) (method, endpoint string, query url.Values, needsBody bool, err error) {
	query = make(url.Values)
	addQuery := func(allowed ...string) error {
		for key, value := range input.Query {
			valid := false
			for _, candidate := range allowed {
				if key == candidate {
					valid = true
					break
				}
			}
			if !valid || len(value) > 500 {
				return siteconnectioncontract.ErrInvalid
			}
			query.Set(key, value)
		}
		return nil
	}
	id := strings.TrimSpace(input.ResourceID)
	needNumericID := func() bool { return fastAccsNumericID.MatchString(id) }

	switch input.Action {
	case "balance":
		method, endpoint = http.MethodGet, "balance"
	case "products":
		method, endpoint = http.MethodGet, "products"
		err = addQuery("in_stock")
	case "product":
		if !fastAccsCodeID.MatchString(id) {
			err = siteconnectioncontract.ErrInvalid
			break
		}
		method, endpoint = http.MethodGet, "products/"+url.PathEscape(id)
	case "quote":
		method, endpoint, needsBody = http.MethodPost, "quote", true
	case "orders":
		method, endpoint = http.MethodGet, "orders"
		err = addQuery("client_order_id", "page", "page_size")
	case "create_order":
		method, endpoint, needsBody = http.MethodPost, "orders", true
	case "order":
		if !needNumericID() {
			err = siteconnectioncontract.ErrInvalid
			break
		}
		method, endpoint = http.MethodGet, "orders/"+id
		err = addQuery("include", "wait")
		if err == nil && query.Get("wait") != "" {
			wait, parseErr := strconv.Atoi(query.Get("wait"))
			if parseErr != nil || wait < 0 || wait > 20 {
				err = siteconnectioncontract.ErrInvalid
			}
		}
		if err == nil && query.Get("include") != "" && query.Get("include") != "sessions" {
			err = siteconnectioncontract.ErrInvalid
		}
	case "order_files":
		if !needNumericID() {
			err = siteconnectioncontract.ErrInvalid
			break
		}
		method, endpoint = http.MethodGet, "orders/"+id+"/files"
		err = addQuery("format", "accounts")
		if err == nil && !validFastAccsFormat(query.Get("format")) {
			err = siteconnectioncontract.ErrInvalid
		}
	case "account":
		if !needNumericID() {
			err = siteconnectioncontract.ErrInvalid
			break
		}
		method, endpoint = http.MethodGet, "accounts/"+id
	case "account_files":
		if !needNumericID() {
			err = siteconnectioncontract.ErrInvalid
			break
		}
		method, endpoint = http.MethodGet, "accounts/"+id+"/files"
		err = addQuery("format")
		if err == nil && !validFastAccsFormat(query.Get("format")) {
			err = siteconnectioncontract.ErrInvalid
		}
	case "account_activity":
		if !needNumericID() {
			err = siteconnectioncontract.ErrInvalid
			break
		}
		method, endpoint = http.MethodGet, "accounts/"+id+"/activity"
	case "code_open":
		if !needNumericID() {
			err = siteconnectioncontract.ErrInvalid
			break
		}
		method, endpoint = http.MethodPost, "accounts/"+id+"/code"
	case "code_poll":
		if !needNumericID() {
			err = siteconnectioncontract.ErrInvalid
			break
		}
		method, endpoint = http.MethodGet, "accounts/"+id+"/code"
	case "code_close":
		if !needNumericID() {
			err = siteconnectioncontract.ErrInvalid
			break
		}
		method, endpoint = http.MethodPost, "accounts/"+id+"/code/close"
	case "jobs":
		method, endpoint, needsBody = http.MethodPost, "jobs", true
	case "job":
		if !needNumericID() {
			err = siteconnectioncontract.ErrInvalid
			break
		}
		method, endpoint = http.MethodGet, "jobs/"+id
	case "activity":
		method, endpoint = http.MethodGet, "activity"
		err = addQuery("since", "until", "order", "account", "type", "channel", "limit", "cursor")
		if err == nil && query.Get("limit") != "" {
			limit, parseErr := strconv.Atoi(query.Get("limit"))
			if parseErr != nil || limit < 1 || limit > 1000 {
				err = siteconnectioncontract.ErrInvalid
			}
		}
	case "create_deposit":
		method, endpoint, needsBody = http.MethodPost, "deposits", true
	case "deposit":
		if !fastAccsCodeID.MatchString(id) {
			err = siteconnectioncontract.ErrInvalid
			break
		}
		method, endpoint = http.MethodGet, "deposits/"+url.PathEscape(id)
	default:
		err = siteconnectioncontract.ErrInvalid
	}
	return method, endpoint, query, needsBody, err
}

func validFastAccsFormat(format string) bool {
	switch format {
	case "tdata", "telethon", "pyrogram", "txt":
		return true
	default:
		return false
	}
}

func (s *Service) pingFastAccs(conn *siteconnectiondomain.Connection) (*PingResult, error) {
	key, err := s.decryptSecret(conn)
	if err != nil {
		return nil, err
	}
	client := upstream.NewFastAccsClient(conn.BaseURL, key)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	body, _, pingErr := client.Request(ctx, http.MethodGet, "balance", nil, nil)
	now := time.Now()
	if pingErr != nil {
		conn.LastPingAt = &now
		conn.LastPingOK = false
		_ = s.connRepo.Update(conn)
		return nil, pingErr
	}
	var result struct {
		Balance  json.RawMessage `json:"balance"`
		Currency string          `json:"currency"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		conn.LastPingAt = &now
		conn.LastPingOK = false
		_ = s.connRepo.Update(conn)
		return nil, fmt.Errorf("decode Fast accs balance: %w", err)
	}
	conn.LastPingAt = &now
	conn.LastPingOK = true
	if conn.Status == constants.ConnectionStatusPending {
		conn.Status = constants.ConnectionStatusActive
	}
	_ = s.connRepo.Update(conn)
	balance := strings.Trim(string(result.Balance), `"`)
	if balance == "" {
		balance = "0"
	}
	return &PingResult{
		SiteName:        "Fast accs shop",
		ProtocolVersion: "Fast accs API v1",
		Balance:         balance,
		Currency:        result.Currency,
		TestMode:        strings.HasPrefix(key, "fas_test_"),
	}, nil
}

func validateFastAccsPayload(action string, payload json.RawMessage) error {
	type line struct {
		Product  string `json:"product"`
		Quantity int    `json:"quantity"`
	}
	validateItems := func(product string, quantity int, items []line) (int, error) {
		if len(items) == 0 && product != "" {
			items = []line{{Product: product, Quantity: quantity}}
		}
		if len(items) == 0 {
			return 0, siteconnectioncontract.ErrInvalid
		}
		total := 0
		for _, item := range items {
			if !fastAccsCodeID.MatchString(item.Product) || item.Quantity < 1 {
				return 0, siteconnectioncontract.ErrInvalid
			}
			total += item.Quantity
			if total > 1000 {
				return 0, siteconnectioncontract.ErrInvalid
			}
		}
		return total, nil
	}

	switch action {
	case "quote":
		var input struct {
			Product  string `json:"product"`
			Quantity int    `json:"quantity"`
			Items    []line `json:"items"`
		}
		if err := json.Unmarshal(payload, &input); err != nil {
			return siteconnectioncontract.ErrInvalid
		}
		_, err := validateItems(input.Product, input.Quantity, input.Items)
		return err
	case "create_order":
		var input struct {
			Product       string          `json:"product"`
			Quantity      int             `json:"quantity"`
			Items         []line          `json:"items"`
			ClientOrderID string          `json:"client_order_id"`
			ExpectedTotal json.RawMessage `json:"expected_total"`
		}
		if err := json.Unmarshal(payload, &input); err != nil {
			return siteconnectioncontract.ErrInvalid
		}
		if strings.TrimSpace(input.ClientOrderID) == "" || len(input.ClientOrderID) > 128 || len(input.ExpectedTotal) == 0 {
			return siteconnectioncontract.ErrInvalid
		}
		var total float64
		if err := json.Unmarshal(input.ExpectedTotal, &total); err != nil || math.IsNaN(total) || math.IsInf(total, 0) || total <= 0 {
			return siteconnectioncontract.ErrInvalid
		}
		_, err := validateItems(input.Product, input.Quantity, input.Items)
		return err
	case "jobs":
		var input struct {
			Action   string  `json:"action"`
			Accounts []int64 `json:"accounts"`
		}
		if err := json.Unmarshal(payload, &input); err != nil || (input.Action != "close_sessions" && input.Action != "remove_2fa") || len(input.Accounts) == 0 || len(input.Accounts) > 1000 {
			return siteconnectioncontract.ErrInvalid
		}
		for _, accountID := range input.Accounts {
			if accountID <= 0 {
				return siteconnectioncontract.ErrInvalid
			}
		}
	case "create_deposit":
		var input struct {
			Amount float64 `json:"amount"`
			Method string  `json:"method"`
		}
		if err := json.Unmarshal(payload, &input); err != nil || math.IsNaN(input.Amount) || math.IsInf(input.Amount, 0) || input.Amount <= 0 {
			return siteconnectioncontract.ErrInvalid
		}
		switch input.Method {
		case "cryptobot", "heleket", "xrocket":
		default:
			return siteconnectioncontract.ErrInvalid
		}
	}
	return nil
}
