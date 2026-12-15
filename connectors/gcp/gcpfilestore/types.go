package gcpfilestore

// validTiers enumerates the supported Filestore pricing tiers in the fixture.
var validTiers = map[string]bool{
	"basic_hdd":  true,
	"basic_ssd":  true,
	"zonal":      true,
	"regional":   true,
	"enterprise": true,
	"backup":     true,
}

// validDimensions enumerates the supported Filestore pricing dimensions.
var validDimensions = map[string]bool{
	"instance":        true,
	"capacity":        true,
	"iops":            true,
	"backup_capacity": true,
}

// sourceFile mirrors the captured Google Cloud Filestore pricing fixture JSON.
type sourceFile struct {
	Provider   string       `json:"provider"`
	Service    string       `json:"service"`
	SourceURL  string       `json:"source_url"`
	CapturedAt string       `json:"captured_at"`
	Prices     []priceEntry `json:"prices"`
}

// priceEntry represents a single tier x region x dimension rate entry.
type priceEntry struct {
	Tier              string `json:"tier"`
	Region            string `json:"region"`
	Dimension         string `json:"dimension"`
	CustomPerformance *bool  `json:"custom_performance,omitempty"`
	PricePerHour      string `json:"price_per_hour,omitempty"`
	PricePerMonth     string `json:"price_per_month,omitempty"`
	PricePerGiBHour   string `json:"price_per_gib_hour,omitempty"`
	PricePerGiBMonth  string `json:"price_per_gib_month,omitempty"`
	PricePerIOPSHour  string `json:"price_per_iops_hour,omitempty"`
	PricePerIOPSMonth string `json:"price_per_iops_month,omitempty"`
	CapacityMinGiB    string `json:"capacity_min_gib,omitempty"`
	CapacityMaxGiB    string `json:"capacity_max_gib,omitempty"`
	Notes             string `json:"notes,omitempty"`
}
