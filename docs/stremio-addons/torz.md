# Torz Addon

The Torz addon integrates Torrent with Stremio.

**Path:** `/stremio/torz`

## Features

- Crowdsourced content
- Jackett Indexer support
- Filter and Sort
- Multi-Store support

## Configuration

Check [documentation](/configuration/stremio-addons#stremthru-torz).

## Torznab Indexers

Torznab and Jackett indexers are managed in **Dashboard → Torrent → Indexers**.

### Feed Scraping

Edit an indexer and check **Scrape Feed (every 10 minutes)**. Every 10 minutes StremThru then:

1. reads the indexer's newest releases and stores them. That is one page (more with **Pagination**), and at most 100 releases per page unless **Limit** is set; see [Indexer Settings](#indexer-settings);
2. identifies the title of each release (with [MatchLab](/integrations/matchlab), or the built-in matcher without it);
3. queues an indexer search for that title, the same search a Stremio request would start. Series are searched without season or episode, which finds the most results.

The setting is off by default, works per indexer and respects the indexer's rate limits. Each cycle is logged with a short summary. Finished indexer searches older than 7 days are deleted daily, so the search queue does not grow without bound.

### Indexer Settings

The advanced settings of an indexer apply to both background searches and feed scraping:

| Setting        | Effect                                                                                            |
| -------------- | ------------------------------------------------------------------------------------------------- |
| Limit          | Results per page, up to 1000. Blank uses the indexer's own page size.                             |
| Pagination     | Fetch further pages with `offset`.                                                                |
| Max Pages      | Pages per search when paginating, up to 10. Default 3.                                            |
| Auto Max Pages | Keep paging until a page is empty or brings nothing new (at most 100 pages). Overrides Max Pages. |

Paging stops early when the indexer's rate limit is reached.

### Power States

The power button of an indexer cycles through three states:

| State              | Scrapes its own feed      | Searches titles found in feeds | Searches titles from Stremio requests |
| ------------------ | ------------------------- | ------------------------------ | ------------------------------------- |
| On (green)         | If Scrape Feed is checked | Yes                            | Yes                                   |
| Feed only (yellow) | If Scrape Feed is checked | Yes, from every indexer's feed | No                                    |
| Off (red)          | If Scrape Feed is checked | No                             | No                                    |
