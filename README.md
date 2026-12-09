# moms.lostmarbles.nl

## Project setup

Use Node.js 22.12 or newer. Enable Corepack to use the Yarn version pinned in
`package.json`, then install the locked dependencies:

```bash
corepack enable
yarn install --immutable
```

### Compiles and hot-reloads for development

```bash
yarn serve
```

### Compiles and minifies for production

```bash
yarn build
```

### Run your tests

```bash
yarn test
```

### Type-check the app

```bash
yarn typecheck
```

### Release and deployment

Run `yarn version-patch`, `yarn version-minor`, or `yarn version-major` from a
clean, up-to-date `develop` checkout. The release flow verifies the local
`develop` and `master` branches match their freshly fetched `origin` branches,
then creates a `Release <version>` commit containing `package.json` and an
annotated `v<version>` tag. It pushes the tag and `master`, deploys the app to
the existing App Engine project, then rebases and pushes `develop`.

The version displayed in the Vue app is injected from `package.json` at build
time. `yarn deploy` only builds and deploys the current checkout; it does not
perform the version release flow. `yarn deploy:cron` separately deploys the
existing cron configuration.

The release command stops at the first failure and does not roll back earlier
steps. Before retrying, inspect the current branch, worktree, release commit,
and local and remote tags and branches, since a failure can occur after some
release steps have completed.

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
