// Package verifiedsms provides a Go client for the VerifiedSMS API v2.
package verifiedsms

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const DefaultBaseURL = "https://verifiedsms.com/api/v2"

// ─── Client ──────────────────────────────────────────────────────────────────

// Client is the VerifiedSMS API client.
type Client struct {
	apiKey   string
	baseURL  string
	timeout  time.Duration
	httpClient *http.Client
}

// Option configures the client.
type Option func(*Client)

// WithBaseURL sets a custom base URL.
func WithBaseURL(url string) Option {
	return func(c *Client) { c.baseURL = strings.TrimRight(url, "/") }
}

// WithTimeout sets the request timeout in seconds.
func WithTimeout(seconds int) Option {
	return func(c *Client) {
		c.timeout = time.Duration(seconds) * time.Second
		c.httpClient.Timeout = c.timeout
	}
}

// NewClient creates a new VerifiedSMS client.
func NewClient(apiKey string, opts ...Option) *Client {
	c := &Client{
		apiKey:   apiKey,
		baseURL:  DefaultBaseURL,
		timeout:  30 * time.Second,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// ─── Models ──────────────────────────────────────────────────────────────────

// SendResponse is the response from POST /send.
type SendResponse struct {
	MessageID  string `json:"message_id"`
	SMSCount   int    `json:"sms_count"`
	Cost       string `json:"cost"`
	NewBalance string `json:"new_balance"`
}

// StatusResponse is the response from GET /status.
type StatusResponse struct {
	MessageID      string  `json:"message_id"`
	Destination    string  `json:"destination"`
	Message        *string `json:"message"`
	Status         string  `json:"status"`
	DeliveryStatus string  `json:"delivery_status"`
	Cost           string  `json:"cost"`
	CreatedAt      string  `json:"created_at"`
	AcceptedAt     *string `json:"accepted_at"`
	DeliveredAt    *string `json:"delivered_at"`
}

// BalanceResponse is the response from GET /balance.
type BalanceResponse struct {
	Balance string `json:"balance"`
}

// HistoryResponse is the response from GET /history.
type HistoryResponse struct {
	History    []map[string]interface{} `json:"history"`
	Pagination Pagination               `json:"pagination"`
}

// Pagination contains pagination info.
type Pagination struct {
	Total     int `json:"total"`
	Page      int `json:"page"`
	PerPage   int `json:"per_page"`
	TotalPages int `json:"total_pages"`
}

// ValidateResponse is the response from POST /validate.
type ValidateResponse struct {
	Valid   []string `json:"valid"`
	Invalid []string `json:"invalid"`
}

// UsageResponse is the response from GET /usage.
type UsageResponse struct {
	Period    string                   `json:"period"`
	TotalSMS  int                      `json:"total_sms"`
	TotalCost string                   `json:"total_cost"`
	Stats     []map[string]interface{} `json:"stats"`
}

// ValidateKeyResponse is the response from GET /validate_key.
type ValidateKeyResponse struct {
	Balance string `json:"balance"`
}

// SendOptions are optional parameters for Send.
type SendOptions struct {
	Type      int
	Sensitive bool
}

// HistoryOptions are optional parameters for History.
type HistoryOptions struct {
	Page     int
	Limit    int
	DateFrom string
	DateTo   string
	Status   string
	Search   string
}

// Error is a VerifiedSMS API error.
type Error struct {
	Message     string
	StatusCode  int
	MessageID   string
}

func (e *Error) Error() string {
	return fmt.Sprintf("VerifiedSMS error %d: %s", e.StatusCode, e.Message)
}

// ─── API Methods ─────────────────────────────────────────────────────────────

// Send sends SMS to one or more Nepali mobile numbers.
func (c *Client) Send(destination, message string, opts *SendOptions) (*SendResponse, error) {
	params := map[string]string{
		"key":         c.apiKey,
		"destination": destination,
		"message":     message,
		"type":        "1",
	}
	if opts != nil {
		params["type"] = strconv.Itoa(opts.Type)
		if opts.Sensitive {
			params["sensitive"] = "true"
		}
	}

	var result SendResponse
	if err := c.request("POST", "/send", params, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Status checks delivery status of a sent message.
func (c *Client) Status(messageID string) (*StatusResponse, error) {
	params := map[string]string{
		"key":        c.apiKey,
		"message_id": messageID,
	}

	var result StatusResponse
	if err := c.request("GET", "/status", params, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Balance checks account balance.
func (c *Client) Balance() (*BalanceResponse, error) {
	params := map[string]string{"key": c.apiKey}

	var result BalanceResponse
	if err := c.request("GET", "/balance", params, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// History gets SMS history with optional filters.
func (c *Client) History(opts *HistoryOptions) (*HistoryResponse, error) {
	params := map[string]string{"key": c.apiKey}
	if opts != nil {
		if opts.Page > 0 {
			params["page"] = strconv.Itoa(opts.Page)
		}
		if opts.Limit > 0 {
			params["limit"] = strconv.Itoa(opts.Limit)
		}
		if opts.DateFrom != "" {
			params["date_from"] = opts.DateFrom
		}
		if opts.DateTo != "" {
			params["date_to"] = opts.DateTo
		}
		if opts.Status != "" {
			params["status"] = opts.Status
		}
		if opts.Search != "" {
			params["search"] = opts.Search
		}
	}

	var result HistoryResponse
	if err := c.request("GET", "/history", params, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Validate validates Nepali phone numbers.
func (c *Client) Validate(destination string) (*ValidateResponse, error) {
	params := map[string]string{
		"key":         c.apiKey,
		"destination": destination,
	}

	var result ValidateResponse
	if err := c.request("POST", "/validate", params, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Usage gets daily or monthly usage statistics.
func (c *Client) Usage(period string) (*UsageResponse, error) {
	if period == "" {
		period = "daily"
	}
	params := map[string]string{
		"key":    c.apiKey,
		"period": period,
	}

	var result UsageResponse
	if err := c.request("GET", "/usage", params, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ValidateKey checks if API key is valid.
func (c *Client) ValidateKey() (*ValidateKeyResponse, error) {
	params := map[string]string{"key": c.apiKey}

	var result ValidateKeyResponse
	if err := c.request("GET", "/validate_key", params, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ─── Static Utilities ────────────────────────────────────────────────────────

// VerifyWebhook verifies a webhook HMAC-SHA256 signature.
func VerifyWebhook(payload, signature, secret string) bool {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(signature))
}

// CalculateSmsCount calculates the number of SMS segments.
func CalculateSmsCount(message string, smsType int) int {
	charsPerSms := 160
	if smsType == 2 {
		charsPerSms = 70
	}
	return int(math.Ceil(float64(len(message)) / float64(charsPerSms)))
}

// NormalizePhone normalizes a Nepali phone number.
func NormalizePhone(phone string) string {
	phone = regexp.MustCompile(`[\s\-()]`).ReplaceAllString(phone, "")

	if m := regexp.MustCompile(`^00977(\d{10})$`).FindStringSubmatch(phone); m != nil {
		return "977" + m[1]
	}
	if m := regexp.MustCompile(`^\+977(\d{10})$`).FindStringSubmatch(phone); m != nil {
		return "977" + m[1]
	}
	if matched, _ := regexp.MatchString(`^977\d{10}$`, phone); matched {
		return phone
	}
	if matched, _ := regexp.MatchString(`^(98|97)\d{8}$`, phone); matched {
		return "977" + phone
	}
	if m := regexp.MustCompile(`^(\d{10})$`).FindStringSubmatch(phone); m != nil {
		return "977" + m[1]
	}

	return phone
}

// DetectOperator detects NTC or Ncell from phone number.
func DetectOperator(phone string) string {
	normalized := NormalizePhone(phone)
	local := normalized[len(normalized)-10:]

	if matched, _ := regexp.MatchString(`^98[0-3]`, local); matched {
		return "ncell"
	}
	if matched, _ := regexp.MatchString(`^98[4-8]`, local); matched {
		return "ntc"
	}
	return "unknown"
}

// ─── Private Helpers ─────────────────────────────────────────────────────────

func (c *Client) request(method, endpoint string, params map[string]string, result interface{}) error {
	var resp *http.Response
	var err error

	if method == "POST" {
		form := url.Values{}
		for k, v := range params {
			form.Set(k, v)
		}
		resp, err = c.httpClient.Post(
			c.baseURL+endpoint,
			"application/x-www-form-urlencoded",
			strings.NewReader(form.Encode()),
		)
	} else {
		form := url.Values{}
		for k, v := range params {
			form.Set(k, v)
		}
		resp, err = c.httpClient.Get(c.baseURL + endpoint + "?" + form.Encode())
	}

	if err != nil {
		return &Error{Message: err.Error()}
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	var apiResp struct {
		Status  string      `json:"status"`
		Message string      `json:"message"`
		Data    interface{} `json:"data"`
	}
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return &Error{Message: "Invalid JSON response"}
	}

	if apiResp.Status == "success" {
		dataBytes, _ := json.Marshal(apiResp.Data)
		return json.Unmarshal(dataBytes, result)
	}

	smsErr := &Error{
		Message:    apiResp.Message,
		StatusCode: resp.StatusCode,
	}

	// Try to extract message_id from data
	if dataMap, ok := apiResp.Data.(map[string]interface{}); ok {
		if mid, ok := dataMap["message_id"].(string); ok {
			smsErr.MessageID = mid
		}
	}

	return smsErr
}
