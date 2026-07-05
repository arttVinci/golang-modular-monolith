# Golang Modular Monolith Base Template

A production-ready template for building scalable web services in Go using the **Modular Monolith** architecture.

## 🏗️ Architecture: Data Isolation & Decoupling

This project strictly follows the **Data Isolation** principles:

- **No Cross-Module Foreign Keys**: Entities do not use GORM `foreignKey` to reference tables from other modules. Only plain reference ID strings.
- **Inter-module Communication via Client Interfaces**: Each module exposes a `*-client` interface. No direct SQL JOINs across modules.
- **Independent Data Ownership**: Every module handles its own `AutoMigrate`.

## 📁 Project Structure

```
├── cmd/api/main.go           # Application entrypoint
├── config.json               # Configuration
├── internal/
│   ├── modules/
│   │   ├── auth/             # Authentication & User Management
│   │   ├── auth-client/      # Public API contract for Auth
│   │   ├── store/            # Store Management
│   │   ├── store-client/     # Public API contract for Store
│   │   ├── product/          # Product Catalog
│   │   └── product-client/   # Public API contract for Product
│   └── shared/
│       ├── config/           # GORM, Viper, Fiber, Logrus setup
│       ├── middleware/       # JWT Auth middleware
│       ├── module/           # Generic Module interface
│       ├── repository/       # Generic Repository[T] base
│       └── response/         # Standardized WebResponse
```

## 🚀 How to Run

1. Clone this repository
2. Create a MySQL database named `modular_monolith`
3. Edit `config.json` with your database credentials
4. Run:
   ```bash
   go run cmd/api/main.go
   ```

## 🧩 Adding a New Module

1. Create `internal/modules/<name>/` and `internal/modules/<name>-client/`
2. Define the public interface in `<name>-client/client.go`
3. Implement `module.go` satisfying `module.Module` interface:
   - `Migrate() error`
   - `RegisterRoutes(router fiber.Router, authMiddleware fiber.Handler)`
4. Wire it in `cmd/api/main.go`
