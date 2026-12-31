# client-s3 — developer guide

Status: draft. Generated for org-wide developer automation; review before turning this into a PR.

## Purpose

S3-compatible client built on AWS SDK v2, exposed as a DI resource in the omcrgnt ecosystem.
One client instance is bound to one bucket and one credential type; the package is oriented towards
MinIO deployments (custom endpoint, path-style addressing) and integrates OpenTelemetry tracing for S3 calls.

## Core types

| Entity | Role |
| --- | --- |
| `Config[C CredentialsProvider]` | Configuration: `Label`, `Endpoint`, `Region` (default `us-east-1`), `Bucket` (required), `UsePathStyle` (field exists but is ignored in `Build` — pathStyle is always true). This is the spec that `ecfg` fills from the environment before `Build`. |
| `Client[C]` | Implements `app.Configurable`. `Build()` belongs to `*Config[C]` (Materializer). Client methods: `BuildConfig() → app.Materializer`, `Deps()`, `Inject()`, `Put`, `Get`, `Head`, `Delete`, `PresignGet`, `Ready`, `Close` (no-op), `Label`, `Bucket`. |
| `CredentialsProvider` | Port: `Retrieve(ctx) (aws.Credentials, error)` |
| `CredentialsStatic[Tag]` / `CredentialsStaticConfig[Tag]` | Static credentials with `AccessKey`, `SecretKey`; `Tag` type allows multiple credential sets per process; use `Default` tag for a single set. `Retrieve` is on a pointer receiver. |
| `PutOptions` | `ContentType`, `ContentLength` |
| `Head` | `ContentType`, `ContentLength`, `ETag`, `SHA256` |
| `ErrNotFound` / `IsNotFound(err)` | Maps SDK errors (NoSuchKey, NoSuchBucket, NotFound, 404) to a sentinel |
| `ProbeReady(ctx)` | Ops readiness probe via `HeadBucket`; errors if client is not initialized. |

## Usage

Import the package with an explicit alias (package name differs from path):

```go
import clients3 "github.com/omcrgnt/client-s3"
```

Declare the Config in the application catalog with `ecfg` tags; `ecfg` fills it from the environment before `Build`:

```go
type catalog struct {
    S3     *clients3.Client[*clients3.CredentialsStatic[clients3.Default]] `ecfg:"S3"`
    S3Cred *clients3.CredentialsStatic[clients3.Default]                    `ecfg:"S3_CRED"`
}
```

`Config.Build()` returns `(any, error)` — use a type assertion to get the concrete client:

```go
cfg := &clients3.Config[*clients3.CredentialsStatic[clients3.Default]]{
    Endpoint: "http://localhost:9000",
    Bucket:   "my-bucket",
    Region:   "us-east-1",
}
built, err := cfg.Build()
c, ok := built.(*clients3.Client[*clients3.CredentialsStatic[clients3.Default]])
```

`Deps` declares the dependency on the credential provider `C` (e.g. `*CredentialsStatic[Default]`). The client's `Deps()` returns the zero value of `C`; the actual credential instance is resolved and injected by SDI:

```go
// In client_wiring_test.go: deps := c.Deps() → []any{(*CredentialsStatic[Default])(nil)}
// Inject receives the concrete creds built from CredentialsStaticConfig:
creds := built.(*clients3.CredentialsStatic[clients3.Default]) // from CredentialsStaticConfig.Build()
c.Inject([]any{creds})
```

Upload and retrieve objects:

```go
err := c.Put(ctx, "key.txt", body, clients3.PutOptions{ContentType: "text/plain"})
body, head, err := c.Get(ctx, "key.txt")
defer body.Close() // caller must close
```

Check existence and generate presigned URLs. `Head` returns `(Head, error)`; 404 maps to `ErrNotFound`:

```go
head, err := c.Head(ctx, "key.txt")
url, err := c.PresignGet(ctx, "key.txt", 15*time.Minute) // ttl must be > 0
```

Handle missing keys:

```go
if clients3.IsNotFound(err) {
    // object or bucket not found
}
```

Multiple credential sets in one process using tags:

```go
type BucketA struct{}
type BucketB struct{}

// Separate credential providers for different buckets
cfgA := &clients3.Config[*clients3.CredentialsStatic[BucketA]]{...}
cfgB := &clients3.Config[*clients3.CredentialsStatic[BucketB]]{...}
```

MinIO deployment reference: see `docker/service/minio.yml` (default credentials `minioadmin/minioadmin`, port 9000).

## Rules

1. Declare the Config in the application catalog with `ecfg` tags; `ecfg` fills it from the environment before `Build`.
2. Bind one `Client` instance to one bucket and one credential type; use distinct `Tag` types for multiple credential sets.
3. Always close the response body returned by `Get`.
4. Ensure `ttl > 0` when calling `PresignGet`.
5. Use `IsNotFound(err)` to distinguish missing objects/buckets from other errors.
6. Use clean object keys; the client trims a leading slash and rejects empty keys and keys containing `".."`.
7. Use `ProbeReady(ctx)` for ops-level readiness checks via `HeadBucket`.

## Integration

- Depends on AWS SDK v2 (`service/s3`, `credentials`, `smithy-go`, `smithyoteltracing`) and `otelaws` for OpenTelemetry middleware.
- Integrates with omcrgnt `app` package: `Client[C]` implements `app.Configurable`.
- Tracing: S3 calls are automatically traced via `otelaws.AppendMiddlewares` and the tracer from `otel.GetTracerProvider()`.
- Key validation: trims whitespace, trims a leading `/`, rejects empty keys and keys containing `".."`.
- Typical deployment: MinIO with static credentials; see `docker/service/minio.yml` for a compose fragment.
