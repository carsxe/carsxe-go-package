package carsxe

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client is a minimal CarsXE API client that works with simple key/value maps.
type Client struct {
	apiKey     string
	baseURL    string
	source     string
	httpClient *http.Client
}

// Option configures a Client instance.
type Option func(*Client)

// WithBaseURL overrides the default API base URL.
func WithBaseURL(u string) Option {
	return func(c *Client) { c.baseURL = strings.TrimRight(u, "/") }
}

// WithHTTPClient allows providing a custom *http.Client.
func WithHTTPClient(h *http.Client) Option {
	return func(c *Client) { c.httpClient = h }
}

// WithSource changes the default "source" query parameter (default: "go").
func WithSource(src string) Option {
	return func(c *Client) { c.source = src }
}

// New creates a new CarsXE client.
func New(apiKey string, opts ...Option) *Client {
	c := &Client{
		apiKey:  apiKey,
		baseURL: "https://api.carsxe.com",
		source:  "go",
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

// buildURL builds a full URL with provided raw map params (no reflection).
func (c *Client) buildURL(endpoint string, params map[string]string) string {
	u, err := url.Parse(c.baseURL + "/" + strings.TrimLeft(endpoint, "/"))
	if err != nil {
		panic(fmt.Sprintf("Failed to parse URL: %v", err))
	}
	q := u.Query()
	q.Set("key", c.apiKey)
	q.Set("source", c.source)
	for k, v := range params {
		if v != "" {
			q.Add(k, v)
		}
	}
	u.RawQuery = q.Encode()
	return u.String()
}

// redactError returns the error text without the API key. http.Client errors
// (*url.Error) include the full request URL, which has the key in its query.
func (c *Client) redactError(err error) string {
	msg := err.Error()
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		safe := *urlErr
		if u, parseErr := url.Parse(urlErr.URL); parseErr == nil {
			if q := u.Query(); q.Has("key") {
				q.Set("key", "REDACTED")
				u.RawQuery = q.Encode()
			}
			safe.URL = u.String()
		} else {
			safe.URL, _, _ = strings.Cut(urlErr.URL, "?")
		}
		msg = safe.Error()
	}
	// The wrapped error can repeat the key, for example in a bad redirect.
	if c.apiKey != "" {
		msg = strings.ReplaceAll(msg, url.QueryEscape(c.apiKey), "REDACTED")
		msg = strings.ReplaceAll(msg, c.apiKey, "REDACTED")
	}
	return msg
}

// doRequest executes the HTTP request and decodes JSON into a generic map.
func (c *Client) doRequest(req *http.Request) map[string]any {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		panic(fmt.Sprintf("HTTP request failed: %s", c.redactError(err)))
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(fmt.Sprintf("Failed to read response body: %v", err))
	}

	if len(bodyBytes) == 0 {
		return map[string]any{}
	}

	var out map[string]any
	if err := json.Unmarshal(bodyBytes, &out); err != nil {
		panic(fmt.Sprintf("Failed to decode JSON: %v (body=%s)", err, string(bodyBytes)))
	}
	return out
}

// Get performs a generic GET request to any endpoint with query params.
func (c *Client) Get(endpoint string, params map[string]string) map[string]any {
	if params == nil {
		params = map[string]string{}
	}
	urlStr := c.buildURL(endpoint, params)
	req, err := http.NewRequest(http.MethodGet, urlStr, nil)
	if err != nil {
		panic(fmt.Sprintf("Failed to create request: %v", err))
	}
	return c.doRequest(req)
}

// postJSON performs a POST with a JSON body (used for image-based endpoints).
func (c *Client) postJSON(endpoint string, body any) map[string]any {
	urlStr := c.buildURL(endpoint, nil)
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			panic(fmt.Sprintf("Failed to encode JSON body: %v", err))
		}
	}
	req, err := http.NewRequest(http.MethodPost, urlStr, &buf)
	if err != nil {
		panic(fmt.Sprintf("Failed to create request: %v", err))
	}
	req.Header.Set("Content-Type", "application/json")
	return c.doRequest(req)
}

/*
Convenience methods mirroring the TypeScript SDK.
All of these simply pass through to Get() or postJSON() with map[string]string.
You can remove these if you prefer only the generic Get().
*/

// Specs => GET /specs (vin required; deepdata, disableIntVINDecoding optional)
func (c *Client) Specs(params map[string]string) map[string]any {
	return c.Get("specs", params)
}

