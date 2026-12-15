package gcpfilestore

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"pricing-catalog/pkg/connector"
	"pricing-catalog/pkg/connector/testkit"
)

func TestConnectorContract(t *testing.T) {
	newConnector := func() connector.Connector {
		data, err := os.ReadFile(filepath.Join("testdata", "source.json"))
		if err != nil {
			t.Fatalf("read fixture: %v", err)
		}
		return New(bytes.NewReader(data))
	}

	records := testkit.AssertConnectorContract(t, newConnector)
	if len(records) != 14 {
		t.Fatalf("expected 14 records, got %d", len(records))
	}

	type spotKey struct {
		sku    string
		region string
	}
	pricesByKey := make(map[spotKey]string, len(records))
	for _, r := range records {
		if r.Provider != "gcp" {
			t.Fatalf("expected provider %q, got %q", "gcp", r.Provider)
		}
		pricesByKey[spotKey{sku: r.SKU, region: r.Region}] = r.Price.Amount
	}

	checks := []struct {
		sku    string
		region string
		want   string
	}{
		{sku: "filestore-zonal-capacity-custom", region: "us-central1", want: "0.12"},
		{sku: "filestore-regional-instance-custom", region: "us-central1", want: "40.00"},
		{sku: "filestore-backup-backup_capacity", region: "us-central1", want: "0.08"},
		{sku: "filestore-zonal-capacity", region: "europe-west1", want: "0.28"},
	}

	for _, c := range checks {
		got, ok := pricesByKey[spotKey{sku: c.sku, region: c.region}]
		if !ok {
			t.Errorf("missing expected record for sku=%q region=%q", c.sku, c.region)
			continue
		}
		if got != c.want {
			t.Errorf("record (%q, %q): expected price %q, got %q", c.sku, c.region, c.want, got)
		}
	}
}

func TestNormalizeValidation(t *testing.T) {
	tests := []struct {
		name  string
		entry priceEntry
	}{
		{
			name: "unknown tier",
			entry: priceEntry{
				Tier:             "hyperdisk_tier",
				Region:           "us-central1",
				Dimension:        "capacity",
				PricePerGiBMonth: "0.16",
			},
		},
		{
			name: "missing region",
			entry: priceEntry{
				Tier:             "basic_hdd",
				Region:           "",
				Dimension:        "capacity",
				PricePerGiBMonth: "0.16",
			},
		},
		{
			name: "negative price",
			entry: priceEntry{
				Tier:             "basic_hdd",
				Region:           "us-central1",
				Dimension:        "capacity",
				PricePerGiBMonth: "-0.16",
			},
		},
		{
			name: "unknown dimension",
			entry: priceEntry{
				Tier:             "basic_hdd",
				Region:           "us-central1",
				Dimension:        "throughput",
				PricePerGiBMonth: "0.16",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := sourceFile{
				Provider:   "gcp",
				Service:    "filestore",
				SourceURL:  pricingPageURL,
				CapturedAt: "2026-12-14",
				Prices:     []priceEntry{tc.entry},
			}
			if _, err := normalizePrices(&src); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestFetchContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	c := New(bytes.NewReader([]byte(`{}`)))
	_, err := c.Fetch(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
