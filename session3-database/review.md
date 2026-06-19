# Session 3 - Database Integration: Review

## Core Objectives

| Objective | Status | Evidence |
|---|---|---|
| Design database schema | Done | `migrations/001_create_assets.up.sql` — UUID PK, CHECK constraints, 4 indexes |
| PostgreSQL integration | Done | `internal/storage/postgres/postgres.go` — full CRUD + scan operations |
| Database migrations (up/down) | Done | `migrations/001_create_assets.{up,down}.sql` and `002_create_scans.{up,down}.sql` |
| In-memory vs DB persistence comparison | Done | Both `storage/memory/` and `storage/postgres/` implement the same `Storage` interface |
| Configuration management | Done | `internal/config/config.go` + env var loading with defaults in `main.go` |

---

## Required New Files

| File | Status | Notes |
|---|---|---|
| `internal/storage/postgres/postgres.go` | Done | All methods implemented (496 lines) |
| `migrations/001_create_assets.up.sql` | Done | Schema with 4 indexes and CHECK constraints |
| `migrations/001_create_assets.down.sql` | Done | Drops indexes then table |
| `migrations/002_create_scans.up.sql` | Done | scan_jobs + scan_results tables with FK and JSONB |
| `migrations/002_create_scans.down.sql` | Done | Clean rollback |
| `docker-compose.yml` | Done | PostgreSQL 15-alpine with health check, volume, network |
| `README.md` | Done | Comprehensive 323-line doc with setup, schema, tips |
| `.env.example` | **Missing** | Referenced in README/SETUP_GUIDE.md but never created |

---

## Bài 1: Migrate sang Database — ✅ 95% Complete (est. ~28/30 pts)

| Requirement | Status | Notes |
|---|---|---|
| `migrations/` folder with `.up.sql` / `.down.sql` | ✅ | 001 (assets) + 002 (scans) |
| `assets` table with UUID PK + indexes | ✅ | 4 indexes: type, status, name, created_at DESC |
| CHECK constraints for type/status | ✅ | Enforced at DB level |
| PostgreSQL storage — CRUD | ✅ | Create, GetAll, GetByID, Update, Delete, Filter, Search |
| PostgreSQL storage — scan ops | ✅ | CreateScanJob, UpdateScanJob, GetScanJob, CreateScanResult, ListScanResults |
| `docker-compose.yml` with DB service | ✅ | Health check, persistent volume, auto-init migrations |
| DB config from env vars (DB_HOST/PORT/USER/PASSWORD/NAME) | ✅ | All 6 vars in `main.go` with defaults |
| `.loadDotEnv()` reads `.env` file | ✅ | Implemented in `main.go` |
| `.env` / `.env.example` file | ❌ | **Missing** — file referenced but not created |
| README describes DB setup | ✅ | Step-by-step Docker + curl examples |
| DB health check on `/health` | ✅ | `health_handler.go` pings DB with 2s timeout, reports pool stats, returns 503 on failure |
| Connection retry logic | ✅ | `pingWithRetry()` in `main.go:152` — 10 retries, exponential backoff 2s→10s |
| Connection pool tuning | ✅ | MaxOpenConns=25, MaxIdleConns=5, MaxLifetime=5min |
| golang-migrate or equivalent | ❌ | **Missing** — `.sql` files exist but must be run manually via `psql`; no schema_migrations tracking |

---

## Bài 2: Mở rộng Scan API — ✅ 85% Complete (est. ~21/25 pts)

| Requirement | Status | Notes |
|---|---|---|
| `ip` scan type | ✅ | Returns ip_address, geolocation (mock), ASN, reverse_dns |
| `port` scan type | ✅ | TCP connect scan; returns open_ports, closed count, duration |
| `ssl` scan type | ✅ | Real TLS dial; returns cert details, expiry, grade, issues |
| `tech` scan type | ✅ | HTTP header + body inspection; returns technologies, headers, meta_tags |
| Port scan safety check (private IPs only) | ✅ | `isAllowedPortScanTarget()` uses `ip.IsLoopback() || ip.IsPrivate()`; returns `ErrScanNotAllowed` |
| `GET /scan-jobs/{id}` | ✅ | Returns job with status |
| `GET /scan-jobs/{id}/results` | ✅ | Returns job_id, scan_type, status, results array |
| `POST /assets/{id}/scan` | ✅ | Returns 202 with pending job |
| `GET /assets/{id}/scans` | ❌ | **Missing** — endpoint not implemented |
| `GET /assets/{id}/results` | ❌ | **Missing** — endpoint not implemented |
| Separate scanner files (`ip_scanner.go`, etc.) | ❌ | All 4 scanners consolidated in `scan_service.go` (design choice, not a bug) |
| scan_type validation per asset type | ✅ | IP/Port only for TypeIP; SSL/Tech only for TypeDomain or TypeService |
| Scan types in DB schema | ✅ | CHECK constraint in `002_create_scans.up.sql` covers ip, port, ssl, tech |
| Async scan execution | ✅ | `runScan()` runs in goroutine; status transitions pending→running→completed/failed |

