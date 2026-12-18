# Google Cloud Filestore Connector Design

## Source and access date

- **Authoritative public source:** [Google Cloud Filestore Pricing](https://cloud.google.com/filestore/pricing)
- **Captured / access date:** `2026-12-14`
- **Fixture path:** `testdata/source.json`

Prices in the fixture capture published hourly and monthly rates (primarily for `us-central1`, plus cross-checked worked examples in `us-west1` and `europe-west1`) without requiring live GCP API credentials.

## Tier semantics

Google Cloud Filestore exposes six distinct pricing tiers in the connector scope:

| Tier | Description | Dimensions |
| --- | --- | --- |
| `basic_hdd` | Entry-level HDD-backed managed NFS | `instance` (below 1 TiB), `capacity` (1024 GiB to 65433.6 GiB) |
| `basic_ssd` | Entry-level SSD-backed managed NFS | `capacity` (min 2560 GiB) |
| `zonal` | Single-zone SSD tier supporting fixed or custom performance | `capacity` (fixed or custom), `instance` (custom), `iops` (custom) |
| `regional` | Regionally replicated HA tier supporting fixed or custom performance | `capacity` (fixed or custom), `instance` (custom), `iops` (custom) |
| `enterprise` | High-availability enterprise tier (legacy/standard capacity rate) | `capacity` |
| `backup` | Filestore instance backup storage | `backup_capacity` |

## Mapping table

| Fixture Field | `catalog.PricingRecord` Field | Notes / Per-Dimension Rule |
| --- | --- | --- |
| *(constant)* `"gcp"` | `Provider` | Canonical provider identifier (`providerName`) |
| *(constant)* `"Filestore"` | `Product` | Canonical product name |
| `tier`, `dimension`, `custom_performance` | `SKU`, `ProviderSKUID` | `"filestore-<tier>-<dimension>"`, plus `"-custom"` if `custom_performance == true` |
| *(constant)* `"filestore"` | `ProviderProductID` | Provider-level service identifier |
| `region` | `Region` | Preserved verbatim (e.g., `us-central1`, `us-west1`, `europe-west1`) |
| *(constant)* `"on_demand"` | `PurchaseModel` | Filestore uses on-demand rates in this fixture |
| `dimension` | `BillingUnit` | `"GiBy.mo"` (`capacity`, `backup_capacity`), `"mo"` (`instance`), `"IOPS.mo"` (`iops`) |
| `dimension` | `PricingDimension` | Preserved verbatim (`instance`, `capacity`, `iops`, `backup_capacity`) |
| `tier`, `custom_performance` | `Dimensions` | `tier=<tier>`; `custom_performance="true"` or `"false"` when present |
| `price_per_month` (`instance`), `price_per_gib_month` (`capacity`, `backup_capacity`), `price_per_iops_month` (`iops`) | `Price` | `Money{Amount: <monthly decimal string>, Currency: "USD"}` |
| *(constant)* `"fixture"`, `pricingPageURL` | `Source` | `Source{Type: "fixture", URL: "https://cloud.google.com/filestore/pricing"}` |
| `capacity_min_gib`, `capacity_max_gib`, `notes`, per-hour rates (`price_per_hour`, `price_per_gib_hour`, `price_per_iops_hour`) | `Attributes` | Retained as optional metadata keys when present |

## Normalisation decisions

- **730-hour month conversion:** Google Cloud quotes Filestore rates on an hourly basis and derives monthly equivalents using the standard 730-hours-per-month convention (for example, `0.045205479 * 730 ≈ 33.00`, `0.000219178 * 730 ≈ 0.16`). Canonical records store the published monthly decimal string directly in `Price.Amount` with monthly billing units (`GiBy.mo`, `mo`, `IOPS.mo`) while preserving the raw per-hour figure in `Attributes`.
- **Three-part custom performance pricing:** `zonal` and `regional` tiers with `custom_performance: true` bill across three independent dimensions (`instance` per month, `capacity` per GiB-month, and `iops` per IOPS-month), whereas `custom_performance: false` bundles performance into a single `capacity` rate. Each dimension emits its own `PricingRecord` with `-custom` appended to `SKU` and `custom_performance` recorded in `Dimensions`.
- **Capacity minimums and maximums as `Attributes`:** Constraints such as `capacity_min_gib` (e.g., `1024` for `basic_hdd`, `2560` for `basic_ssd`) and `capacity_max_gib` (`65433.6` for `basic_hdd`) are stored in `Attributes` rather than `Tier`, because they represent provisioning bounds on an instance rather than progressive volume-discount brackets.
- **Backups as own record:** Filestore backups (`tier: "backup"`, `dimension: "backup_capacity"`) are normalized as their own `PricingRecord` under `Product: "Filestore"` with `BillingUnit: "GiBy.mo"` and `PricingDimension: "backup_capacity"`.
- **Agent Volumes excluded:** Filestore Agent Volumes (or unrelated preview/specialized storage offerings) are out of scope for this connector and are excluded from the fixture and `validTiers`.

## Limitations

- **Snapshot date:** Rates reflect a point-in-time capture from `2026-12-14` in `testdata/source.json` rather than a live Cloud Billing Catalog API query; updates require refreshing the fixture.
- **Basic HDD per-instance fee waiver at 1 TiB:** The `basic_hdd` `instance` fee (`$33.00/mo`) is waived when provisioned capacity is 1 TiB (1024 GiB) or above. The canonical single-record model cannot express cross-dimension conditional fee waivers directly, so this rule is preserved in `Attributes["notes"]`.
- **GKE-only 100 GB to 1 TiB range:** `basic_hdd` capacities between 100 GB and 1 TiB apply exclusively to GKE workloads via the Filestore CSI driver; this workload-specific eligibility is documented in `Attributes["notes"]` rather than a separate record field.
- **1-second billing documented as monthly rates:** Filestore instances are metered at 1-second granularity (and backups carry a minimum charge of one hour), while canonical records report monthly normalized rates (`GiBy.mo`, `mo`, `IOPS.mo`) to align with the repository's storage pricing conventions.

## How to run the tests

```bash
go test -v ./connectors/gcp/filestore/
make check
make validate-example
```

The contract test runs the connector through the generic validation and snapshot pipeline twice and requires identical output, 15 records, and the spot prices for custom zonal capacity, custom regional instance, backup capacity, and the europe-west1 worked example.
