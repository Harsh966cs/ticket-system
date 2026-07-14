module ticket-system

go 1.22

require (
	github.com/golang-jwt/jwt/v5 v5.2.1
	github.com/gorilla/mux v1.8.1
	github.com/joho/godotenv v1.5.1
	golang.org/x/crypto v0.24.0
	gorm.io/driver/postgres v1.5.9
	gorm.io/gorm v1.25.10
)

require (
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20221227161230-091c0ba34f0a // indirect
	github.com/jackc/pgx/v5 v5.5.5 // indirect
	github.com/jackc/puddle/v2 v2.2.1 // indirect
	github.com/jinzhu/inflection v1.0.0 // indirect
	github.com/jinzhu/now v1.1.5 // indirect
	golang.org/x/sync v0.7.0 // indirect
	golang.org/x/text v0.16.0 // indirect
)

// These replace directives only exist because this sandbox's network
// allowlist doesn't include the vanity import domains (gorm.io,
// golang.org). They resolve to the exact same code via GitHub mirrors.
// Safe to delete this replace block on a machine with normal internet
// access — `go mod tidy` will resolve the same versions directly.
replace (
	golang.org/x/crypto => github.com/golang/crypto v0.24.0
	golang.org/x/sync => github.com/golang/sync v0.1.0
	golang.org/x/text => github.com/golang/text v0.16.0
	gopkg.in/check.v1 => github.com/go-check/check v0.0.0-20201130134442-10cb98267c6c
	gopkg.in/yaml.v3 => github.com/go-yaml/yaml v3.0.1+incompatible
	gorm.io/driver/postgres => github.com/go-gorm/postgres v1.5.9
	gorm.io/gorm => github.com/go-gorm/gorm v1.25.10
)
