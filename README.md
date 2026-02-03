# Food Ordering System


### Hybrid Coupon Validation Approach

- The server is immediately available. It uses a concurrent file-scanning fallback to validate coupons while the index is being built.
- A background goroutine indexes the coupon dataset into BadgerDB. 
- Once indexed, validation time should drop significantly
- The index is stored in a Docker volume, ensuring that subsequent restarts are near-instant.



### Backend
- Architecture: Organized into handlers, services, and repositories.
- Usage of goroutines and atomic operations for safe parallel processing.
- DB: PostgreSQL for menu items and order tracking.

---

## Tech Stack

- Backend: Go (standard library `net/http`)
- Frontend: React (CDN-based), Tailwind CSS
- Databases: 
  - PostgreSQL: Product and Order management
  - BadgerDB: High-speed coupon indexing
- Infra: Docker, Docker Compose

## Getting Started

### Run the Application
1. Clone the repository.
2. Build and start the stack:
   ```bash
   make devstack.up
   ```
3. Access the frontend at `http://localhost:8080`.

### Ingestion Logs
Since the coupon dataset is massive, background indexing progress can be monitored via logs:
```bash
docker logs backend -f
```
Progress logs should be visible like:
`indexed 1000000 coupons in couponbase1`


## Testing


Unit tests:
```bash
make test.unit
```
Blackbox tests:
```bash
make test.blackbox
```
