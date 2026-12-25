# Coremesh – Vault Schema API Design

## 1. Overview

Coremesh is a data vault system. The Schema API acts as the control plane for creating and managing vault resources through gRPC and HTTP APIs.

It provides operations to create, retrieve, update, delete, and list vaults. Vault metadata is stored in Aerospike.

## 2. Scope

The API supports five operations:

- `CreateVault`
- `GetVault`
- `DeleteVault`
- `UpdateVault`
- `ListVaults`

The implementation uses Aerospike for Vault metadata storage. The Aerospike client is initialized during application startup and injected into the database and service layers.

## 3. Vault Resource

Each vault has a unique resource identifier:

`vaults/{vault_id}`

A vault contains the following fields:

| Field | Description |
|---|---|
| `vault_id` | Server-generated unique identifier |
| `name` | Vault name |
| `version` | Version number, incremented when columns are added |
| `table` | Associated table definition |
| `columns` | Column definitions |
| `create_time` | Server-assigned creation timestamp |

Each table and column is assigned a unique identifier by the server.

## 4. API Operations

| RPC | Purpose |
|---|---|
| `CreateVault` | Creates a vault and generates its identifiers |
| `GetVault` | Retrieves a vault using its ID |
| `DeleteVault` | Deletes an existing vault |
| `UpdateVault` | Adds new columns to an existing vault |
| `ListVaults` | Lists vaults with a specified result limit |

### Update Constraints

`UpdateVault` supports adding columns only.

- Existing columns cannot be removed.
- Existing column names and data types cannot be changed.
- Existing column identifiers are preserved.
- The table name cannot be changed.
- At least one new column must be added.
- The vault version is incremented after a successful update.
- Generation-based concurrency checks prevent conflicting updates.

### List Constraints

`ListVaults` supports:

- Default limit: 10
- Minimum limit: 1
- Maximum limit: 100

## 5. HTTP Endpoints

| Method | Endpoint | Operation |
|---|---|---|
| POST | `/v1/vaults` | CreateVault |
| GET | `/v1/vaults/{vault_id}` | GetVault |
| GET | `/v1/vaults` | ListVaults |
| PATCH | `/v1/vaults/{vault.vault_id}` | UpdateVault |
| DELETE | `/v1/vaults/{vault_id}` | DeleteVault |

HTTP requests are translated into gRPC calls using gRPC-Gateway.

## 6. Error Handling

The API uses standard gRPC status codes:

- `INVALID_ARGUMENT`: Invalid request parameters or schema definitions.
- `ALREADY_EXISTS`: A vault with the requested identifier already exists.
- `NOT_FOUND`: The requested vault does not exist.
- `ABORTED`: An update failed because the vault was modified concurrently.
- `INTERNAL`: An unexpected server or database error occurred.

## 7. Storage and Application Infrastructure

- Aerospike runs locally through Docker Compose.
- Vault metadata is stored in the `coremesh` namespace and `vaults` set.
- The Aerospike client is initialized during application startup.
- Database operations are separated into a database service layer.
- The Vault service handles request validation, business logic, and error mapping.
- The application exposes gRPC and HTTP endpoints through gRPC-Gateway.
- HTTP and gRPC servers support graceful shutdown.

## 8. Future Work

- Add reliable idempotency-key support for safe retries.
- Extend filtering and pagination for vault listing.
- Add further schema validation and access control.
- Expand resource management capabilities beyond column additions.
- Improve operational monitoring and health-check coverage.

## 9. Conclusion

The Coremesh Vault Schema API provides resource creation, retrieval, deletion, updating, and listing through gRPC and HTTP. It uses Aerospike for persistent vault metadata storage and supports controlled schema evolution through column additions, versioning, and concurrency checks.