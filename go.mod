module auth-service

go 1.25.0

replace shared => ../shared

require (
	github.com/golang-jwt/jwt/v5 v5.3.1
	github.com/google/uuid v1.6.0
	github.com/lib/pq v1.11.2
	golang.org/x/crypto v0.48.0
	shared v0.0.0-00010101000000-000000000000
)
