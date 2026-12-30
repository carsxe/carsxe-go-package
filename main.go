package carsxe

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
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
		panic("Failed to parse URL: invalid base URL or endpoint")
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

// describeError says why a request failed without quoting the original error.
// Transport and redirect errors can repeat the request URL, which holds the API
// key, so only causes that never contain a URL are named.
func describeError(err error) string {
	var dnsErr *net.DNSError
	var sysErr *os.SyscallError
	var certErr *tls.CertificateVerificationError
	var netErr net.Error
	switch {
	case errors.As(err, &dnsErr):
		return "DNS lookup failed: " + dnsErr.Err
	case errors.As(err, &sysErr):
		return sysErr.Error()
	case errors.As(err, &certErr):
		return "TLS certificate verification failed"
	case errors.Is(err, context.Canceled):
		return context.Canceled.Error()
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &netErr) && netErr.Timeout():
		return "request timed out"
	case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF):
		return "connection closed unexpectedly"
	}
	return "network or redirect error (details hidden because they can contain the API key)"
}

// doRequest executes the HTTP request and decodes JSON into a generic map.
func (c *Client) doRequest(req *http.Request) map[string]any {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		panic(fmt.Sprintf("HTTP request failed: %s", describeError(err)))
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(fmt.Sprintf("Failed to read response body: %s", describeError(err)))
	}

	if len(bodyBytes) == 0 {
		return map[string]any{}
	}

	var out map[string]any
	if err := json.Unmarshal(bodyBytes, &out); err != nil {
		// Leave the body out: it can repeat the request URL and the API key.
		panic(fmt.Sprintf("Failed to decode JSON: %v", err))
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
		panic("Failed to create request: invalid base URL or endpoint")
	}
	return c.doRequest(req)
}

// postJSON performs a POST with a JSON body.
func (c *Client) postJSON(endpoint string, body any) map[string]any {
	return c.sendJSON(http.MethodPost, endpoint, body)
}

// deleteJSON performs a DELETE with a JSON body.
func (c *Client) deleteJSON(endpoint string, body any) map[string]any {
	return c.sendJSON(http.MethodDelete, endpoint, body)
}

func (c *Client) sendJSON(method, endpoint string, body any) map[string]any {
	urlStr := c.buildURL(endpoint, nil)
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			panic(fmt.Sprintf("Failed to encode JSON body: %v", err))
		}
	}
	req, err := http.NewRequest(method, urlStr, &buf)
	if err != nil {
		panic("Failed to create request: invalid base URL or endpoint")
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

// MarketValueV1 => GET /marketvalue (vin, format?)
// Legacy v1 endpoint. Use MarketValue (v2) for new code.
func (c *Client) MarketValueV1(params map[string]string) map[string]any {
	return c.Get("marketvalue", params)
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
		panic("Failed to create request: invalid base URL or endpoint")
	}
	return c.doRequestCSV(req)
}

// YmmOptions => GET /v1/ymm-options (dimension?, year?, make?, model?, trim?)
func (c *Client) YmmOptions(params map[string]string) map[string]any {
	return c.Get("v1/ymm-options", params)
}

// RecallsCampaigns => GET /v1/recalls-campaigns (make, code)
func (c *Client) RecallsCampaigns(params map[string]string) map[string]any {
	return c.Get("v1/recalls-campaigns", params)
}

// RecallsCampaignsBulk => POST /v1/recalls-campaigns/bulk
// JSON body: make, codes ([]string, 1 to 100)
func (c *Client) RecallsCampaignsBulk(body any) map[string]any {
	return c.postJSON("v1/recalls-campaigns/bulk", body)
}

// VehicleDimensions => GET /v1/vehicle/dimensions
// Exactly one of: vin; plate and state (US); or year, make, model and trim
func (c *Client) VehicleDimensions(params map[string]string) map[string]any {
	return c.Get("v1/vehicle/dimensions", params)
}

// VehicleClassify => POST /v1/vehicle/classify with JSON {"upload_url": "<url>"}
// The image must show one US plate.
func (c *Client) VehicleClassify(imageURL string) map[string]any {
	if strings.TrimSpace(imageURL) == "" {
		panic("image URL required")
	}
	return c.postJSON("v1/vehicle/classify", map[string]string{"upload_url": imageURL})
}

// VehicleTCO => GET /v1/vehicle/tco (vin, zip, annual_miles, years?)
func (c *Client) VehicleTCO(params map[string]string) map[string]any {
	return c.Get("v1/vehicle/tco", params)
}

// CollateralScore => POST /v1/vehicle/collateral-score
// JSON body: vin, mileage (int), zip (string); loan_term_months (int) optional
func (c *Client) CollateralScore(body any) map[string]any {
	return c.postJSON("v1/vehicle/collateral-score", body)
}

// SubmitCollateralScoreBatch => POST /v1/vehicle/collateral-score/batch
// JSON body: vehicles (1 to 500 CollateralScore bodies); webhook_url optional
func (c *Client) SubmitCollateralScoreBatch(body any) map[string]any {
	return c.postJSON("v1/vehicle/collateral-score/batch", body)
}

// CollateralScoreBatchStatus => GET /v1/vehicle/collateral-score/batch (batch_id)
func (c *Client) CollateralScoreBatchStatus(params map[string]string) map[string]any {
	return c.Get("v1/vehicle/collateral-score/batch", params)
}

// Watchlist => GET /v1/watchlist (limit?, cursor?)
func (c *Client) Watchlist(params map[string]string) map[string]any {
	return c.Get("v1/watchlist", params)
}

// WatchlistRegister => POST /v1/watchlist/register
// JSON body: vins ([]string, 1 to 25), events ([]string), webhook_url;
// metadata and value_alert optional
func (c *Client) WatchlistRegister(body any) map[string]any {
	return c.postJSON("v1/watchlist/register", body)
}

// WatchlistUnregister => DELETE /v1/watchlist/unregister
// JSON body: vins ([]string, 1 to 25)
func (c *Client) WatchlistUnregister(body any) map[string]any {
	return c.deleteJSON("v1/watchlist/unregister", body)
}

// WatchlistDashboard => GET /v1/watchlist/dashboard
func (c *Client) WatchlistDashboard() map[string]any {
	return c.Get("v1/watchlist/dashboard", nil)
}

// WatchlistTest => POST /v1/watchlist/test
// JSON body: vin
func (c *Client) WatchlistTest(body any) map[string]any {
	return c.postJSON("v1/watchlist/test", body)
}

// WatchlistEvents => GET /v1/watchlist/events (limit?, cursor?)
func (c *Client) WatchlistEvents(params map[string]string) map[string]any {
	return c.Get("v1/watchlist/events", params)
}

// doRequestCSV is like doRequest but keeps non-JSON bodies as {"csv": "..."}.
func (c *Client) doRequestCSV(req *http.Request) map[string]any {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		panic(fmt.Sprintf("HTTP request failed: %s", describeError(err)))
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(fmt.Sprintf("Failed to read response body: %s", describeError(err)))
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
