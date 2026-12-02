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