---

## Bài 3: Viết Unit Tests — ⚠️ 60% Complete (est. ~12/20 pts)

| Requirement | Status | Notes |
|---|---|---|
| `internal/model/asset_test.go` (model validation) | ❌ | **Missing** — required by homework spec |
| `internal/handler/asset_handler_test.go` | ✅ | TestCreateAssetHandler, TestCreateAssetHandlerRejectsBadInput |
| `internal/service/asset_service_test.go` | ✅ | TestCreateAssetSetsDefaults, TestCreateAssetRejectsInvalidType, TestUpdateAssetPartialUpdate |
| `internal/service/scan_service_test.go` | ✅ | 4 tests incl. IP scan, invalid type, SSL-on-IP rejection, port safety check |
| Scanner-specific tests | ❌ | **Missing** — no dedicated test for DNS/SSL/Tech/Port scan output |
| Uses memory storage in tests | ✅ | No DB dependency in unit tests |
| `waitForScan()` helper | ✅ | Polls completion with 2s timeout |
| Test coverage | ⚠️ | ~40–50% estimated; gaps in postgres.go, health_handler, CORS, error mapping |

---

## Bài 4: Tích hợp Frontend — ❌ 20% Complete (est. ~4/20 pts)

| Requirement | Status | Notes |
|---|---|---|
| CORS middleware | ✅ | `internal/handler/cors.go` — allows all origins, methods, headers; handles OPTIONS |
| CORS applied to server | ✅ | `handler.WithCORS(mux)` in `main.go:138` |
| Frontend directory | ❌ | **Missing** — no HTML/CSS/JS or framework present |
| Asset list display | ❌ | **Missing** |
| Add asset form | ❌ | **Missing** |
| Delete asset | ❌ | **Missing** |
| Start scan via UI | ❌ | **Missing** |
| View scan results | ❌ | **Missing** |
| Dashboard / stats | ❌ | **Missing** |
| Frontend `.env` with `VITE_API_URL` | ❌ | **Missing** |

**Note:** The backend API surface is fully capable of supporting a frontend (`GET /assets`, `POST /assets`, `DELETE /assets/{id}`, `POST /assets/{id}/scan`, `GET /scan-jobs/{id}/results`). Only CORS middleware is in place; the actual frontend has not been built or integrated.

---

## What Was Added Beyond Requirements

- **Scan workflow persistence** — `002_create_scans.up.sql` creates `scan_jobs` and `scan_results` tables with foreign keys and JSONB storage; `postgres.go` implements full scan storage interface.
- **Extra search method** — `Search(query string)` using `ILIKE` for case-insensitive partial name matching.
- **`NewPostgresStorageFromConfig`** — alternate constructor accepting a `PostgresConfig` struct directly.
- **`scanTech()` header extraction** — reads actual HTTP response headers and parses meta tags for technology fingerprinting.
- **Scan type ↔ asset type validation** — `validateScanForAsset()` enforces that e.g. port scans only run on IP assets.

---

## Guidance: How to Finish Missing Parts

### Fix 1 — Create `.env.example` (5 min)

Create `session3-database/.env.example`:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=mini_asm
DB_SSLMODE=disable
SERVER_PORT=8080
```

Then copy it for local use:
```bash
cp .env.example .env
```

---

### Fix 2 — Add golang-migrate (15 min)

Install the CLI tool:
```bash
# macOS
brew install golang-migrate

# or with Go
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

Run migrations instead of manual `psql`:
```bash
migrate -path migrations \
  -database "postgres://postgres:postgres@localhost:5432/mini_asm?sslmode=disable" up
```

Optionally embed auto-run at server start by adding to `go.mod`:
```bash
go get github.com/golang-migrate/migrate/v4
```

Then in `main.go` after the DB connection is established:
```go
import "github.com/golang-migrate/migrate/v4"
import _ "github.com/golang-migrate/migrate/v4/database/postgres"
import _ "github.com/golang-migrate/migrate/v4/source/file"

m, err := migrate.New("file://migrations", dsn)
if err == nil {
    _ = m.Up() // ignore ErrNoChange
}
```

---

### Fix 3 — Add `GET /assets/{id}/scans` and `GET /assets/{id}/results` (30 min)

