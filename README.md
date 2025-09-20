# grpc-svelte-counter

Click **Increment** in the browser then backend atomic counter increments and returns the new value.

---

## Quickstart

```bash
buf generate

# Terminal A (backend)
cd server
go mod tidy
go test -v    # optional
go run .

# Terminal B (frontend)
cd web
npm install
npm run dev
```

Open http://localhost:5173 and click **Increment**.


## Test gRPC directly

```bash
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest
grpcurl -plaintext localhost:50051 list
grpcurl -plaintext -d '{}' localhost:50051 counter.v1.Counter/Increment
```
