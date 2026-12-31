# 🚗 CarsXE API (Go Package)

[![Go Reference](https://pkg.go.dev/badge/github.com/carsxe/carsxe-go-package.svg)](https://pkg.go.dev/github.com/carsxe/carsxe-go-package)

**[CarsXE](https://carsxe.com)** is a powerful and developer-friendly API that gives you instant access to a wide range of vehicle data. From [VIN decoding](https://carsxe.com/vehicle-specifications) and [market value](https://carsxe.com/vehicle-market-value) estimation to [vehicle history](https://carsxe.com/vehicle-history), [images](https://carsxe.com/vehicle-images), OBD code explanations, and [plate recognition](https://carsxe.com/vehicle-plate-decoder), CarsXE provides everything you need to build automotive applications at scale.

🌐 **Website:** [https://carsxe.com](https://carsxe.com)  
📄 **Docs:** [https://carsxe.com/docs](https://carsxe.com/docs)  
📦 **All Products:** [https://carsxe.com/all-products](https://carsxe.com/all-products)

**Product pages:** [Vehicle History](https://carsxe.com/vehicle-history) · [Plate Decoder](https://carsxe.com/vehicle-plate-decoder) · [Vehicle Specifications](https://carsxe.com/vehicle-specifications) · [International VIN Decoder](https://carsxe.com/international-vin-decoder) · [Vehicle Images](https://carsxe.com/vehicle-images) · [Vehicle Recalls](https://carsxe.com/vehicle-recalls) · [Market Value](https://carsxe.com/vehicle-market-value)

To get started with the CarsXE API, follow these steps:

1. **Sign up for a CarsXE account:**
   - [Register here](https://carsxe.com/register)
   - Add a [payment method](https://carsxe.com/dashboard/billing#payment-methods) to activate your subscription and get your API key.

2. **Install the CarsXE Go package:**

   Run this command in your terminal:

   ```bash
   go get -u github.com/carsxe/carsxe-go-package
   ```

3. **Import the CarsXE API into your code:**

   ```go
   import "github.com/carsxe/carsxe-go-package"
   ```

4. **Initialize the API with your API key:**

   ```go
   client := carsxe.New("YOUR_API_KEY")
   ```

5. **Use the various endpoint methods provided by the API to access the data you need.**

## Usage

```go
package main

import (
	"fmt"

	"github.com/carsxe/carsxe-go-package"
)

func main() {
	client := carsxe.New("YOUR_API_KEY")
	vin := "WBAFR7C57CC811956"

	vehicle := client.Specs(map[string]string{"vin": vin})
	fmt.Println(vehicle["input"].(map[string]interface{})["vin"])
}
```

---

## 📚 Endpoints

The CarsXE API provides the following endpoint methods:

### `Specs` – Decode VIN & get full [vehicle specifications](https://carsxe.com/vehicle-specifications)

**Required:**

- `vin`

**Optional:**

- `deepdata`
- `disableIntVINDecoding`

**Example:**

```go
vehicle := client.Specs(map[string]string{"vin": "WBAFR7C57CC811956"})
```

---

### `InternationalVINDecoder` – Decode VIN with [worldwide support](https://carsxe.com/international-vin-decoder)

**Required:**

- `vin`

**Optional:**

- None

**Example:**

```go
intvin := client.InternationalVINDecoder(map[string]string{"vin": "WF0MXXGBWM8R43240"})
```

---

### `PlateDecoder` – Decode [license plate](https://carsxe.com/vehicle-plate-decoder) info (plate, country)

**Required:**

- `plate`
- `country` (always required except for US, where it is optional and defaults to 'US')

**Optional:**

- `state` (required for some countries, e.g. US, AU, CA)
- `district` (required for Pakistan)

> **Note:**
>
> - The `state` parameter is required only when applicable (for
>   specific countries such as US, AU, CA, etc.).
> - For Pakistan (`country='pk'`), both `state` and `district`
>   are required.

**Example:**

```go
decodedPlate := client.PlateDecoder(map[string]string{"plate": "7XER187", "state": "CA", "country": "US"})
```

---

### `MarketValue` – Estimate vehicle [market value](https://carsxe.com/vehicle-market-value) based on VIN

**Required:**

- `vin`

**Optional:**

- `state` — US state code for regional pricing (e.g. `CA`, `TX`)
- `mileage` — current mileage to adjust the value
- `condition` — vehicle condition: `excellent` | `clean` | `average` | `rough`

**Example:**

```go
marketvalueDetailed := client.MarketValue(map[string]string{"vin": "WBAFR7C57CC811956", "state": "CA", "mileage": "45000", "condition": "clean"})
```

---

### `MarketValueV1` – Legacy market value (v1)

This is the legacy v1 endpoint (`GET /marketvalue`). It still works for existing integrations. For new code, use `MarketValue` (v2), which also supports `state`, `mileage` and `condition`.

> **Note:** This method is not in every release. In a release without it, code that calls it does not compile. To upgrade to the newest release, run `go get -u github.com/carsxe/carsxe-go-package`. If it is still missing, it is not published yet.

**Required:**

- `vin`

**Optional:**

- `format` — keep the default, `json`. This SDK parses JSON, so `xml` fails

**Example:**

```go
marketvalueV1 := client.MarketValueV1(map[string]string{"vin": "WBAFR7C57CC811956"})
```

---

### `History` – Retrieve [vehicle history](https://carsxe.com/vehicle-history)

**Required:**

- `vin`

**Optional:**

- None

**Example:**

```go
history := client.History(map[string]string{"vin": "WBAFR7C57CC811956"})
```

---

### `Images` – Fetch [images](https://carsxe.com/vehicle-images) by make, model, year, trim

**Required:**

- `make`
- `model`

**Optional:**

- `year`
- `trim`
- `color`
- `transparent`
- `angle`
- `photoType`
- `size`
- `license`

**Example:**

```go
images := client.Images(map[string]string{"make": "BMW", "model": "X5", "year": "2019"})
```

---

### `Recalls` – Get safety [recall](https://carsxe.com/vehicle-recalls) data for a VIN

**Required:**

- `vin`

**Optional:**

- None

**Example:**

```go
recalls := client.Recalls(map[string]string{"vin": "1C4JJXR64PW696340"})
```

---

### `PlateImageRecognition` – Read & decode [plates](https://carsxe.com/vehicle-plate-decoder) from images

**Required:**

- `imageURL`

**Optional:**

- None

**Example:**

```go
plateimg := client.PlateImageRecognition("https://imagedelivery.net/moyiiSImjJPI_EZVxNMBBw/f49aed53-d736-4370-f3f4-97418841c800/public")
```

![Plate recognition sample](https://imagedelivery.net/moyiiSImjJPI_EZVxNMBBw/f49aed53-d736-4370-f3f4-97418841c800/public)

---

### `VinOCR` – Extract VINs from images using OCR

**Required:**

- `imageURL`

**Optional:**

- None

**Example:**

```go
vinocr := client.VinOCR("https://imagedelivery.net/moyiiSImjJPI_EZVxNMBBw/f49aed53-d736-4370-f3f4-97418841c800/public")
```

---

### `YearMakeModel` – Query vehicle by year, make, model and trim (optional)

**Required:**

- `year`
- `make`
- `model`

**Optional:**

- `trim`

**Example:**

```go
yymm := client.YearMakeModel(map[string]string{"year": "2012", "make": "BMW", "model": "5 Series"})
```

---

### `ObdCodesDecoder` – Decode OBD error/diagnostic codes

**Required:**

- `code`

**Optional:**

- None

**Example:**

```go
obdcode := client.ObdCodesDecoder(map[string]string{"code": "P0115"})
```

---

### `LienAndTheft` – Check lien and theft records by VIN

**Required:**

- `vin`

**Optional:**

- None

**Example:**

```go
lienTheft := client.LienAndTheft(map[string]string{"vin": "2C3CDXFG1FH762860"})
```

---

### `RecallsYmm` – Get safety [recall](https://carsxe.com/vehicle-recalls) data by year, make, and model

**Required:**

- `year`
- `make`
- `model`

**Optional:**

- None

**Example:**

```go
recallsYmm := client.RecallsYmm(map[string]string{"year": "2026", "make": "toyota", "model": "corolla"})
```

---

### `SubmitRecallsBatch` – Submit VINs for async bulk [recall](https://carsxe.com/vehicle-recalls) checking

POST JSON to `/v1/recalls-batch/submit`. Provide at least one of `vins`, `csv`, or `csvUrl` (they can be combined). Max 10,000 unique VINs.

**Required (at least one):**

- `vins` — array of 17-character VIN strings
- `csv` — inline CSV text
- `csvUrl` — HTTPS URL to a CSV file

**Optional:**

- `webhookUrl` — HTTPS URL notified when the batch finishes

**Example:**

```go
batch := client.SubmitRecallsBatch(map[string]any{
	"vins": []string{"1HGBH41JXMN109186", "5YJSA1E26HF000001", "1C4JJXR64PW696340"},
})
```

---

### `RecallsBatchStatus` – Poll a [recall](https://carsxe.com/vehicle-recalls) batch job

**Required:**

- `batchId`

**Optional:**

- None

**Example:**

```go
status := client.RecallsBatchStatus(map[string]string{"batchId": "brb_mnablbn7_wvbaqv"})
```

---

### `RecallsBatchResults` – Fetch completed [recall](https://carsxe.com/vehicle-recalls) batch results as JSON

**Required:**

- `batchId`

**Optional:**

- None

**Example:**

```go
results := client.RecallsBatchResults(map[string]string{"batchId": "brb_mnablbn7_wvbaqv"})
```

---

### `RecallsBatchDownload` – Download completed [recall](https://carsxe.com/vehicle-recalls) batch results as CSV

**Required:**

- `batchId`

**Optional:**

- None

CSV responses are returned as `map[string]any{"csv": "<csv text>"}`. JSON error bodies are decoded as usual.

**Example:**

```go
download := client.RecallsBatchDownload(map[string]string{"batchId": "brb_mnablbn7_wvbaqv"})
```

---

### `YmmOptions` – List years, makes, models, variants, or trims for dropdowns

**Required:**

- None (no filters lists years)

**Optional:**

- `dimension` — `years` | `makes` | `models` | `trims` | `variants`
- `year`
- `make` (required for `dimension=models`)
- `model` (required for `dimension=trims`, and for `dimension=variants` unless both `year` and `make` are set)
- `trim` — substring filter on trim/variant names

**Example:**

```go
years := client.YmmOptions(map[string]string{})
makes := client.YmmOptions(map[string]string{"year": "2026"})
models := client.YmmOptions(map[string]string{"make": "Toyota"})
variants := client.YmmOptions(map[string]string{"year": "2026", "make": "Toyota", "model": "Tacoma"})
```

---

> **Note:** The 14 methods below, from `RecallsCampaigns` to `WatchlistEvents`, are not in every release. In a release without them, code that calls them does not compile. To upgrade to the newest release, run `go get -u github.com/carsxe/carsxe-go-package`. If they are still missing, they are not published yet.
>
> GET methods take a `map[string]string`, so pass numbers as strings. POST and DELETE methods take a JSON body, so use real numbers and slices there. The client does not check required fields; the API returns an error for a missing one.

### `RecallsCampaigns` – Look up a manufacturer [recall campaign](https://carsxe.com/recalls-campaigns) code

`GET /v1/recalls-campaigns`

**Required:**

- `make`
- `code`

**Optional:**

- None

**Example:**

```go
campaign := client.RecallsCampaigns(map[string]string{"make": "volkswagen", "code": "37M2"})
```

---

### `RecallsCampaignsBulk` – Look up 1 to 100 [recall campaign](https://carsxe.com/recalls-campaigns) codes for one make

`POST /v1/recalls-campaigns/bulk`

**Required:**

- `make`
- `codes` (array of 1 to 100 codes)

**Optional:**

- None

**Example:**

```go
campaigns := client.RecallsCampaignsBulk(map[string]any{
	"make":  "volkswagen",
	"codes": []string{"37M2", "37M3"},
})
```

---

### `VehicleDimensions` – Get measurements, parking category and weight class

`GET /v1/vehicle/dimensions`

**Required (exactly one set):**

- `vin`
- or `plate` and `state` (US)
- or `year`, `make`, `model` and `trim`

**Optional:**

- None

**Example:**

```go
dimensions := client.VehicleDimensions(map[string]string{"vin": "3TMKB5FNXRM012539"})
```

---

### `VehicleClassify` – Get the same dimensions data from a photo of one US plate

`POST /v1/vehicle/classify`

**Required:**

- `imageURL` (public image URL)

**Optional:**

- None

**Example:**

```go
classified := client.VehicleClassify("https://example.com/us-plate.jpg")
```

---

### `VehicleTCO` – Project the [total cost of ownership](https://carsxe.com/vehicle-tco)

`GET /v1/vehicle/tco`

Available on request.

**Required:**

- `vin`
- `zip` (string, to keep leading zeros)
- `annual_miles`

**Optional:**

- `years`

**Example:**

```go
tco := client.VehicleTCO(map[string]string{"vin": "4T1BF1FK6HU280187", "zip": "20878", "annual_miles": "12000"})
```

---

### `CollateralScore` – Score vehicle collateral risk for lenders

`POST /v1/vehicle/collateral-score`

Available on request.

**Required:**

- `vin`
- `mileage`
- `zip` (string, to keep leading zeros)

**Optional:**

- `loan_term_months`

**Example:**

```go
loan := map[string]any{"vin": "3TMKB5FNXRM012539", "mileage": 42000, "zip": "20878", "loan_term_months": 48}
score := client.CollateralScore(loan)
```

---

### `SubmitCollateralScoreBatch` – Score 1 to 500 vehicles in one batch

`POST /v1/vehicle/collateral-score/batch`

Available on request.

**Required:**

- `vehicles` (array of objects with the `CollateralScore` parameters)

**Optional:**

- `webhook_url`

**Example:**

```go
scoreBatch := client.SubmitCollateralScoreBatch(map[string]any{"vehicles": []any{loan}})
```

---

### `CollateralScoreBatchStatus` – Get batch progress and results

`GET /v1/vehicle/collateral-score/batch`

Available on request.

**Required:**

- `batch_id`

**Optional:**

- None

**Example:**

```go
scoreResults := client.CollateralScoreBatchStatus(map[string]string{"batch_id": "YOUR_BATCH_ID"})
```

---

### `WatchlistRegister` – Monitor 1 to 25 VINs and get webhooks for recall and value changes

`POST /v1/watchlist/register`

> **Note:** VIN Watchlist endpoints work only when VIN Watchlist is available (otherwise they return 404), and your account must be on credit billing (otherwise 403).

Store the `webhook_secret` returned for each VIN. You need it to verify webhooks.

**Required:**

- `vins` (array of 1 to 25 VINs)
- `events` (array of `recall_new`, `recall_remedy_available`, `value_shift`)
- `webhook_url`

**Optional:**

- `value_alert` (object with `interval_days`, `threshold_percent`, `comparison_days`; only with `value_shift`)
- `metadata` (object)

**Example:**

```go
registered := client.WatchlistRegister(map[string]any{
	"vins":        []string{"1HGCV1F34LA000001"},
	"events":      []string{"recall_new", "recall_remedy_available", "value_shift"},
	"webhook_url": "https://example.com/webhooks/carsxe-watchlist",
	"value_alert": map[string]any{"interval_days": 7, "threshold_percent": 8, "comparison_days": 30},
})
```

---

### `WatchlistUnregister` – Stop monitoring 1 to 25 VINs

`DELETE /v1/watchlist/unregister`

**Required:**

- `vins` (array of 1 to 25 VINs)

**Optional:**

- None

**Example:**

```go
client.WatchlistUnregister(map[string]any{"vins": []string{"1HGCV1F34LA000001"}})
```

---

### `Watchlist` – List monitored VINs

`GET /v1/watchlist`

**Required:**

- None

**Optional:**

- `limit`
- `cursor` (the `next_cursor` of the previous page)

**Example:**

```go
watched := client.Watchlist(map[string]string{"limit": "25"})
```

---

### `WatchlistDashboard` – Get a summary of the monitored fleet

`GET /v1/watchlist/dashboard`

**Required:**

- None

**Optional:**

- None

**Example:**

```go
fleet := client.WatchlistDashboard()
```

---

### `WatchlistTest` – Send a test webhook event for a registered VIN

`POST /v1/watchlist/test`

**Required:**

- `vin`

**Optional:**

- None

**Example:**

```go
client.WatchlistTest(map[string]any{"vin": "1HGCV1F34LA000001"})
```

---

### `WatchlistEvents` – List webhook events and delivery status

`GET /v1/watchlist/events`

**Required:**

- None

**Optional:**

- `limit`
- `cursor` (the `next_cursor` of the previous page)

**Example:**

```go
events := client.WatchlistEvents(map[string]string{"limit": "25"})
```

---

## Notes & Best Practices

- **Parameter requirements:** Each endpoint requires specific parameters—see the Required/Optional fields above.
- **Return values:** All responses are Go maps (`map[string]any`) for easy access and manipulation.
- **Error handling:** The client currently panics on network or JSON decode errors. Panic messages never include the request URL, the API key or the response body. Consider wrapping calls with `recover` or modifying the client to return errors for production use.
- **More info:** For advanced usage and full details, visit the [official API documentation](https://carsxe.com/docs).

---

## Overall

The CarsXE Go package provides a wide range of powerful, easy-to-use tools for accessing and integrating vehicle data into your applications and services. Whether you're a developer or a business owner, you can quickly get the information you need to take your projects to the next level—without hassle or inconvenience.