**Step 1** — Add `ListScanJobsByAsset` to the storage interface (`internal/storage/storage.go`):
```go
ListScanJobsByAsset(ctx context.Context, assetID string) ([]*model.ScanJob, error)
ListScanResultsByAsset(ctx context.Context, assetID string) ([]*model.ScanResult, error)
```

**Step 2** — Implement in `internal/storage/postgres/postgres.go`:
```go
func (s *PostgresStorage) ListScanJobsByAsset(ctx context.Context, assetID string) ([]*model.ScanJob, error) {
    rows, err := s.db.QueryContext(ctx,
        `SELECT id, asset_id, scan_type, status, started_at, ended_at, error, results, created_at
         FROM scan_jobs WHERE asset_id = $1 ORDER BY created_at DESC`, assetID)
    // ... scan rows into []*model.ScanJob
}
```

**Step 3** — Add methods to `internal/service/scan_service.go`:
```go
func (s *ScanService) ListScansByAsset(ctx context.Context, assetID string) ([]*model.ScanJob, error) {
    return s.scanStorage.ListScanJobsByAsset(ctx, assetID)
}
```

**Step 4** — Add handlers in `internal/handler/scan_handler.go`:
```go
func (h *ScanHandler) ListAssetScans(w http.ResponseWriter, r *http.Request) {
    id := r.PathValue("id")
    jobs, err := h.scanService.ListScansByAsset(r.Context(), id)
    if err != nil { /* 404 or 500 */ }
    writeJSON(w, http.StatusOK, jobs)
}
```

**Step 5** — Register routes in `main.go`:
```go
mux.HandleFunc("GET /assets/{id}/scans",   scanHandler.ListAssetScans)
mux.HandleFunc("GET /assets/{id}/results", scanHandler.ListAssetResults)
```

---

### Fix 4 — Add `internal/model/asset_test.go` (20 min)

Create `session3-database/internal/model/asset_test.go`:

```go
package model_test

import (
    "testing"
    "github.com/your-module/internal/model"
)

func TestAssetValidation(t *testing.T) {
    tests := []struct {
        name    string
        asset   model.Asset
        wantErr bool
    }{
        {"valid domain", model.Asset{Name: "example.com", Type: model.TypeDomain}, false},
        {"valid ip",     model.Asset{Name: "192.168.1.1", Type: model.TypeIP},     false},
        {"invalid type", model.Asset{Name: "test", Type: "invalid"},               true},
        {"empty name",   model.Asset{Name: "", Type: model.TypeDomain},             true},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := tt.asset.Validate() // add Validate() to model.Asset if not present
            if (err != nil) != tt.wantErr {
                t.Errorf("got err=%v, wantErr=%v", err, tt.wantErr)
            }
        })
    }
}
```

If `model.Asset` doesn't have a `Validate()` method yet, add it in `internal/model/asset.go`:
```go
func (a *Asset) Validate() error {
    if a.Name == "" {
        return ErrInvalidAsset
    }
    if a.Type != TypeDomain && a.Type != TypeIP && a.Type != TypeService {
        return ErrInvalidType
    }
    return nil
}
```

---

### Fix 5 — Add Scanner-Specific Tests (20 min)

Add to `internal/service/scan_service_test.go` (or a new `internal/service/scanner_test.go`):

```go
func TestSSLScanReturnsValidCert(t *testing.T) {
    // Uses real TLS connection — requires network
    storage := memory.NewMemoryStorage()
    svc := NewScanService(storage, storage)

    asset := &model.Asset{ID: "1", Name: "google.com", Type: model.TypeDomain, Status: "active"}
    storage.Create(context.Background(), asset)

    job, err := svc.StartScan(context.Background(), "1", "ssl")
    require.NoError(t, err)

    waitForScan(t, svc, job.ID)

    results, err := svc.GetScanResults(context.Background(), job.ID)
    require.NoError(t, err)
    require.NotEmpty(t, results.Results)
}

func TestTechScanReturnsHeaders(t *testing.T) {
    // Similar pattern — google.com returns headers we can assert on
}

func TestIPScanResolvesHostname(t *testing.T) {
    // Use "localhost" or "127.0.0.1" for deterministic result
}
```

Run and check coverage:
```bash
cd session3-database
go test -cover ./...
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
```

---

### Fix 6 — Build Frontend (2–4 hours)

The homework allows reusing the frontend from `session7-deployment`. If that directory exists in the repo, run:
```bash
cd session7-deployment/frontend   # or wherever it lives
npm install
echo "VITE_API_URL=http://localhost:8080" > .env
npm run dev
# open http://localhost:5173
```

If no pre-built frontend exists, the fastest path is a plain HTML + fetch page.

Create `session3-database/frontend/index.html`:

