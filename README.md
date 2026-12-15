# Open Thread

Open Thread is an anonymous microblog for students and casual writers. Open the page, get a private identity automatically, then post threads, reply, edit or delete your own posts, and attach up to four photos. There is no login, no search, no likes, and no reposts. The feed is just writing, newest first.

The interface is monochrome black and white in both light and dark mode, set in Geist, and built around a compact social feed with a vertical thread line through replies.

## Features

- Automatic anonymous identity stored in the browser, with a generated name and handle such as `Humble Grove` and `@humble-grove-8732`.
- Thread feed with `All threads` and `Yours` tabs and cursor based `Load more`.
- Composer, reply composer, inline editing, and inline delete confirmation with focus handling and Escape to cancel.
- Up to 4 photos per thread or reply, JPEG, PNG, GIF, or WebP, 5 MB each, with previews and removable drafts.
- Photo replacement while editing. Removing an existing photo saves the new list, and removing a newly uploaded photo deletes it immediately.
- Light and dark themes with a toggle that persists in `localStorage` and defaults to the system preference.
- Accessible labels, visible focus rings, 44 px minimum controls, reduced motion support, empty/loading/error states, and a 404 page.
- Framer Motion for feed rows, composer photo previews, inline edit and confirm panels, and the feed tab underline.

## Stack

- Frontend: Vite, React, TypeScript, Tailwind CSS v4, `@gravity-ui/icons`, Framer Motion, Geist variable fonts from Fontsource.
- Backend: Go standard library `net/http` router, `pgx/v5`, PostgreSQL 18, AWS SDK for Go v2 against S3 compatible storage (RustFS).
- Storage: photos are uploaded to S3 through the API and served from a public read bucket.
- Serving: the frontend build is embedded into the Go binary, so one process on port 8080 serves both the UI and the API.

No `Dockerfile` or `docker-compose.yml` is included on purpose. The brief asked to run PostgreSQL and RustFS with plain Docker commands only.

## Project structure

```
.
├── .env.example          Root environment template, copied to .env locally
├── .gitignore
├── Makefile              Build the frontend, embed it, then build the server
├── DESIGN.md             Design direction, palette, typography, motion
├── README.md
├── backend
│   ├── cmd/server        Server entry point, serves the UI and the API
│   ├── internal/config   Environment loading and validation
│   ├── internal/httpapi  Routes, handlers, middleware, integration tests
│   ├── internal/storage  S3 client, bucket setup, public URL builder
│   ├── internal/store    Connection pool and embedded SQL migrations
│   └── internal/web      Embedded frontend bundle and SPA file handler
└── frontend
    ├── index.html
    ├── public/favicon.svg
    └── src
        ├── components    Shell, composer, post item, media, forms
        ├── context       Auth and theme providers
        ├── hooks         Session, photo draft, auto grow, page title
        ├── lib           API client, formatting, theme persistence
        └── pages         Feed, thread detail, not found
```

## Requirements

- Go 1.26 or newer
- Node.js 22 or newer and npm, only needed to build the frontend
- Docker for PostgreSQL 18 and RustFS

## Environment

The backend reads one `.env` file from the project root. Copy the template once and adjust values if your machine differs:

```bash
cp .env.example .env
```

The local `.env` is ignored by git. Only `.env.example` belongs in the repository.

| Variable | Default in example | Purpose |
| --- | --- | --- |
| `APP_ADDR` | `:8080` | Address the server listens on |
| `DATABASE_URL` | `postgres://openthread:openthread@127.0.0.1:5432/openthread?sslmode=disable` | PostgreSQL connection string |
| `CORS_ALLOWED_ORIGINS` | `http://localhost:5173` | Comma separated browser origins allowed to call the API from a different origin |
| `S3_ENDPOINT` | `http://127.0.0.1:9000` | Internal S3 endpoint the API uses for uploads, deletes, and health checks. May be a Docker hostname |
| `S3_PUBLIC_ENDPOINT` | `http://localhost:9000` | Browser facing S3 endpoint used only to build media URLs |
| `S3_REGION` | `us-east-1` | S3 region, RustFS accepts any value |
| `S3_BUCKET` | `open-thread-media` | Bucket for photos. Created on startup with a public read policy |
| `S3_ACCESS_KEY` | `OPENTHREADADMIN` | S3 access key |
| `S3_SECRET_KEY` | `openthread-rustfs-secret-2026` | S3 secret key |
| `S3_PATH_STYLE` | `true` | Path style for requests from the API to S3 |
| `S3_PUBLIC_PATHSTYLE` | `true` | Path style for media URLs returned to the browser |

Two extra optional variables help tests and deployments:

- `ENV_FILE=/path/to/file` makes the backend load a specific env file instead of searching for `.env`.
- `TEST_DATABASE_URL`, `TEST_S3_ENDPOINT`, `TEST_S3_PUBLIC_ENDPOINT`, `TEST_S3_BUCKET`, `TEST_S3_ACCESS_KEY`, `TEST_S3_SECRET_KEY` override integration test targets.

