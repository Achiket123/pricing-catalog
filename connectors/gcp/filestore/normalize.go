package gcpfilestore

import (
	"cmp"
	"fmt"
	"math/big"
	"slices"
	"strconv"
	"strings"

	"pricing-catalog/pkg/catalog"
)

const (
	sourceType    = "gcp_pricing_page"
	productName   = "Cloud Filestore"
	purchaseModel = "on_demand"
	currencyUSD   = "USD"
	serviceName   = "filestore"
)

// House billing units, aligned with the persistent-disk connector.
const (
	unitGiBMonth  = "GiBy.mo"
	unitMonth     = "mo"
	unitIOPSMonth = "IOPS.mo" // unverified against persistent-disk; see DESIGN notes
)

// normalizePrices validates every fixture entry and converts it into a
// canonical PricingRecord. Output is sorted by the canonical record key so
// repeated runs produce identical results.
func normalizePrices(src *sourceFile) ([]catalog.PricingRecord, error) {
	if src.Provider != providerName {
		return nil, fmt.Errorf("unexpected provider %q", src.Provider)
	}
	if src.Service != serviceName {
		return nil, fmt.Errorf("unexpected service %q", src.Service)
	}
	if len(src.Prices) == 0 {
		return nil, fmt.Errorf("no prices in source")
	}

	records := make([]catalog.PricingRecord, 0, len(src.Prices))
	for i, p := range src.Prices {
		rec, err := normalizeEntry(src, p)
		if err != nil {
			return nil, fmt.Errorf("price entry %d (%s/%s/%s): %w",
				i, p.Tier, p.Region, p.Dimension, err)
		}
		records = append(records, rec)
	}

	slices.SortFunc(records, func(a, b catalog.PricingRecord) int {
		return cmp.Compare(catalog.RecordKey(a), catalog.RecordKey(b))
	})
	return records, nil
}

// normalizeEntry validates one fixture row and maps it to a PricingRecord.
func normalizeEntry(src *sourceFile, p priceEntry) (catalog.PricingRecord, error) {
	if !validTiers[p.Tier] {
		return catalog.PricingRecord{}, fmt.Errorf("unknown tier %q", p.Tier)
	}
	if !validDimensions[p.Dimension] {
		return catalog.PricingRecord{}, fmt.Errorf("unknown dimension %q", p.Dimension)
	}

	region := strings.ToLower(strings.TrimSpace(p.Region))
	if region == "" {
		return catalog.PricingRecord{}, fmt.Errorf("missing region")
	}

	amount, billingUnit, err := priceFor(p)
	if err != nil {
		return catalog.PricingRecord{}, err
	}

	rat, ok := new(big.Rat).SetString(amount)
	if !ok {
		return catalog.PricingRecord{}, fmt.Errorf("invalid price %q", amount)
	}
	if rat.Sign() < 0 {
		return catalog.PricingRecord{}, fmt.Errorf("negative price %q", amount)
	}

	custom := p.CustomPerformance != nil && *p.CustomPerformance
	sku := skuID(p.Tier, p.Dimension, custom)

	dims := map[string]string{
		"tier":      p.Tier,
		"dimension": p.Dimension,
	}
	if p.CustomPerformance != nil {
		dims["custom_performance"] = strconv.FormatBool(custom)
	}

	// Capacity ranges describe the quantity a rate applies to, which is not
	// the same thing as the catalog Tier (a price that applies from a given
	// quantity). They are therefore recorded as attributes, and Tier is left
	// unset for these rows.
	attrs := map[string]string{}
	if p.CapacityMinGiB != "" {
		attrs["capacity_min_gib"] = p.CapacityMinGiB
	}
	if p.CapacityMaxGiB != "" {
		attrs["capacity_max_gib"] = p.CapacityMaxGiB
	}
	if p.Notes != "" {
		attrs["notes"] = p.Notes
	}

	return catalog.PricingRecord{
		Provider:          providerName,
		Product:           productName,
		SKU:               sku,
		ProviderProductID: src.Service,
		ProviderSKUID:     sku,
		Region:            region,
		PurchaseModel:     purchaseModel,
		BillingUnit:       billingUnit,
		PricingDimension:  p.Dimension,
		Dimensions:        dims,
		Price: catalog.Money{
			Amount:   amount,
			Currency: currencyUSD,
		},
		Source: catalog.Source{
			Type: sourceType,
			URL:  src.SourceURL,
		},
		Attributes: attrs,
	}, nil
}

// priceFor selects the monthly rate field that matches the dimension and
// returns the decimal amount and its house billing unit.
func priceFor(p priceEntry) (string, string, error) {
	var amount, unit string
	switch p.Dimension {
	case "instance":
		amount, unit = p.PricePerMonth, unitMonth
	case "capacity", "backup_capacity":
		amount, unit = p.PricePerGiBMonth, unitGiBMonth
	case "iops":
		amount, unit = p.PricePerIOPSMonth, unitIOPSMonth
	}
	if strings.TrimSpace(amount) == "" {
		return "", "", fmt.Errorf("missing monthly price for dimension %q", p.Dimension)
	}
	return strings.TrimSpace(amount), unit, nil
}

// skuID builds a stable SKU identifier such as "filestore-zonal-capacity-custom".
func skuID(tier, dimension string, custom bool) string {
	id := "filestore-" + tier + "-" + dimension
	if custom {
		id += "-custom"
	}
	return id
}
