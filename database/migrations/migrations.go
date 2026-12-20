package migrations

import (
	"go.laravel.com/db"
	"go.laravel.com/workflow"
)

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "0001_01_01_000004_create_workflow_tables", Run: workflow.CreateTables},
	{Name: "2026_12_15_000000_create_settings_tables", Run: createSettingsTables},
	{Name: "2026_12_15_000001_create_catalog_tables", Run: createCatalogTables},
	{Name: "2026_12_15_000002_create_reading_tables", Run: createReadingTables},
	{Name: "2026_12_15_000003_create_operations_tables", Run: createOperationsTables},
	{Name: "2026_12_16_000000_add_nsfw_to_settings", Run: addNSFWToSettings},
	{Name: "2026_12_16_000001_add_mode_to_provider_credentials", Run: addModeToProviderCredentials},
	{Name: "2026_12_20_000000_preserve_creator_roles", Run: preserveCreatorRoles},
	{Name: "2026_12_20_000001_add_scan_fingerprint_to_releases", Run: addScanFingerprintToReleases},
	{Name: "2026_12_20_000010_create_metadata_locks", Run: createMetadataLocks},
	{Name: "2026_12_20_000010_create_series_covers_table", Run: createSeriesCoversTable},
}