The frontend always calls the same origin path `/api/v1`. In production the Go server on port 8080 answers both the static files and the API, so no CORS or second host is involved. In development the Vite server proxies `/api` to `http://127.0.0.1:8080`. Override that target with `VITE_API_PROXY_TARGET` in the shell that starts Vite if the server runs elsewhere.

## Run PostgreSQL and RustFS with Docker

Start PostgreSQL 18:

```bash
docker run -d --name open-thread-postgres \
  -e POSTGRES_USER=openthread \
  -e POSTGRES_PASSWORD=openthread \
  -e POSTGRES_DB=openthread \
  -p 5432:5432 \
  -v open-thread-pgdata:/var/lib/postgresql \
  postgres:18
```

Start RustFS:

```bash
docker run -d --name open-thread-rustfs \
  -e RUSTFS_ACCESS_KEY=OPENTHREADADMIN \
  -e RUSTFS_SECRET_KEY=openthread-rustfs-secret-2026 \
  -e RUSTFS_ADDRESS=:9000 \
  -e RUSTFS_CONSOLE_ADDRESS=:9001 \
  -e RUSTFS_CONSOLE_ENABLE=true \
  -e RUSTFS_CONSOLE_CORS_ALLOWED_ORIGINS='*' \
  -e RUSTFS_VOLUMES=/data \
  -p 9000:9000 \
  -p 9001:9001 \
  -v open-thread-rustfsdata:/data \
  rustfs/rustfs:latest
```

Check both are ready:

```bash
docker exec open-thread-postgres pg_isready -U openthread
curl -fsS http://127.0.0.1:9000/health
```

RustFS console is at `http://localhost:9001` with the access key and secret from the command above. The API creates the `open-thread-media` bucket and its public read policy on startup, so no manual bucket setup is needed.

To stop and remove the containers later (volumes stay unless you pass `-v`):

```bash
docker rm -f open-thread-postgres open-thread-rustfs
```

## Build and run

One command builds the frontend, copies it into the server package, and compiles the binary:

```bash
make build
```

The result is `./open-thread` in the project root. It loads `.env` from the current directory, applies the embedded SQL migrations, ensures the S3 bucket exists, and listens on `:8080`, serving the UI and the API from the same process.

```bash
./open-thread
```

Open `http://localhost:8080`. Client routes such as `/t/12` reload correctly because the server falls back to the embedded `index.html` for paths that are not files. Hashed files under `/assets` are cached for a year, and the HTML itself is always revalidated.

Health check:

```bash
curl http://127.0.0.1:8080/api/v1/healthz
```

Expected response: `{"database":"ok","status":"ok","storage":"ok"}`.

```bash
make test    # go test -race ./... from backend/
make lint    # npm run lint plus go vet
```

### Without make

```bash
cd frontend
npm ci
npm run build
mkdir -p ../backend/internal/web/dist
cp -R dist/. ../backend/internal/web/dist/
cd ../backend
go build -o ../open-thread ./cmd/server
```

The copy step matters: `go:embed` only reads files inside the module, so the build output has to sit in `backend/internal/web/dist` at compile time. That directory is ignored by git except for its placeholder file. If the bundle was never copied, the server still starts and answers page requests with a short message asking for `make build`.

## Frontend development

```bash
cd frontend
npm install
npm run dev
```

Open `http://localhost:5173`. Vite serves the app with hot reload and proxies `/api` to the Go server on port 8080, which runs separately:

```bash
make dev-backend
```

## Deployment

The binary is the whole deployment. There is no separate static host and no second web server in front of it.

1. Run PostgreSQL and RustFS somewhere the server can reach. Set `DATABASE_URL` and the S3 variables in the environment or in a `.env` file next to the binary. Keep `S3_ENDPOINT` on the private network path and set `S3_PUBLIC_ENDPOINT` to the address browsers can open. Media URLs use `S3_PUBLIC_ENDPOINT` and `S3_PUBLIC_PATHSTYLE`; uploads and deletes always use `S3_ENDPOINT`.
2. Run `make build` on a machine with Node and Go, then copy `open-thread` to the host.
3. Start it with the production environment, for example `ENV_FILE=/etc/open-thread.env ./open-thread`. `APP_ADDR` controls the listen address.
4. The app speaks plain HTTP. If the host needs HTTPS, terminate TLS at the network edge and forward to port 8080. The frontend only calls relative `/api/v1` paths, so no build time URL is involved.

## Continuous integration

`.github/workflows/build.yml` is a starting point for CI, not a complete pipeline. It runs manually, checks out the repository, and sets up Node 22 and the Go toolchain from `backend/go.mod`. The frontend build, backend test and build, and image publishing steps are left as commented TODOs for whoever finishes the assignment. Any full build has to run the frontend build before `go build` because the bundle is embedded; `make build` does both in order.