```html
<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <title>Mini ASM</title>
  <style>
    body { font-family: sans-serif; max-width: 900px; margin: 2rem auto; }
    table { width: 100%; border-collapse: collapse; }
    th, td { border: 1px solid #ccc; padding: 8px; text-align: left; }
    input, select, button { margin: 4px; padding: 6px; }
  </style>
</head>
<body>
  <h1>Mini ASM Dashboard</h1>

  <h2>Add Asset</h2>
  <input id="name" placeholder="example.com or 1.2.3.4" />
  <select id="type"><option value="domain">domain</option><option value="ip">ip</option></select>
  <button onclick="createAsset()">Add</button>

  <h2>Assets</h2>
  <table id="assets-table">
    <thead><tr><th>Name</th><th>Type</th><th>Status</th><th>Actions</th></tr></thead>
    <tbody id="assets-body"></tbody>
  </table>

  <h2>Scan Results</h2>
  <pre id="results" style="background:#f4f4f4;padding:1rem"></pre>

  <script>
    const API = 'http://localhost:8080';

    async function loadAssets() {
      const res = await fetch(`${API}/assets`);
      const data = await res.json();
      const body = document.getElementById('assets-body');
      body.innerHTML = (data.assets || data || []).map(a => `
        <tr>
          <td>${a.name}</td>
          <td>${a.type}</td>
          <td>${a.status}</td>
          <td>
            <button onclick="startScan('${a.id}','dns')">DNS</button>
            <button onclick="startScan('${a.id}','ssl')">SSL</button>
            <button onclick="startScan('${a.id}','tech')">Tech</button>
            <button onclick="startScan('${a.id}','port')">Port</button>
            <button onclick="deleteAsset('${a.id}')">Delete</button>
          </td>
        </tr>`).join('');
    }

    async function createAsset() {
      await fetch(`${API}/assets`, {
        method: 'POST',
        headers: {'Content-Type':'application/json'},
        body: JSON.stringify({ name: document.getElementById('name').value, type: document.getElementById('type').value })
      });
      loadAssets();
    }

    async function deleteAsset(id) {
      await fetch(`${API}/assets/${id}`, { method: 'DELETE' });
      loadAssets();
    }

    async function startScan(assetId, scanType) {
      const job = await (await fetch(`${API}/assets/${assetId}/scan`, {
        method: 'POST',
        headers: {'Content-Type':'application/json'},
        body: JSON.stringify({ scan_type: scanType })
      })).json();

      document.getElementById('results').textContent = `Started ${scanType} scan — job ${job.id}\nPolling...`;

      // Poll until done
      for (let i = 0; i < 20; i++) {
        await new Promise(r => setTimeout(r, 1000));
        const status = await (await fetch(`${API}/scan-jobs/${job.id}`)).json();
        if (status.status === 'completed' || status.status === 'failed') {
          const results = await (await fetch(`${API}/scan-jobs/${job.id}/results`)).json();
          document.getElementById('results').textContent = JSON.stringify(results, null, 2);
          return;
        }
        document.getElementById('results').textContent = `Status: ${status.status} (${i+1}s)`;
      }
    }

    loadAssets();
  </script>
</body>
</html>
```

Serve it (no build step needed):
```bash
cd session3-database/frontend
python3 -m http.server 5173
# open http://localhost:5173
```

---

### Priority Order

| Priority | Fix | Time | Points recovered |
|---|---|---|---|
| 1 | Fix 6: Build frontend | 2–4 h | +16 pts |
| 2 | Fix 4: `model/asset_test.go` | 20 min | +4 pts |
| 3 | Fix 3: Missing scan endpoints | 30 min | +3 pts |
| 4 | Fix 5: Scanner tests | 20 min | +3 pts |
| 5 | Fix 1: `.env.example` | 5 min | +1 pt |
| 6 | Fix 2: golang-migrate | 15 min | +1 pt |

---

## Summary

| Task | Score Estimate | Done | Not Done |
|---|---|---|---|
| Bài 1: Migrate sang Database | ~28 / 30 | Migrations, PostgreSQL CRUD, Docker, env config, health check, retry, pool tuning | `.env.example`, golang-migrate tool |
| Bài 2: Mở rộng Scan API | ~21 / 25 | ip/port/ssl/tech scanners, safety check, core scan endpoints | `GET /assets/{id}/scans`, `GET /assets/{id}/results`, separate scanner files |
| Bài 3: Viết Unit Tests | ~12 / 20 | Handler, service, scan service tests | `model/asset_test.go`, dedicated scanner tests, low overall coverage |
| Bài 4: Tích hợp Frontend | ~4 / 20 | CORS middleware | Everything frontend — no UI built |
| **Total** | **~65 / 95** | | |
