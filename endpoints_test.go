package carsxe

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

type params = map[string]string

// Checks the method, path, query and JSON body that each method sends.
func TestEndpointContracts(t *testing.T) {
	loan := map[string]any{"vin": "VIN", "mileage": 42000, "zip": "01234", "loan_term_months": 48}

	cases := []struct {
		name   string
		call   func(*Client) map[string]any
		method string
		path   string
		query  params // without key and source
		body   string // JSON, or empty for no body
	}{
		{
			"MarketValue",
			func(c *Client) map[string]any { return c.MarketValue(params{"vin": "VIN", "state": "CA"}) },
			"GET", "/v2/marketvalue", params{"vin": "VIN", "state": "CA"}, "",
		},
		{
			"MarketValueV1",
			func(c *Client) map[string]any { return c.MarketValueV1(params{"vin": "VIN"}) },
			"GET", "/marketvalue", params{"vin": "VIN"}, "",
		},
		{
			"MarketValueV1/format",
			func(c *Client) map[string]any { return c.MarketValueV1(params{"vin": "VIN", "format": "json"}) },
			"GET", "/marketvalue", params{"vin": "VIN", "format": "json"}, "",
		},
		// The API can answer with JSON when XML was requested. It ignores the case of format.
		{
			"MarketValueV1/xml",
			func(c *Client) map[string]any { return c.MarketValueV1(params{"vin": "VIN", "format": "xml"}) },
			"GET", "/marketvalue", params{"vin": "VIN", "format": "xml"}, "",
		},
		{
			"MarketValueV1/XML",
			func(c *Client) map[string]any { return c.MarketValueV1(params{"vin": "VIN", "format": "XML"}) },
			"GET", "/marketvalue", params{"vin": "VIN", "format": "XML"}, "",
		},
		{
			"RecallsCampaigns",
			func(c *Client) map[string]any {
				return c.RecallsCampaigns(params{"make": "volkswagen", "code": "37M2"})
			},
			"GET", "/v1/recalls-campaigns", params{"make": "volkswagen", "code": "37M2"}, "",
		},
		{
			"RecallsCampaignsBulk",
			func(c *Client) map[string]any {
				return c.RecallsCampaignsBulk(map[string]any{"make": "volkswagen", "codes": []string{"37M2", "24TT"}})
			},
			"POST", "/v1/recalls-campaigns/bulk", nil, `{"make": "volkswagen", "codes": ["37M2", "24TT"]}`,
		},
		{
			"VehicleDimensions/vin",
			func(c *Client) map[string]any { return c.VehicleDimensions(params{"vin": "VIN"}) },
			"GET", "/v1/vehicle/dimensions", params{"vin": "VIN"}, "",
		},
		{
			"VehicleDimensions/plate",
			func(c *Client) map[string]any {
				return c.VehicleDimensions(params{"plate": "7XER187", "state": "CA"})
			},
			"GET", "/v1/vehicle/dimensions", params{"plate": "7XER187", "state": "CA"}, "",
		},
		{
			"VehicleDimensions/ymm",
			func(c *Client) map[string]any {
				return c.VehicleDimensions(params{"year": "2023", "make": "Toyota", "model": "Camry", "trim": "LE"})
			},
			"GET", "/v1/vehicle/dimensions",
			params{"year": "2023", "make": "Toyota", "model": "Camry", "trim": "LE"}, "",
		},
		{
			"VehicleClassify",
			func(c *Client) map[string]any { return c.VehicleClassify("https://example.com/plate.jpg?a=1&b=2") },
			"POST", "/v1/vehicle/classify", nil, `{"upload_url": "https://example.com/plate.jpg?a=1&b=2"}`,
		},
		{
			"VehicleTCO",
			func(c *Client) map[string]any {
				return c.VehicleTCO(params{"vin": "VIN", "zip": "01234", "annual_miles": "0", "years": "3"})
			},
			"GET", "/v1/vehicle/tco", params{"vin": "VIN", "zip": "01234", "annual_miles": "0", "years": "3"}, "",
		},
		{
			"CollateralScore",
			func(c *Client) map[string]any { return c.CollateralScore(loan) },
			"POST", "/v1/vehicle/collateral-score", nil,
			`{"vin": "VIN", "mileage": 42000, "zip": "01234", "loan_term_months": 48}`,
		},
		{
			"SubmitCollateralScoreBatch",
			func(c *Client) map[string]any {
				return c.SubmitCollateralScoreBatch(map[string]any{
					"vehicles":    []any{loan},
					"webhook_url": "https://example.com/hook",
				})
			},
			"POST", "/v1/vehicle/collateral-score/batch", nil,
			`{"vehicles": [{"vin": "VIN", "mileage": 42000, "zip": "01234", "loan_term_months": 48}],
			  "webhook_url": "https://example.com/hook"}`,
		},
		{
			"CollateralScoreBatchStatus",
			func(c *Client) map[string]any { return c.CollateralScoreBatchStatus(params{"batch_id": "b1"}) },
			"GET", "/v1/vehicle/collateral-score/batch", params{"batch_id": "b1"}, "",
		},
		{
			"Watchlist",
			func(c *Client) map[string]any { return c.Watchlist(params{"limit": "25", "cursor": "c1"}) },
			"GET", "/v1/watchlist", params{"limit": "25", "cursor": "c1"}, "",
		},
		{
			"Watchlist/nil",
			func(c *Client) map[string]any { return c.Watchlist(nil) },
			"GET", "/v1/watchlist", nil, "",
		},
		{
			"WatchlistRegister",
			func(c *Client) map[string]any {
				return c.WatchlistRegister(map[string]any{
					"vins":        []string{"VIN"},
					"events":      []string{"recall_new", "value_shift"},
					"webhook_url": "https://example.com/hook",
					"metadata":    map[string]any{"fleet_id": "f1"},
					"value_alert": map[string]any{"interval_days": 7, "threshold_percent": 8},
				})
			},
			"POST", "/v1/watchlist/register", nil,
			`{"vins": ["VIN"], "events": ["recall_new", "value_shift"], "webhook_url": "https://example.com/hook",
			  "metadata": {"fleet_id": "f1"}, "value_alert": {"interval_days": 7, "threshold_percent": 8}}`,
		},
		{
			"WatchlistUnregister",
			func(c *Client) map[string]any {
				return c.WatchlistUnregister(map[string]any{"vins": []string{"VIN"}})
			},
			"DELETE", "/v1/watchlist/unregister", nil, `{"vins": ["VIN"]}`,
		},
		{
			"WatchlistDashboard",
			func(c *Client) map[string]any { return c.WatchlistDashboard() },
			"GET", "/v1/watchlist/dashboard", nil, "",
		},
		{
			"WatchlistTest",
			func(c *Client) map[string]any { return c.WatchlistTest(map[string]any{"vin": "VIN"}) },
			"POST", "/v1/watchlist/test", nil, `{"vin": "VIN"}`,
		},
		{
			"WatchlistEvents",
			func(c *Client) map[string]any { return c.WatchlistEvents(params{"limit": "25", "cursor": "c1"}) },
			"GET", "/v1/watchlist/events", params{"limit": "25", "cursor": "c1"}, "",
		},
		{
			"WatchlistEvents/nil",
			func(c *Client) map[string]any { return c.WatchlistEvents(nil) },
			"GET", "/v1/watchlist/events", nil, "",
		},
	}

	// A key that breaks the query string if it is not encoded.
	const key = "a+b/c&d=e%41#f g"
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requests := 0
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				if r.Method != tc.method || r.URL.Path != tc.path {
					t.Errorf("sent %s %s, want %s %s", r.Method, r.URL.Path, tc.method, tc.path)
				}
				query := url.Values{"key": {key}, "source": {"go"}}
				for k, v := range tc.query {
					query.Set(k, v)
				}
				if got := r.URL.Query(); !reflect.DeepEqual(got, query) {
					t.Errorf("query = %v, want %v", got, query)
				}
				body, _ := io.ReadAll(r.Body)
				if tc.body == "" {
					if len(body) != 0 {
						t.Errorf("unexpected body: %s", body)
					}
				} else {
					if ct := r.Header.Get("Content-Type"); ct != "application/json" {
						t.Errorf("content-type = %q", ct)
					}
					var got, want any
					if err := json.Unmarshal([]byte(tc.body), &want); err != nil {
						t.Fatal(err)
					}
					if err := json.Unmarshal(body, &got); err != nil || !reflect.DeepEqual(got, want) {
						t.Errorf("body = %s, want %s", body, tc.body)
					}
				}
				io.WriteString(w, `{"success": true}`)
			}))
			defer srv.Close()

			if out := tc.call(New(key, WithBaseURL(srv.URL))); out["success"] != true {
				t.Errorf("result = %#v", out)
			}
			if requests != 1 {
				t.Errorf("sent %d requests, want 1", requests)
			}
		})
	}
}

