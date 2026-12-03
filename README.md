# moms.lostmarbles.nl

## Project setup
```
yarn install
```

### Compiles and hot-reloads for development
```
yarn run serve
```

### Compiles and minifies for production
```
yarn run build
```

### Run your tests
```
yarn run test
```

### Lints and fixes files
```
yarn run lint
```

### Backend security and deployment

The App Engine runtime is Go 1.27. Menu reads and the latest change remain public
for the existing Vue pages. Menu writes and analysis require a chef session;
menu import, recipe conversion, and stale-session cleanup require an admin
session. The frontend must handle authorization failures for these operations.

Existing plaintext passwords are upgraded to bcrypt on successful privileged
login. New passwords are hashed immediately; user API responses omit passwords.
Production session cookies require HTTPS. The configured stale-session cron does
not have an admin session and will receive 401 until a secure authenticated
replacement is configured; expired sessions are rejected in the meantime.
Users and sessions still share one storage file; separating them requires a
coordinated migration to avoid losing sessions or overwriting user updates.

### Backend storage

Storage is selected once at startup using the existing configuration: an empty
`ENVIRONMENT` uses `./data`, and a non-empty value uses `CLOUD_STORAGE_BUCKET`
with Google Application Default Credentials. GCS client/credential initialization
errors now stop startup rather than failing on the first storage request. The
client is shared across requests and closed when the server exits normally.
No new environment variables or data migration are required.

JSON and XML filenames and the GCS `data/` prefix are unchanged. Local data
directories (including recipe subdirectories) must already exist. Writes remain
unconditional: there are no generation preconditions or optimistic concurrency.

The router injects a `storage.Store` into request context. Tests and non-router
callers can use `storage.WithStore(ctx, storage.NewFileStore(directory))` (or a
fake implementing `Get`, `Put`, and `Delete`) before invoking controllers.
Storage helpers accept `context.Context`; a missing store returns an error.
