package carsxe

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return New("test-key", WithBaseURL(srv.URL), WithHTTPClient(srv.Client()))
}

func TestRecallsYmm(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s", r.Method)
		}
		if r.URL.Path != "/v1/recalls-ymm" {
			t.Errorf("path = %s", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("key") != "test-key" || q.Get("year") != "2026" || q.Get("make") != "toyota" {
			t.Errorf("query = %s", r.URL.RawQuery)
		}
		json.NewEncoder(w).Encode(map[string]any{"success": true})
	})
	out := c.RecallsYmm(map[string]string{"year": "2026", "make": "toyota", "model": "corolla"})
	if out["success"] != true {
		t.Fatalf("got %#v", out)
	}
}

func TestSubmitRecallsBatch(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s", r.Method)
		}
		if r.URL.Path != "/v1/recalls-batch/submit" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("content-type = %s", r.Header.Get("Content-Type"))
		}
		body, _ := io.ReadAll(r.Body)
		var payload map[string]any
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Fatalf("body: %v", err)
		}
		vins, _ := payload["vins"].([]any)
		if len(vins) != 2 {
			t.Errorf("vins = %#v", payload["vins"])
		}
		json.NewEncoder(w).Encode(map[string]any{"success": true, "data": map[string]any{"batchId": "brb_test"}})
	})
	out := c.SubmitRecallsBatch(map[string]any{"vins": []string{"1HGBH41JXMN109186", "5YJSA1E26HF000001"}})
	data := out["data"].(map[string]any)
	if data["batchId"] != "brb_test" {
		t.Fatalf("got %#v", out)
	}
}

func TestRecallsBatchStatusResults(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s", r.Method)
		}
		if r.URL.Query().Get("batchId") != "brb_1" {
			t.Errorf("batchId = %s", r.URL.Query().Get("batchId"))
		}
		json.NewEncoder(w).Encode(map[string]any{"path": r.URL.Path})
	})
	if c.RecallsBatchStatus(map[string]string{"batchId": "brb_1"})["path"] != "/v1/recalls-batch/status" {
		t.Fatal("status path")
	}
	if c.RecallsBatchResults(map[string]string{"batchId": "brb_1"})["path"] != "/v1/recalls-batch/results" {
		t.Fatal("results path")
	}
}

func TestRecallsBatchDownloadCSV(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/recalls-batch/download" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "text/csv")
		io.WriteString(w, "vin,hasRecalls\n1HGBH41JXMN109186,true\n")
	})
	out := c.RecallsBatchDownload(map[string]string{"batchId": "brb_1"})
	csv, _ := out["csv"].(string)
	if csv == "" || csv[:3] != "vin" {
		t.Fatalf("got %#v", out)
	}
}

func TestYmmOptions(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("year") != "2026" {
			t.Errorf("year = %s", r.URL.Query().Get("year"))
		}
		json.NewEncoder(w).Encode(map[string]any{"path": r.URL.Path})
	})
	out := c.YmmOptions(map[string]string{"year": "2026"})
	if out["path"] != "/v1/ymm-options" {
		t.Fatalf("got path %v", out["path"])
	}
}

func TestRequestErrorsDoNotLeakAPIKey(t *testing.T) {
	const key = "secret/key+1"
	unreachable := httptest.NewServer(http.NotFoundHandler())
	unreachable.Close()
	// A bad redirect that repeats the request URL inside the wrapped error.
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "http://bad host/?"+r.URL.RawQuery)
		w.WriteHeader(http.StatusFound)
	}))
	defer redirect.Close()

	calls := map[string]func(*Client){
		"doRequest":    func(c *Client) { c.Specs(map[string]string{"vin": "1HGBH41JXMN109186"}) },
		"doRequestCSV": func(c *Client) { c.RecallsBatchDownload(map[string]string{"batchId": "brb_1"}) },
	}
	for server, baseURL := range map[string]string{"unreachable": unreachable.URL, "redirect": redirect.URL} {
		for name, call := range calls {
			t.Run(server+"/"+name, func(t *testing.T) {
				defer func() {
					msg := fmt.Sprint(recover())
					if !strings.HasPrefix(msg, "HTTP request failed: ") || !strings.Contains(msg, "key=REDACTED") {
						t.Errorf("unexpected panic: %s", msg)
					}
					if strings.Contains(msg, "secret") {
						t.Errorf("API key leaked: %s", msg)
					}
				}()
				call(New(key, WithBaseURL(baseURL)))
			})
		}
	}
}