func TestVehicleClassifyRequiresImageURL(t *testing.T) {
	defer func() {
		if got := recover(); got != "image URL required" {
			t.Errorf("panic = %v", got)
		}
	}()
	New("test-key").VehicleClassify(" ")
}

// call returns the result of f, or the text of its panic.
func call(t *testing.T, f func() map[string]any) (out map[string]any, message string) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			text, ok := r.(string)
			if !ok {
				t.Fatalf("panic value is %T, want string", r)
			}
			message = text
		}
	}()
	return f(), ""
}

func TestErrorsDoNotLeakAPIKey(t *testing.T) {
	const key = "secret/key+1"

	unreachable := httptest.NewServer(http.NotFoundHandler())
	unreachable.Close()
	serve := func(handler http.HandlerFunc) string {
		srv := httptest.NewServer(handler)
		t.Cleanup(srv.Close)
		return srv.URL
	}
	// The server repeats the request URL and the decoded key in everything it sends.
	echo := func(status int) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(status)
			io.WriteString(w, "<p>"+r.URL.String()+" "+r.URL.Query().Get("key")+"</p>")
		}
	}
	redirect := func(location func(*http.Request) string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Location", location(r))
			w.WriteHeader(http.StatusTemporaryRedirect)
		}
	}

	servers := []struct {
		name, baseURL, want string
	}{
		{"network failure", unreachable.URL, "HTTP request failed: "},
		{"401 with invalid JSON", serve(echo(http.StatusUnauthorized)), "Failed to decode JSON: "},
		{"200 with invalid JSON", serve(echo(http.StatusOK)), "Failed to decode JSON: "},
		{"redirect to a bad URL", serve(redirect(func(r *http.Request) string {
			return "http://bad host/?" + r.URL.RawQuery
		})), "HTTP request failed: "},
		{"redirect with the key in the path", serve(redirect(func(r *http.Request) string {
			return "ftp://example.com/" + r.URL.Query().Get("key")
		})), "HTTP request failed: "},
		{"redirect loop", serve(redirect(func(r *http.Request) string {
			return r.URL.String()
		})), "HTTP request failed: "},
		{"cut off body", serve(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Length", "1000")
			io.WriteString(w, r.URL.String())
		}), "Failed to read response body: "},
		{"bad base URL", "http://bad host", "Failed to parse URL: "},
	}
	calls := map[string]func(*Client) map[string]any{
		"GET":    func(c *Client) map[string]any { return c.Watchlist(nil) },
		"GET v1": func(c *Client) map[string]any { return c.MarketValueV1(params{"vin": "VIN"}) },
		"POST":   func(c *Client) map[string]any { return c.WatchlistTest(params{"vin": "VIN"}) },
		"DELETE": func(c *Client) map[string]any { return c.WatchlistUnregister(map[string]any{"vins": []string{"VIN"}}) },
		"CSV":    func(c *Client) map[string]any { return c.RecallsBatchDownload(params{"batchId": "b1"}) },
	}
	for _, server := range servers {
		for name, f := range calls {
			if name == "CSV" && strings.HasPrefix(server.want, "Failed to decode JSON") {
				continue // CSV downloads return bodies that are not JSON.
			}
			t.Run(server.name+"/"+name, func(t *testing.T) {
				_, message := call(t, func() map[string]any { return f(New(key, WithBaseURL(server.baseURL))) })
				if !strings.HasPrefix(message, server.want) {
					t.Errorf("panic = %q, want prefix %q", message, server.want)
				}
				for _, leak := range []string{"secret", "key=", "://", "/v1/", "source="} {
					if strings.Contains(message, leak) {
						t.Errorf("panic contains %q: %s", leak, message)
					}
				}
			})
		}
	}
}

// A 401 with a JSON body is returned like any other response. It does not panic.
func TestUnauthorizedJSONIsReturned(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		io.WriteString(w, `{"success": false, "message": "Invalid API key"}`)
	})
	out, message := call(t, func() map[string]any { return c.Watchlist(nil) })
	want := map[string]any{"success": false, "message": "Invalid API key"}
	if message != "" || !reflect.DeepEqual(out, want) {
		t.Errorf("result = %#v, panic = %q", out, message)
	}
}

func TestNetworkErrorsKeepTheirCause(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	_, message := call(t, func() map[string]any { return New("test-key", WithBaseURL(srv.URL)).Watchlist(nil) })
	if !strings.Contains(message, "refused") {
		t.Errorf("panic = %q", message)
	}
}
