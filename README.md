# SkyBlock Daily Backend

Small Go API for SkyBlock Daily Planner.

No database, no auth, no cache. The backend only proxies and normalizes Hypixel mayor/election data.

## Local run

```bash
export HYPIXEL_API_KEY="your-key"
export PORT=8080

go run ./cmd/api
