# 1) เตรียม DB
psql -c "CREATE DATABASE <name>;"
psql -d <name> -f db/001_init.sql
psql -d <name> -f db/002_seed.sql

# 2) เตรียมโปรเจกต์
cp config.example.yaml config/config.yaml
go mod tidy

# 3) รัน
air      # หรือ go run ./cmd/main.go
