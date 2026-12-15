package gcpfilestore

import (
	"strings"
	"testing"

	"pricing-catalog/pkg/catalog"
)

func baseSource(prices ...priceEntry) *sourceFile {
	return &sourceFile{
		Provider:   providerName,
		Service:    "filestore",
		SourceURL:  pricingPageURL,
		CapturedAt: "2026-12-14",
		Prices:     prices,
	}
}

func boolPtr(b bool) *bool { return &b }

func TestNormalizePricesHappyPath(t *testing.T) {
	src := baseSource(priceEntry{
		Tier:             "basic_hdd",
		Region:           "US-Central1",
		Dimension:        "capacity",
		PricePerGiBMonth: "0.16",
		CapacityMinGiB:   "1024",
		CapacityMaxGiB:   "65433.6",
	})

	records, err := normalizePrices(src)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("expected 1 record, got %d", len(records))
	}

	r := records[0]
	if r.Provider != providerName {
		t.Errorf("provider: want %q, got %q", providerName, r.Provider)
	}
	if r.Product != productName {
		t.Errorf("product: want %q, got %q", productName, r.Product)
	}
	if r.SKU != "filestore-basic_hdd-capacity" {
		t.Errorf("sku: got %q", r.SKU)
	}
	if r.ProviderSKUID != r.SKU {
		t.Errorf("provider sku id: want %q, got %q", r.SKU, r.ProviderSKUID)
	}
	if r.Region != "us-central1" {
		t.Errorf("region should be lowercased, got %q", r.Region)
	}
	if r.BillingUnit != unitGiBMonth {
		t.Errorf("billing unit: want %q, got %q", unitGiBMonth, r.BillingUnit)
	}
	if r.PurchaseModel != purchaseModel {
		t.Errorf("purchase model: got %q", r.PurchaseModel)
	}
	if r.Price.Amount != "0.16" || r.Price.Currency != currencyUSD {
		t.Errorf("price: got %+v", r.Price)
	}
	if r.Tier != nil {
		t.Errorf("capacity range must not be recorded as Tier, got %+v", r.Tier)
	}
	if r.Attributes["capacity_min_gib"] != "1024" || r.Attributes["capacity_max_gib"] != "65433.6" {
		t.Errorf("capacity range attributes: got %+v", r.Attributes)
	}
	if r.Source.URL != pricingPageURL || r.Source.Type != sourceType {
		t.Errorf("source: got %+v", r.Source)
	}
}
func TestNormalizePricesBillingUnits(t *testing.T) {
	tests := []struct {
		name     string
		entry    priceEntry
		wantUnit string
		wantAmt  string
	}{
		{
			name:     "instance uses monthly instance price",
			entry:    priceEntry{Tier: "zonal", Region: "us-central1", Dimension: "instance", PricePerMonth: "20.00"},
			wantUnit: unitMonth,
			wantAmt:  "20.00",
		},
		{
			name:     "iops uses monthly iops price",
			entry:    priceEntry{Tier: "regional", Region: "us-central1", Dimension: "iops", PricePerIOPSMonth: "0.027"},
			wantUnit: unitIOPSMonth,
			wantAmt:  "0.027",
		},
		{
			name:     "backup capacity uses GiB month",
			entry:    priceEntry{Tier: "backup", Region: "us-central1", Dimension: "backup_capacity", PricePerGiBMonth: "0.08"},
			wantUnit: unitGiBMonth,
			wantAmt:  "0.08",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			records, err := normalizePrices(baseSource(tc.entry))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if records[0].BillingUnit != tc.wantUnit {
				t.Errorf("billing unit: want %q, got %q", tc.wantUnit, records[0].BillingUnit)
			}
			if records[0].Price.Amount != tc.wantAmt {
				t.Errorf("amount: want %q, got %q", tc.wantAmt, records[0].Price.Amount)
			}
		})
	}
}

func TestNormalizePricesCustomPerformanceSKU(t *testing.T) {
	src := baseSource(
		priceEntry{Tier: "zonal", Region: "us-central1", Dimension: "capacity",
			CustomPerformance: boolPtr(false), PricePerGiBMonth: "0.25"},
		priceEntry{Tier: "zonal", Region: "us-central1", Dimension: "capacity",
			CustomPerformance: boolPtr(true), PricePerGiBMonth: "0.12"},
	)

	records, err := normalizePrices(src)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	skus := map[string]string{}
	for _, r := range records {
		skus[r.SKU] = r.Price.Amount
	}
	if skus["filestore-zonal-capacity"] != "0.25" {
		t.Errorf("standard zonal capacity: got %q", skus["filestore-zonal-capacity"])
	}
	if skus["filestore-zonal-capacity-custom"] != "0.12" {
		t.Errorf("custom zonal capacity: got %q", skus["filestore-zonal-capacity-custom"])
	}
}

