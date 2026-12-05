# Database & Cache

StremThru supports SQLite and PostgreSQL for persistent storage, and Redis for caching.

## Database

### `STREMTHRU_DATABASE_URI`

URI for the database connection.

**Format:** `<scheme>://<user>:<pass>@<host>[:<port>][/<db>]`

- **Default:** `sqlite://./data/stremthru.db`

**Supported schemes:**

| Scheme       | Database         |
| ------------ | ---------------- |
| `sqlite`     | SQLite (default) |
| `postgresql` | PostgreSQL       |

**Supported query parameters:**

| Parameter   | Description                                                        | Default      |
| ----------- | ------------------------------------------------------------------ | ------------ |
| `max_conns` | Maximum number of connections                                      | `8` (SQLite) |
| `min_conns` | Minimum number of connections (PostgreSQL). For SQLite, see below. | —            |

#### SQLite

::: tip
SQLite is the recommended database for the vast majority of the users. You don't really need PostgreSQL.
:::

SQLite is used by default with no configuration required. The database file is stored in the data directory.

```sh
STREMTHRU_DATABASE_URI=sqlite://./data/stremthru.db?max_conns=8
```

::: warning
Every SQLite connection gets its own 64 MB page cache, so memory scales with the
pool size (8 connections ≈ 512 MB). The pool defaults to 8; bump `max_conns` if
you need more read concurrency and can spare ~64 MB per extra connection.
:::

Idle SQLite connections stay open, up to `max_conns`, so a burst of queries
reuses warm connections instead of opening new ones. A connection that stays
idle for 5 minutes is closed and its page cache is freed, so memory grows with
the busiest recent burst and shrinks again when the server is quiet.

For SQLite, `min_conns` turns off the idle timeout: up to `min_conns` idle
connections stay open for good, and any other connection is closed as soon as
it goes idle. No connections are opened in advance. Leave `min_conns` unset for
SQLite unless you need this.

#### PostgreSQL

To use PostgreSQL, set the database URI:

```sh
STREMTHRU_DATABASE_URI=postgresql://stremthru:stremthru@localhost:5432/stremthru
```

With connection pool configuration:

```sh
STREMTHRU_DATABASE_URI=postgresql://stremthru:stremthru@localhost:5432/stremthru?max_conns=20&min_conns=5
```

A Docker Compose setup with PostgreSQL:

```yaml
services:
  stremthru:
    image: muniftanjim/stremthru
    ports:
      - 8080:8080
    environment:
      STREMTHRU_DATABASE_URI: postgresql://stremthru:stremthru@postgres:5432/stremthru
    depends_on:
      - postgres

  postgres:
    image: postgres:16.6-alpine
    environment:
      POSTGRES_DB: stremthru
      POSTGRES_USER: stremthru
      POSTGRES_PASSWORD: stremthru
    volumes:
      - ./data/postgres:/var/lib/postgresql/data
```

### `STREMTHRU_DATABASE_REPLICA_URIS`

Comma-separated list of PostgreSQL replica URIs for read scaling. Only supported with PostgreSQL.

**Format:** Same as `STREMTHRU_DATABASE_URI` (PostgreSQL only)

**Behavior:**

- Read queries are routed to replicas
- Write queries and transactions use the primary
- Round-robin load balancing across replicas
- Falls back to primary if no replicas are configured

**Example:**

```sh
STREMTHRU_DATABASE_REPLICA_URIS=postgresql://stremthru:stremthru@replica1:5432/stremthru,postgresql://stremthru:stremthru@replica2:5432/stremthru
```

## Cache

### Redis

::: tip
Redis is completely optional, it is not required for StremThru to function properly.
:::

#### `STREMTHRU_REDIS_URI`

URI for Redis connection.

**Format:** `redis://<user>:<pass>@<host>[:<port>][/<db>]`

If provided, Redis is used for caching instead of in-memory storage.

**Example:**

```sh
STREMTHRU_REDIS_URI=redis://localhost:6379
```

A Docker Compose setup with Redis:

```yaml
services:
  stremthru:
    image: muniftanjim/stremthru
    ports:
      - 8080:8080
    environment:
      STREMTHRU_REDIS_URI: redis://redis:6379
    depends_on:
      - redis

  redis:
    image: redis:8-alpine
```
