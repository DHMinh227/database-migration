module mini-asm

go 1.24.0

toolchain go1.24.12

require (
	github.com/google/uuid v1.6.0 // UUID generation
	github.com/lib/pq v1.10.9 // PostgreSQL driver
	github.com/spf13/viper v1.21.0
)

require (
	github.com/fsnotify/fsnotify v1.9.0 // indirect
	github.com/go-viper/mapstructure/v2 v2.4.0 // indirect
	github.com/golang-migrate/migrate/v4 v4.19.1 // indirect
	github.com/pelletier/go-toml/v2 v2.2.4 // indirect
	github.com/sagikazarmark/locafero v0.11.0 // indirect
	github.com/sourcegraph/conc v0.3.1-0.20240121214520-5f936abd7ae8 // indirect
	github.com/spf13/afero v1.15.0 // indirect
	github.com/spf13/cast v1.10.0 // indirect
	github.com/spf13/pflag v1.0.10 // indirect
	github.com/subosito/gotenv v1.6.0 // indirect
	go.yaml.in/yaml/v3 v3.0.4 // indirect
	golang.org/x/sys v0.38.0 // indirect
	golang.org/x/text v0.31.0 // indirect
)

// 🎓 TEACHING NOTES:
//
// Dependencies for Session 3:
//
// 1. github.com/google/uuid
//    - Generate unique IDs for assets
//    - Same as Session 2
//
// 2. github.com/lib/pq (NEW!)
//    - Pure Go PostgreSQL driver
//    - Implements database/sql interface
//    - Most popular PostgreSQL driver for Go
//
// Alternative drivers:
// - github.com/jackc/pgx (more features, slightly more complex)
// - github.com/go-pg/pg (ORM, not raw SQL)
//
// Why lib/pq?
// - Simple and stable
// - Well-documented
// - Works with database/sql (standard library)
// - No magic, just SQL
//
// Installation:
//   go mod tidy
//   (automatically downloads dependencies)
//
// Import in code:
//   import _ "github.com/lib/pq"
//   (blank import registers the driver)
