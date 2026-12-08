# MatchLab Integration

[MatchLab](https://github.com/Dizzybog/MatchLab) is a self-hosted torrent title parser and IMDb/AniDB identity matcher. When it is configured, StremThru uses it instead of its built-in parser and matchers, for torrents and for each file inside them.

Without a MatchLab URL, nothing changes: StremThru keeps its built-in Go-PTT parser and IMDb/AniDB workers.

## Used For

- Parsing torrent titles (`POST /parse`)
- Matching torrents and their individual files to IMDb and AniDB (`POST /match`)
- The optional [`mlpremap`](/configuration/features#mlpremap) Torz request path, which serves streams from these precomputed file matches

## Setup

1. Run a MatchLab server that StremThru can reach, for example as a `matchlab` service on the same Docker network.
2. Set the [environment variables](/configuration/integrations#matchlab):

   ```sh
   STREMTHRU_INTEGRATION_MATCHLAB_URL=http://matchlab:8765
   STREMTHRU_INTEGRATION_MATCHLAB_TIMEOUT=10s
   STREMTHRU_INTEGRATION_MATCHLAB_CONCURRENCY=8
   ```

   Use the base URL only, without `/match`, `/parse` or credentials. `MATCHLAB_URL` is accepted as an alias.

3. Restart StremThru. The parse and mapping workers start once MatchLab answers `GET /health/ready` with HTTP 200.

Optionally enable [`+mlpremap`](/configuration/features#mlpremap) for the faster Torz request path. The `anime` feature is independent: MatchLab matches anime without it, and `+anime` only turns on StremThru's local anime dataset sync.

::: warning
If you run custom PostgreSQL triggers that write IMDb or anime mappings, disable them before enabling MatchLab, so that two engines do not modify the same rows. StremThru does not remove user-defined triggers.
:::

## What Changes

With MatchLab enabled:

- **Parsing:** the parse worker sends each raw torrent title to MatchLab and stores the result in the usual parser fields. Existing parsed torrents are reparsed gradually, not all at once.
- **Matching:** the native IMDb and AniDB matchers no longer run. A MatchLab outage pauses matching; it never falls back to the native matchers.
- **Per-file identities:** every video file in a torrent is matched on its own, so a pack with several seasons or several anime series gets the right identity per file.
- **Torz:** search results from indexers are checked against the requested title with MatchLab. Season packs no longer serve an episode by guessing from file names; only files MatchLab has matched to that episode are used.
- **Store addon:** the movie or episode you open in your debrid library is found through MatchLab's file matches. That works even when the torrent name differs from the title (for example _Sousou no Frieren_ for _Frieren_), or when files use absolute episode numbering. Torrents MatchLab has not mapped yet are matched by name, as before.
- **Torznab anime-only indexers** are also queued for IMDb titles that MatchLab identified as anime, with or without `+anime`.
- **Bitmagnet** ingestion no longer waits for the local IMDb dataset sync.

## Mapping Queue

The mapping worker takes torrents that were never mapped first, in hash order, and then due retries, oldest first. New torrents are never stuck behind a large retry backlog. A torrent goes back into the queue when its files or title change.

When MatchLab finds no IMDb or AniDB identity, the torrent is retried later, with growing delays: **7 days, then 30 days, then 90 days**. The delay starts over at 7 days after a match, a reset, a re-import or a file change. This lets improved MatchLab rules pick up previously unmatched titles without millions of retries crowding out new work.

Errors are not no-matches and do not grow that delay. A failed request is retried after 1 hour; 24 hours after a timeout and 7 days if MatchLab rejects the request.

To see the backlog:

```sql
-- never mapped
SELECT count(*) FROM torrent_info
WHERE matchlab_mapped_at IS NULL AND matchlab_retry_at IS NULL AND t_title = parser_input;

-- waiting for a retry
SELECT count(*) FROM torrent_info
WHERE matchlab_mapped_at IS NULL AND matchlab_retry_at IS NOT NULL;
```

## Dashboard

### Reset All Mappings

**Workers → Map IMDb/AniDB via MatchLab → Reset MatchLab Mapping** queues every torrent for MatchLab again. Check **Also reset parsing** to parse every title again first.

- **Results stay visible:** the reset only clears queue markers in `torrent_info`. It does not delete IMDb/AniDB mappings or file identities; each torrent's results are replaced when it is mapped again.
- **Runs in the background:** the request returns immediately (HTTP 202). The dashboard polls the status (`idle`, `started`, `done`, `failed`, `interrupted`) and shows how many torrents were reset.
- **Batched:** the reset rewrites 5,000 torrents per short transaction. Writes from this StremThru process pause during each batch, and workers wait between batches. Nothing is stopped or killed.
- **One at a time:** only one reset can run. If the process restarts mid-reset, the status shows `interrupted`, and the reset can safely be started again.

::: warning
The write pause only covers the StremThru process running the reset. If several StremThru replicas share one database, stop the others during a reset.
:::

API: `POST /dash/api/workers/map-imdb-torrent/matchlab/reset` with `{"include_parsing": true}` (or `false`) starts a reset; `GET` on the same path returns its status.

### Reprocess Selected Torrents

In **Torrent → Info**, select torrents and choose **Reprocess**. With MatchLab enabled, their mappings and file identities are cleared and they are queued for MatchLab. The response is always asynchronous, and the `targets` filter does not apply.

## Disabling MatchLab

Remove the URL and restart. Torrents that MatchLab parsed are reparsed by the native parser, and their MatchLab mappings are removed as each one is handed back to the native workers. Results may be reduced until the native workers have rebuilt them. Other torrents and native mappings are not touched.

## Technical Details

### Data Flow

1. **Import:** torrents are stored with their raw title and, when known, their file paths. File identities (`sid`/`asid`) supplied by sources are ignored; only MatchLab assigns them.
2. **Parse:** `POST /parse` with the full raw title. The result fills the normal parser fields, marked with MatchLab's parser version.
3. **Match:** `POST /match` with the raw title, then with `title + "/" + path` for each video file (including `.vob` and `.iso`). For anime, the file path alone is also matched, to separate mixed series in one pack. The torrent-level result is only accepted when it agrees with the file-level results.
4. **Store:** one transaction updates `torrent_info`, replaces the torrent's rows in `imdb_torrent` and `anidb_torrent`, writes the file identities and sets `matchlab_mapped_at`. If the torrent's files changed while MatchLab was answering (`matchlab_file_revision`), the result is discarded and the torrent is mapped again.

### How Results Are Stored

- **`imdb_torrent`:** one row per IMDb title found. A mixed pack can have several.
- **`torrent_info.seasons`:** a sorted list (`1,2,3`). `episodes` is filled only for single-season torrents (for example `1,…,7`), with at most 2,048 values. For packs spanning several seasons it stays empty, because it cannot say which season an episode belongs to.
- **`anidb_torrent`:** one row per AniDB title and numbering (`ani`, `tv` or absolute `abs`), with `ep_start`, `ep_end` and the exact `eps`. Missing episodes are never filled in. For ranges that cross a season or an AniDB title, the exact segments come from `POST /debug/match`. An unknown AniDB season is stored as `-1`.
- **File identities:** a file gets a `sid`/`asid` only when it matches exactly one movie or episode. Files holding several episodes are not labelled as one, and unmatched files get `sid = '*'`.
- **Episode numbering:** anime seasons follow MatchLab's TVDB-style numbering, which may differ from IMDb's. StremThru stores it as returned and does not convert it.

### Limits

- The mapping worker maps up to 4 torrents in parallel, below the client's request limit (`STREMTHRU_INTEGRATION_MATCHLAB_CONCURRENCY`).
- The first mapping of a large existing catalogue sends many requests. Run MatchLab close to StremThru and watch the backlog and the error logs.
- MatchLab returns matched start and end coordinates, not file lists. Without the torrent's files in `torrent_stream`, only torrent-level seasons and episodes are stored.

## Testing

```sh
STREMTHRU_ENV=test go test --tags fts5 ./internal/matchlab ./internal/worker ./internal/torrent_info ./internal/torrent_stream
for flags in "" "+anime" "+mlpremap" "+anime,+mlpremap"; do
  STREMTHRU_ENV=test STREMTHRU_FEATURE="$flags" go test --tags fts5 ./internal/config ./internal/matchlab ./internal/worker ./internal/torrent_info ./internal/torrent_stream ./internal/torznab ./internal/stremio/torz ./internal/torznab/indexer/syncinfo
done
```
