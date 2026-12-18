# AWS Containers Retail Sample - Catalog Service

| Language | Persistence | Search     |
| -------- | ----------- | ---------- |
| Go       | MySQL       | OpenSearch |

This service provides an API for retrieving product catalog information. Data is stored in a MySQL database.

## Configuration

The following environment variables are available for configuring the service:

| Name                                       | Description                                                     | Default                 |
| ------------------------------------------ | --------------------------------------------------------------- | ----------------------- |
| PORT                                       | The port which the server will listen on                        | `8080`                  |
| RETAIL_CATALOG_PERSISTENCE_PROVIDER        | The persistence provider to use, can be `in-memory` or `mysql`. | `in-memory`             |
| RETAIL_CATALOG_PERSISTENCE_ENDPOINT        | Database endpoint URL                                           | `""`                    |
| RETAIL_CATALOG_PERSISTENCE_DB_NAME         | Database name                                                   | `catalogdb`             |
| RETAIL_CATALOG_PERSISTENCE_USER            | Database user                                                   | `catalog_user`          |
| RETAIL_CATALOG_PERSISTENCE_PASSWORD        | Database password                                               | `""`                    |
| RETAIL_CATALOG_PERSISTENCE_CONNECT_TIMEOUT | Database connection timeout in seconds                          | `5`                     |
| RETAIL_CATALOG_SEARCH_ENABLED              | Enable or disable search                                        | `false`                 |
| RETAIL_CATALOG_SEARCH_OS_ENDPOINT          | OpenSearch endpoint URL                                         | `http://localhost:9200` |
| RETAIL_CATALOG_SEARCH_OS_INDEX             | Index name                                                      | `products`              |
| RETAIL_CATALOG_SEARCH_OS_USERNAME          | OpenSearch user                                                 | `admin`                 |
| RETAIL_CATALOG_SEARCH_OS_PASSWORD          | OpenSearch password                                             | `""`                    |
| RETAIL_CATALOG_SEARCH_OS_TLS_SKIP_VERIFY   | Skip TLS certificate verification for OpenSearch                | `false`                 |
| RETAIL_CATALOG_SEARCH_PROVIDER             | Search provider (aws or self-hosted)                            | `self-hosted`           |

## API

| Method | Path                     | Description                                     |
| ------ | ------------------------ | ----------------------------------------------- |
| `GET`  | `/catalog/products`      | List products (`tags`, `order`, `page`, `size`) |
| `GET`  | `/catalog/products/{id}` | Get a single product                            |
| `GET`  | `/catalog/tags`          | List tags                                       |
| `GET`  | `/catalog/size`          | Count products (optionally filtered by `tags`)  |
| `POST` | `/catalog/products`      | Create a product                                |
| `PUT`  | `/catalog/products/{id}` | Replace an existing product                     |

### Creating a product

```json
{
  "id": "my-product-1",
  "name": "Test Gadget",
  "description": "A test gadget",
  "price": 120,
  "tags": ["accessories", "clothing"]
}
```

```
curl -X POST localhost:8080/catalog/products \
  -H 'Content-Type: application/json' \
  -d '{"id":"my-product-1","name":"Test Gadget","description":"A test gadget","price":120,"tags":["accessories","clothing"]}'
```

### Updating a product

```json
{
  "name": "Renamed Gadget",
  "description": "A renamed gadget",
  "price": 99,
  "tags": ["food"]
}
```

```
curl -X PUT localhost:8080/catalog/products/my-product-1 \
  -H 'Content-Type: application/json' \
  -d '{"name":"Renamed Gadget","description":"A renamed gadget","price":99,"tags":["food"]}'
```

### Rules

- `name` and `price` are required. `price` is an integer of 0 or more.
- `id` is optional on create and is generated as a UUID when omitted. It must be 1-64 characters of letters, digits, `-` or `_`.
- `tags` must be names of existing tags (see `GET /catalog/tags`). Unknown tags give `400`.
- `PUT` replaces the whole product: an omitted `description` or `tags` is cleared.
- Successful calls return `201` (create) or `200` (update) with the stored product. Errors return `400` (invalid input), `404` (product to update does not exist), `409` (product ID already exists) or `500`, with a `{"code": 400, "message": "..."}` body.

### Caveats

- Changes survive a catalog restart only with `RETAIL_CATALOG_PERSISTENCE_PROVIDER=mysql`, because seeding skips existing product IDs. The in-memory SQLite database loses them.
- The compose `catalog-db` has no volume, so `docker compose down` wipes the changes.
- The OpenSearch index is not updated by writes, and `POST /catalog/reindex` rebuilds it from the bundled sample data, so search does not reflect them.
- The write endpoints are unauthenticated, like the chaos and reindex endpoints.

## Endpoints

Several "utility" endpoints are provided with useful functionality for various scenarios:

| Method   | Name                     | Description                                                                        |
| -------- | ------------------------ | ---------------------------------------------------------------------------------- |
| `POST`   | `/chaos/status/{code}`   | All HTTP requests to API paths will return the given HTTP status code              |
| `DELETE` | `/chaos/status`          | Disables the HTTP status response above                                            |
| `POST`   | `/chaos/latency/{delay}` | All HTTP requests to API paths will have the specified delay added in milliseconds |
| `DELETE` | `/chaos/latency`         | Disables the HTTP response latency above                                           |
| `POST`   | `/chaos/health`          | Causes all health check requests to fail                                           |
| `DELETE` | `/chaos/health`          | Returns the health check to its default behavior                                   |

## Running

There are two main options for running the service:

### Local

Note: You must already have a MySQL database running

Build the binary as follows:

```
go build -o main main.go
```

Then run it:

```
./main
```

Test access:

```
curl localhost:8080/catalog/products
```

### Docker

A `docker-compose.yml` file is included to run the service in Docker, including a MySQL database:

```
DB_PASSWORD="testing" docker compose up
```

Test access:

```
curl localhost:8080/catalog/products
```

To clean up:

```
docker compose down
```
