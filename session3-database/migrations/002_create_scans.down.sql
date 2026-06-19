-- Rollback migration: Drop scan result and scan job tables
-- Version: 002

DROP INDEX IF EXISTS idx_scan_results_job_id;
DROP INDEX IF EXISTS idx_scan_jobs_created_at;
DROP INDEX IF EXISTS idx_scan_jobs_status;
DROP INDEX IF EXISTS idx_scan_jobs_asset_id;

DROP TABLE IF EXISTS scan_results;
DROP TABLE IF EXISTS scan_jobs;