// MarketValue => GET /v2/marketvalue
// Required: vin
// Optional: state (US state code), mileage (numeric string), condition (excellent|clean|average|rough)
func (c *Client) MarketValue(params map[string]string) map[string]any {
	return c.Get("v2/marketvalue", params)
}

// History => GET /history (vin)
func (c *Client) History(params map[string]string) map[string]any {
	return c.Get("history", params)
}

// Recalls => GET /v1/recalls (vin)
func (c *Client) Recalls(params map[string]string) map[string]any {
	return c.Get("v1/recalls", params)
}

// InternationalVINDecoder => GET /v1/international-vin-decoder (vin)
func (c *Client) InternationalVINDecoder(params map[string]string) map[string]any {
	return c.Get("v1/international-vin-decoder", params)
}

// PlateDecoder => GET /v2/platedecoder (plate, country, state?, district?)
func (c *Client) PlateDecoder(params map[string]string) map[string]any {
	return c.Get("v2/platedecoder", params)
}

// PlateImageRecognition => POST /platerecognition with JSON {"image": "<url>"}
func (c *Client) PlateImageRecognition(imageURL string) map[string]any {
	if strings.TrimSpace(imageURL) == "" {
		panic("image URL required")
	}
	return c.postJSON("platerecognition", map[string]string{"image": imageURL})
}

// VinOCR => POST /v1/vinocr with JSON {"image": "<url>"}
func (c *Client) VinOCR(imageURL string) map[string]any {
	if strings.TrimSpace(imageURL) == "" {
		panic("image URL required")
	}
	return c.postJSON("v1/vinocr", map[string]string{"image": imageURL})
}

// YearMakeModel => GET /v1/ymm (year, make, model, trim?)
func (c *Client) YearMakeModel(params map[string]string) map[string]any {
	return c.Get("v1/ymm", params)
}

// Images => GET /images (make, model, optional year, trim, color, etc.)
func (c *Client) Images(params map[string]string) map[string]any {
	return c.Get("images", params)
}

// ObdCodesDecoder => GET /obdcodesdecoder (code)
func (c *Client) ObdCodesDecoder(params map[string]string) map[string]any {
	return c.Get("obdcodesdecoder", params)
}

func (c *Client) LienAndTheft(params map[string]string) map[string]any {
	return c.Get("/v1/lien-theft", params)
}

// RecallsYmm => GET /v1/recalls-ymm (year, make, model)
func (c *Client) RecallsYmm(params map[string]string) map[string]any {
	return c.Get("v1/recalls-ymm", params)
}

// SubmitRecallsBatch => POST /v1/recalls-batch/submit
// JSON body: vins ([]string) and/or csv and/or csvUrl; webhookUrl optional
func (c *Client) SubmitRecallsBatch(body any) map[string]any {
	return c.postJSON("v1/recalls-batch/submit", body)
}

// RecallsBatchStatus => GET /v1/recalls-batch/status (batchId)
func (c *Client) RecallsBatchStatus(params map[string]string) map[string]any {
	return c.Get("v1/recalls-batch/status", params)
}

// RecallsBatchResults => GET /v1/recalls-batch/results (batchId)
func (c *Client) RecallsBatchResults(params map[string]string) map[string]any {
	return c.Get("v1/recalls-batch/results", params)
}

// RecallsBatchDownload => GET /v1/recalls-batch/download (batchId)
// Returns decoded JSON on error/JSON responses, or {"csv": "<text>"} for CSV.
func (c *Client) RecallsBatchDownload(params map[string]string) map[string]any {
	if params == nil {
		params = map[string]string{}
	}
	urlStr := c.buildURL("v1/recalls-batch/download", params)
	req, err := http.NewRequest(http.MethodGet, urlStr, nil)
	if err != nil {
		panic(fmt.Sprintf("Failed to create request: %v", err))
	}
	return c.doRequestCSV(req)
}

// YmmOptions => GET /v1/ymm-options (dimension?, year?, make?, model?, trim?)
func (c *Client) YmmOptions(params map[string]string) map[string]any {
	return c.Get("v1/ymm-options", params)
}

// doRequestCSV is like doRequest but keeps non-JSON bodies as {"csv": "..."}.
func (c *Client) doRequestCSV(req *http.Request) map[string]any {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		panic(fmt.Sprintf("HTTP request failed: %s", c.redactError(err)))
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(fmt.Sprintf("Failed to read response body: %v", err))
	}
	if len(bodyBytes) == 0 {
		return map[string]any{}
	}

	var out map[string]any
	if err := json.Unmarshal(bodyBytes, &out); err == nil {
		return out
	}
	return map[string]any{"csv": string(bodyBytes)}
}