func TestNormalizePricesDimensionsAndNotes(t *testing.T) {
	src := baseSource(priceEntry{
		Tier:              "basic_hdd",
		Region:            "us-central1",
		Dimension:         "instance",
		CustomPerformance: boolPtr(false),
		PricePerMonth:     "33.00",
		Notes:             "waived at 1 TiB and above",
	})

	records, err := normalizePrices(src)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	r := records[0]
	if r.Dimensions["tier"] != "basic_hdd" || r.Dimensions["dimension"] != "instance" {
		t.Errorf("dimensions: got %+v", r.Dimensions)
	}
	if r.Dimensions["custom_performance"] != "false" {
		t.Errorf("custom_performance: got %q", r.Dimensions["custom_performance"])
	}
	if r.Attributes["notes"] != "waived at 1 TiB and above" {
		t.Errorf("notes not preserved: got %+v", r.Attributes)
	}
	if _, ok := r.Attributes["capacity_min_gib"]; ok {
		t.Errorf("unexpected capacity attribute on instance row: %+v", r.Attributes)
	}
}
func TestNormalizePricesOpenEndedCapacity(t *testing.T) {
	src := baseSource(priceEntry{
		Tier:             "basic_ssd",
		Region:           "us-central1",
		Dimension:        "capacity",
		PricePerGiBMonth: "0.30",
		CapacityMinGiB:   "2560",
	})

	records, err := normalizePrices(src)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	r := records[0]
	if r.Attributes["capacity_min_gib"] != "2560" {
		t.Errorf("capacity_min_gib: got %+v", r.Attributes)
	}
	if _, ok := r.Attributes["capacity_max_gib"]; ok {
		t.Errorf("open-ended range should omit capacity_max_gib, got %+v", r.Attributes)
	}
	if r.Tier != nil {
		t.Errorf("Tier must stay unset for capacity ranges, got %+v", r.Tier)
	}
}

func TestNormalizePricesDeterministicOrder(t *testing.T) {
	entries := []priceEntry{
		{Tier: "zonal", Region: "us-central1", Dimension: "capacity", PricePerGiBMonth: "0.25"},
		{Tier: "basic_hdd", Region: "us-central1", Dimension: "capacity", PricePerGiBMonth: "0.16"},
		{Tier: "backup", Region: "us-central1", Dimension: "backup_capacity", PricePerGiBMonth: "0.08"},
	}

	first, err := normalizePrices(baseSource(entries...))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	reversed := []priceEntry{entries[2], entries[0], entries[1]}
	second, err := normalizePrices(baseSource(reversed...))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(first) != len(second) {
		t.Fatalf("length differs: %d vs %d", len(first), len(second))
	}
	for i := range first {
		if catalog.RecordKey(first[i]) != catalog.RecordKey(second[i]) {
			t.Errorf("order differs at %d: %q vs %q", i,
				catalog.RecordKey(first[i]), catalog.RecordKey(second[i]))
		}
	}
}

func TestNormalizePricesSourceErrors(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*sourceFile)
		errText string
	}{
		{
			name:    "wrong provider",
			mutate:  func(s *sourceFile) { s.Provider = "aws" },
			errText: "unexpected provider",
		},
		{
			name:    "wrong service",
			mutate:  func(s *sourceFile) { s.Service = "persistent-disk" },
			errText: "unexpected service",
		},
		{
			name:    "no prices",
			mutate:  func(s *sourceFile) { s.Prices = nil },
			errText: "no prices in source",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := baseSource(priceEntry{
				Tier: "basic_hdd", Region: "us-central1",
				Dimension: "capacity", PricePerGiBMonth: "0.16",
			})
			tc.mutate(src)
			_, err := normalizePrices(src)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !strings.Contains(err.Error(), tc.errText) {
				t.Errorf("error %q does not contain %q", err, tc.errText)
			}
		})
	}
}

func TestNormalizePricesMissingMonthlyPrice(t *testing.T) {
	_, err := normalizePrices(baseSource(priceEntry{
		Tier:      "zonal",
		Region:    "us-central1",
		Dimension: "iops",
		// PricePerIOPSMonth deliberately omitted
	}))
	if err == nil {
		t.Fatal("expected error for missing monthly price, got nil")
	}
}

func TestNormalizePricesInvalidPriceString(t *testing.T) {
	_, err := normalizePrices(baseSource(priceEntry{
		Tier:             "basic_hdd",
		Region:           "us-central1",
		Dimension:        "capacity",
		PricePerGiBMonth: "abc",
	}))
	if err == nil {
		t.Fatal("expected error for non-numeric price, got nil")
	}
}
