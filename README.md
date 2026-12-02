<div><h1 align="center">guardian</h1><p align="center">A self-hosted image proxy with referrer analytics and access control. One Go binary with an embedded dashboard, deployed as one Docker container.</p></div>

### Features

- **Albums:** import images by URL, upload files, replace an image's file while keeping its link and stats, drag-and-drop reordering.
- **Local-first serving:** images are served from local disk when a copy exists, otherwise proxied from their source URL. "Pull" downloads an album's images to disk.
- **Referrer analytics:** views per image and per referring domain. Requests without a referrer are counted as `direct`.
- **Domain firewall:** ban, unban or forget domains, with an optional redirect image for banned referrers.

### Ports

| Port | Serves | Exposure |
|------|--------|----------|
| `8082` | `/assets/{id}.{ext}`, `/assets/{id}`, `/art/{id}`, `/health`, `/robots.txt` | public |
| `8083` | dashboard and `/api/*` | private |

The admin port has **no authentication**. Bind it to localhost (as `docker-compose.yml` does) and put it behind a reverse proxy that authenticates, e.g. Caddy with Authelia forward auth. Never expose it directly.

Image responses are sent with `no-store` headers so that bans and view counts apply to every request; don't add caching in front of the public port.

### Quick start

```bash
docker compose up --build -d
```

Public images on `http://localhost:8082`, dashboard on `http://127.0.0.1:8083`.

### Environment variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8082` | Public listen port |
| `ADMIN_PORT` | `8083` | Admin listen port (dashboard + API) |
| `PUBLIC_URL` | empty | Public base URL used by the dashboard to build image links, e.g. `https://img.example.com` |
| `DB_PATH` | `/app/data/assets.db` | SQLite database path |
| `DATA_PATH` | `/app/data` | Data directory |

`docker-compose.yml` reads `PUBLIC_URL` from a `.env` file next to it. Start from the example and edit it:

```bash
cp .example.env .env
```

### Storage layout

```
data/
  assets.db*        live SQLite database (plus WAL files)
  images/{id}       local image copies, no extension
  backup/assets.db  database snapshot, refreshed hourly
```

### Backups (restic)

Back up `data/images` and `data/backup`. Exclude the live `data/assets.db*` files; copying them while the server runs can produce a corrupt backup. The snapshot in `data/backup/assets.db` is written with `VACUUM INTO` and swapped in atomically, so it is always consistent.

```bash
restic backup data/images data/backup
```

### Development

```bash
cd dashboard && bun install && bun run build && cd ..
DATA_PATH=./data DB_PATH=./data/assets.db go run .
```
