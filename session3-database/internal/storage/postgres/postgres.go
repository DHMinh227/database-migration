package postgres

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"mini-asm/internal/config"
	"mini-asm/internal/model"

	_ "github.com/lib/pq" // PostgreSQL driver
)

// PostgresStorage implements the Storage interface using PostgreSQL
// This is a concrete implementation that can be swapped with MemoryStorage
type PostgresStorage struct {
	db *sql.DB
}

// NewPostgresStorage creates a new PostgreSQL storage instance
func NewPostgresStorage(db *sql.DB) *PostgresStorage {
	return &PostgresStorage{db: db}
}

func NewPostgresStorageFromConfig(config *config.PostgresConfig) (*PostgresStorage, error) {
	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		config.DBHost,
		config.DBPort,
		config.DBUser,
		config.DBPassword,
		config.DBName,
	)
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Verify connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}
	return &PostgresStorage{db: db}, nil
}

// Create inserts a new asset into the database
func (p *PostgresStorage) Create(asset *model.Asset) error {
	query := `
		INSERT INTO assets (id, name, type, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := p.db.Exec(
		query,
		asset.ID,
		asset.Name,
		asset.Type,
		asset.Status,
		asset.CreatedAt,
		asset.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create asset: %w", err)
	}

	return nil
}

// GetAll retrieves all assets from the database
func (p *PostgresStorage) GetAll() ([]*model.Asset, error) {
	query := `
		SELECT id, name, type, status, created_at, updated_at
		FROM assets
		ORDER BY created_at DESC
	`

	rows, err := p.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query assets: %w", err)
	}
	defer rows.Close()

	var assets []*model.Asset
	for rows.Next() {
		asset := &model.Asset{}
		err := rows.Scan(
			&asset.ID,
			&asset.Name,
			&asset.Type,
			&asset.Status,
			&asset.CreatedAt,
			&asset.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan asset: %w", err)
		}
		assets = append(assets, asset)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	return assets, nil
}

// GetByID retrieves a single asset by its ID
func (p *PostgresStorage) GetByID(id string) (*model.Asset, error) {
	query := `
		SELECT id, name, type, status, created_at, updated_at
		FROM assets
		WHERE id = $1
	`

	asset := &model.Asset{}
	err := p.db.QueryRow(query, id).Scan(
		&asset.ID,
		&asset.Name,
		&asset.Type,
		&asset.Status,
		&asset.CreatedAt,
		&asset.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, model.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get asset: %w", err)
	}

	return asset, nil
}

// Update modifies an existing asset in the database
func (p *PostgresStorage) Update(id string, asset *model.Asset) error {
	query := `
		UPDATE assets
		SET name = $1, type = $2, status = $3, updated_at = $4
		WHERE id = $5
	`

	result, err := p.db.Exec(
		query,
		asset.Name,
		asset.Type,
		asset.Status,
		asset.UpdatedAt,
		id,
	)

	if err != nil {
		return fmt.Errorf("failed to update asset: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}

	if rows == 0 {
		return model.ErrNotFound
	}

	return nil
}

// Delete removes an asset from the database
func (p *PostgresStorage) Delete(id string) error {
	query := `DELETE FROM assets WHERE id = $1`

	result, err := p.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete asset: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}

	if rows == 0 {
		return model.ErrNotFound
	}

	return nil
}

// Filter returns assets matching the given criteria
func (p *PostgresStorage) Filter(assetType, status string) ([]*model.Asset, error) {
	query := `
		SELECT id, name, type, status, created_at, updated_at
		FROM assets
		WHERE 1=1
	`

	var args []interface{}
	argCount := 1

	if assetType != "" {
		query += fmt.Sprintf(" AND type = $%d", argCount)
		args = append(args, assetType)
		argCount++
	}

	if status != "" {
		query += fmt.Sprintf(" AND status = $%d", argCount)
		args = append(args, status)
		argCount++
	}

	query += " ORDER BY created_at DESC"

	rows, err := p.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to filter assets: %w", err)
	}
	defer rows.Close()

	var assets []*model.Asset
	for rows.Next() {
		asset := &model.Asset{}
		err := rows.Scan(
			&asset.ID,
			&asset.Name,
			&asset.Type,
			&asset.Status,
			&asset.CreatedAt,
			&asset.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan asset: %w", err)
		}
		assets = append(assets, asset)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	return assets, nil
}

// Search finds assets by partial name match
func (p *PostgresStorage) Search(query string) ([]*model.Asset, error) {
	sqlQuery := `
		SELECT id, name, type, status, created_at, updated_at
		FROM assets
		WHERE name ILIKE $1
		ORDER BY created_at DESC
	`

	// Add wildcards for partial matching
	searchPattern := "%" + query + "%"

	rows, err := p.db.Query(sqlQuery, searchPattern)
	if err != nil {
		return nil, fmt.Errorf("failed to search assets: %w", err)
	}
	defer rows.Close()

	var assets []*model.Asset
	for rows.Next() {
		asset := &model.Asset{}
		err := rows.Scan(
			&asset.ID,
			&asset.Name,
			&asset.Type,
			&asset.Status,
			&asset.CreatedAt,
			&asset.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan asset: %w", err)
		}
		assets = append(assets, asset)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	return assets, nil
}

// CreateScanJob inserts a new scan job.
func (p *PostgresStorage) CreateScanJob(job *model.ScanJob) error {
	query := `
		INSERT INTO scan_jobs (id, asset_id, scan_type, status, started_at, ended_at, error, results, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`

	_, err := p.db.Exec(
		query,
		job.ID,
		job.AssetID,
		job.ScanType,
		job.Status,
		job.StartedAt,
		job.EndedAt,
		job.Error,
		job.Results,
		job.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create scan job: %w", err)
	}

	return nil
}

// UpdateScanJob updates scan job status and metadata.
func (p *PostgresStorage) UpdateScanJob(job *model.ScanJob) error {
	query := `
		UPDATE scan_jobs
		SET status = $1, ended_at = $2, error = $3, results = $4
		WHERE id = $5
	`

	result, err := p.db.Exec(query, job.Status, job.EndedAt, job.Error, job.Results, job.ID)
	if err != nil {
		return fmt.Errorf("failed to update scan job: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}

	if rows == 0 {
		return model.ErrNotFound
	}

	return nil
}

// GetScanJob retrieves a scan job by ID.
func (p *PostgresStorage) GetScanJob(id string) (*model.ScanJob, error) {
	query := `
		SELECT id, asset_id, scan_type, status, started_at, ended_at, error, results, created_at
		FROM scan_jobs
		WHERE id = $1
	`

	job := &model.ScanJob{}
	err := p.db.QueryRow(query, id).Scan(
		&job.ID,
		&job.AssetID,
		&job.ScanType,
		&job.Status,
		&job.StartedAt,
		&job.EndedAt,
		&job.Error,
		&job.Results,
		&job.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, model.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get scan job: %w", err)
	}

	return job, nil
}

// CreateScanResult inserts a JSON scan result payload.
func (p *PostgresStorage) CreateScanResult(result *model.ScanResult) error {
	data, err := json.Marshal(result.Data)
	if err != nil {
		return fmt.Errorf("failed to encode scan result: %w", err)
	}

	query := `
		INSERT INTO scan_results (id, job_id, scan_type, data, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err = p.db.Exec(query, result.ID, result.JobID, result.ScanType, data, result.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to create scan result: %w", err)
	}

	return nil
}

// ListScanResults returns all results for a scan job.
func (p *PostgresStorage) ListScanResults(jobID string) ([]*model.ScanResult, error) {
	query := `
		SELECT id, job_id, scan_type, data, created_at
		FROM scan_results
		WHERE job_id = $1
		ORDER BY created_at ASC
	`

	rows, err := p.db.Query(query, jobID)
	if err != nil {
		return nil, fmt.Errorf("failed to query scan results: %w", err)
	}
	defer rows.Close()

	var results []*model.ScanResult
	for rows.Next() {
		result := &model.ScanResult{}
		var rawData []byte

		err := rows.Scan(
			&result.ID,
			&result.JobID,
			&result.ScanType,
			&rawData,
			&result.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan scan result: %w", err)
		}

		if err := json.Unmarshal(rawData, &result.Data); err != nil {
			return nil, fmt.Errorf("failed to decode scan result: %w", err)
		}

		results = append(results, result)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating scan results: %w", err)
	}

	if results == nil {
		results = []*model.ScanResult{}
	}

	return results, nil
}

// ListScanJobsByAsset returns all scan jobs for a specific asset.
func (p *PostgresStorage) ListScanJobsByAsset(assetID string) ([]*model.ScanJob, error) {
	query := `
		SELECT id, asset_id, scan_type, status, started_at, ended_at, error, results, created_at
		FROM scan_jobs
		WHERE asset_id = $1
		ORDER BY created_at DESC
	`

	rows, err := p.db.Query(query, assetID)
	if err != nil {
		return nil, fmt.Errorf("failed to query scan jobs by asset: %w", err)
	}
	defer rows.Close()

	var jobs []*model.ScanJob
	for rows.Next() {
		job := &model.ScanJob{}
		err := rows.Scan(
			&job.ID,
			&job.AssetID,
			&job.ScanType,
			&job.Status,
			&job.StartedAt,
			&job.EndedAt,
			&job.Error,
			&job.Results,
			&job.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan scan job: %w", err)
		}
		jobs = append(jobs, job)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating scan jobs: %w", err)
	}

	if jobs == nil {
		jobs = []*model.ScanJob{}
	}

	return jobs, nil
}

// ListScanResultsByAsset returns all scan results for a specific asset.
func (p *PostgresStorage) ListScanResultsByAsset(assetID string) ([]*model.ScanResult, error) {
	query := `
		SELECT sr.id, sr.job_id, sr.scan_type, sr.data, sr.created_at
		FROM scan_results sr
		JOIN scan_jobs sj ON sr.job_id = sj.id
		WHERE sj.asset_id = $1
		ORDER BY sr.created_at DESC
	`

	rows, err := p.db.Query(query, assetID)
	if err != nil {
		return nil, fmt.Errorf("failed to query scan results by asset: %w", err)
	}
	defer rows.Close()

	var results []*model.ScanResult
	for rows.Next() {
		result := &model.ScanResult{}
		var rawData []byte

		err := rows.Scan(
			&result.ID,
			&result.JobID,
			&result.ScanType,
			&rawData,
			&result.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan scan result: %w", err)
		}

		if err := json.Unmarshal(rawData, &result.Data); err != nil {
			return nil, fmt.Errorf("failed to decode scan result data: %w", err)
		}

		results = append(results, result)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating scan results: %w", err)
	}

	if results == nil {
		results = []*model.ScanResult{}
	}

	return results, nil
}

/*
🎓 TEACHING NOTES:

1. Interface Implementation:
   - PostgresStorage implements Storage interface
   - Same methods as MemoryStorage
   - Main.go CHỈ CẦN THAY 1 DÒNG!

2. SQL Queries:
   - Parameterized queries ($1, $2) prevent SQL injection
   - NEVER concatenate user input into SQL!
   - ❌ BAD: query := "SELECT * FROM assets WHERE id = '" + id + "'"
   - ✅ GOOD: query := "SELECT * FROM assets WHERE id = $1"

3. Error Handling:
   - Check sql.ErrNoRows → return model.ErrNotFound
   - Wrap errors with fmt.Errorf("context: %w", err)
   - RowsAffected() to verify UPDATE/DELETE success

4. Scanning Rows:
   - rows.Scan() maps columns to struct fields
   - ORDER MATTERS! Must match SELECT order
   - Don't forget defer rows.Close()

5. Dynamic Query Building:
   - Filter() builds query dynamically based on parameters
   - Track parameter count for $1, $2, $3...
   - WHERE 1=1 trick for easier dynamic AND conditions

6. ILIKE vs LIKE:
   - LIKE: case-sensitive
   - ILIKE: case-insensitive (PostgreSQL specific)
   - % wildcards for partial matching

7. Connection Pool:
   - sql.DB maintains connection pool automatically
   - db.Exec(), db.Query(), db.QueryRow() reuse connections
   - Don't close db in storage methods!

8. Transaction Support (Buổi 4):
   - Current: each operation is auto-committed
   - Future: db.Begin() for multi-step operations

COMPARISON: Memory vs Postgres

MemoryStorage:
- data := make(map[string]*model.Asset)
- Fast: O(1) lookups

PostgresStorage:
- data in database on disk
- Slightly slower but persistent
- Can handle millions of records
- Support for advanced queries (JOIN, aggregation)

KEY POINT: Clean Architecture cho phép swap giữa 2 implementations này
mà KHÔNG THAY ĐỔI business logic!
*/
