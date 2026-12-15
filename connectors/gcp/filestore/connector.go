package gcpfilestore

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"pricing-catalog/pkg/catalog"
)

const (
	providerName   = "gcp"
	connectorName  = "gcp-filestore"
	pricingPageURL = "https://cloud.google.com/filestore/pricing"
)

// Connector is a fixture-backed connector for Google Cloud Filestore pricing.
type Connector struct {
	reader io.Reader
}

// New creates a new Google Cloud Filestore Connector reading from reader.
func New(reader io.Reader) Connector {
	return Connector{reader: reader}
}

// Name returns the unique identifier of this connector.
func (c Connector) Name() string {
	return connectorName
}

// Fetch reads the Filestore pricing fixture, validates context cancellation,
// and normalizes entries into canonical catalog.PricingRecord values.
func (c Connector) Fetch(ctx context.Context) ([]catalog.PricingRecord, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	if c.reader == nil {
		return nil, errors.New("reader is nil")
	}

	var src sourceFile
	if err := json.NewDecoder(c.reader).Decode(&src); err != nil {
		return nil, fmt.Errorf("decode source: %w", err)
	}

	return normalizePrices(&src)
}