## Ports

| Service | Port | Notes |
| --- | --- | --- |
| PostgreSQL | 5432 | Database `openthread`, test database `openthread_test` |
| RustFS S3 API | 9000 | Uploads from the server and public photo reads |
| RustFS console | 9001 | Web console for local inspection |
| Open Thread server | 8080 | Serves the UI, the client routes, and the API under `/api/v1` |
| Vite dev server | 5173 | Development only, proxies `/api` to port 8080 |

## API overview

All JSON endpoints live under `/api/v1`. Authenticated endpoints expect `Authorization: Bearer <token>` from `POST /session`.

| Method | Path | Auth | Purpose |
| --- | --- | --- | --- |
| `GET` | `/healthz` | No | Database and storage health |
| `POST` | `/session` | No | Create an anonymous identity and token |
| `GET` | `/me` | Yes | Current identity |
| `GET` | `/threads` | Optional | Feed of threads. Query: `cursor`, `limit` (1 to 50, default 20), `author=me` |
| `POST` | `/threads` | Yes | Create a thread. Body: `body`, `media_ids` (up to 4) |
| `GET` | `/threads/{id}` | Optional | Thread detail with replies |
| `PATCH` | `/threads/{id}` | Owner | Edit body and/or replace `media_ids` |
| `DELETE` | `/threads/{id}` | Owner | Delete thread, replies, and attached media |
| `POST` | `/threads/{id}/replies` | Yes | Create a reply. Replies stay one level deep |
| `PATCH` | `/replies/{id}` | Owner | Edit reply body and/or replace `media_ids` |
| `DELETE` | `/replies/{id}` | Owner | Delete reply and its media |
| `POST` | `/media` | Yes | Upload one image as multipart field `file`, max 5 MB |
| `DELETE` | `/media/{id}` | Owner | Delete an uploaded image that is not attached to a post |

Errors use `{"error":{"code":"...","message":"...","fields":{...}}}` with `fields` present on validation failures. Thread body allows up to 500 characters. A post may contain photos with an empty body, but not neither.

## S3 endpoints and public media URLs

The API talks to S3 through `S3_ENDPOINT` and control plane style requests use `S3_PATH_STYLE`. Browser URLs are built separately from `S3_PUBLIC_ENDPOINT` and `S3_PUBLIC_PATHSTYLE`:

- Path style (`S3_PUBLIC_PATHSTYLE=true`): `{S3_PUBLIC_ENDPOINT}/{bucket}/{object_key}`
- Virtual host style (`S3_PUBLIC_PATHSTYLE=false`): `{scheme}://{bucket}.{host}/{object_key}`

For the local example, uploads go to `http://127.0.0.1:9000`, while responses return URLs such as `http://localhost:9000/open-thread-media/media/1/<hash>.png`. This lets the API use a private or Docker network address while browsers load the same object through a public address. Unit tests in `backend/internal/storage/s3_test.go` cover both URL styles, and integration tests verify that stored media is readable via the public URL.

Uploads that are never attached to a post are cleaned up after 24 hours by a periodic background task. Removing a photo while editing a post deletes the unattached media row and object.

## Tests

Backend unit and integration tests use a real PostgreSQL test database and the real RustFS instance. Create the test database once:

```bash
docker exec open-thread-postgres createdb -U openthread openthread_test
```

Run everything from the project root:

```bash
make test
```

Or directly from `backend/`:

```bash
go test ./...
go test -race ./...
```

Defaults match the `.env.example` values: database `openthread_test` on `127.0.0.1:5432`, RustFS on `127.0.0.1:9000`, test bucket `open-thread-media-test`. Override with the `TEST_*` variables listed above when your setup differs. Tests truncate tables in the test database only and create their own test bucket.

Frontend checks:

```bash
cd frontend
npm run lint
npm run build
```

`npm run build` alone writes `frontend/dist` and does not touch the server. The `internal/web` tests run with the backend suite and check SPA fallback, asset caching, missing files, rejected writes, and the message shown when no bundle was embedded.

The integration suite covers health, sessions and identity, auth failures, CORS, thread and reply CRUD, ownership checks, nesting rejection, cascade deletes with media, uploads, public fetch, photo replacement, media deletion, orphan cleanup, pagination, `author=me`, validation errors, and unknown routes.

## Behavior notes

- An identity lives in `localStorage` under `open-thread.session.v1`. Clearing site data starts a new anonymous identity, and posts made with the old identity can no longer be edited or deleted from that browser.
- Tokens are stored hashed in the database. The raw token is shown once to the browser that created the session.
- Replies are one level deep. Deleting a thread removes its replies and all attached photos.
- There is no search, like, repost, follower count, or notification system.
