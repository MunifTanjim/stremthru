# Changelog

## [0.107.0](https://github.com/MunifTanjim/stremthru/compare/0.106.0...0.107.0) (2026-12-30)


### Features

* **debug:** add database pool stats endpoint ([166c8f2](https://github.com/MunifTanjim/stremthru/commit/166c8f25c6966d91f1072510a01ac3a68aedba31))


### Bug Fixes

* **anidb:** read tvdb episode map index under lock ([39c55b0](https://github.com/MunifTanjim/stremthru/commit/39c55b00b2751f69312bf2c0f3bb4138e5e0e2a5))
* **cache:** lock CachedValue reloads ([8b4e338](https://github.com/MunifTanjim/stremthru/commit/8b4e338923122d2314614829cbdcd2503a16308e))
* **config:** detect machine ip once and read tunnel ip maps under lock ([48a6148](https://github.com/MunifTanjim/stremthru/commit/48a6148f81e6cacfadbe55f9c425f8ecec717fd4))
* **config:** stop content proxy lookups writing to shared maps ([eb4439b](https://github.com/MunifTanjim/stremthru/commit/eb4439ba01c0a028d86475463853100c9ae6108b))
* **db:** respect sqlite busy timeout from uri with 5000ms minimum ([8828053](https://github.com/MunifTanjim/stremthru/commit/8828053f0fed38568f3c6f505318cacd246d6639))
* **endpoint:** normalize magnet input for name lookup in magnet check ([cffaf01](https://github.com/MunifTanjim/stremthru/commit/cffaf01fcd8a8a154c226ec7bd4fb721b07221a0))
* **endpoint:** return lowercase hashes from magnet check and list ([f1be247](https://github.com/MunifTanjim/stremthru/commit/f1be24710df40b8ddaedf7ed6f82fa4d524e213f))
* **letterboxd:** cap list item count to fetched items after full sync ([cc45368](https://github.com/MunifTanjim/stremthru/commit/cc453685e53d154ce7abd53384822a5814637496))
* **letterboxd:** fetch remaining list items when version is unchanged ([d9679e8](https://github.com/MunifTanjim/stremthru/commit/d9679e8d127e07367a741b28aea6d739b3920a64))
* **letterboxd:** refresh list timestamp when version is unchanged ([fc399f0](https://github.com/MunifTanjim/stremthru/commit/fc399f023570181d062a79769aeb4fa9a864bc73))
* **nntp:** destroy connections that fail the health check ([900d96e](https://github.com/MunifTanjim/stremthru/commit/900d96e79f3405276b20d79ca0a5c2ecd49d2745))
* **nntp:** do not mutate shared config in Connect ([04ae32d](https://github.com/MunifTanjim/stremthru/commit/04ae32dc6ab364d953cee1f17476984907e741ba))
* **nntp:** set pool id once in NewPool ([30dff63](https://github.com/MunifTanjim/stremthru/commit/30dff63d30cd7119732012bfd6b36e8794396e9d))
* **nntp:** stop marking providers offline when the caller's context ends ([6d4204d](https://github.com/MunifTanjim/stremthru/commit/6d4204d88cd48c43e39ed9c1d9d49f0f0d67c7b2))
* **ratelimit:** share one limiter per id on concurrent first use ([cf74cf1](https://github.com/MunifTanjim/stremthru/commit/cf74cf14d412c8bb7767b31185bd2a83907a003a))
* set read header and idle timeouts on the http server ([3a9a3c5](https://github.com/MunifTanjim/stremthru/commit/3a9a3c5cdff68651e2221e3c5a297168d74a3ba3))
* **shared:** expire cached proxy tokens and reject unknown tunnel types ([9892c70](https://github.com/MunifTanjim/stremthru/commit/9892c70a14905a41b21e8eab6d44cde41d0b542d))
* **store/realdebrid:** copy cached id sets before changing them ([ecf05fc](https://github.com/MunifTanjim/stremthru/commit/ecf05fcf58962fbf682d9631d1dfd22f963f39dd))
* **stremio/addon:** forward client ip headers on proxied resources ([57a1ec3](https://github.com/MunifTanjim/stremthru/commit/57a1ec343255acb0a177a533f9915b323a458e73))
* **stremio/addon:** forward client ip headers to upstream addons ([5d81d60](https://github.com/MunifTanjim/stremthru/commit/5d81d603ff5b6d0fd8a7f03b88e7597bd2c866a5))
* **stremio/store:** keep meta, season and episode per goroutine in stream handler ([1e0cdc5](https://github.com/MunifTanjim/stremthru/commit/1e0cdc5359816e32be7ec1b6940d9cdadca0c077))
* **stremio/wrap:** copy shared behavior hints before setting filename ([69519ab](https://github.com/MunifTanjim/stremthru/commit/69519ab729e91196743f387b1d0c6ec6687be447))
* **torrent_info:** include torrent_stream season packs for season-only strem ids ([924285c](https://github.com/MunifTanjim/stremthru/commit/924285c47a2309e51e943b77d2bfdaf3a9ee0de2))
* **torznab:** sort results so season packs survive the limit ([0968be5](https://github.com/MunifTanjim/stremthru/commit/0968be5183ef58e1756886af15d9c64f47942de5))
* **usenet/nzb:** compute file sizes at parse time ([412da8d](https://github.com/MunifTanjim/stremthru/commit/412da8df8ae735420810e123c521ead638ba3b44))
* **usenet/pool:** decouple shared segment fetch from first caller context ([29fcc51](https://github.com/MunifTanjim/stremthru/commit/29fcc517b9f7c7b5447408fdffd1f4615f066670))
* validate IP checker responses before accepting an address ([5bf8163](https://github.com/MunifTanjim/stremthru/commit/5bf816391cbbc58513af10355f505cafb97742bf))


### Performance Improvements

* **buddy:** precompile strem id regex in CheckMagnet ([9077fb0](https://github.com/MunifTanjim/stremthru/commit/9077fb0dc23af99c8ac38d64392a1c7bdecf9e5a))
* **cache:** pool disk cache encode buffers ([cbd31b6](https://github.com/MunifTanjim/stremthru/commit/cbd31b649e4ab6e859aa76ff64a36d651f80ffee))
* **cache:** skip disk on index misses and decode from the file ([9af801a](https://github.com/MunifTanjim/stremthru/commit/9af801a6160cbaa4e06e1d03872437f7717eb748))
* **config:** enable keep-alive for outbound http connections ([827fd8e](https://github.com/MunifTanjim/stremthru/commit/827fd8e43191b4f66d5feae852e12ef7470d4116))
* **core:** avoid allocations in client ip detection ([c1eeddf](https://github.com/MunifTanjim/stremthru/commit/c1eeddf626e798f367ac40950189f687f1295456))
* **core:** cache aes-gcm cipher per secret ([0661c78](https://github.com/MunifTanjim/stremthru/commit/0661c785336bdf4d363003878d1545b465278878))
* **db:** keep idle sqlite connections warm ([f708d83](https://github.com/MunifTanjim/stremthru/commit/f708d83b385ddc5ce62182e1a50d4143c1bc19de))
* **logger:** bind logger attributes lazily ([dcf791f](https://github.com/MunifTanjim/stremthru/commit/dcf791ffd0f5b026dfe24544346e048449e571c0))
* **nntp:** keep busy pooled connections past keep-alive time ([f4a9924](https://github.com/MunifTanjim/stremthru/commit/f4a9924d242eb2ceea9b6121246b91ee912383f7))
* **nntp:** skip date health check for recently released connections ([57da409](https://github.com/MunifTanjim/stremthru/commit/57da4090b0b3421c706daa0e71b9b3123ba63404))
* **proxy:** copy headers without lowercasing each key ([7e691a7](https://github.com/MunifTanjim/stremthru/commit/7e691a76b7cc41d3c3be74ea9d34e2e692ff6370))
* **proxy:** join proxy link path once ([abc97c9](https://github.com/MunifTanjim/stremthru/commit/abc97c9852449a637562575b3227e847728a043b))
* **proxy:** pool the response copy buffer ([d4d38a1](https://github.com/MunifTanjim/stremthru/commit/d4d38a106abc3263c23d0ae3071bb0f5324db478))
* **request:** pre-size response body from content-length ([ef5f5cb](https://github.com/MunifTanjim/stremthru/commit/ef5f5cbadbbd8e908a222dc56fd369cfb9b85563))
* **server:** skip building disabled request logs ([65f1e79](https://github.com/MunifTanjim/stremthru/commit/65f1e79c5389e20ca7b25c47dbe04c4552dbebcd))
* **store:** precompute multipart form memory limit ([6318885](https://github.com/MunifTanjim/stremthru/commit/6318885102d5a286da910f70b89e271bcbfd6eb8))
* **stremio/torz:** reuse title parse for extractor result ([df0371f](https://github.com/MunifTanjim/stremthru/commit/df0371f3cdee27f779d951bb088e46f2daa30369))
* **stremio/transformer:** avoid embedded field lookup for ptt fields in templates ([fd09e8c](https://github.com/MunifTanjim/stremthru/commit/fd09e8cbe2febad0c709abea7b3f9bacbac1b78b))
* **stremio/transformer:** memoize parsed extractors, templates and filters ([5acb999](https://github.com/MunifTanjim/stremthru/commit/5acb99973b5a6302f0d5f74d652d38d60d6fc6ad))
* **stremio/transformer:** pool template buffers and collapse newlines without regex ([f4e8760](https://github.com/MunifTanjim/stremthru/commit/f4e876052ff0d7abf21785ac62ae0ee65666acb8))
* **stremio/transformer:** precompute stream sort keys ([623a07a](https://github.com/MunifTanjim/stremthru/commit/623a07a4544b5ce51422fc5316ed381c8888e862))
* **stremio/wrap:** preallocate stream slices ([0efc882](https://github.com/MunifTanjim/stremthru/commit/0efc882a573fca042a3d092fe33b88423dcd06d2))
* **stremio:** normalize query titles once per request ([49ca33a](https://github.com/MunifTanjim/stremthru/commit/49ca33a75e1403c50064188ca3170b53fe1fd8c2))
* **stremio:** render store-independent descriptions once per stream ([086e2e1](https://github.com/MunifTanjim/stremthru/commit/086e2e1f990723f05019ee8a504c398d7c2e3975))
* **torrent_info:** decode torrentio hostname once ([eb8f244](https://github.com/MunifTanjim/stremthru/commit/eb8f24428ac40fb0d3fdb379fa5cd6e04090968a))
* **usenet/pool:** allocate provider excluder maps on first write ([fbceba3](https://github.com/MunifTanjim/stremthru/commit/fbceba377ad4602c07e5b423994853df6bcb4182))
* **usenet/pool:** binary-search segment estimates ([f618682](https://github.com/MunifTanjim/stremthru/commit/f61868204176f802667586cbbbe903a367ab86de))
* **usenet/pool:** decode yenc straight into the segment buffer ([8846321](https://github.com/MunifTanjim/stremthru/commit/88463214259e33f76c8d8ed61e549bf3b667852d))
* **usenet/pool:** end nntp response before releasing the connection ([8d0d760](https://github.com/MunifTanjim/stremthru/commit/8d0d7600e2aabac50bade7b8a08e5a1ef2be31ec))
* **usenet/pool:** read rar archives through a 64 KB buffer ([1ad1e86](https://github.com/MunifTanjim/stremthru/commit/1ad1e86980cd677face6394d8920b82cb0086d30))
* **usenet/pool:** reuse the first segment and cache volume sizes within a request ([592ef81](https://github.com/MunifTanjim/stremthru/commit/592ef81b185f1c024ae5c8a1c7d9aac384a7675d))
* **usenet/pool:** skip building log arguments for disabled levels ([20b450b](https://github.com/MunifTanjim/stremthru/commit/20b450b00c1dd958ae42274a3b8d1cefafc5a220))
* **usenet/pool:** skip bytes without copying on seek ([f1d59b2](https://github.com/MunifTanjim/stremthru/commit/f1d59b2146fac33f2d3ae1f6ff8ef5b2669ace7e))
* **usenet/pool:** skip copying the first segment to read rar volume info ([8ffc7d5](https://github.com/MunifTanjim/stremthru/commit/8ffc7d50a312ff9ebbf420e7ea5e18b370eda242))
* **usenet/pool:** wait on every candidate provider for a connection ([fa6925a](https://github.com/MunifTanjim/stremthru/commit/fa6925ab248b6938bdf6f932eb9414447cf36220))
* **usenet/webdav:** read the nzb info listing once per request ([50eb0f2](https://github.com/MunifTanjim/stremthru/commit/50eb0f290ad1e08d080bb5ea5eeb3e6e5c16eba5))
* **util:** add ascii fast path to string normalizer ([de0bde7](https://github.com/MunifTanjim/stremthru/commit/de0bde77fc228621ad1ef4bbc95f8fe86c9f7737))
* **util:** parse sizes without regex ([3df1dc3](https://github.com/MunifTanjim/stremthru/commit/3df1dc38b26021b294e376c0a2d7e8c2a08fa3f8))

## [0.106.0](https://github.com/MunifTanjim/stremthru/compare/0.105.4...0.106.0) (2026-12-05)


### Features

* **media_info:** add track index, audio bitrate/sample rate and video bit depth ([5c50ccc](https://github.com/MunifTanjim/stremthru/commit/5c50ccc4c37fd759fc112735280a07e7718d3631))
* **media_info:** improve bit depth detection and fill rd track details ([81d4764](https://github.com/MunifTanjim/stremthru/commit/81d4764bb12c000afdbfc991a4700660bc92cd84))


### Bug Fixes

* **core:** handle ipv6 in x-forwarded-for ([e455990](https://github.com/MunifTanjim/stremthru/commit/e455990bc2e984494cf028b9a039571b1a813a90))
* **magnet_cache:** refresh stale rows on touch ([8d95700](https://github.com/MunifTanjim/stremthru/commit/8d95700000df5c95539744d9fd1d9ee221a0690a))
* **shared:** reject proxy link token for unknown user ([c538b9d](https://github.com/MunifTanjim/stremthru/commit/c538b9dd38f56f8c015e8cf4b81447f6ce091fe1))
* **store/alldebrid:** add missing error codes ([f747f88](https://github.com/MunifTanjim/stremthru/commit/f747f88fd3cf25ff1f7a3c027d3cd4498028a1d2))
* **store/alldebrid:** send errors with an error status ([9a218af](https://github.com/MunifTanjim/stremthru/commit/9a218afdd15907e1b4e74d1e45b326aca3e22c09))
* **store/debridlink:** clamp negative offset and limit in list ([653faab](https://github.com/MunifTanjim/stremthru/commit/653faabc7a9880209aa7c2f2c1883bdb58e692b4))
* **store/debridlink:** exact total items on the last page ([256e29d](https://github.com/MunifTanjim/stremthru/commit/256e29d04436e965b933435b4b08fb3fa100ec51))
* **store/offcloud:** send errors with an error status ([ed146d9](https://github.com/MunifTanjim/stremthru/commit/ed146d9c55625783260257c049d5a6861381928b))
* **store/premiumize:** match not logged in without the full stop ([6c7d6da](https://github.com/MunifTanjim/stremthru/commit/6c7d6da45c0050a7b7161652c7ac1e0653ec0281))
* **store/stremthru:** reject newz stream token for unknown user ([846db48](https://github.com/MunifTanjim/stremthru/commit/846db480f1bd53d1393840fba3239beb935713ce))
* **store/torbox:** include client ip in generate link cache key ([bc1ba27](https://github.com/MunifTanjim/stremthru/commit/bc1ba2708efe73419a2f9526f741509f970588b6))
* **store/torbox:** map failed download state to failed status ([64ca0ad](https://github.com/MunifTanjim/stremthru/commit/64ca0ad42e0af3a2633431b9bd939858c6eff95c))
* **store/torbox:** report queued torrent on add magnet ([caeadad](https://github.com/MunifTanjim/stremthru/commit/caeadade8bc10b456193837bbb2a7d1881499491))
* **stremio/shared:** reject admin cookie for unknown user ([d27d2bb](https://github.com/MunifTanjim/stremthru/commit/d27d2bb268c929741157fdc1bb8c976747bd5135))
* **stremio/shared:** skip magnet status polling when id is empty ([b4523b3](https://github.com/MunifTanjim/stremthru/commit/b4523b3fdf2df3ea24365a0927a7975f92dfb059))
* **stremio/userdata:** lock result writes in concurrent store checks ([18eda47](https://github.com/MunifTanjim/stremthru/commit/18eda4798fd502b388befa8e1c548dbba42c3ae8))
* **usenet:** continue one SegmentsStream across sequential ReadAt calls ([d2cc85f](https://github.com/MunifTanjim/stremthru/commit/d2cc85f18ee4a286105d80c4285c3355c42f646d))


### Performance Improvements

* **torrent_info:** limit seeders updates by source ([ddc60ed](https://github.com/MunifTanjim/stremthru/commit/ddc60ed26223ff20747c664ccd6c8815d45b7d39))
* **torrent_info:** skip no-op upsert for dht and weak sources ([7b0e4d5](https://github.com/MunifTanjim/stremthru/commit/7b0e4d5a1fa0abc136e09874563543014a4069a2))
* **torrent_stream:** reduce memory held by caches ([c054ad6](https://github.com/MunifTanjim/stremthru/commit/c054ad670d33b68f41c8a49cb1c6957029da9848))
* **torrent_stream:** skip no-op upsert when source is unchanged ([6897916](https://github.com/MunifTanjim/stremthru/commit/68979160f6ed761e870af77cfc12d13ae4f14454))
* **torrent:** stop source and indexer flip-flop, ignore mediafusion data ([a50e6b7](https://github.com/MunifTanjim/stremthru/commit/a50e6b7a8c229e4f7ad46e307e388a93a9672608))

## [0.105.4](https://github.com/MunifTanjim/stremthru/compare/0.105.3...0.105.4) (2026-10-25)


### Bug Fixes

* **store/debridlink:** use username as user id ([14cd22d](https://github.com/MunifTanjim/stremthru/commit/14cd22d31b8a875f2e4521043b66f8dc6b16ddb0))

## [0.105.3](https://github.com/MunifTanjim/stremthru/compare/0.105.2...0.105.3) (2026-10-02)


### Bug Fixes

* **db:** release postgres advisory lock tx when acquire fails ([94e2ae3](https://github.com/MunifTanjim/stremthru/commit/94e2ae3158779bcf3ae6938d88e32f3c3c45e017))
* **lzstring:** return error instead of panic on truncated input ([808ba00](https://github.com/MunifTanjim/stremthru/commit/808ba00b6c0c267769a8c75edff88da46118bcd6))
* **torznab:** include season packs for tvsearch without episode ([b76b234](https://github.com/MunifTanjim/stremthru/commit/b76b234982f8bc5babad90d2d5dc2e726953aceb))
* **worker:** support dmm hashlist stored list format ([f848a56](https://github.com/MunifTanjim/stremthru/commit/f848a569c7d10354c5af987ae8047dab0df2693e))


### Performance Improvements

* **lzstring:** use lookup table for base value ([731eec9](https://github.com/MunifTanjim/stremthru/commit/731eec95faee17f90b810947fbca3bba2fdee6a1))

## [0.105.2](https://github.com/MunifTanjim/stremthru/compare/0.105.1...0.105.2) (2026-09-21)


### Performance Improvements

* preload mimalloc to bound container memory ([1b5e99a](https://github.com/MunifTanjim/stremthru/commit/1b5e99a121da059c3c0ed4b3ad39b8651252a514))
* **worker:** cut allocation churn in anidb title matching ([90ac479](https://github.com/MunifTanjim/stremthru/commit/90ac4797251ab5ab1630318e3e3dd6fd1870d536))

## [0.105.1](https://github.com/MunifTanjim/stremthru/compare/0.105.0...0.105.1) (2026-09-19)


### Performance Improvements

* **db:** set sqlite pool size to cap memory usage ([ee89105](https://github.com/MunifTanjim/stremthru/commit/ee89105885cbe4f5b7d943f39480d0dd023c9d03))

## [0.105.0](https://github.com/MunifTanjim/stremthru/compare/0.104.2...0.105.0) (2026-09-15)


### Features

* **debug:** add admin-guarded pprof endpoints ([d55e759](https://github.com/MunifTanjim/stremthru/commit/d55e75999dc4f8c55c67701ef5286cd666407b7f))

## [0.104.2](https://github.com/MunifTanjim/stremthru/compare/0.104.1...0.104.2) (2026-09-11)


### Bug Fixes

* **stremio:** fix race between magnet tracking and strem id tagging ([a4d09bc](https://github.com/MunifTanjim/stremthru/commit/a4d09bcbdb2be1f8d1418495e99dd3237465de6b))

## [0.104.1](https://github.com/MunifTanjim/stremthru/compare/0.104.0...0.104.1) (2026-08-31)


### Bug Fixes

* **stremio/transformer:** add missing ISO 639-2/B language aliases ([c5cad99](https://github.com/MunifTanjim/stremthru/commit/c5cad997fc317996d5594e93fbf0a201911ca1a9))
* **stremio/transformer:** add missing subtitle/audio languages ([73bf362](https://github.com/MunifTanjim/stremthru/commit/73bf362ecab3780bf094fba0fdf7f078f00291ce))
* **stremio:** preserve private flag across magnet status wait ([3433b40](https://github.com/MunifTanjim/stremthru/commit/3433b40cdb9aa7c531a0f40b5098be51c9ab87b0))
* **stremio:** propagate private flag from add magnet response ([eaea9a2](https://github.com/MunifTanjim/stremthru/commit/eaea9a27f8336bf9309a1fab31e6f964a8b12095))
* **stremio:** propagate size from add magnet response ([6aebd72](https://github.com/MunifTanjim/stremthru/commit/6aebd72d0c4d5c3fadebdbc72452d2337020f0d0))

## [0.104.0](https://github.com/MunifTanjim/stremthru/compare/0.103.2...0.104.0) (2026-08-28)


### Features

* **stremio/transformer:** show edition in default stream template ([360206a](https://github.com/MunifTanjim/stremthru/commit/360206a37a5b3e0cc5cc739930c7e494c4b9a306))
* **torznab:** add team attr for release group ([e97392a](https://github.com/MunifTanjim/stremthru/commit/e97392a78210d4b51cc556659e1c90a83d1f4a55))
* **torz:** try to record torrent info when generating links ([227c508](https://github.com/MunifTanjim/stremthru/commit/227c5088e5fc1f257bf2ca3335cd04c4138a433d))


### Bug Fixes

* **shared:** add response header timeout to proxy clients ([00ff82d](https://github.com/MunifTanjim/stremthru/commit/00ff82dc63e8a9703568b2b2e47b90e0a5b843e1))
* **shared:** bind proxied request to request context ([de49535](https://github.com/MunifTanjim/stremthru/commit/de49535dcde6a382f093ba3057e5478b37e1e087))
* **stremio/torz:** cancel indexer search on timeout ([8b8bcb2](https://github.com/MunifTanjim/stremthru/commit/8b8bcb2749faf19508b91d926b8011a37fdfeb0b))
* **stremio/torz:** cancel magnet fetch on timeout ([552ddc6](https://github.com/MunifTanjim/stremthru/commit/552ddc6c8d9854891a75f7ddc52bc62760078e29))
* use tini as init to reap zombie processes ([d9b2fe2](https://github.com/MunifTanjim/stremthru/commit/d9b2fe2e700cd8603ab30b40ba46636169e21238))

## [0.103.2](https://github.com/MunifTanjim/stremthru/compare/0.103.1...0.103.2) (2026-08-01)


### Bug Fixes

* **stremio:** surface torrin in addons ([b13a0e9](https://github.com/MunifTanjim/stremthru/commit/b13a0e9d02ef527d663b8292a4c16858672220dd))

## [0.103.1](https://github.com/MunifTanjim/stremthru/compare/0.103.0...0.103.1) (2026-07-31)


### Bug Fixes

* **usenet:** guard nil content file in StreamByContentPath ([4fe814e](https://github.com/MunifTanjim/stremthru/commit/4fe814e5303f3a474f34257d627f2b1d0cbfc1bb))


### Reverts

* **nntp:** drop multi-command dead codes ([e824f6b](https://github.com/MunifTanjim/stremthru/commit/e824f6bf2c3806eb420a8674580b7f60a04036b1))

## [0.103.0](https://github.com/MunifTanjim/stremthru/compare/0.102.2...0.103.0) (2026-07-30)


### Features

* **config:** lower stale time limit when peer is unset ([307c09a](https://github.com/MunifTanjim/stremthru/commit/307c09a76bc08cdcea9082e9e067d18bfcbf061c))
* **store/torrin:** add initial support ([0180635](https://github.com/MunifTanjim/stremthru/commit/0180635e8687945f84cbc07da3e2342532f1a849))
* **stremio/store:** support webdl for debridlink ([94fd191](https://github.com/MunifTanjim/stremthru/commit/94fd1917642357159cd36c4b558b98669d45166b))
* **usenet:** support randomizing server selection ([4f1b9f7](https://github.com/MunifTanjim/stremthru/commit/4f1b9f7481051a49d642a72833356aecdfb97e86))
* **usenet:** update newz preset headers ([7f55e28](https://github.com/MunifTanjim/stremthru/commit/7f55e28f3a8351a83111f275d671a9a85c28c7dd))

## [0.102.2](https://github.com/MunifTanjim/stremthru/compare/0.102.1...0.102.2) (2026-06-10)


### Bug Fixes

* **store/stremthru:** fix double nzb for own newznab nzb link ([b198844](https://github.com/MunifTanjim/stremthru/commit/b198844c6fa915baebf6593ba768ba9b1d2e4195))

## [0.102.1](https://github.com/MunifTanjim/stremthru/compare/0.102.0...0.102.1) (2026-06-01)


### Bug Fixes

* **store:** fix nil pointer dereference for check magnet ([b1eb651](https://github.com/MunifTanjim/stremthru/commit/b1eb651f22df22be2c97e0fbedf95a6b133e77dc))

## [0.102.0](https://github.com/MunifTanjim/stremthru/compare/0.101.7...0.102.0) (2026-05-29)


### Features

* **bitmagnet:** allow progress reset from dashboard ([dc7ff22](https://github.com/MunifTanjim/stremthru/commit/dc7ff22b579fb812ff8fd29ad8d3da54c1a2a29e))
* **config:** re-organize feature list ([424bbbd](https://github.com/MunifTanjim/stremthru/commit/424bbbda8e897b845b97a9d21b5cd96e3bb69893))
* **dash/settings:** make all config sections collapsible ([7bf6f16](https://github.com/MunifTanjim/stremthru/commit/7bf6f161bc6c6eb399b132e872a869dca03bd3ab))
* **dmm_hashlist:** allow progress reset from dashboard ([852891d](https://github.com/MunifTanjim/stremthru/commit/852891de6f30da104a7a8e359a9b69fc4d2c1510))
* **newznab:** add indexer stats ([d077c65](https://github.com/MunifTanjim/stremthru/commit/d077c658e4bc6ff81c6c1a8d16085c78e0651abf))
* **newznab:** add tunnel settings for indexer ([1076fce](https://github.com/MunifTanjim/stremthru/commit/1076fce189dd37b31b6b4f758efb485727c2f32b))
* **newznab:** support newznab for individual indexer ([d822032](https://github.com/MunifTanjim/stremthru/commit/d822032fef855498ffac595d0a5a60949719f98d))
* **sabnzbd:** support mode - get_cats, history, queue ([f3a4713](https://github.com/MunifTanjim/stremthru/commit/f3a4713a2e0795ec25162a1c1b11ad712a0f603b))
* **store:** forward retry-after header ([7060cec](https://github.com/MunifTanjim/stremthru/commit/7060cecd0f2647246ccbb822aeb81c1efe5b1625))
* **stremio:** strictly validate stream filter ([ac167c3](https://github.com/MunifTanjim/stremthru/commit/ac167c3e41e62837509c87d44b3610e89eda28b1))
* **torrent_info:** revamp dashboard torrent info page ([edc1e64](https://github.com/MunifTanjim/stremthru/commit/edc1e64836dcf453c60cecf361b65496bb1bc80d))
* **torrent_info:** revamp dashboard torrent info page ([8e851e2](https://github.com/MunifTanjim/stremthru/commit/8e851e2c9cfb0807b484ab15815e58c2202a2084))
* **torz:** add name in check endpoint response ([7b86760](https://github.com/MunifTanjim/stremthru/commit/7b8676033f73b226bfb01333420022e5042cbf89))
* **torznab/indexer:** shorten syncinfo error from jackett ([a0a2959](https://github.com/MunifTanjim/stremthru/commit/a0a2959bd90398ec4bbb4a35bd65d3b03db4f50f))
* **usenet:** record nzb file inspection meta ([b9b0016](https://github.com/MunifTanjim/stremthru/commit/b9b00168749dc0b4a15dcdadc50fb1a3e59f41bd))
* **usenet:** support tunnel fallback for nzb grab ([97e0e11](https://github.com/MunifTanjim/stremthru/commit/97e0e114897a80f78e05a7c667b9d9890bfbec52))


### Bug Fixes

* **dash/usenet:** fix colliding stats chart color ([7a5d19b](https://github.com/MunifTanjim/stremthru/commit/7a5d19bfa55035bda48082addf78d46736cbf39e))
* **torznab/client:** fix cache key for torrent file download ([f67234a](https://github.com/MunifTanjim/stremthru/commit/f67234ab38084a6880507617cab67abfb8fc2de7))
* **torznab/client:** fix nil pointer dereference in SetLimit ([0eca6f3](https://github.com/MunifTanjim/stremthru/commit/0eca6f357c03ad4c2faf5e3cae04ce1515a1e07b))
* **usenet:** purge idle connections from pool info ([a3b8b59](https://github.com/MunifTanjim/stremthru/commit/a3b8b5943abed1dd0f8a30549d4fc656fdb4e9c4))

## [0.101.7](https://github.com/MunifTanjim/stremthru/compare/0.101.6...0.101.7) (2026-05-25)


### Bug Fixes

* **mdblist:** deal with undocumented/inconsistent data type ([d3cad16](https://github.com/MunifTanjim/stremthru/commit/d3cad1691e74e9c9da8874b618572eeb90f03742))
* **store/torbox:** extract error message from html response ([6f6322d](https://github.com/MunifTanjim/stremthru/commit/6f6322de9cd50a5965d2d177ae5cd75647952797))
* **stremio/store:** fix panic on bad request for unsupported store ([ab094ac](https://github.com/MunifTanjim/stremthru/commit/ab094ac02afef0a4b6d160facc5c56ebb8d00661))
* **torrent_info:** fix lingering data on re-parse ([c2cf2cd](https://github.com/MunifTanjim/stremthru/commit/c2cf2cd151e03137c4a43e55cc2674aca93efe7e))
* **torrent_info:** fix OOM when parsing bad titles ([ad8fc1f](https://github.com/MunifTanjim/stremthru/commit/ad8fc1f6d9dcdb92f6dfab17ec3a4d896ff36746))

## [0.101.6](https://github.com/MunifTanjim/stremthru/compare/0.101.5...0.101.6) (2026-05-21)


### Bug Fixes

* **newznab:** adjust queries in stremthru indexer ([c3afea2](https://github.com/MunifTanjim/stremthru/commit/c3afea2421497ccfb1a17b16a0e09f9b93d5cd63))
* **torz:** fix error handling for add torz ([b8972d9](https://github.com/MunifTanjim/stremthru/commit/b8972d93bb4f348c673527f11858d6567fdb9441))
* **usenet:** fix HashNZBFileLink for newznab api t=g ([46d5e9d](https://github.com/MunifTanjim/stremthru/commit/46d5e9d194afd73a06ba74c0dec4405648033915))

## [0.101.5](https://github.com/MunifTanjim/stremthru/compare/0.101.4...0.101.5) (2026-05-13)


### Bug Fixes

* **torz:** remove duplicate add torz tracking ([e488982](https://github.com/MunifTanjim/stremthru/commit/e488982ac8d74fa9ae9e33b3746e33f1aea186a5))

## [0.101.4](https://github.com/MunifTanjim/stremthru/compare/0.101.3...0.101.4) (2026-05-13)


### Bug Fixes

* **store/realdebrid:** track http status 451 for add torz ([d6af410](https://github.com/MunifTanjim/stremthru/commit/d6af410ad3d775bfa8e13485c98660a0f6c6fb9a))

## [0.101.3](https://github.com/MunifTanjim/stremthru/compare/0.101.2...0.101.3) (2026-05-13)


### Bug Fixes

* **store/realdebrid:** update user-agent ([ecffff0](https://github.com/MunifTanjim/stremthru/commit/ecffff02b02614dfc8f6fa7e55e836b8a37828cb))

## [0.101.2](https://github.com/MunifTanjim/stremthru/compare/0.101.1...0.101.2) (2026-05-09)


### Bug Fixes

* **letterboxd:** fix typo for cache write ([176c18a](https://github.com/MunifTanjim/stremthru/commit/176c18a46a0e1d720dc229fa4b31957e9f43f8db))

## [0.101.1](https://github.com/MunifTanjim/stremthru/compare/0.101.0...0.101.1) (2026-05-08)


### Bug Fixes

* **stremio/store:** add stremthru usenet prefix to getIdPrefixes ([5eff9e4](https://github.com/MunifTanjim/stremthru/commit/5eff9e4b91626917cae67486db7f132d3789bf8c))
* **torrent_stream:** save title for audio streams in mediainfo ([de7bb54](https://github.com/MunifTanjim/stremthru/commit/de7bb54cedf8e402e6cecdb904856b807e170288))

## [0.101.0](https://github.com/MunifTanjim/stremthru/compare/0.100.9...0.101.0) (2026-05-03)


### Features

* **sabnzbd:** support mode - get_config, status, version ([b243983](https://github.com/MunifTanjim/stremthru/commit/b243983c8429b664806f7a1bbf853fbcf1692b62))
* **usenet:** add webdav endpoint ([ffcbb7c](https://github.com/MunifTanjim/stremthru/commit/ffcbb7ca942132731e57aaf1928be56a915a10a4))
* **usenet:** support re-queue all nzbs ([5da1e0a](https://github.com/MunifTanjim/stremthru/commit/5da1e0a3c2de0a5cbac7ebdd0448fec0ef476cae))


### Bug Fixes

* **imdb_title:** fix dataset parsing error ([dbb8b2b](https://github.com/MunifTanjim/stremthru/commit/dbb8b2bfeca9e69210e22616f0b89a5992542fa1))
* **usenet:** do not set alias unnecessarily ([5965ee3](https://github.com/MunifTanjim/stremthru/commit/5965ee3733fe3a03bfe10a97732bd2c837aa95a7))
* **usenet:** fix HashNZBFileLink for newznab api t=get ([a7e7b54](https://github.com/MunifTanjim/stremthru/commit/a7e7b549a2ce57ef9faef656abad70061651cd64))

## [0.100.9](https://github.com/MunifTanjim/stremthru/compare/0.100.8...0.100.9) (2026-05-02)


### Bug Fixes

* **stremio:** improve language in transformer ([64d283b](https://github.com/MunifTanjim/stremthru/commit/64d283b222095830d0af9d34d671095119c26f4d))

## [0.100.8](https://github.com/MunifTanjim/stremthru/compare/0.100.7...0.100.8) (2026-05-02)


### Bug Fixes

* **usenet:** improve provider utilization logic ([1d855fc](https://github.com/MunifTanjim/stremthru/commit/1d855fc878bbaab074c0a9b0b891b962b98fd325))

## [0.100.7](https://github.com/MunifTanjim/stremthru/compare/0.100.6...0.100.7) (2026-04-26)


### Bug Fixes

* **stremio/wrap:** add workaround for non-standard p2p addon ([efe5965](https://github.com/MunifTanjim/stremthru/commit/efe5965d12fa6801448eb239d7ac90ae3a18225e))

## [0.100.6](https://github.com/MunifTanjim/stremthru/compare/0.100.5...0.100.6) (2026-04-26)


### Bug Fixes

* **stremio/wrap:** add workaround for non-standard p2p addon ([7ec4278](https://github.com/MunifTanjim/stremthru/commit/7ec427855c715fd3ffb437aafd4a9b3af7bb2153))

## [0.100.5](https://github.com/MunifTanjim/stremthru/compare/0.100.4...0.100.5) (2026-04-26)


### Bug Fixes

* **store/torbox:** deal with inconsistent data type ([4184c16](https://github.com/MunifTanjim/stremthru/commit/4184c1649839f7a29607f61ef8d5e5d9acc0d5fb))

## [0.100.4](https://github.com/MunifTanjim/stremthru/compare/0.100.3...0.100.4) (2026-04-25)


### Bug Fixes

* **stremio/store:** add missing media_info data for stream ([ef304bb](https://github.com/MunifTanjim/stremthru/commit/ef304bb600a5b8c70c55a6c92eb93c8ac6b61f28))
* **usenet:** detect file alias from par2 ([68c2edb](https://github.com/MunifTanjim/stremthru/commit/68c2edb110478dcabb5bf79402cdb50904daf7fd))

## [0.100.3](https://github.com/MunifTanjim/stremthru/compare/0.100.2...0.100.3) (2026-04-20)


### Bug Fixes

* **config:** keep imdb_title enabled for stremio_newz ([c3647ab](https://github.com/MunifTanjim/stremthru/commit/c3647ab848767a77b4d1aea00402e7cbffbfae7f))

## [0.100.2](https://github.com/MunifTanjim/stremthru/compare/0.100.1...0.100.2) (2026-04-19)


### Bug Fixes

* **newz:** update nzbget preset grab header ([c915f8b](https://github.com/MunifTanjim/stremthru/commit/c915f8bd53049dad1451018dd4c3183a18b288c2))
* **store/realdebrid:** deal with inconsistent type in response ([abc9280](https://github.com/MunifTanjim/stremthru/commit/abc9280a9d21c53a2e7884bf42be9a25960d7459))
* **worker:** hide disabled workers in dashboard ([40305e5](https://github.com/MunifTanjim/stremthru/commit/40305e5710d5995a20325a9b58fd9ffd3498f15b))

## [0.100.1](https://github.com/MunifTanjim/stremthru/compare/0.100.0...0.100.1) (2026-04-17)


### Bug Fixes

* **stremio/torz:** handle nil pointer dereference for media info ([65ba38f](https://github.com/MunifTanjim/stremthru/commit/65ba38f711b2663c61b079aa37052693bf08016d))

## [0.100.0](https://github.com/MunifTanjim/stremthru/compare/0.99.1...0.100.0) (2026-04-17)


### Features

* add maintenance mode ([de44654](https://github.com/MunifTanjim/stremthru/commit/de446548e5f84853e6f8101087e278eb15c191ba))
* **config:** update cdn hostnames for torbox ([62fc51a](https://github.com/MunifTanjim/stremthru/commit/62fc51a91099b4da16ce6b16e31edd1523674005))
* **dash/settings:** add page for viewing config ([013b6d1](https://github.com/MunifTanjim/stremthru/commit/013b6d19096607f1e4a9361c2eeda16a1809a117))
* **dash/torrent:** add page for torrent info ([f596c62](https://github.com/MunifTanjim/stremthru/commit/f596c62afd94199120bd22cd0e617a174bfd2237))
* **newznab:** include indexer info in attributes ([5d590a0](https://github.com/MunifTanjim/stremthru/commit/5d590a0f8ef70f9d5cece1c42ceb8d66289fa622))
* **stremio/list:** support new trakt domain ([d7110f5](https://github.com/MunifTanjim/stremthru/commit/d7110f5f37637240fd84630ec25af7c82a79ea7f))
* **stremio/torz:** integrate media info in stream list ([5e0b3d7](https://github.com/MunifTanjim/stremthru/commit/5e0b3d755c1c5d663ac516ca8d9c1f2044f4702f))
* **stremio:** hide noisy site in default stream template ([2ee0e74](https://github.com/MunifTanjim/stremthru/commit/2ee0e74cc3eeaa98925caea62273ae4884cfa2e5))
* **torrent_stream:** queue media info probing from store endpoint ([e73258d](https://github.com/MunifTanjim/stremthru/commit/e73258d55ff283e8d3ae0759e1e3048a34ce722f))
* **torrent_stream:** queue media info probing from store torz endpoint ([71457ed](https://github.com/MunifTanjim/stremthru/commit/71457ed14afd6fcfd0d96cc25a069dd5c2453910))
* **torrent_stream:** support media info from realdebrid ([44ed542](https://github.com/MunifTanjim/stremthru/commit/44ed542da8ba78d8772fc49c302a0abc7d0d83e6))
* **torznab/indexer:** add support for generic torznab ([d48cc69](https://github.com/MunifTanjim/stremthru/commit/d48cc69aff1b3188f87e326632669df92d692f36))
* **torznab/indexer:** prioritize syncing never before synced items ([c591bfc](https://github.com/MunifTanjim/stremthru/commit/c591bfc002dcf62cddb4945fbc040c8bea3878a7))
* **torznab/indexer:** support search mode for forcing query ([cd0f995](https://github.com/MunifTanjim/stremthru/commit/cd0f9953a3687e4a856261f24ba2de7e25d9dd36))
* **torznab/indexer:** support toggle for anime only indexer ([bf42743](https://github.com/MunifTanjim/stremthru/commit/bf427433b6e6d561be910831c723f40aaf89449c))
* **torznab:** extract season, ep and use proper db queries ([8d3bdad](https://github.com/MunifTanjim/stremthru/commit/8d3bdad88f5728202c5e3497322df45953f18c7a))
* upgrade to golang 1.26 ([804da7d](https://github.com/MunifTanjim/stremthru/commit/804da7d995638e6debc69e4c7f1b4d6ce4a95b72))
* **usenet:** add stats ([0670f3f](https://github.com/MunifTanjim/stremthru/commit/0670f3fb54e9cd14d51c1f3f968df3fa45dfeb4a))
* **usenet:** support streaming for encrypted 7z archive ([5dace7a](https://github.com/MunifTanjim/stremthru/commit/5dace7a425deb87c5056ef0b4f684bca8aa7af95))


### Bug Fixes

* **anidb:** handle boundary-less map in AniDBTVDBEpisodeMaps.GetByAnidbEpisode ([ebdf58d](https://github.com/MunifTanjim/stremthru/commit/ebdf58dbd64a2ee3cf650251ba2e2a16b360d6dc))
* **config:** fix concurrent map access for tunnel ([abf232a](https://github.com/MunifTanjim/stremthru/commit/abf232a066399f4659ffb8a1f0b980f692d1ccb7))
* **dash/torrent:** fix scroll area for indexer queries popover ([45e6b21](https://github.com/MunifTanjim/stremthru/commit/45e6b21c86d069a659cc7a9dc7a34af031af5b21))
* **stremio/transformer:** update extractor for mediafusion ([cd5a26c](https://github.com/MunifTanjim/stremthru/commit/cd5a26cf4eb21f4a716debe0612d1740572c5c54))
* **stremio:** fix CatalogHandlerResponse json tags ([ddc38e5](https://github.com/MunifTanjim/stremthru/commit/ddc38e566e324ffc7b94c6bbeaf3b39f4e8915cc))
* **torrent_info:** ignore malicious torrent title ([0ce4d1a](https://github.com/MunifTanjim/stremthru/commit/0ce4d1a5d142c3f122648b811145e3db5f44808c))
* **torrent_stream:** ignore malicious file ([9cf1ccc](https://github.com/MunifTanjim/stremthru/commit/9cf1ccc305f1e958199c3f05d423554aa33c45be))
* **torznab/indexer:** properly handle rate limit znab error ([36a3f40](https://github.com/MunifTanjim/stremthru/commit/36a3f40f17e18c04c700aad3bdb5217a36baea82))
* **torznab/jackett:** consider magneturl attr for extracting info ([f27c7db](https://github.com/MunifTanjim/stremthru/commit/f27c7db32f1688f27c417b07cb90a09956b5642a))
* **torznab:** record generic indexer name in torrrent_info ([50c4a74](https://github.com/MunifTanjim/stremthru/commit/50c4a7460a6195b600057a7a04f514008b123057))
* **znab:** make CapsSearchingItem.SupportsParam concurrency safe ([36a81ed](https://github.com/MunifTanjim/stremthru/commit/36a81ededab5d832f3bf5ee0c40bbebe9fe295da))
* **znab:** normalize anime title in GetQueryMeta ([2611dcd](https://github.com/MunifTanjim/stremthru/commit/2611dcd56f53c9c13ca0c921101a5b99abbf57ce))


### Performance Improvements

* **db:** run pragma optimize on startup for sqlite ([4e3a671](https://github.com/MunifTanjim/stremthru/commit/4e3a671ea198597a5c45492aa80c9d622dc52183))
* **torznab/indexer:** optimize db indices ([8c22252](https://github.com/MunifTanjim/stremthru/commit/8c22252a7ef997b26a8a33ece8ab2519a1180c94))

## [0.99.1](https://github.com/MunifTanjim/stremthru/compare/0.99.0...0.99.1) (2026-03-20)


### Bug Fixes

* **torznab/indexer:** fix sync stats query for postgres ([ac199b4](https://github.com/MunifTanjim/stremthru/commit/ac199b4f198593a550ef03ee49171e801fedbfe2))

## [0.99.0](https://github.com/MunifTanjim/stremthru/compare/0.98.11...0.99.0) (2026-03-20)


### Features

* **config:** support various ip checkers ([555487a](https://github.com/MunifTanjim/stremthru/commit/555487a3b0d15ceb1d97c643abe7910ac6460ca6))
* **dash:** reorganize torrent pages ([4103029](https://github.com/MunifTanjim/stremthru/commit/4103029349a7adb86a6bba4961e62231b3043aa0))
* **sabnzbd:** add sabnzbd compatible endpoint ([e56510c](https://github.com/MunifTanjim/stremthru/commit/e56510c12912abd04d386f9c2778cd5df08a6a60))
* **serializd:** add initial integration ([33d15b8](https://github.com/MunifTanjim/stremthru/commit/33d15b81081a821840ff98c20ed00562e121e53e))
* **store:** add stats ([d0f8ecc](https://github.com/MunifTanjim/stremthru/commit/d0f8eccfe5d813a1263a8a39c5687ebeb60a4b5b))
* **stremio/list:** add support for serializd ([0277651](https://github.com/MunifTanjim/stremthru/commit/027765152f4f52a4de08028a90daf152e8919144))
* **stremio/store:** support webdl for pikpak ([174a575](https://github.com/MunifTanjim/stremthru/commit/174a5754a294bc8c16b4fdeee7084949adc65c80))
* **torznab/indexer:** add stats in dashboard ([a3e3345](https://github.com/MunifTanjim/stremthru/commit/a3e3345616087fe93999ef5d7ee893626409a5f1))
* **torznab/indexer:** show indicator for recently synced ([9a813ab](https://github.com/MunifTanjim/stremthru/commit/9a813ab2fd5d9f4ad0a787fab9939462e7dd835d))
* **torznab/indexer:** sync newly queued items first ([2bc830e](https://github.com/MunifTanjim/stremthru/commit/2bc830e84bafad3896388e2a929c29eedc2938d2))


### Bug Fixes

* **torznab:** respect lazy peer flag config ([0db8b91](https://github.com/MunifTanjim/stremthru/commit/0db8b91a0006267a7727d131d5e3192b04f933f1))


### Performance Improvements

* **torznab/indexer:** update queries and indices ([90dc63f](https://github.com/MunifTanjim/stremthru/commit/90dc63f53d6947f770f6d057ba6ade2e6f7511a2))

## [0.98.11](https://github.com/MunifTanjim/stremthru/compare/0.98.10...0.98.11) (2026-03-18)


### Performance Improvements

* **store/torbox:** skip peer for check magnet ([3e7cabe](https://github.com/MunifTanjim/stremthru/commit/3e7cabe7ef4a662dc658dda24ca5419eda97e654))

## [0.98.10](https://github.com/MunifTanjim/stremthru/compare/0.98.9...0.98.10) (2026-03-17)


### Bug Fixes

* **usenet:** fix playback from multi-vol rar with random names ([b4cd2cf](https://github.com/MunifTanjim/stremthru/commit/b4cd2cf2ef5dd8a2b9af3e505fd44bf3b3e6cd99))


### Performance Improvements

* **usenet:** speed up nzb inspection ([2d94423](https://github.com/MunifTanjim/stremthru/commit/2d944234e9ddd3168697a6f82bb2c8362c186f75))

## [0.98.9](https://github.com/MunifTanjim/stremthru/compare/0.98.8...0.98.9) (2026-03-16)


### Bug Fixes

* **newznab/indexer:** fix id discovery after insert ([8ee56e6](https://github.com/MunifTanjim/stremthru/commit/8ee56e6bbc9e89dc207217ddf75d6c6953e91f12))
* **torznab/indexer:** fix id discovery after insert ([3b4af55](https://github.com/MunifTanjim/stremthru/commit/3b4af554dfa4aa91569eae076150f456ea6af221))
* **torznab/indexer:** fix log for rate limited indexer search ([8b1edae](https://github.com/MunifTanjim/stremthru/commit/8b1edae2bbfc2596c2f77fca3c58b9d69a679e9d))

## [0.98.8](https://github.com/MunifTanjim/stremthru/compare/0.98.7...0.98.8) (2026-03-14)


### Bug Fixes

* **anidb:** handle nil pointer in map torrent worker ([a4ad614](https://github.com/MunifTanjim/stremthru/commit/a4ad61401945ddb17cb827b5c9401a0e42c42a61))

## [0.98.7](https://github.com/MunifTanjim/stremthru/compare/0.98.6...0.98.7) (2026-03-13)


### Performance Improvements

* **torznab/indexer:** fix strategy for sync parallel processing ([b6e9aaf](https://github.com/MunifTanjim/stremthru/commit/b6e9aaf2076e870d057a3af9ed6f13f03b4e164e))

## [0.98.6](https://github.com/MunifTanjim/stremthru/compare/0.98.5...0.98.6) (2026-03-12)


### Bug Fixes

* **torznab:** add missing check for search error ([a25bce5](https://github.com/MunifTanjim/stremthru/commit/a25bce5be13f8247176999efc58b67eeb286b818))
* **usenet:** fix nzb subject parser for mangled quoted filename ([135496a](https://github.com/MunifTanjim/stremthru/commit/135496a02bbe59eb66fb2097b228d0312df69a7f))
* **usenet:** properly detect compression for encrypted rar archive ([bced66b](https://github.com/MunifTanjim/stremthru/commit/bced66b455231b52897a0db87b4346d53685ee27))


### Performance Improvements

* **db:** make postgres queries stable for IN condition ([79e5c22](https://github.com/MunifTanjim/stremthru/commit/79e5c22f49e9edaff54d09ee82ccc9db6f8283b2))
* **imdb_torrent:** optimize GetLastMappedIMDBId query for postgres ([9bc6977](https://github.com/MunifTanjim/stremthru/commit/9bc697748ba891dbba345bc08e680fbbfc35e539))
* **torznab/indexer:** add some parallel processing for sync ([33075ec](https://github.com/MunifTanjim/stremthru/commit/33075ec0672a583b9129e04b7e4bca39b8d0ca51))

## [0.98.5](https://github.com/MunifTanjim/stremthru/compare/0.98.4...0.98.5) (2026-03-08)


### Bug Fixes

* **usenet:** remove unnecessary group selection to fetch article ([ade4c9a](https://github.com/MunifTanjim/stremthru/commit/ade4c9acc49d445c5672e29eaf23366459a5e967))


### Performance Improvements

* **store/stremthru:** optimize check newz db query ([69f88e7](https://github.com/MunifTanjim/stremthru/commit/69f88e7c502b1c508bbcbd6559cbb59fcdbe2187))

## [0.98.4](https://github.com/MunifTanjim/stremthru/compare/0.98.3...0.98.4) (2026-03-07)


### Bug Fixes

* **store/offcloud:** adapt to new offcloud api ([51aa5c4](https://github.com/MunifTanjim/stremthru/commit/51aa5c4ea131dcbf2ad2fba5fb56e806fd3a4b38))
* **store/offcloud:** handle link generation properly ([f3859e7](https://github.com/MunifTanjim/stremthru/commit/f3859e7b15497cb12619b61efa7d212d9487d11f))
* **torz:** accept hash in add torz endpoint ([c279115](https://github.com/MunifTanjim/stremthru/commit/c2791155923c413136bfcdb2e6527f6920f95355))

## [0.98.3](https://github.com/MunifTanjim/stremthru/compare/0.98.2...0.98.3) (2026-03-07)


### Bug Fixes

* **torrent_stream:** fix query for updating idx and size ([a50bfe1](https://github.com/MunifTanjim/stremthru/commit/a50bfe11e7bf6b1747b71af6d5584fb3818e3842))
* **usenet:** detect missing password for rar archive ([768bf42](https://github.com/MunifTanjim/stremthru/commit/768bf42e8c3822fc77e044c03050335010949136))

## [0.98.2](https://github.com/MunifTanjim/stremthru/compare/0.98.1...0.98.2) (2026-03-05)


### Bug Fixes

* **cache:** ignore empty key ([a34975a](https://github.com/MunifTanjim/stremthru/commit/a34975a18e2130466898056dd7fdf70b3dd3d816))
* **torrent_info:** fix torrent file cache on public instance ([a607f35](https://github.com/MunifTanjim/stremthru/commit/a607f35ba4722965994aaf8c9eda153654594899))

## [0.98.1](https://github.com/MunifTanjim/stremthru/compare/0.98.0...0.98.1) (2026-03-05)


### Bug Fixes

* **store/stremthru:** normalize file name for newz ([b377dca](https://github.com/MunifTanjim/stremthru/commit/b377dca20a4ddc153e94f0178945da92a773bddd))
* **stremio:** prioritize file size for sort ([1c9c91a](https://github.com/MunifTanjim/stremthru/commit/1c9c91a372c3a17b16d624d1cb99c371ddc86121))
* **usenet:** do not retry on context canceled error ([2ff7e41](https://github.com/MunifTanjim/stremthru/commit/2ff7e41017a704aa4557aba6a71d86687f913029))


### Performance Improvements

* add read cache - magnet_cache, torrent_stream ([39d17ee](https://github.com/MunifTanjim/stremthru/commit/39d17ee5876b65eda77def9e7457f7a6d833d985))
* **magnet_cache:** reduce database write ([8a9c5c4](https://github.com/MunifTanjim/stremthru/commit/8a9c5c4ba74ed630d37ee176708051347b0d94ec))
* **torrent_info:** reduce database write ([e99f34d](https://github.com/MunifTanjim/stremthru/commit/e99f34dddd19690f86be47be5a4660985ff13d54))
* **torrent_stream:** reduce database write ([fac708f](https://github.com/MunifTanjim/stremthru/commit/fac708facd49839a553f11f7c61f261ed26bc0f5))

## [0.98.0](https://github.com/MunifTanjim/stremthru/compare/0.97.1...0.98.0) (2026-03-02)


### Features

* **cache:** increase disk backed persist interval ([6a9ea79](https://github.com/MunifTanjim/stremthru/commit/6a9ea7948b58af7c8a605d3733ed7b4149a98d05))
* **db:** support replica for postgresql ([b9cb2e6](https://github.com/MunifTanjim/stremthru/commit/b9cb2e6aea1bf8f8da39613eafa9d4eedb089372))
* **torrent_stream:** add support for media info ([aba3ae9](https://github.com/MunifTanjim/stremthru/commit/aba3ae9e1e671e7f2d825b3cc492f58aa665fc14))
* **usenet:** improve inspection for rar archives ([962d9a8](https://github.com/MunifTanjim/stremthru/commit/962d9a81ee9c81409cdb40c62223ada27ed13941))
* **usenet:** improve nzb name detection ([36bd156](https://github.com/MunifTanjim/stremthru/commit/36bd1569f4665d48b8953b64c1faab92236dd87b))
* **usenet:** improve nzb subject parsing ([606281b](https://github.com/MunifTanjim/stremthru/commit/606281be2ea70bb1510cd36d79065260752b517a))


### Bug Fixes

* add graceful shutdown ([3284a22](https://github.com/MunifTanjim/stremthru/commit/3284a2299daaa2649e4b169fdf653c4fffc8fba8))
* **cache:** cleanup ticker for disk backed cache ([9dcdb7d](https://github.com/MunifTanjim/stremthru/commit/9dcdb7dd297dad8411eadaf9b1f6c0f17c29e8b3))
* **nntp:** do not mark offline for context canceled error ([2734c5d](https://github.com/MunifTanjim/stremthru/commit/2734c5d50228a1e8b869ec048ba83ca638a83e30))
* **posthog:** check nil client on close ([87fb845](https://github.com/MunifTanjim/stremthru/commit/87fb84527d857e0556eb6f6fd957201812d45015))
* **usenet:** normalize rar part number zero padding ([ea1f825](https://github.com/MunifTanjim/stremthru/commit/ea1f825c2a9d1f77ba754f92841bfbb9023879ad))
* **usenet:** surface archive streamable check error ([7083bed](https://github.com/MunifTanjim/stremthru/commit/7083bed5306958863991831a333a0d01a827fb7a))

## [0.97.1](https://github.com/MunifTanjim/stremthru/compare/0.97.0...0.97.1) (2026-02-26)


### Bug Fixes

* **stremio/newz:** exclude non-newz stores from streams ([c5f2f0b](https://github.com/MunifTanjim/stremthru/commit/c5f2f0b9de264c57e793bc25586db12d0d953be2))
* **usenet:** fix queries for postgresql ([c7b13e5](https://github.com/MunifTanjim/stremthru/commit/c7b13e5922aa8638d5daf58689832b38227470cd))

## [0.97.0](https://github.com/MunifTanjim/stremthru/compare/0.96.9...0.97.0) (2026-02-25)


### Features

* add link to dash on site ([9c90c3a](https://github.com/MunifTanjim/stremthru/commit/9c90c3a38ddc756d0061a3e2af0d72604ba78919))
* **cache:** add persistent and disk backed cache ([b1aa0e8](https://github.com/MunifTanjim/stremthru/commit/b1aa0e8f89aae54295d65e76584f1b048561adc7))
* **config:** add STREMTHRU_AUTH config ([e102bc6](https://github.com/MunifTanjim/stremthru/commit/e102bc6cc2ac1e85cc126604b3f147e5a1a2539d))
* **config:** add STREMTHRU_LISTEN_ADDR env var ([cfb4b60](https://github.com/MunifTanjim/stremthru/commit/cfb4b6072ae9315302bb38e725122478631cdb39))
* **config:** print newz config at startup ([8dea2b8](https://github.com/MunifTanjim/stremthru/commit/8dea2b8e30e5c4e29a065ae1e0167be647c367cd))
* **config:** refactor auth config ([f2efdd5](https://github.com/MunifTanjim/stremthru/commit/f2efdd59ffb4fc2e8eeb8a9c805f08889fb33679))
* **dash/usenet:** add nzb page ([1e20901](https://github.com/MunifTanjim/stremthru/commit/1e209019240f260575914294bf549f924df9271a))
* **job:** add job queue ([956b71f](https://github.com/MunifTanjim/stremthru/commit/956b71fe40b1ae14a26f87941c20fff51332d6e5))
* **newznab:** add api endpoint ([0396ef3](https://github.com/MunifTanjim/stremthru/commit/0396ef3b9f2742041f70b3c62e9b3581b2ee6fd5))
* **newznab:** add client ([e0bca72](https://github.com/MunifTanjim/stremthru/commit/e0bca7271786c35d31224f58c9da693c8f51e97c))
* **newznab:** add config for request header ([6835ceb](https://github.com/MunifTanjim/stremthru/commit/6835cebcc5666d1a4eabc32956699e3106456ce5))
* **newznab:** add node for indexer ([807de1e](https://github.com/MunifTanjim/stremthru/commit/807de1e356f966a6dae788f05986060ee6cc557e))
* **newznab:** improve client request error handling ([76bea5c](https://github.com/MunifTanjim/stremthru/commit/76bea5c2db36b80338180a3fd54cd63f8b5ef6e6))
* **nntp:** add client ([9799d6d](https://github.com/MunifTanjim/stremthru/commit/9799d6df4969e1700789b7b13f69556e51065f56))
* **proxy:** add dash page to proxify link ([424e516](https://github.com/MunifTanjim/stremthru/commit/424e516d9a15d47127558c38c5ce9f49fdd9f0d4))
* **store/torbox:** implement NewzStore ([d01d37d](https://github.com/MunifTanjim/stremthru/commit/d01d37db2b4d3ed6719ca8f2c9a1ec643486ed69))
* **store:** add endpoints for newz store ([86b8171](https://github.com/MunifTanjim/stremthru/commit/86b81712360f4f476439db3f32ae2180689224bc))
* **store:** add endpoints for torz store ([e4798de](https://github.com/MunifTanjim/stremthru/commit/e4798de3564c347ecf4a74b782757131463dd81f))
* **store:** allow HEAD request for newz stream ([1f083e6](https://github.com/MunifTanjim/stremthru/commit/1f083e6e2eba8d87850e602f3ad7af09866db0ee))
* **stremio/list:** support mdblist external list ([9f84978](https://github.com/MunifTanjim/stremthru/commit/9f84978c6b99aa81df4170c7ea1536979ce270a3))
* **stremio/newz:** add initial implementation ([922ac42](https://github.com/MunifTanjim/stremthru/commit/922ac42ada8062743bd27ce7915f8c5df6734965))
* **stremio/newz:** include age in default template ([b437192](https://github.com/MunifTanjim/stremthru/commit/b437192015295c08c3b02d85867424113966fc6d))
* **stremio/newz:** make available on public instance ([23f8ce1](https://github.com/MunifTanjim/stremthru/commit/23f8ce169aaf4c69910373936f297436883b5b48))
* **stremio/newz:** make playback wait time configurable ([4400fbf](https://github.com/MunifTanjim/stremthru/commit/4400fbf830de2d0e4e8d07b739900dfb9f7ad139))
* **stremio/newz:** support saved userdata ([c4ddeba](https://github.com/MunifTanjim/stremthru/commit/c4ddebabdf1dbfdd3787030fbf907daf2a970fd4))
* **stremio/newz:** support stremthru as indexer ([38c8ab8](https://github.com/MunifTanjim/stremthru/commit/38c8ab8c703d74f604e6c111f1be0b5f7c485e19))
* **stremio/newz:** support torbox as indexer ([8e5d8dc](https://github.com/MunifTanjim/stremthru/commit/8e5d8dc4527f98590e1728579c65cfcf27e05651))
* **stremio/newz:** use stremthru store for usenet streaming ([44b1619](https://github.com/MunifTanjim/stremthru/commit/44b1619e6a332f5f154c70ce56cab68f258f22b0))
* **stremio/store:** add stremthru usenet support ([137a9ea](https://github.com/MunifTanjim/stremthru/commit/137a9eae43ae6f8c40e1623dd3c419a0f2afe0d6))
* **stremio/store:** support saved userdata ([9e5801a](https://github.com/MunifTanjim/stremthru/commit/9e5801a43bbc9d30f5e27ac55329f9b5c669d4a4))
* **stremio/torz:** support saved userdata ([e9b5496](https://github.com/MunifTanjim/stremthru/commit/e9b54961505ebd678d15516c31e5eb06f2ac08bd))
* **stremio:** include newz in addon catalog ([8a88f55](https://github.com/MunifTanjim/stremthru/commit/8a88f550a40d7c1cc69fb6338238a082a4b0e65d))
* **stremio:** introduce locked mode ([163b83e](https://github.com/MunifTanjim/stremthru/commit/163b83e945e2dba503bdffd50f3cba4f9215a53f))
* **torz:** add cache for torrent file ([4906c22](https://github.com/MunifTanjim/stremthru/commit/4906c225bf2d6572f9fb9d6f296b73850af473e7))
* **torznab/indexer:** support toggling indexer ([e9ffebf](https://github.com/MunifTanjim/stremthru/commit/e9ffebf0cc3053248d487bf2282c5fd26b831959))
* **torznab/indexer:** update db primary key ([633afff](https://github.com/MunifTanjim/stremthru/commit/633afff4366b6de42ee97ec30aac722ba82b052d))
* **usenet:** add date and status for nzb info ([a29fe9b](https://github.com/MunifTanjim/stremthru/commit/a29fe9b91ab72b471906f5f4f9762a4c309c2ac5))
* **usenet:** add nzb management ([d16eb3f](https://github.com/MunifTanjim/stremthru/commit/d16eb3fb4c0ecc2bdce25eeb61d8b6c8e88daf70))
* **usenet:** add nzb parser ([e38e82c](https://github.com/MunifTanjim/stremthru/commit/e38e82cddb0adb5b8ba7efd19378650625094edd))
* **usenet:** add nzb queue ([7ff577e](https://github.com/MunifTanjim/stremthru/commit/7ff577e7789f662a1899d2c80815c09627a9e84e))
* **usenet:** add pool and stream ([d637276](https://github.com/MunifTanjim/stremthru/commit/d63727612a783453e8e8ff1aa08423cef209ed14))
* **usenet:** add sabnzbd compatible endpoint ([32072af](https://github.com/MunifTanjim/stremthru/commit/32072afe19d9ccbf93bfd1b866f23d4fdfb30b11))
* **usenet:** capture exact error in nzb inspect ([3c660e6](https://github.com/MunifTanjim/stremthru/commit/3c660e60b5da7b89405da75416ad65d5f7037d69))
* **usenet:** improve inspection and error detection ([13e4e38](https://github.com/MunifTanjim/stremthru/commit/13e4e38b935f4d80451c71dc56f206f074f47c30))
* **usenet:** rearrange dashboard pages ([74bfdc8](https://github.com/MunifTanjim/stremthru/commit/74bfdc89fc6ca14ea82f80e8eb22fc61b0746f59))
* **usenet:** show connection pool state in dash ([7bd1d0c](https://github.com/MunifTanjim/stremthru/commit/7bd1d0c3d33571df04e5cc4c6cc197ff54a038af))
* **usenet:** show newz config in dashboard ([66938cf](https://github.com/MunifTanjim/stremthru/commit/66938cfa0d0a589dfea653cb50628f71519375ae))
* **usenet:** support toggling newznab indexer ([47bd211](https://github.com/MunifTanjim/stremthru/commit/47bd211639726ee77faffc57ee9d1bad3d102ddd))
* **usenet:** support toggling usenet server ([f56347b](https://github.com/MunifTanjim/stremthru/commit/f56347bb3ada76b25c7f805f8f554941b192a747))
* **vault:** add newznab indexer ([7a32ba0](https://github.com/MunifTanjim/stremthru/commit/7a32ba0eaaec2b94fd23141ea83960ade3f1e924))
* **vault:** add usenet server ([f429849](https://github.com/MunifTanjim/stremthru/commit/f42984974dcf886e77ed921af5d75d9f35c78c93))


### Bug Fixes

* **anidb:** prevent infinite loop in map torrent worker ([9fb8649](https://github.com/MunifTanjim/stremthru/commit/9fb8649261f5920d2b14a7cac05973956ed75243))
* **cache:** fix size detection for disk backed cache ([661a290](https://github.com/MunifTanjim/stremthru/commit/661a290e4f5c828c3041b9e964c2fd7f3a32cffb))
* **config:** revert default value for listen_addr ([b1c7233](https://github.com/MunifTanjim/stremthru/commit/b1c72332694c82e92ac7ee476aa366eac4d14daf))
* **newznab:** fix nzbhydra2 integration ([f896221](https://github.com/MunifTanjim/stremthru/commit/f89622179ab9e3691598109b5a9a18a5696d4539))
* **nntp:** do not try to re-use stale connection ([e8a7e23](https://github.com/MunifTanjim/stremthru/commit/e8a7e23832e78286b86735dc0c6ca4f6137cb276))
* **nntp:** fix acquire healthcheck error handling ([fb6892c](https://github.com/MunifTanjim/stremthru/commit/fb6892c03ced03c8770a90d7c9ecca451d52a91b))
* **server:** handle legacy error in response ([4a781ee](https://github.com/MunifTanjim/stremthru/commit/4a781eee7fff54fc2c4bd311a22c07d59d039f7c))
* **store/stremthru:** fix status calculation for newz ([a4a0e71](https://github.com/MunifTanjim/stremthru/commit/a4a0e715bc8cc0b6b3dad63b8d8349fbce46c2c1))
* **store/stremthru:** fix status for non-streamable newz ([e6d1b9d](https://github.com/MunifTanjim/stremthru/commit/e6d1b9d8de137076c12a98bd722b74ff335c0fac))
* **stremio/newz:** format age properly ([e985291](https://github.com/MunifTanjim/stremthru/commit/e98529135a0a2ac94d90694aa678be6af2552621))
* **stremio/store:** add some missing fields for formatter ([b592b5d](https://github.com/MunifTanjim/stremthru/commit/b592b5d7f573c676e1cc0ed737577cbdd352cef3))
* **stremio/store:** ignore sample file in stream list ([3b85672](https://github.com/MunifTanjim/stremthru/commit/3b856723acb47cb89d4a9da3eca69182958dafe3))
* **stremio/store:** send empty streams response if missing meta ([3b5ccd8](https://github.com/MunifTanjim/stremthru/commit/3b5ccd8792f27e9f34ef28567baf32faf1cca101))
* **stremio/transformer:** update extractor for comet ([6a1a602](https://github.com/MunifTanjim/stremthru/commit/6a1a6027f8bbaa1121a8525bfba602b67ea6531a))
* **stremio:** fix quality rank for filtering ([6418804](https://github.com/MunifTanjim/stremthru/commit/64188046baba8284518ebdf1b4a56e8d0aa57528))
* **stremio:** try to always add filename to proxied links ([b11c1d3](https://github.com/MunifTanjim/stremthru/commit/b11c1d3f732669a6351c149adbdb64208d358279))
* **torrent_info:** upgrade go-ptt ([8f52ca4](https://github.com/MunifTanjim/stremthru/commit/8f52ca435de09bf4cfec376448ff1c9faae3f48c))
* **torrent_stream:** skip insert query for zero items ([6490f67](https://github.com/MunifTanjim/stremthru/commit/6490f67326be910fdbeddc6ecf30a619f38f69ec))
* **usenet:** correctly pick streamable largest file ([e413c67](https://github.com/MunifTanjim/stremthru/commit/e413c673357a8d90a5a99bfa1bc496f4f4a71783))
* **usenet:** fix max nzb size check for missing content-length ([6aea330](https://github.com/MunifTanjim/stremthru/commit/6aea3303efcf3a4482868c6d80dd23a5e65f7f7d))
* **usenet:** fix playback from unnamed rar volumes ([0762130](https://github.com/MunifTanjim/stremthru/commit/076213091b6f8c9c621621f953be139b0a91648e))
* **usenet:** improve pool error handling and logs ([01a66f6](https://github.com/MunifTanjim/stremthru/commit/01a66f636c11e46fa2a5b7f7172021c1e9d9ee67))
* **usenet:** make apikey optional for indexers ([1bdd75b](https://github.com/MunifTanjim/stremthru/commit/1bdd75b7f539a958e9f3684b2e1b6d3b9e0f1f41))
* **usenet:** properly sanitize content path ([b86683c](https://github.com/MunifTanjim/stremthru/commit/b86683c8760136b17a14e1807f27c42f68f9faaa))
* **util:** fix typo in json dataset file delete ([67f74db](https://github.com/MunifTanjim/stremthru/commit/67f74db996e98e939dc8fdf48324ec70df2ff00e))
* **util:** reject empty user/pass in basic auth ([5653ec5](https://github.com/MunifTanjim/stremthru/commit/5653ec5af7d526252cfe537d8d6fbe5dbf41d810))


### Performance Improvements

* **db:** tweak sqlite pragma ([57183ac](https://github.com/MunifTanjim/stremthru/commit/57183acfade5419e161eac6155a4cbc7790a9e30))
* **magnet_cache:** reduce database write ([7553e0a](https://github.com/MunifTanjim/stremthru/commit/7553e0a3bf38034bf0739613b33d5dde7057d28f))
* **torrent_info:** reduce database write ([2013457](https://github.com/MunifTanjim/stremthru/commit/2013457474feb1572c71d92c615c3e9f465fcfc6))
* **usenet/pool:** improve connection picker for fetching segment ([b778e84](https://github.com/MunifTanjim/stremthru/commit/b778e843e27b942177226fdba7bd1dbe333495e0))
* **usenet:** speed up nzb inspection ([d1f57e5](https://github.com/MunifTanjim/stremthru/commit/d1f57e5512561e619ccefb22ad9723b60793ab6d))

## [0.96.9](https://github.com/MunifTanjim/stremthru/compare/0.96.8...0.96.9) (2026-02-14)


### Bug Fixes

* **store/torbox:** use POST for checkcached ([67a6729](https://github.com/MunifTanjim/stremthru/commit/67a6729888028094f222fd51967e9b0b9d842d60))

## [0.96.8](https://github.com/MunifTanjim/stremthru/compare/0.96.7...0.96.8) (2026-02-13)


### Bug Fixes

* **animeapi:** process newly added column in dataset ([476bd7a](https://github.com/MunifTanjim/stremthru/commit/476bd7ad4d01a60337c056c92b40601d5dd50b65))
* **store/torbox:** sleep 1s after each 500 hash check ([addcf53](https://github.com/MunifTanjim/stremthru/commit/addcf5358e4cf99e9fe73d674306424fe74ec64c))
* **util:** auto delete corrupted json dataset file ([b2ea49d](https://github.com/MunifTanjim/stremthru/commit/b2ea49d5d74af451e88a8ef0183a1361cf79f33c))

## [0.96.7](https://github.com/MunifTanjim/stremthru/compare/0.96.6...0.96.7) (2026-02-08)


### Bug Fixes

* **db:** allow setting min/max connections ([73f5ac0](https://github.com/MunifTanjim/stremthru/commit/73f5ac0a2e7351d261f4cca627f3f2ff07c45d97))

## [0.96.6](https://github.com/MunifTanjim/stremthru/compare/0.96.5...0.96.6) (2026-02-02)


### Bug Fixes

* **stremio/list:** add fallback for letterboxd user id detection ([0262d77](https://github.com/MunifTanjim/stremthru/commit/0262d77bed2517420cc4e087920c8219831da4e4))

## [0.96.5](https://github.com/MunifTanjim/stremthru/compare/0.96.4...0.96.5) (2026-01-28)


### Bug Fixes

* **stremio/list:** reduce head call to letterboxd ([c17cfa7](https://github.com/MunifTanjim/stremthru/commit/c17cfa7c48b4f899904ca1c1e4b01c3722f8ad70))

## [0.96.4](https://github.com/MunifTanjim/stremthru/compare/0.96.3...0.96.4) (2026-01-28)


### Bug Fixes

* **posthog:** add hostname in log prop allowlist ([6f62f66](https://github.com/MunifTanjim/stremthru/commit/6f62f66337848ff57ad2371d0ed94d8c9f3d1ad5))
* **store/premiumize:** handle web server down error ([708f4ff](https://github.com/MunifTanjim/stremthru/commit/708f4ff8305a7d57e8318aa76e4daf3337dd1a4c))
* **stremio/torz:** add store.name in error ([24fa263](https://github.com/MunifTanjim/stremthru/commit/24fa2639b72a8ef5c5bd141252fd6e8769e133b1))
* **stremio/wrap:** add store.name in error ([433d51f](https://github.com/MunifTanjim/stremthru/commit/433d51fd8781f700b0b21f06f7f949d56f53fca2))

## [0.96.3](https://github.com/MunifTanjim/stremthru/compare/0.96.2...0.96.3) (2026-01-21)


### Bug Fixes

* **dash/sync:** hide dummy buttons ([6ec79a4](https://github.com/MunifTanjim/stremthru/commit/6ec79a4576d1ff73c34bfe59853545c28ae5deb3))
* **dash/vault:** show refresh button for invalid trakt account ([ea71cee](https://github.com/MunifTanjim/stremthru/commit/ea71ceecc1b8dfac08ea55839e80b3594e6ed000))
* **stremio/torz:** fix logger assignment ([89114f1](https://github.com/MunifTanjim/stremthru/commit/89114f1c7168e138920b1f65edbf782e5b8f4d42))
* **torznab:** queue indexer sync in torznab endpoint ([6a2fab5](https://github.com/MunifTanjim/stremthru/commit/6a2fab50cb8f1510f597698a1359dbd28225aabb))
* **torznab:** unmarshal CapsSearchingItemSupportedParams properly ([3807c4b](https://github.com/MunifTanjim/stremthru/commit/3807c4b82f654163719c5fa4d65e6ddf847b0433))

## [0.96.2](https://github.com/MunifTanjim/stremthru/compare/0.96.1...0.96.2) (2026-01-10)


### Bug Fixes

* **torznab/indexer:** fix queue query for postgres ([1fcc71c](https://github.com/MunifTanjim/stremthru/commit/1fcc71c17abab4c06e432b75b82b4b053e05bf87))
* **worker:** invalidate cache after purging temporary files ([76c4067](https://github.com/MunifTanjim/stremthru/commit/76c4067a4fe6c5a860ac5be314ec0b4ae304524c))

## [0.96.1](https://github.com/MunifTanjim/stremthru/compare/0.96.0...0.96.1) (2026-01-09)


### Bug Fixes

* **torznab:** fix rate limiter key for re-used rl config ([61e8221](https://github.com/MunifTanjim/stremthru/commit/61e82219eb63bcd6096355470daaf32b593a6edd))

## [0.96.0](https://github.com/MunifTanjim/stremthru/compare/0.95.4...0.96.0) (2026-01-09)


### Features

* **animetosho:** add button for purging temporary files ([0245560](https://github.com/MunifTanjim/stremthru/commit/024556053e994c4aecbad76e568e5662d3258359))
* **ratelimit:** introduce rate limit config ([ea4020a](https://github.com/MunifTanjim/stremthru/commit/ea4020a94e8254dc535d0371c1dabc1629164482))
* **torznab:** add support for configurable rate limit ([c3e5309](https://github.com/MunifTanjim/stremthru/commit/c3e53094b9e2dbb53b7e10d800f9255282262876))
* **torznab:** support json output format ([b0f7e29](https://github.com/MunifTanjim/stremthru/commit/b0f7e29dfc3fb2335417975e29cef7a3d826cd50))
* **torznab:** surface indexer sync status and queries ([021d99d](https://github.com/MunifTanjim/stremthru/commit/021d99d9805ec5fee95211e792d6b9d025ad6159))


### Bug Fixes

* **anidb:** update download headers for dataset ([19490f4](https://github.com/MunifTanjim/stremthru/commit/19490f459153a07df95bdd6a5ba0c12a11c60d2b))
* **animelists:** ignore tmdb data ([c08c1f9](https://github.com/MunifTanjim/stremthru/commit/c08c1f912fb6f806666d7da6b0b2c05f9688c9d1))
* **animetosho:** update columns for dataset ([3632ce1](https://github.com/MunifTanjim/stremthru/commit/3632ce1c9d6db80d2fd5237102d688ebe6496498))
* **stremio/sidekick:** handle missing addon flags ([9fb4a09](https://github.com/MunifTanjim/stremthru/commit/9fb4a09eed1d02f9e499197075c387af9cfb92a7))
* **stremio/wrap:** run extractor regardless of template presence ([e72c15d](https://github.com/MunifTanjim/stremthru/commit/e72c15dbbcda148c7834bb08c0c71b1675b9136f))

## [0.95.4](https://github.com/MunifTanjim/stremthru/compare/0.95.3...0.95.4) (2026-01-02)


### Bug Fixes

* **stremio/transformer:** update extractor for comet ([806e17a](https://github.com/MunifTanjim/stremthru/commit/806e17a79356bb6104030fb9d53f88081b7abd5f))
* **stremio/transformer:** update extractor for mediafusion ([7235d39](https://github.com/MunifTanjim/stremthru/commit/7235d393f3d3afc76d7bc710b8a06dfdb010d3ab))

## [0.95.3](https://github.com/MunifTanjim/stremthru/compare/0.95.2...0.95.3) (2025-12-29)


### Bug Fixes

* **core:** deprioritize x-forwarded-for for ip detection ([c264334](https://github.com/MunifTanjim/stremthru/commit/c264334b8447ffbf74514031fc6b30fb468d8545))
* **health:** include client ip for health debugging ([4c611c6](https://github.com/MunifTanjim/stremthru/commit/4c611c629880f8b9a1d87e989e5bfc3a4e18bc13))
* **health:** include request ip headers for health debugging ([65b55a3](https://github.com/MunifTanjim/stremthru/commit/65b55a3179239c178f6eea81a11a3fe439cec388))
* **letterboxd:** handle negative StaleIn duration for list ([aeb3ae2](https://github.com/MunifTanjim/stremthru/commit/aeb3ae2e64d17e60cb769848263169d232e086e8))

## [0.95.2](https://github.com/MunifTanjim/stremthru/compare/0.95.1...0.95.2) (2025-12-27)


### Bug Fixes

* **stremio/torz:** fix title list for anime ([b928121](https://github.com/MunifTanjim/stremthru/commit/b928121429310b27138b5ddb8017826f95be3cff))
* **stremio/transformer:** expose .Raw for filter ([5c0eada](https://github.com/MunifTanjim/stremthru/commit/5c0eadab29592c78ecc9bb8328cc3295ba04868f))
* **stremio/transformer:** improve fallback extractor ([83bb550](https://github.com/MunifTanjim/stremthru/commit/83bb55057114a4416e61bcf0b9f9be754138ef8e))
* **sync/stremio-trakt:** do not ignore removed items ([9f6d36e](https://github.com/MunifTanjim/stremthru/commit/9f6d36eba51ca750cb0816cd0047df970de8a771))
* **torznab/indexer:** grab private torrent files in worker ([f77d481](https://github.com/MunifTanjim/stremthru/commit/f77d4812e641be02bc9405f6d260a3a0690e175d))
* **torznab/indexer:** support anime in worker ([3858a1f](https://github.com/MunifTanjim/stremthru/commit/3858a1f13bcc6e8425b26fea9fa7fc54489d5e11))

## [0.95.1](https://github.com/MunifTanjim/stremthru/compare/0.95.0...0.95.1) (2025-12-27)


### Bug Fixes

* **stremio/disabled:** correctly handle manifest url with query params ([a3e69f6](https://github.com/MunifTanjim/stremthru/commit/a3e69f6b263f418f90cff9cb9129220d528fd554))
* **stremio/transformer:** fix comparison for file.size ([4835c6b](https://github.com/MunifTanjim/stremthru/commit/4835c6bec0e7752f5f7c5c5c1659271d49c440bf))
* **stremio/transformer:** fix comparison for resolution/quality/size ([08fe39b](https://github.com/MunifTanjim/stremthru/commit/08fe39b3aeead3bb6fbe3b32aba7ac682bebae2d))

## [0.95.0](https://github.com/MunifTanjim/stremthru/compare/0.94.9...0.95.0) (2025-12-24)


### Features

* **stremio/list:** support top posters as poster provider ([ca0f1af](https://github.com/MunifTanjim/stremthru/commit/ca0f1af2a4f30b528a639508d047930b66ea2ced))
* **stremio/torz:** add experimental filter support ([d0a2f5d](https://github.com/MunifTanjim/stremthru/commit/d0a2f5d775fd4a68af1960e4756b89e3b723297f))
* **stremio/torz:** add sort support ([7fa9271](https://github.com/MunifTanjim/stremthru/commit/7fa927114420c4d03288997e33ac5a2da3c5eb65))
* **stremio/wrap:** add experimental filter support ([355c1d0](https://github.com/MunifTanjim/stremthru/commit/355c1d0767c883f077d149620065ba36c660648c))
* **stremio/wrap:** support top posters as poster provider ([a02d2e8](https://github.com/MunifTanjim/stremthru/commit/a02d2e8a7a25303222af0d631c3663e0faa2643c))
* **torznab/jackett:** support new encoded URL format ([74c9fd3](https://github.com/MunifTanjim/stremthru/commit/74c9fd3e34aaeeaf2719386dbf46ff566c53dbdf))
* **torznab:** add background indexer syncer ([32aa409](https://github.com/MunifTanjim/stremthru/commit/32aa409e235bd7283cd615ea15ffb32f69ebf7a4))
* **torznab:** support manual queueing for background indexer sync ([8305390](https://github.com/MunifTanjim/stremthru/commit/8305390d597ea828a38538e73ac74f37e8357414))
* **vault:** add torznab indexer ([b3f3157](https://github.com/MunifTanjim/stremthru/commit/b3f31572d02d7009bf9cafdf7bf680e0903ba2c1))

## [0.94.9](https://github.com/MunifTanjim/stremthru/compare/0.94.8...0.94.9) (2025-12-19)


### Bug Fixes

* **stremio/torz:** add missing parsed result ([e01824c](https://github.com/MunifTanjim/stremthru/commit/e01824c7dd34cde95254044d3993393ac597a121))

## [0.94.8](https://github.com/MunifTanjim/stremthru/compare/0.94.7...0.94.8) (2025-12-19)


### Bug Fixes

* **letterboxd:** fix incorrect rank calculation ([ee24b72](https://github.com/MunifTanjim/stremthru/commit/ee24b7249ddc9ccc90a87e8a327f9f900be69d9f))

## [0.94.7](https://github.com/MunifTanjim/stremthru/compare/0.94.6...0.94.7) (2025-12-19)


### Bug Fixes

* **sync/stremio-trakt:** do not mix up time offset for stremio ([7d090c0](https://github.com/MunifTanjim/stremthru/commit/7d090c022d04aa097753a92f52efeb0656018f0a))

## [0.94.6](https://github.com/MunifTanjim/stremthru/compare/0.94.5...0.94.6) (2025-12-19)


### Bug Fixes

* **logger:** include timezone data in compiled binary ([57afc17](https://github.com/MunifTanjim/stremthru/commit/57afc17b870880cce7ed1f4faa48e0a8722a6db7))
* **stremio/watched_bitfield:** fix index out of range error ([a663d12](https://github.com/MunifTanjim/stremthru/commit/a663d12d92a440abc6f9686dc302b67fb0affb35))
* **sync/stremio-trakt:** set correct next unwatched video for stremio ([112d2c6](https://github.com/MunifTanjim/stremthru/commit/112d2c6c89e5f791af2c27cb957a339780d6aa4a))

## [0.94.5](https://github.com/MunifTanjim/stremthru/compare/0.94.4...0.94.5) (2025-12-17)


### Bug Fixes

* **trakt:** fix types for user settings ([30970d0](https://github.com/MunifTanjim/stremthru/commit/30970d0787efce47ee9625291790a487827a0d1b))

## [0.94.4](https://github.com/MunifTanjim/stremthru/compare/0.94.3...0.94.4) (2025-12-17)


### Bug Fixes

* **stremio/list:** fix sorting for trakt progress list ([9f9c124](https://github.com/MunifTanjim/stremthru/commit/9f9c124e7f3b9be5afc246b64d09ca9e8a9ccd4a))
* **sync/stremio-trakt:** include trakt scrobble and checkin ([0e81a80](https://github.com/MunifTanjim/stremthru/commit/0e81a803e734bfcf5ef95349564e36a52d72f9dc))

## [0.94.3](https://github.com/MunifTanjim/stremthru/compare/0.94.2...0.94.3) (2025-12-15)


### Bug Fixes

* **stremio/api:** add .metasDetailed for catalog response ([5bc3ca3](https://github.com/MunifTanjim/stremthru/commit/5bc3ca3e55fa4708cf79dadf0f6ed191301235c8))
* **stremio/api:** handle video ids list for .metasDetailed[].videos ([febeb8c](https://github.com/MunifTanjim/stremthru/commit/febeb8ca21667083f883f582c5b86d8d0aa67f12))
* **stremio/wrap:** fix multi addons with calendar-videos catalog ([87e8049](https://github.com/MunifTanjim/stremthru/commit/87e80498e88bd8db7b5267d46e6935fceda4f0a8))
* **stremio/wrap:** fix multi addons with last-videos catalog ([bdbc2f0](https://github.com/MunifTanjim/stremthru/commit/bdbc2f09b22a26df7ab4c43b173396e1ed54d7d0))
* **stremio/wrap:** preserve .behaviorHints.newEpisodeNotifications in manifest ([0d48716](https://github.com/MunifTanjim/stremthru/commit/0d48716d884a471d03144db91e0a83f3a5cc2799))

## [0.94.2](https://github.com/MunifTanjim/stremthru/compare/0.94.1...0.94.2) (2025-12-14)


### Bug Fixes

* **imdb_title:** fix catagorization for movie/show ([dec8597](https://github.com/MunifTanjim/stremthru/commit/dec85974a70e8ccb4444abbdc73207c6212591de))
* **stremio/api:** make library item timestamp fault tolerant ([fbe1933](https://github.com/MunifTanjim/stremthru/commit/fbe19333e16d1688bd0bae93b837e40f31087b6d))

## [0.94.1](https://github.com/MunifTanjim/stremthru/compare/0.94.0...0.94.1) (2025-12-13)


### Bug Fixes

* **stremio/torz:** include non-lazy pulled hashes immediately ([d4fef6c](https://github.com/MunifTanjim/stremthru/commit/d4fef6c4db648d0d33921bf8bc2f7c6ec696200b))
* **sync/stremio-trakt:** fix checking already watched episode in trakt ([8848d91](https://github.com/MunifTanjim/stremthru/commit/8848d91d65901ee5350afc48bca10b898389af94))

## [0.94.0](https://github.com/MunifTanjim/stremthru/compare/0.93.0...0.94.0) (2025-12-12)


### Features

* **imdb_title:** add GetIdMapsByIMDBId ([d0f1a6c](https://github.com/MunifTanjim/stremthru/commit/d0f1a6cd4ab37e14ca1f001f0c0cc1428f4386af))
* **meta/id-map:** add support for trakt ids ([110e894](https://github.com/MunifTanjim/stremthru/commit/110e8945439e22c2f408e487209f53e5ebf7ed3a))
* **stremio/watched_bitfield:** add GetFirstUnwatchedVideoId method ([f417f7f](https://github.com/MunifTanjim/stremthru/commit/f417f7f250acc4bb6d81ffc27e30dbfb8f681a1e))
* **sync/stremio-stremio:** add watched history sync ([c7c8014](https://github.com/MunifTanjim/stremthru/commit/c7c8014e6bcffd6a9120c4ebfcdbe6dd592567bc))
* **sync/stremio-trakt:** add watched history sync ([a6aef89](https://github.com/MunifTanjim/stremthru/commit/a6aef89dc9d398e5893569271713df45c3db17bc))


### Bug Fixes

* **config:** make url for forced proxy overridable ([89a12e8](https://github.com/MunifTanjim/stremthru/commit/89a12e8124e481d7171a3e0de993e705b86c5ab5))
* **mdblist:** adjust watchlist params for new ordering ([34384ec](https://github.com/MunifTanjim/stremthru/commit/34384ec3c19aae40eec8060089036c2c56a77333))
* **meta/id-map:** query correct title type for tvdb ([fe26e7e](https://github.com/MunifTanjim/stremthru/commit/fe26e7e1df956d1e850f7d4eb6a4f9cc95d5c487))
* **torrent_info:** ignore parsed size if already present ([db443f1](https://github.com/MunifTanjim/stremthru/commit/db443f15f3e79415daa56dcf4274d2eeb2a8db6c))

## [0.93.0](https://github.com/MunifTanjim/stremthru/compare/0.92.11...0.93.0) (2025-12-08)


### Features

* **dash/lists:** add separate section ([5a34157](https://github.com/MunifTanjim/stremthru/commit/5a34157c9ae30a36f2f9a14feeee911902366bf7))
* **dash/stats:** add stats for imdb titles ([eeb1f38](https://github.com/MunifTanjim/stremthru/commit/eeb1f38d1423b0e9da53de6ec1e5f0a8395d3a39))
* **dash/torrents:** add separate section ([bc180d7](https://github.com/MunifTanjim/stremthru/commit/bc180d7e0b348a5953607d48019f4b46ba996f88))
* **dash/vault:** link between stremio account and saved userdata ([2bdf298](https://github.com/MunifTanjim/stremthru/commit/2bdf2989ff104f0ce726c74f41bf8e6210017963))
* **dash/vault:** support direct login to sidekick ([f39c664](https://github.com/MunifTanjim/stremthru/commit/f39c664bcb6f37fead43abc84d766089809ac259))
* **dash/workers:** add failure indicator in dropdown ([ac9877c](https://github.com/MunifTanjim/stremthru/commit/ac9877c8b7d4bfcd46c733b90add3068a9e2c398))
* **dash/workers:** remember worker selection ([ce983b3](https://github.com/MunifTanjim/stremthru/commit/ce983b3db406b0bf19886cf5ae935be3b245886f))
* **dash/workers:** support deleting job log ([f1335f9](https://github.com/MunifTanjim/stremthru/commit/f1335f971ddc095d5bc32ab618551984b8a4871d))
* **dash/workers:** support purging job logs ([0e9a8a7](https://github.com/MunifTanjim/stremthru/commit/0e9a8a7b5a26e102ea0dfd24bc76595946ccfc20))
* **dash/workers:** support purging temp files for sync-imdb ([f5c1470](https://github.com/MunifTanjim/stremthru/commit/f5c1470750fe81ea412d884d6941a6e683ead284))
* **dash:** make auth session stick on dev ([1ec2f5c](https://github.com/MunifTanjim/stremthru/commit/1ec2f5c38954065919f47988162e9edd725ae916))
* **store:** add has_usenet field for get user ([15de4ee](https://github.com/MunifTanjim/stremthru/commit/15de4ee1acddf2f20dd97a4b308330c4287f394a))
* **stremio/sidekick:** support login with accounts in vault ([fbf70ef](https://github.com/MunifTanjim/stremthru/commit/fbf70efaffac392e99413d360e29e5d6cf4e5994))
* **stremio/store:** add toggle for usenet ([41bdc97](https://github.com/MunifTanjim/stremthru/commit/41bdc97615b011d4e872d66d928bc14bad64e7c0))
* **stremio/store:** unify catalog cache key ([e18dc3a](https://github.com/MunifTanjim/stremthru/commit/e18dc3ac59bd7caed6203debccf4e2ddede08f2f))
* **stremio/torz:** invalidate store catalog cache on playback ([52bcde3](https://github.com/MunifTanjim/stremthru/commit/52bcde311a8dd4c1e54a8e84d65753cdcfd4755a))
* **stremio/userdata:** auto reload linked userdata addons ([250c92a](https://github.com/MunifTanjim/stremthru/commit/250c92ab292f69c3cb0bc3a019cbc708ba45eb6d))
* **stremio/watched_bitfield:** port to golang ([b6a03bc](https://github.com/MunifTanjim/stremthru/commit/b6a03bc9c6d36498ba18e9d81fee3219958a1d65))
* **stremio/wrap:** invalidate store catalog cache on playback ([30d90c4](https://github.com/MunifTanjim/stremthru/commit/30d90c476633c2ca659d48d513fe8bdee0f40d76))
* upgrade to golang 1.25 ([503d5ec](https://github.com/MunifTanjim/stremthru/commit/503d5ec668e87da9221a2596d89dc3fdfcc32e60))
* **vault:** add trakt account ([99b77a5](https://github.com/MunifTanjim/stremthru/commit/99b77a5762f86d57fb8ed4ffa6845d0f5ad59302))
* **vault:** introduce vault for stremio account ([d3b2b96](https://github.com/MunifTanjim/stremthru/commit/d3b2b963dd0b2afa97ac04bbbb81623503a97b8b))
* **worker:** add should skip condition ([f72718e](https://github.com/MunifTanjim/stremthru/commit/f72718e3ccedc204f24d7eaf5e4b5a2bfda27ca4))


### Bug Fixes

* **stremio/list:** validate username for mdblist watchlist ([29ff231](https://github.com/MunifTanjim/stremthru/commit/29ff2314512b4cf189a555eecd2e70b710a3ff79))

## [0.92.11](https://github.com/MunifTanjim/stremthru/compare/0.92.10...0.92.11) (2025-12-03)


### Bug Fixes

* **core:** ignore loopback ip as client ip ([2b0e9de](https://github.com/MunifTanjim/stremthru/commit/2b0e9ded83b76554ffd0ef888df09d3df9011b46))
* **store/torbox:** do not set default seed value ([f5d1a9b](https://github.com/MunifTanjim/stremthru/commit/f5d1a9b77beb595c9ba760e2d51a1a629655bf4b))
* **stremio/torz:** fix level for playback error log ([6269905](https://github.com/MunifTanjim/stremthru/commit/626990557cad84eb7e642027fad93c5a7f658b29))
* **stremio/wrap:** fix level for playback error log ([0cdd00b](https://github.com/MunifTanjim/stremthru/commit/0cdd00b462f761e8019a7a94ce42d5a4d527b19f))
* **torznab:** exclude unsupported sub-categories ([437258c](https://github.com/MunifTanjim/stremthru/commit/437258c796568536a0d84c4dfa2b1c0e05f13ffa))
* **trakt:** update integration for progress list ([fb639eb](https://github.com/MunifTanjim/stremthru/commit/fb639ebf270740ab95eeb7dfbb574c9f73adfd1a))

## [0.92.10](https://github.com/MunifTanjim/stremthru/compare/0.92.9...0.92.10) (2025-11-26)


### Bug Fixes

* **store:** stop repeated upserts for torrent info ([2716c88](https://github.com/MunifTanjim/stremthru/commit/2716c889445179ab4b2b4e35ba08c8119789a2f7))
* **stremio/store:** fix playback for premiumize cached magnet ([27d387b](https://github.com/MunifTanjim/stremthru/commit/27d387b7d152ccd1e8b7372bf370a339f263b8c7))
* **stremio/torz:** handle 451 status gracefully ([c640438](https://github.com/MunifTanjim/stremthru/commit/c640438cc14adc663bec9c7c88715db11400daeb))

## [0.92.9](https://github.com/MunifTanjim/stremthru/compare/0.92.8...0.92.9) (2025-11-21)


### Bug Fixes

* **torrent_info:** gracefully handle invalid parsed title ([46e8601](https://github.com/MunifTanjim/stremthru/commit/46e8601a277945d45307a6fccd913e7e4e974295))
* **torrent_info:** upgrade go-ptt ([1625b57](https://github.com/MunifTanjim/stremthru/commit/1625b57185f99d76daf0507c0471e94e8351a16a))

## [0.92.8](https://github.com/MunifTanjim/stremthru/compare/0.92.7...0.92.8) (2025-11-20)


### Bug Fixes

* **stremio/torz:** fix condition for including uncached streams ([8728451](https://github.com/MunifTanjim/stremthru/commit/872845131c9e782a11cc897ba23d384c0f61df6a))

## [0.92.7](https://github.com/MunifTanjim/stremthru/compare/0.92.6...0.92.7) (2025-11-17)


### Bug Fixes

* **stremio/torz:** filter out known fake season packs for imdb ids ([ee4ea01](https://github.com/MunifTanjim/stremthru/commit/ee4ea016d126a924909f7bd649308e238cd6d3df))
* **stremio/torz:** fix nil pointer dereference ([6c9c18b](https://github.com/MunifTanjim/stremthru/commit/6c9c18b377213e489aa3059123e3d5afbbf5698e))

## [0.92.6](https://github.com/MunifTanjim/stremthru/compare/0.92.5...0.92.6) (2025-11-17)


### Bug Fixes

* **stremio/wrap:** fix nil pointer dereference ([dfccc16](https://github.com/MunifTanjim/stremthru/commit/dfccc16eb1c738ed19389113080de1a3e50a132e))

## [0.92.5](https://github.com/MunifTanjim/stremthru/compare/0.92.4...0.92.5) (2025-11-17)


### Bug Fixes

* **stremio/wrap:** hide uncached private torrent ([34e69a4](https://github.com/MunifTanjim/stremthru/commit/34e69a4dd54c2760515dae9e8dc7f9aa5b825586))
* **torrent_info:** enabled push/pull for private torrents ([250cdc4](https://github.com/MunifTanjim/stremthru/commit/250cdc404cf09b1a770cd423c2c7456f7621c91b))

## [0.92.4](https://github.com/MunifTanjim/stremthru/compare/0.92.3...0.92.4) (2025-11-17)


### Bug Fixes

* **store/torbox:** consider free plan as expired ([384d932](https://github.com/MunifTanjim/stremthru/commit/384d93276738339ea62c5207502a8741059d49b1))

## [0.92.3](https://github.com/MunifTanjim/stremthru/compare/0.92.2...0.92.3) (2025-11-15)


### Bug Fixes

* **stremio/list:** show export/import on public instance ([6a10afd](https://github.com/MunifTanjim/stremthru/commit/6a10afde92e03fd567dccdf9f862377ae5bba3c2))

## [0.92.2](https://github.com/MunifTanjim/stremthru/compare/0.92.1...0.92.2) (2025-11-15)


### Bug Fixes

* **db:** fix scan for NullString ([45b954c](https://github.com/MunifTanjim/stremthru/commit/45b954c2a6236048e584dfcd85503e462f2a7a31))

## [0.92.1](https://github.com/MunifTanjim/stremthru/compare/0.92.0...0.92.1) (2025-11-15)


### Bug Fixes

* **job_log:** fix queries for postgresql ([0dcb257](https://github.com/MunifTanjim/stremthru/commit/0dcb257f66d8f0d38353cbf46149cb8885464d42))

## [0.92.0](https://github.com/MunifTanjim/stremthru/compare/0.91.8...0.92.0) (2025-11-15)


### Features

* **dash:** show worker job logs ([b7514c2](https://github.com/MunifTanjim/stremthru/commit/b7514c2679eebad4710b0c3721423d3fb7c8e7f7))
* **job_log:** add dedicated table for job logs ([51ecbb7](https://github.com/MunifTanjim/stremthru/commit/51ecbb72a31c7214a32eed68b41027cd560b3e05))
* **logger:** add levels - trace, fatal ([9b3a344](https://github.com/MunifTanjim/stremthru/commit/9b3a34458abc6fd611e979f753358b0e22d5aca6))
* **logger:** add support for context ([2f3db0f](https://github.com/MunifTanjim/stremthru/commit/2f3db0fc52fb712b7afdbbec33a4a268fda8f3a1))
* **posthog:** add posthog integration ([4bb1cfb](https://github.com/MunifTanjim/stremthru/commit/4bb1cfb3b05016c4476c09c5245fd65b2c2222c5))
* **store:** support add magnet using torrent link ([1c64d07](https://github.com/MunifTanjim/stremthru/commit/1c64d07d1560b316258687eeafc7d0a9dbaf4138))
* **stremio/list:** support export/import config w/o secrets ([45bbd36](https://github.com/MunifTanjim/stremthru/commit/45bbd360ef3b0206bd885f697711984b8c5b55c5))
* **stremio/sidekick:** add library reset ([fe86e48](https://github.com/MunifTanjim/stremthru/commit/fe86e4846094d278a1682f40fb0a1bb97c2a5da9))
* **stremio/torz:** add support for jackett indexers ([94020bb](https://github.com/MunifTanjim/stremthru/commit/94020bbdfed98adfbb4e7808e499fc249f9342bd))
* **stremio/torz:** support uncached private torrents for torbox ([bc13acc](https://github.com/MunifTanjim/stremthru/commit/bc13acc02e65eb6db2873b38ef52fbe89c3594f5))


### Bug Fixes

* **store:** fix nil pointer dereference ([4769d9f](https://github.com/MunifTanjim/stremthru/commit/4769d9f209d622609cf6eed2270fcef3f3f44697))

## [0.91.8](https://github.com/MunifTanjim/stremthru/compare/0.91.7...0.91.8) (2025-11-11)


### Bug Fixes

* **stremio/torz:** fix installion w/ p2p as store ([a032366](https://github.com/MunifTanjim/stremthru/commit/a032366fb718442c076149d4da0cb9023e3b8e42))

## [0.91.7](https://github.com/MunifTanjim/stremthru/compare/0.91.6...0.91.7) (2025-11-11)


### Bug Fixes

* **buddy:** pause pull torrent if peer is under pressure ([be40d2d](https://github.com/MunifTanjim/stremthru/commit/be40d2dd7583cdad11bb7f48707738ed78cfc142))
* **stremio:** handle no configured store bad config ([c014f78](https://github.com/MunifTanjim/stremthru/commit/c014f7814631bd8dd0d0bf31de3a2f0a75d76479))

## [0.91.6](https://github.com/MunifTanjim/stremthru/compare/0.91.5...0.91.6) (2025-11-04)


### Bug Fixes

* **torrent_info:** priotize private flag from dht ([a6bd9e1](https://github.com/MunifTanjim/stremthru/commit/a6bd9e1e80998489c964d1164eeecabee186285c))

## [0.91.5](https://github.com/MunifTanjim/stremthru/compare/0.91.4...0.91.5) (2025-11-04)


### Bug Fixes

* **store/torbox:** fix typo in add magnet ([35cf875](https://github.com/MunifTanjim/stremthru/commit/35cf875006ed157fc84acdd05fa924967ea71996))
* **torznab:** exclude private torrents ([c5a249d](https://github.com/MunifTanjim/stremthru/commit/c5a249d445d25b4cebed338d51b4ead8f8505077))

## [0.91.4](https://github.com/MunifTanjim/stremthru/compare/0.91.3...0.91.4) (2025-11-04)


### Bug Fixes

* **torznab:** fix sql query for search ([afc0867](https://github.com/MunifTanjim/stremthru/commit/afc0867ad1c908a3c91656c1bfb1d3013c55a90e))

## [0.91.3](https://github.com/MunifTanjim/stremthru/compare/0.91.2...0.91.3) (2025-11-02)


### Bug Fixes

* **store:** update validation for add magnet ([736e7de](https://github.com/MunifTanjim/stremthru/commit/736e7de997130c5519ee2b55960d244da86a5b23))

## [0.91.2](https://github.com/MunifTanjim/stremthru/compare/0.91.1...0.91.2) (2025-11-02)


### Bug Fixes

* **store:** ensure files array is always present ([6233335](https://github.com/MunifTanjim/stremthru/commit/6233335b2d17d82f7a5ff35828bef5df64ca7a64))

## [0.91.1](https://github.com/MunifTanjim/stremthru/compare/0.91.0...0.91.1) (2025-10-31)


### Bug Fixes

* **anidb:** fix concurrent map writes ([e72fa6d](https://github.com/MunifTanjim/stremthru/commit/e72fa6d4c3ea7dd78a446fc26fbe9e266396fee0))
* **anizip:** fix nil pointer dereference ([e2593c8](https://github.com/MunifTanjim/stremthru/commit/e2593c81952f8b162fb484c977277caa9ddc75f4))
* **dash:** fix breadcrumb and sidebar ([4c2f18a](https://github.com/MunifTanjim/stremthru/commit/4c2f18a8dc786622ed97f08d5e57d8e451d2c89f))
* **dash:** support cookie in insecure context ([ce0bc5a](https://github.com/MunifTanjim/stremthru/commit/ce0bc5aed7435e35801f076b10d39304f76d737b))
* **letterboxd:** fix nil pointer dereference ([9ec18c7](https://github.com/MunifTanjim/stremthru/commit/9ec18c749cc6d1638484ad2f3cc227e2fb93a04a))
* **store/realdebrid:** fix concurrent map writes ([5e72259](https://github.com/MunifTanjim/stremthru/commit/5e72259151277cd6ee497971f8ca7839963e7445))

## [0.91.0](https://github.com/MunifTanjim/stremthru/compare/0.90.8...0.91.0) (2025-10-28)


### Features

* add indicator for trusted instance ([c7a4347](https://github.com/MunifTanjim/stremthru/commit/c7a434722826187e8548fa12325b1d87aa393560))
* **dash:** initial implementation ([4fd609d](https://github.com/MunifTanjim/stremthru/commit/4fd609d58a97c3741b89df040a80529b20647a79))
* **store:** support add magnet using torrent file ([f00aeb9](https://github.com/MunifTanjim/stremthru/commit/f00aeb96a796e61c149f1bdc760edaf5fab9b5fa))
* **torrent_info:** add flag for private torrent ([c40958f](https://github.com/MunifTanjim/stremthru/commit/c40958ffd9d773f43a4a951b4f0fdf0678de6cee))


### Bug Fixes

* **config:** correctly process auth admin config ([395109a](https://github.com/MunifTanjim/stremthru/commit/395109a04e0ee10f0fc0febd69ef87f2861a0d0f))
* **meta/id-map:** fix typo ([22495b5](https://github.com/MunifTanjim/stremthru/commit/22495b5d9ad54a70beb8aa01157d4083304869d6))


### Performance Improvements

* add database indices for torrents stats ([66781ea](https://github.com/MunifTanjim/stremthru/commit/66781ea088a83b1ee7d78fad53d5f6099b04976c))

## [0.90.8](https://github.com/MunifTanjim/stremthru/compare/0.90.7...0.90.8) (2025-10-22)


### Performance Improvements

* **config:** respect feature config everywhere ([b96ea52](https://github.com/MunifTanjim/stremthru/commit/b96ea52730f8a2a8a2329f41b0799091215cbabc))

## [0.90.7](https://github.com/MunifTanjim/stremthru/compare/0.90.6...0.90.7) (2025-10-22)


### Bug Fixes

* **animeapi:** process newly added columns in dataset ([9a3a37b](https://github.com/MunifTanjim/stremthru/commit/9a3a37bcc9dacbba857d75826a1318dbf259f052))
* **imdb_title:** fix sql query for upserting id map ([c0daa7e](https://github.com/MunifTanjim/stremthru/commit/c0daa7e1573125ddec348baf6e6c7584dfb2102a))
* **tvdb:** wait for sync when fetching for id map ([ab6127d](https://github.com/MunifTanjim/stremthru/commit/ab6127d04633ab4041daecce35f79ece2a1c3625))


### Performance Improvements

* **letterboxd:** fetch list items only if version is newer ([bde1c0b](https://github.com/MunifTanjim/stremthru/commit/bde1c0bde1147bbc2d6a4ad7a31d76877373363e))

## [0.90.6](https://github.com/MunifTanjim/stremthru/compare/0.90.5...0.90.6) (2025-10-18)


### Bug Fixes

* **core:** ignore private ip in client_ip query param ([f9215e3](https://github.com/MunifTanjim/stremthru/commit/f9215e311c657009eebde8e9558724c5ca7d7c8a))
* **store/torbox:** process non-json response body correctly ([5aae12a](https://github.com/MunifTanjim/stremthru/commit/5aae12a0b8d0250e67b980c10b78868c3f41e5f4))

## [0.90.5](https://github.com/MunifTanjim/stremthru/compare/0.90.4...0.90.5) (2025-10-17)


### Bug Fixes

* **core:** do not use private ip as client ip ([5ee678b](https://github.com/MunifTanjim/stremthru/commit/5ee678b2f22c5818954d2029b4c053f59498d6b4))

## [0.90.4](https://github.com/MunifTanjim/stremthru/compare/0.90.3...0.90.4) (2025-10-16)


### Bug Fixes

* **config:** reject invalid store name ([042763d](https://github.com/MunifTanjim/stremthru/commit/042763d73a3ce9c947230f919212e891a437efa8))
* **letterboxd:** fix oauth client credentials token refresh ([50397a8](https://github.com/MunifTanjim/stremthru/commit/50397a8a71cb868f9434b4886a7d7fcccc1cbb15))
* **store/realdebrid:** handle get magnet failure when adding magnet ([b29c438](https://github.com/MunifTanjim/stremthru/commit/b29c438d1c21617f350882a3e13c8700a77d790d))
* **stremio/store:** escape path segments for generated playback url properly ([9b74f69](https://github.com/MunifTanjim/stremthru/commit/9b74f690612c08b399176accd568b8c6606ba2da))
* **stremio/torz:** escape path segments for generated playback url properly ([bf07909](https://github.com/MunifTanjim/stremthru/commit/bf0790990d1b1c397525c59a32a69d7b7c220824))
* **trakt:** fix unhandled error ([b54fca4](https://github.com/MunifTanjim/stremthru/commit/b54fca42caf7c81ee0381fe1b81ab66251904065))


### Performance Improvements

* **peer:** decrease http timeout to 30s ([2ca1ce9](https://github.com/MunifTanjim/stremthru/commit/2ca1ce96509900c2cf059aa7cba3c63c4d608a63))

## [0.90.3](https://github.com/MunifTanjim/stremthru/compare/0.90.2...0.90.3) (2025-09-29)


### Performance Improvements

* **stremio/store:** add cache for generated playback link ([20db222](https://github.com/MunifTanjim/stremthru/commit/20db22243e73342b87babfec98709740d1aa41fd))
* **stremio/store:** add optimizations and logs ([b4a8a08](https://github.com/MunifTanjim/stremthru/commit/b4a8a08f0d5fdbfb35889dd7f425cc6d6bbdbbc9))
* **stremio/store:** increase catalog cache capacity ([8331f49](https://github.com/MunifTanjim/stremthru/commit/8331f499e08cebb1d6d30ebd2ff9f9d5d86c9aa1))

## [0.90.2](https://github.com/MunifTanjim/stremthru/compare/0.90.1...0.90.2) (2025-09-29)


### Bug Fixes

* **store/premiumize:** fix index out of range panic ([125f518](https://github.com/MunifTanjim/stremthru/commit/125f51859a14a5a60861889bbea2d14feaaf16d0))

## [0.90.1](https://github.com/MunifTanjim/stremthru/compare/0.90.0...0.90.1) (2025-09-29)


### Bug Fixes

* **util:** handle nested dirs in EnsureDir ([642b915](https://github.com/MunifTanjim/stremthru/commit/642b915c208a8d2919e0b8d4bbfb2cbcaad89191))

## [0.90.0](https://github.com/MunifTanjim/stremthru/compare/0.89.6...0.90.0) (2025-09-29)


### Features

* **animetosho:** add dataset sync ([2134c42](https://github.com/MunifTanjim/stremthru/commit/2134c421cb30ab3c7e8a908d880e989f17ed96a6))
* **stremio/list:** support tmdb network list ([cfdc10c](https://github.com/MunifTanjim/stremthru/commit/cfdc10cfac9cc95a6e22d3e4cc197a607b7ff492))
* **stremio/store:** add config for item limit and cache time ([4b3aa21](https://github.com/MunifTanjim/stremthru/commit/4b3aa21cf8ec9ca6646f8b17a419c407eed21526))


### Bug Fixes

* **store/alldebrid:** construct file path correctly ([656fb41](https://github.com/MunifTanjim/stremthru/commit/656fb416a94e1b3a57dbd43a811abf8bf1c2ce6d))
* **stremio/torz:** do not pick largest file from multiple episodes ([1a2159f](https://github.com/MunifTanjim/stremthru/commit/1a2159f08c8152ee79241ef6f7fed470f8587ca2))

## [0.89.6](https://github.com/MunifTanjim/stremthru/compare/0.89.5...0.89.6) (2025-09-27)


### Bug Fixes

* **anidb:** fix season detection for title dataset ([6cd7fd4](https://github.com/MunifTanjim/stremthru/commit/6cd7fd407a2a9539e17a305325eb39e4f3d9f5c2))
* **anime:** improve processing for joined tv seasons ([de8a49b](https://github.com/MunifTanjim/stremthru/commit/de8a49b3d1e4016ab626777236877cffcc986d4f))
* **stremio/store:** improve file matching for joined tv seasons ([5ee9b60](https://github.com/MunifTanjim/stremthru/commit/5ee9b60296f77c1bb87a80d40736ebf35dbdcba2))
* **stremio/store:** include filename in playback url ([53617c0](https://github.com/MunifTanjim/stremthru/commit/53617c06295ace1011d73a839e5b8bd0bcd99b6e))
* **util:** correctly normalize unicode decomposed chars ([aff1696](https://github.com/MunifTanjim/stremthru/commit/aff1696337760d3168318e48871310a2893393f3))
* **worker:** detect heartbeat timeout correctly ([d195d56](https://github.com/MunifTanjim/stremthru/commit/d195d56ccb3f4ab1f9bf1dd92b146d515cc1822a))

## [0.89.5](https://github.com/MunifTanjim/stremthru/compare/0.89.4...0.89.5) (2025-09-24)


### Bug Fixes

* **meta/letterboxd:** respond with correct item type ([d34fe1d](https://github.com/MunifTanjim/stremthru/commit/d34fe1dde2cdb1072d440745cf49040491361c35))

## [0.89.4](https://github.com/MunifTanjim/stremthru/compare/0.89.3...0.89.4) (2025-09-24)


### Bug Fixes

* **letterboxd:** fix piggybacked sync and stale detection ([6b75f8e](https://github.com/MunifTanjim/stremthru/commit/6b75f8e4ebe3b90598fca50948101612602811da))

## [0.89.3](https://github.com/MunifTanjim/stremthru/compare/0.89.2...0.89.3) (2025-09-23)


### Bug Fixes

* **letterboxd:** respect max list item count ([0c6b2f1](https://github.com/MunifTanjim/stremthru/commit/0c6b2f1c1865e57d400397d4970384c863e9cd1c))
* **letterboxd:** tweak min list stale time ([c169e7a](https://github.com/MunifTanjim/stremthru/commit/c169e7a984aa96dfc7f0a414e489b6f5a004646f))

## [0.89.2](https://github.com/MunifTanjim/stremthru/compare/0.89.1...0.89.2) (2025-09-22)


### Bug Fixes

* **meta/letterboxd:** ensure user id for watchlist ([32fbe1f](https://github.com/MunifTanjim/stremthru/commit/32fbe1fff3cf0a259608039caddcfedce64644eb))

## [0.89.1](https://github.com/MunifTanjim/stremthru/compare/0.89.0...0.89.1) (2025-09-22)


### Bug Fixes

* **config:** fix letterboxd startup log ([269f6a5](https://github.com/MunifTanjim/stremthru/commit/269f6a52a3d8aea63decdff8f938672f72104310))


### Performance Improvements

* **peer_token:** cache peer token check ([5c41c1b](https://github.com/MunifTanjim/stremthru/commit/5c41c1b47d21623bf6bb64a8f537b2a49e9b02e4))

## [0.89.0](https://github.com/MunifTanjim/stremthru/compare/0.88.0...0.89.0) (2025-09-18)


### Features

* **config:** support alternative ip checker ([b816c87](https://github.com/MunifTanjim/stremthru/commit/b816c875e8ec9fbd0ffff783f06cea714c6d6fc6))
* **letterboxd:** update client implementation ([6e206ad](https://github.com/MunifTanjim/stremthru/commit/6e206ad547a052b0e8edd3bba48e32fa43c9b049))
* **stremio/list:** support letterboxd watchlist ([5ef291e](https://github.com/MunifTanjim/stremthru/commit/5ef291ee807bfaad95b6d3cfe3a214e98e2bb5d0))
* **stremio/list:** support name/type override on public instance ([6b5c2a1](https://github.com/MunifTanjim/stremthru/commit/6b5c2a16fb28ff97b0b80e802d0f010944ddf0c6))
* **stremio/list:** support tmdb company list ([d88ff2a](https://github.com/MunifTanjim/stremthru/commit/d88ff2a366fab09e4c83a69bc1e2a73093dae1f6))
* **torrent_info:** support pulling anidb torrent ([72c7fb8](https://github.com/MunifTanjim/stremthru/commit/72c7fb8327b562dc2d1a7ba8f762b98e2fab10a7))
* **torznab:** include seeders and leechers ([96410d4](https://github.com/MunifTanjim/stremthru/commit/96410d4d0b93aa76f0adfd211b5932146ce62af8))


### Bug Fixes

* **imdb_title:** fix catagorization for movie/show ([540b531](https://github.com/MunifTanjim/stremthru/commit/540b53134a472b82155849d7117ffe71b2dd1b90))
* **stremio/list:** add missing examples ([5412a20](https://github.com/MunifTanjim/stremthru/commit/5412a203884db3868e2e02ff64a6c181e259b0d7))
* **stremio/list:** fix type for letterboxd non-movie items ([e2d8c56](https://github.com/MunifTanjim/stremthru/commit/e2d8c56bafd21b587cbc9b2f417582e52cb36122))
* **stremio/torz:** show appropriate error feedback ([e34526b](https://github.com/MunifTanjim/stremthru/commit/e34526ba69a1fd06ef9c6733aa2334bafb20d8eb))
* **torrent_info:** make GetCategoryFromStremid stricter ([5ff1807](https://github.com/MunifTanjim/stremthru/commit/5ff18071b5a730987a250eca7a52c258bf033318))
* **torrent_stream:** fix files normalization ([a2b13dd](https://github.com/MunifTanjim/stremthru/commit/a2b13dd95be666368adf7c9139a685d445bdf147))

## [0.88.0](https://github.com/MunifTanjim/stremthru/compare/0.87.5...0.88.0) (2025-09-15)


### Features

* **config:** print missing configs in startup log ([96f6208](https://github.com/MunifTanjim/stremthru/commit/96f620873a4a9a5a5b398e7cd45dc1d765757925))
* **peer:** add peer flags ([ec7f00a](https://github.com/MunifTanjim/stremthru/commit/ec7f00a88b4b1d430591dd7769444daa2c7ecd92))
* **stremio:** show seeders when available ([6a29ba4](https://github.com/MunifTanjim/stremthru/commit/6a29ba44f871918116d76480e738f6dbe9e8c819))

## [0.87.5](https://github.com/MunifTanjim/stremthru/compare/0.87.4...0.87.5) (2025-09-14)


### Bug Fixes

* **db:** fix advisory lock for sqlite ([77aa0fb](https://github.com/MunifTanjim/stremthru/commit/77aa0fb6128f06fc9b583f5695a0e5a4f32a7522))
* **kv:** delete rows with empty keys when listing ([a84f7aa](https://github.com/MunifTanjim/stremthru/commit/a84f7aa12b58d93c62acb4358f5f72365a075eeb))
* **oauth:** handle token refresh race condition ([0c652dd](https://github.com/MunifTanjim/stremthru/commit/0c652dd48910a0c6dbbe4191e19fecd98120b702))

## [0.87.4](https://github.com/MunifTanjim/stremthru/compare/0.87.3...0.87.4) (2025-09-12)


### Bug Fixes

* **worker:** handle panic caused by empty kv key ([1d9e753](https://github.com/MunifTanjim/stremthru/commit/1d9e753f2aaa6abe98c8bc296acdb679b4a79f50))

## [0.87.3](https://github.com/MunifTanjim/stremthru/compare/0.87.2...0.87.3) (2025-09-11)


### Bug Fixes

* **torrent_stream:** cleanup items with empty path ([f71f6ca](https://github.com/MunifTanjim/stremthru/commit/f71f6ca9f69e8aa8bbb71036ca42c3556fcf460e))

## [0.87.2](https://github.com/MunifTanjim/stremthru/compare/0.87.1...0.87.2) (2025-09-11)


### Bug Fixes

* **store:** make sure magnet file name field exists ([91f2ec9](https://github.com/MunifTanjim/stremthru/commit/91f2ec9eb646467b52e9fe83cf783287ba7e644e))

## [0.87.1](https://github.com/MunifTanjim/stremthru/compare/0.87.0...0.87.1) (2025-09-10)


### Bug Fixes

* **torrent_info:** save seeders/leechers for pulled items ([70ee48b](https://github.com/MunifTanjim/stremthru/commit/70ee48b0b6a01cb057ad17e444b8e2d25a490a4b))

## [0.87.0](https://github.com/MunifTanjim/stremthru/compare/0.86.13...0.87.0) (2025-09-09)


### Features

* **bitmagnet:** add initial integration ([d88a568](https://github.com/MunifTanjim/stremthru/commit/d88a568a327e9f5aaba3135d8b24b29c93c2af60))
* **store:** include video_hash in check magnet response ([483a245](https://github.com/MunifTanjim/stremthru/commit/483a245a808e5e51b76c2cc8ca2f40b2d2b99d61))
* **torrent_stream:** save path instead of name ([94e7d72](https://github.com/MunifTanjim/stremthru/commit/94e7d723239ae98581533df23912371f3d718efa))


### Bug Fixes

* **bitmagnet:** sql query for get torrents ([e9f9cb2](https://github.com/MunifTanjim/stremthru/commit/e9f9cb24a9f69c4a2e9808b8ea00f35794ee9440))
* **torrent_stream:** do not record pm files w/ missing videos ([7dcf4bf](https://github.com/MunifTanjim/stremthru/commit/7dcf4bf662d0590385e09def57c71bd01aa4c1f8))
* **torrent_stream:** skip cleanup when sid/asid migration fails ([9e78072](https://github.com/MunifTanjim/stremthru/commit/9e780720aaaffefe8f629528c4e866e5e4e625bf))
* **worker:** handle race condition between multiple instance ([0fc0445](https://github.com/MunifTanjim/stremthru/commit/0fc0445060953074305f864eba53d595770ed112))

## [0.86.13](https://github.com/MunifTanjim/stremthru/compare/0.86.12...0.86.13) (2025-09-09)


### Bug Fixes

* **store/premiumize:** fix name and size for add magnet response ([d75eec3](https://github.com/MunifTanjim/stremthru/commit/d75eec3f06fea761345d03908f43ef2a111eb5b7))
* **stremio/wrap:** gracefully handle upstream failures ([29bfdb6](https://github.com/MunifTanjim/stremthru/commit/29bfdb6a9816393f80f345e64d1f87294ca03ee6))

## [0.86.12](https://github.com/MunifTanjim/stremthru/compare/0.86.11...0.86.12) (2025-09-06)


### Bug Fixes

* **store/offcloud:** correctly extract name and path ([9c2c71f](https://github.com/MunifTanjim/stremthru/commit/9c2c71f5b9f0e0f7df796f9035c9067d5ca579e7))
* **store/offcloud:** fix magnet status detection ([2a268cc](https://github.com/MunifTanjim/stremthru/commit/2a268ccce4b0e07a543d978fea652b6275ca8690))

## [0.86.11](https://github.com/MunifTanjim/stremthru/compare/0.86.10...0.86.11) (2025-09-05)


### Bug Fixes

* **store/debrider:** correctly extract name and path for check magnet ([3e7be2d](https://github.com/MunifTanjim/stremthru/commit/3e7be2d2def129bea3c9e4c1c0583b520dc9e145))
* **store/easydebrid:** correctly extract name and path ([83b40b9](https://github.com/MunifTanjim/stremthru/commit/83b40b911d5dc90fd933281d513d00619b010e40))
* **store/pikpak:** calculate size for get magnet ([b588717](https://github.com/MunifTanjim/stremthru/commit/b5887177da968a8f6e256c11019d2f07e57bb29c))

## [0.86.10](https://github.com/MunifTanjim/stremthru/compare/0.86.9...0.86.10) (2025-09-04)


### Bug Fixes

* **letterboxd:** fix retry-after tracking ([3bcc216](https://github.com/MunifTanjim/stremthru/commit/3bcc21673e5541c106dd22eb8f439d0632fbed6b))
* **store/debrider:** correctly extract name and path ([b88a514](https://github.com/MunifTanjim/stremthru/commit/b88a514701e8ece63de718a88db613192ebb5af5))
* **store/debridlink:** fix list magnets pagination ([7ca9d54](https://github.com/MunifTanjim/stremthru/commit/7ca9d54acb04e5505b86f45c0161f17217e56f29))
* **store/debridlink:** remove incorrect file path ([5a9a83f](https://github.com/MunifTanjim/stremthru/commit/5a9a83fe5d86e5aae9c7154cbd156e5c69c35071))
* **store/premiumize:** correctly extract name and path ([aba10fc](https://github.com/MunifTanjim/stremthru/commit/aba10fc4d3e14d4294e7f605a017ae5b150167b1))
* **store/torbox:** correctly extract name and path ([f4668e0](https://github.com/MunifTanjim/stremthru/commit/f4668e0e08ff1a5381485a7b6854b71b2a1d068b))

## [0.86.9](https://github.com/MunifTanjim/stremthru/compare/0.86.8...0.86.9) (2025-09-02)


### Bug Fixes

* **imdb_title:** fix record genre query for empty args ([f2f2073](https://github.com/MunifTanjim/stremthru/commit/f2f2073f009e6f1c001ccf21caabf0df7733ad16))

## [0.86.8](https://github.com/MunifTanjim/stremthru/compare/0.86.7...0.86.8) (2025-08-30)


### Bug Fixes

* **stremio/store:** normalize diacritics when searching catalog ([b19913b](https://github.com/MunifTanjim/stremthru/commit/b19913b23f8e6db89655c568b541bbc2cf1a7e62))

## [0.86.7](https://github.com/MunifTanjim/stremthru/compare/0.86.6...0.86.7) (2025-08-30)


### Bug Fixes

* **stremio/store:** normalize diacritics when matching titles ([5323fdd](https://github.com/MunifTanjim/stremthru/commit/5323fddcc7573bd544e4f954d82e9a9eefc7cfcf))
* **stremio/wrap:** correctly send empty manifest.json ([085c2ee](https://github.com/MunifTanjim/stremthru/commit/085c2ee848250557db209b85ae1e8ddff296c4cd))

## [0.86.6](https://github.com/MunifTanjim/stremthru/compare/0.86.5...0.86.6) (2025-08-28)


### Bug Fixes

* **imdb_title:** fix id map queries for postgresql ([747c66f](https://github.com/MunifTanjim/stremthru/commit/747c66f722f35ab47abbbd432d0a9f3bae63c91d))


### Performance Improvements

* add missing database indices ([13c2521](https://github.com/MunifTanjim/stremthru/commit/13c25219d0e9df91f4b8c25fcf2f04932d634ed7))
* **anime:** cache result for get anidb id by kitsu/mal id query ([2b091aa](https://github.com/MunifTanjim/stremthru/commit/2b091aa12f585c44c599116d8f815761638afbaf))

## [0.86.5](https://github.com/MunifTanjim/stremthru/compare/0.86.4...0.86.5) (2025-08-27)


### Performance Improvements

* add cache-control header for generic endpoints ([e5e3b21](https://github.com/MunifTanjim/stremthru/commit/e5e3b21e560c504fdc656ca6af240106b57c679d))

## [0.86.4](https://github.com/MunifTanjim/stremthru/compare/0.86.3...0.86.4) (2025-08-27)


### Bug Fixes

* **letterboxd:** sync large list in background to avoid rate-limits ([40cce82](https://github.com/MunifTanjim/stremthru/commit/40cce82c1cf7b5b97874d3c55a91a7cc6b1efa79))


### Performance Improvements

* **stremio/list:** increase stale time for letterboxd ([7a7f9cf](https://github.com/MunifTanjim/stremthru/commit/7a7f9cf7d0e63f583f97036bef53d522766b2eb4))

## [0.86.3](https://github.com/MunifTanjim/stremthru/compare/0.86.2...0.86.3) (2025-08-26)


### Bug Fixes

* **util:** disable lazy quote for tsv dataset parser ([f60818e](https://github.com/MunifTanjim/stremthru/commit/f60818e45b0aac181e359cbd3534b3bd94686c60))

## [0.86.2](https://github.com/MunifTanjim/stremthru/compare/0.86.1...0.86.2) (2025-08-26)


### Bug Fixes

* **imdb_title:** normalize ids for record id map ([a92ccde](https://github.com/MunifTanjim/stremthru/commit/a92ccde97fd2e9f55f17a9d1ec00b4a66e67cccf))
* **imdb_title:** queries for id map ([e3257a1](https://github.com/MunifTanjim/stremthru/commit/e3257a1c3dde17e8e88ad6bb9a262e329269eca0))

## [0.86.1](https://github.com/MunifTanjim/stremthru/compare/0.86.0...0.86.1) (2025-08-26)


### Bug Fixes

* **stremio/list:** fix url for letterbox ([3e29f74](https://github.com/MunifTanjim/stremthru/commit/3e29f745904f99dc9fd6579463e6f024323583c6))

## [0.86.0](https://github.com/MunifTanjim/stremthru/compare/0.85.4...0.86.0) (2025-08-25)


### Features

* **stremio/list:** add letterboxd integration ([280b471](https://github.com/MunifTanjim/stremthru/commit/280b4710a62fdec738a4527b8e3f97401de8d4ec))
* **stremio/list:** allow filtering out movie/series for trakt list ([2bd51e6](https://github.com/MunifTanjim/stremthru/commit/2bd51e66f78cb5d49d1ec7743a25725034edfff6))
* **stremio/list:** show genre names for mdblist ([1b1d6a0](https://github.com/MunifTanjim/stremthru/commit/1b1d6a0704c0ae9a845a530a5a9d6fc75bc0c39a))
* **stremio/list:** show genre names for trakt ([b7e603d](https://github.com/MunifTanjim/stremthru/commit/b7e603dc2c7b50555ba265e578f7fd2930908bab))
* **stremio/list:** support letterbox via upstream peer ([575b5c1](https://github.com/MunifTanjim/stremthru/commit/575b5c103992c3d92bc029abcb52952f211dbe0b))
* **stremio/wrap:** add config to include torz ([93ec8c4](https://github.com/MunifTanjim/stremthru/commit/93ec8c44d55f386818e11ddf6ede51595516d6af))

## [0.85.4](https://github.com/MunifTanjim/stremthru/compare/0.85.3...0.85.4) (2025-08-25)


### Bug Fixes

* **stremio/list:** correctly fetch list from trakt private profile ([73ac899](https://github.com/MunifTanjim/stremthru/commit/73ac8997a2165c49a058fd8c5fa663daebb69f0e))

## [0.85.3](https://github.com/MunifTanjim/stremthru/compare/0.85.2...0.85.3) (2025-08-25)


### Bug Fixes

* **store:** submit raw magnet link to store for add magnet ([fea434a](https://github.com/MunifTanjim/stremthru/commit/fea434adea0c2ee5c4188fab3ce84738f71a04fa))

## [0.85.2](https://github.com/MunifTanjim/stremthru/compare/0.85.1...0.85.2) (2025-08-24)


### Bug Fixes

* **store/debrider:** fix type for account.subscription.plan.price ([5ca269f](https://github.com/MunifTanjim/stremthru/commit/5ca269fd723b9715863cf05dcbb24f96d20301b2))
* **trakt:** db locked error for set id maps ([4ed12ad](https://github.com/MunifTanjim/stremthru/commit/4ed12adb36c877a07e5ba6ed41bc030a02250e07))
* **tvdb:** db locked error for set id maps ([ad32d9c](https://github.com/MunifTanjim/stremthru/commit/ad32d9c453113352b836e2c215b6a55ce65c4e42))


### Performance Improvements

* **stremio/torz:** improve performance ([4a6e04c](https://github.com/MunifTanjim/stremthru/commit/4a6e04c336c279edfb28e4971729214588bc4548))

## [0.85.1](https://github.com/MunifTanjim/stremthru/compare/0.85.0...0.85.1) (2025-08-23)


### Bug Fixes

* **store/debrider:** fix type for task ([8d46886](https://github.com/MunifTanjim/stremthru/commit/8d46886970e51c5c2b35db1e96ce6a1950432541))
* **stremio/list:** auto open next episode for trakt progress ([217d149](https://github.com/MunifTanjim/stremthru/commit/217d149dd95609352c162a9e7fc3c92be5298741))
* **stremio/sidekick:** prefer required genre for hide from board ([605f5eb](https://github.com/MunifTanjim/stremthru/commit/605f5eb33c117ab4a55f64ebba1798858ad647f9))

## [0.85.0](https://github.com/MunifTanjim/stremthru/compare/0.84.1...0.85.0) (2025-08-22)


### Features

* **meta:** support tvdb for GetIdMap ([3063553](https://github.com/MunifTanjim/stremthru/commit/3063553544e0722e2567403851f99dde0d41e27e))
* **stremio/list:** make public instance limit configurable ([37ebccc](https://github.com/MunifTanjim/stremthru/commit/37ebccc41a87049cf6ec3a29a50f615db872cd54))
* **stremio/list:** support overriding list type ([559a256](https://github.com/MunifTanjim/stremthru/commit/559a25648371c11e0f1be3760b7a0b9d246c219e))
* **stremio/list:** update ui for preferred meta id ([c6767cd](https://github.com/MunifTanjim/stremthru/commit/c6767cdc617dec98b489e424a27396b4c76de85b))
* **stremio/torz:** make public instance limit configurable ([fe1a258](https://github.com/MunifTanjim/stremthru/commit/fe1a258c7e430f2c487edac1ac644a8ead206f45))
* **stremio/wrap:** make public instance limit configurable ([6ad7fdf](https://github.com/MunifTanjim/stremthru/commit/6ad7fdfa36c0e342af4e4d54b23410fac9b401ce))
* **stremio:** add signup links for stores ([fcfc56f](https://github.com/MunifTanjim/stremthru/commit/fcfc56f33072bdb982c0b77bea5800c50684a11f))
* **stremio:** update types ([1d4e4d1](https://github.com/MunifTanjim/stremthru/commit/1d4e4d1b7333b4c339dd08a5419894b2d74befe9))
* **tvdb:** update types ([ef4024f](https://github.com/MunifTanjim/stremthru/commit/ef4024f16cc9bc9a704b473cfcc99d88054a5241))


### Bug Fixes

* **stremio/store:** fix torbox usenet stream matching ([3b64469](https://github.com/MunifTanjim/stremthru/commit/3b64469d2697d9c364576c269dd13fedbf8772d2))
* **trakt:** set id maps synchronously ([dde8422](https://github.com/MunifTanjim/stremthru/commit/dde8422b34cf97365215bf257db8332d32574134))
* **tvdb:** include .IdMap for GetItemById ([417f117](https://github.com/MunifTanjim/stremthru/commit/417f1177ed0923a07d18ce8a8c66dcca95e41d64))
* **tvdb:** set id maps synchronously ([b6fd657](https://github.com/MunifTanjim/stremthru/commit/b6fd65735ac038e023e93fa87ac37d4bb6e83c57))

## [0.84.1](https://github.com/MunifTanjim/stremthru/compare/0.84.0...0.84.1) (2025-08-21)


### Bug Fixes

* **stremio/list:** fix mdblist sort order ([6456aec](https://github.com/MunifTanjim/stremthru/commit/6456aecd3c108057e4f6405b5a5294cdb2d47641))

## [0.84.0](https://github.com/MunifTanjim/stremthru/compare/0.83.4...0.84.0) (2025-08-20)


### Features

* **meta:** add get id map endpoint ([3882e14](https://github.com/MunifTanjim/stremthru/commit/3882e149b86ca2739be93b9adb7b4b1fe6a65578))
* **stremio/list:** add tvdb integration ([8a080c2](https://github.com/MunifTanjim/stremthru/commit/8a080c2878dba4b11b4554d89b70dbefce232b22))
* **stremio/list:** support trakt.tv progress list ([894a7ab](https://github.com/MunifTanjim/stremthru/commit/894a7ab4231bc77050ebe88b06d01b63faf53965))
* **tvdb:** add client ([e12d3b3](https://github.com/MunifTanjim/stremthru/commit/e12d3b30035db2587cbc6d435e7eb4d8743337e0))

## [0.83.4](https://github.com/MunifTanjim/stremthru/compare/0.83.3...0.83.4) (2025-08-19)


### Bug Fixes

* **anilist:** correctly store anilist_item.type value ([ca8ea3c](https://github.com/MunifTanjim/stremthru/commit/ca8ea3c48dbb40b60464f9685a92d1cfa7f3420e))
* **stremio/list:** fix meta preview type for anime lists ([218c4cf](https://github.com/MunifTanjim/stremthru/commit/218c4cf95c115499ee6db1ed681647c67790811e))

## [0.83.3](https://github.com/MunifTanjim/stremthru/compare/0.83.2...0.83.3) (2025-08-19)


### Bug Fixes

* **store/debrider:** do not save archive file as torrent stream ([6a74486](https://github.com/MunifTanjim/stremthru/commit/6a74486353686bdce7315534e8401acbc46f714b))

## [0.83.2](https://github.com/MunifTanjim/stremthru/compare/0.83.1...0.83.2) (2025-08-19)


### Bug Fixes

* **store/debrider:** fix CheckMagnet ([d00e03f](https://github.com/MunifTanjim/stremthru/commit/d00e03f7f5694b567e678438402f8d84d7d1ea1b))

## [0.83.1](https://github.com/MunifTanjim/stremthru/compare/0.83.0...0.83.1) (2025-08-16)


### Bug Fixes

* **stremio/list:** fix anilist sort order ([52a8d65](https://github.com/MunifTanjim/stremthru/commit/52a8d65868dc8000803901642c3a3e21188b1b86))
* **stremio/sidekick:** deal w/ addons with bad types in manifest ([5a43701](https://github.com/MunifTanjim/stremthru/commit/5a43701934de59010d76137c04eb66bbc8770a01))

## [0.83.0](https://github.com/MunifTanjim/stremthru/compare/0.82.0...0.83.0) (2025-08-06)


### Features

* **stremio/list:** rename config file for clarification ([5316871](https://github.com/MunifTanjim/stremthru/commit/53168711e4a94b1e1f45f072eeea5ad0a9d56cee))
* **stremio/store:** support stream for kitsu and mal ids ([53c89aa](https://github.com/MunifTanjim/stremthru/commit/53c89aac77a25aa0c3f31a19da05b42ce83b0d54))
* **stremio/torz:** support stream for mal ids ([6d43d56](https://github.com/MunifTanjim/stremthru/commit/6d43d56ff14f726206b6ac1671bbabb80f180cfc))
* **stremio/wrap:** support sort by hdr ([31faa73](https://github.com/MunifTanjim/stremthru/commit/31faa7320e96357ffb1ced429dc02d40c6bc5f16))
* **stremio:** add background in meta preview ([9bd1d65](https://github.com/MunifTanjim/stremthru/commit/9bd1d654558755faeac6bb44a049eb85ea8c5c37))


### Bug Fixes

* **stremio/list:** hide anime config when feature is disabled ([96fd721](https://github.com/MunifTanjim/stremthru/commit/96fd721bc24f190f9a45529981f99f9321196032))
* **stremio/store:** fix missing poster for cached catalog items ([d8e832d](https://github.com/MunifTanjim/stremthru/commit/d8e832d3ff2b93a3191b8ee1acf83eafd5917475))
* **tmdb:** fix typos ([8db65e5](https://github.com/MunifTanjim/stremthru/commit/8db65e53ffbda9e4038a66fc180dde3de9253e31))


### Performance Improvements

* **stremio/store:** add debug logs for fetch meta time ([8982d2a](https://github.com/MunifTanjim/stremthru/commit/8982d2a7e5aa755ef6d109a40168774e1ccefdb0))

## [0.82.0](https://github.com/MunifTanjim/stremthru/compare/0.81.3...0.82.0) (2025-07-29)


### Features

* **store/debrider:** add initial implementation ([87bddea](https://github.com/MunifTanjim/stremthru/commit/87bddeaac9271d7bd6643b1d56e3e5d052139c3a))
* **stremio/list:** support mal/anilist/anidb as anime metadata provider ([695acb9](https://github.com/MunifTanjim/stremthru/commit/695acb9bc9a4c88a6c79fa87515fd9107141f1dc))
* **stremio:** add support for debrider ([07ae8e7](https://github.com/MunifTanjim/stremthru/commit/07ae8e729fee090170d4a7b62ba730867eeb5663))


### Bug Fixes

* **stremio/list:** fix sort order for profile lists ([1352ee1](https://github.com/MunifTanjim/stremthru/commit/1352ee128401b67c1bca4159fa222f49ca41e41e))
* **stremio/list:** fix tmdb recommendations lists ([ce54c36](https://github.com/MunifTanjim/stremthru/commit/ce54c36538a786a96f57b429b04ccfa7cd8e9129))
* **stremio/list:** handle edge case for oauth ([0763d99](https://github.com/MunifTanjim/stremthru/commit/0763d996e2089cd0058eec643c870a5eef37fc9f))

## [0.81.3](https://github.com/MunifTanjim/stremthru/compare/0.81.2...0.81.3) (2025-07-25)


### Bug Fixes

* **store/torbox:** add missing info in add magnet result ([536d370](https://github.com/MunifTanjim/stremthru/commit/536d370eadaa9955a75102938f0e627bfa65be8c))
* **stremio/list:** handle more edge cases for add/remove ([f0e4ade](https://github.com/MunifTanjim/stremthru/commit/f0e4ade0ad953eb2f25018bc668f6d7769440eea))
* **stremio/store:** improve fuzzy matching behavior ([cddb1a0](https://github.com/MunifTanjim/stremthru/commit/cddb1a06092dba941da739405a6af5a5a70c0783))

## [0.81.2](https://github.com/MunifTanjim/stremthru/compare/0.81.1...0.81.2) (2025-07-22)


### Bug Fixes

* **anime:** fix query for id map insert ([4f7ef0c](https://github.com/MunifTanjim/stremthru/commit/4f7ef0c3a5531beabacd914d6ece1b10b7395b4a))
* **anime:** ignore invalid id maps in upsert ([fe784de](https://github.com/MunifTanjim/stremthru/commit/fe784de8b0c68ad678987cfb936b8d557f1c5442))
* **stremio/list:** handle edge cases for add/remove and move ([dcea434](https://github.com/MunifTanjim/stremthru/commit/dcea4346cfdbbe3b0ebaa0bd53bd375c5e9b8f89))

## [0.81.1](https://github.com/MunifTanjim/stremthru/compare/0.81.0...0.81.1) (2025-07-22)


### Bug Fixes

* **tmdb:** handle oauth flow for multi instance deployment ([712bb30](https://github.com/MunifTanjim/stremthru/commit/712bb3073644376c7aa6892dbd57554017dad847))

## [0.81.0](https://github.com/MunifTanjim/stremthru/compare/0.80.7...0.81.0) (2025-07-21)


### Features

* **db:** use advisory lock during schema migration ([91b78f8](https://github.com/MunifTanjim/stremthru/commit/91b78f8eb45465c9f1a6cb961aee4f3df4665792))
* **magnet_cache:** drop files column ([7ffb6c6](https://github.com/MunifTanjim/stremthru/commit/7ffb6c601e3702be07108fafdafe2c3ccc516e89))
* **store/torbox:** update types for api responses ([da47ca3](https://github.com/MunifTanjim/stremthru/commit/da47ca3248e0e88b23ec540b7a177cd86dbbdfa1))
* **stremio/list:** support move up/down, improve add/remove ux ([6f3a66b](https://github.com/MunifTanjim/stremthru/commit/6f3a66b29482544d17b3ae45acfaf9a49b851281))
* **stremio/list:** support tmdb as metadata provider ([72f5026](https://github.com/MunifTanjim/stremthru/commit/72f50260fae88f0e773d6a23e845132fb9cdbad9))
* **stremio/list:** support tmdb lists ([6deacde](https://github.com/MunifTanjim/stremthru/commit/6deacdef29da8e0388488b2df833d9ddea6bbe99))
* **stremio/store:** add behaviorHints.videoHash when available ([56e9d5c](https://github.com/MunifTanjim/stremthru/commit/56e9d5c54f32057d0d6bc44b928a15ce47c5fa95))
* **worker:** auth with github for sync-dmm-hashlist job ([b371a34](https://github.com/MunifTanjim/stremthru/commit/b371a3403fe4199002e84f65f17e4d9cd5f2cc14))
* **worker:** revamp worker implementation ([69872f5](https://github.com/MunifTanjim/stremthru/commit/69872f5d6949a2626b579a475361b99800341dc1))


### Bug Fixes

* **anime:** handle bulk record id maps unique constraint failure ([fd16b25](https://github.com/MunifTanjim/stremthru/commit/fd16b25b1ff075a91585102ef1eee49beeefb928))
* **stremio/list:** fix missing detection for trakt lists ([f8e9cfb](https://github.com/MunifTanjim/stremthru/commit/f8e9cfb13672007c2498b3c5fc058b749b6908dd))
* **stremio:** update stream extractor for debridio ([a35c86d](https://github.com/MunifTanjim/stremthru/commit/a35c86d02123b154efabef37e636748c3bb00beb))

## [0.80.7](https://github.com/MunifTanjim/stremthru/compare/0.80.6...0.80.7) (2025-07-18)


### Bug Fixes

* **stremio/torz:** ignore store if check magnet fails ([f7fbe9c](https://github.com/MunifTanjim/stremthru/commit/f7fbe9c0d2b61f6c001a8403c5110a31832a0f1f))
* **stremio/wrap:** ignore store if check magnet fails ([d726cd3](https://github.com/MunifTanjim/stremthru/commit/d726cd3bf8a5ec4e0e3ba167798f51112736e614))

## [0.80.6](https://github.com/MunifTanjim/stremthru/compare/0.80.5...0.80.6) (2025-07-15)


### Bug Fixes

* **stremio/list:** avoid rate-limits when refreshing stale lists ([ea97919](https://github.com/MunifTanjim/stremthru/commit/ea97919f8f6851b1509642798efefa5f3802e163))

## [0.80.5](https://github.com/MunifTanjim/stremthru/compare/0.80.4...0.80.5) (2025-07-14)


### Bug Fixes

* **stremio/list:** correctly resolve imdb ids for trakt lists ([c27d5f6](https://github.com/MunifTanjim/stremthru/commit/c27d5f6cbaa7b5801e47ca7f653803ed4ca870aa))

## [0.80.4](https://github.com/MunifTanjim/stremthru/compare/0.80.3...0.80.4) (2025-07-08)


### Bug Fixes

* **stremio/torz:** decouple config for lazy pull from lazypeer ([1e34261](https://github.com/MunifTanjim/stremthru/commit/1e342615573fbb90498abcd857fdd06650e42f02))

## [0.80.3](https://github.com/MunifTanjim/stremthru/compare/0.80.2...0.80.3) (2025-07-07)


### Bug Fixes

* **animelists:** resolve panic for map_anidb_torrent ([d0a641a](https://github.com/MunifTanjim/stremthru/commit/d0a641a08b6a4229dd7855d3024341beecb3fc45))
* **store/alldebrid:** deal with inconsistent type for link size ([0ecab7f](https://github.com/MunifTanjim/stremthru/commit/0ecab7f4cd0639c626ab523b75b1e3dd107cc964))
* **torrent_info:** fix typo in column name struct field ([a0ba0a0](https://github.com/MunifTanjim/stremthru/commit/a0ba0a0e2bdd0d4e00c285be29123218086cebbf))
* **worker:** improve panic hints for map_anidb_torrent ([b139aa1](https://github.com/MunifTanjim/stremthru/commit/b139aa1734ee9842513852353a38b790d89921cd))

## [0.80.2](https://github.com/MunifTanjim/stremthru/compare/0.80.1...0.80.2) (2025-07-06)


### Bug Fixes

* **torznab:** fix sql query for select torrent_info ([7367e38](https://github.com/MunifTanjim/stremthru/commit/7367e38ed491d190bba0070c98f3b54946666126))
* **worker:** handle and recover panics in map_anidb_torrent ([bd6202c](https://github.com/MunifTanjim/stremthru/commit/bd6202ccc5b043d5d91c9cff7bac94ea0c4ddf81))

## [0.80.1](https://github.com/MunifTanjim/stremthru/compare/0.80.0...0.80.1) (2025-07-06)


### Bug Fixes

* **animeapi:** keep going when bulk record id maps fail ([73e1d8d](https://github.com/MunifTanjim/stremthru/commit/73e1d8dfd17b31b0cd2872da78ee645d0dde217c))
* **stremio/store:** fix pagination when webdl meta is included ([fd4d812](https://github.com/MunifTanjim/stremthru/commit/fd4d812058703367fc3586f201b4284e2dda714a))
* **stremio/store:** fix stream detection for premiumize cached contents ([83b9dc1](https://github.com/MunifTanjim/stremthru/commit/83b9dc1c81b8b694033ecde8f7a8d6805efeab81))

## [0.80.0](https://github.com/MunifTanjim/stremthru/compare/0.79.3...0.80.0) (2025-07-05)


### Features

* **anidb:** add map torrent ([67d070d](https://github.com/MunifTanjim/stremthru/commit/67d070d9d94d89aa03f336e479a844243b12d241))
* **anidb:** add titles sync ([8c8df06](https://github.com/MunifTanjim/stremthru/commit/8c8df067669fec38d920fe8446b85d7ecadb384c))
* **animelists:** add dataset sync for anidb tvdb episode map ([3375398](https://github.com/MunifTanjim/stremthru/commit/33753983d48ad99a7e48972227784ded9bf123df))
* **config:** detect test env automatically ([a0f6cb7](https://github.com/MunifTanjim/stremthru/commit/a0f6cb7256a9f12ab526997d5ca379c1abac8cfd))
* **imdb_title:** use dataset processor for sync ([9580443](https://github.com/MunifTanjim/stremthru/commit/9580443446293707f17fafd58434462dc46e490d))
* **magnet_cache:** remove files column usage ([36bf4ff](https://github.com/MunifTanjim/stremthru/commit/36bf4ff6883ab714d61064518a8faf96a266b2d9))
* **manami:** add dataset sync for anime database ([686b547](https://github.com/MunifTanjim/stremthru/commit/686b5478295e52f75dc0cdb9a7869a1836fde9a3))
* **store/alldebrid:** add get recent user links method ([adc64d0](https://github.com/MunifTanjim/stremthru/commit/adc64d094d9320588684636aa6bd2c4d6f2f9e6b))
* **store/alldebrid:** add link related methods ([88495e3](https://github.com/MunifTanjim/stremthru/commit/88495e389dc3ed09fa39bdbbf28509edd982505d))
* **store/alldebrid:** update error codes ([b8365b1](https://github.com/MunifTanjim/stremthru/commit/b8365b13b03b14ac7cd4baa935072972639bbd33))
* **store/premiumize:** add item get and list methods ([38fb42c](https://github.com/MunifTanjim/stremthru/commit/38fb42c6e90ed7f5d2bfea8121cc099899d8d356))
* **stremio/list:** allow setting list stale time for integrations ([621a126](https://github.com/MunifTanjim/stremthru/commit/621a126d38e19f4cb68da09e1760bb19e23ce8c5))
* **stremio/list:** bump public instance limit to 10 ([139d063](https://github.com/MunifTanjim/stremthru/commit/139d063db67d4f167684474ef544202f4528e1b0))
* **stremio/list:** support genre filter for trakt ([ba6d981](https://github.com/MunifTanjim/stremthru/commit/ba6d981bdefcc803157e3c223bad1f418195fecd))
* **stremio/store:** add support for alldebrid webdl ([45a2399](https://github.com/MunifTanjim/stremthru/commit/45a23994ed4d6beb3df660f88fabe36367c59bee))
* **stremio/store:** add support for premiumize webdl ([bddf3d1](https://github.com/MunifTanjim/stremthru/commit/bddf3d1d92723ebb4c95dc1546239f8d4d5f8341))
* **stremio/store:** support saved links for alldebrid webdl ([5d94655](https://github.com/MunifTanjim/stremthru/commit/5d9465567152a14f995f98df877747a126d21449))
* **stremio/torz:** add support for kitsu ids ([491a0b8](https://github.com/MunifTanjim/stremthru/commit/491a0b80281e80c15ffda06d5e5484176cb17dfe))
* **stremio/torz:** support lazy pull from peer ([46870e3](https://github.com/MunifTanjim/stremthru/commit/46870e3ca8b8296a21d77563f942509692065148))
* **torrent_info:** upgrade go-ptt and reparse everything ([17f078b](https://github.com/MunifTanjim/stremthru/commit/17f078b46ff58f249e3a57a4fdfa853dd331b92c))
* **worker:** try to properly sequence workers for anime ([2a4eae7](https://github.com/MunifTanjim/stremthru/commit/2a4eae7cc51a6080ec7cb97de71db4e1882a5198))


### Bug Fixes

* **anidb:** fix torrent map for ova/oad etc. ([ab1cf1a](https://github.com/MunifTanjim/stremthru/commit/ab1cf1a29e642662fa06b4d6c12e9389e77cde13))
* **anilist:** query list media score format consistently ([2dd6978](https://github.com/MunifTanjim/stremthru/commit/2dd69780198c78bd37f10edaa4e5cbc679f752f0))
* **animeapi:** handle error for bulk record id maps ([88e7217](https://github.com/MunifTanjim/stremthru/commit/88e7217965f834ff189e329baf7f5ef1705f0262))
* **anime:** ignore duplicates in bulk record id map ([be0431d](https://github.com/MunifTanjim/stremthru/commit/be0431d74a75a743608bd337b0229208b2cd6605))
* **store/alldebrid:** do not show folders in files list ([d18b09f](https://github.com/MunifTanjim/stremthru/commit/d18b09f61b41780c7957850b9838dbaa8c1838be))
* **store/premiumize:** do not show folders in files list ([b6e2eeb](https://github.com/MunifTanjim/stremthru/commit/b6e2eeb8f0f8b28bb83ac5f8256f3a4c6f018759))
* **store/premiumize:** ignore transfers with non magnet src in list mangets ([15e6762](https://github.com/MunifTanjim/stremthru/commit/15e6762a3964cacb0532d41b228afe98738842c2))
* **store/torbox:** detect downloading status ([28005a6](https://github.com/MunifTanjim/stremthru/commit/28005a6532ec595c5e904ad26c57b6c494dd5c32))
* **stremio/torz:** match file with absolute episode for kitsu id ([6f848f0](https://github.com/MunifTanjim/stremthru/commit/6f848f08d59b8ec6136b4685a59b71e8120701e4))
* **torrent_stream:** fix typo in error checking ([5a15613](https://github.com/MunifTanjim/stremthru/commit/5a15613650bc31de68dd4d3e265f20d4db821be6))
* **torrent_stream:** ignore files duplicate name ([ba63a59](https://github.com/MunifTanjim/stremthru/commit/ba63a593055224085690aa37c796ee599fde6302))


### Performance Improvements

* **stremio/list:** sync stale lists lazily ([0d5f738](https://github.com/MunifTanjim/stremthru/commit/0d5f7380abf6c5c00e1127710cb1eeb829c472d9))

## [0.79.3](https://github.com/MunifTanjim/stremthru/compare/0.79.2...0.79.3) (2025-06-21)


### Bug Fixes

* **anime:** return early for emtpy bulk record id maps ([c00341d](https://github.com/MunifTanjim/stremthru/commit/c00341da4347f7008e0d28a79a68932b652f7a45))
* **stremio:** show file size in default template ([848d9bb](https://github.com/MunifTanjim/stremthru/commit/848d9bb4939425395266b75a5bdc9051ff043557))

## [0.79.2](https://github.com/MunifTanjim/stremthru/compare/0.79.1...0.79.2) (2025-06-16)


### Bug Fixes

* **stremio/list:** unmarshal trakt.tv popular list response properly ([86c6e47](https://github.com/MunifTanjim/stremthru/commit/86c6e47ed2b213bed234c7e1920636c1a55258dc))

## [0.79.1](https://github.com/MunifTanjim/stremthru/compare/0.79.0...0.79.1) (2025-06-14)


### Bug Fixes

* **torznab:** add missing imdb id for search by query ([92a2b43](https://github.com/MunifTanjim/stremthru/commit/92a2b4365a9d8ea78b9002edbef30fe6a9dcdadd))

## [0.79.0](https://github.com/MunifTanjim/stremthru/compare/0.78.4...0.79.0) (2025-06-14)


### Features

* **buddy:** support lazy pull for check magnet ([cdca861](https://github.com/MunifTanjim/stremthru/commit/cdca86122dd08ac54e1585cd677ce44a9df6401a))
* **store:** skip valid subs check for request from trusted peer ([c145c1c](https://github.com/MunifTanjim/stremthru/commit/c145c1c58ecaaf733fc2f324e0776e1846ceb973))
* **worker:** keep item in queue if processor returns error ([5044130](https://github.com/MunifTanjim/stremthru/commit/50441304392a7dcd00f4e4fdbaea93c240a572dc))


### Bug Fixes

* **imdb_title:** fix typo in sqlite search ids func ([c5be5d1](https://github.com/MunifTanjim/stremthru/commit/c5be5d1ee2b1520d37f0806c3e924b2f78975222))

## [0.78.4](https://github.com/MunifTanjim/stremthru/compare/0.78.3...0.78.4) (2025-06-13)


### Bug Fixes

* **store/premiumize:** fix add magnet for cached contents ([526dc59](https://github.com/MunifTanjim/stremthru/commit/526dc598a59fe4cf7eb9448b0e1498b270b0f7c5))

## [0.78.3](https://github.com/MunifTanjim/stremthru/compare/0.78.2...0.78.3) (2025-06-11)


### Bug Fixes

* **stremio/list:** fix typo in trakt.tv popular list ([9c5e870](https://github.com/MunifTanjim/stremthru/commit/9c5e870037250372354d86c39825599af764063b))

## [0.78.2](https://github.com/MunifTanjim/stremthru/compare/0.78.1...0.78.2) (2025-06-07)


### Bug Fixes

* **torznab:** parse query param names as case-insensitive ([dc91b56](https://github.com/MunifTanjim/stremthru/commit/dc91b561e5b17be0d75ea26fa0c23ed246a8bc31))
* **torznab:** remove tt prefix from imdb attr in response ([93bbe74](https://github.com/MunifTanjim/stremthru/commit/93bbe74d114836e47c0a7d1d9b278c8a140e77ee))
* **torznab:** respect limit and offset query ([0f2f99b](https://github.com/MunifTanjim/stremthru/commit/0f2f99bea398b1f589fd790dd8ad34255e660992))
* **torznab:** use correct type for magnet uri enclosure ([44bfa49](https://github.com/MunifTanjim/stremthru/commit/44bfa494bf4d8c8992f3f62d0a8110ca82e57ef8))
* **torznab:** use proper capabilities response ([1781d15](https://github.com/MunifTanjim/stremthru/commit/1781d15c1a6354f61afaec8c1901c56cb5babcff))

## [0.78.1](https://github.com/MunifTanjim/stremthru/compare/0.78.0...0.78.1) (2025-06-07)


### Bug Fixes

* **torznab:** support imdbid without tt prefix ([57eb3b5](https://github.com/MunifTanjim/stremthru/commit/57eb3b5ea4e45f3e945488a7b56052864c173170))

## [0.78.0](https://github.com/MunifTanjim/stremthru/compare/0.77.4...0.78.0) (2025-06-07)


### Features

* **animeapi:** sync mapping dataset ([24fa5fb](https://github.com/MunifTanjim/stremthru/commit/24fa5fbe3aa2892e89ba028eecd5a75ab8ef900e))
* **kitsu:** add integration ([cb170e2](https://github.com/MunifTanjim/stremthru/commit/cb170e28b6d56c5889d206665d5a0237dea69ced))
* **stremio/list:** add mdblist watchlist example ([d35c13b](https://github.com/MunifTanjim/stremthru/commit/d35c13ba884b4cdcd0110d597b137ae8ad5a6d8d))
* **stremio/list:** support mdblist watchlist ([cca70c2](https://github.com/MunifTanjim/stremthru/commit/cca70c23b45bedfdb9f79042d4a7e813735d1d8a))
* **stremio/torz:** support p2p stream ([ad721da](https://github.com/MunifTanjim/stremthru/commit/ad721daf9b466ec2250b5b7a2c06bf4a8a76b287))


### Bug Fixes

* **config:** do not panic on non-default non-responsive http proxy ([4f92e2b](https://github.com/MunifTanjim/stremthru/commit/4f92e2bc3ad6b4b926c7049d872df061d0adc7ce))

## [0.77.4](https://github.com/MunifTanjim/stremthru/compare/0.77.3...0.77.4) (2025-06-04)


### Bug Fixes

* **anime:** fix GetIdMapsForAniList query for postgresql ([f1576dd](https://github.com/MunifTanjim/stremthru/commit/f1576ddb6cb93eb25765daa3749296652c6f707b))
* **oauth:** handle missing oauth token ([1e21726](https://github.com/MunifTanjim/stremthru/commit/1e21726fba76d1d91a08922fde23edea83955fbf))
* **stremio/list:** preserve trakt.tv urls when auth expired/revoked ([c3fdeac](https://github.com/MunifTanjim/stremthru/commit/c3fdeacc4434428cac6d7a4fa32b7def7362b0c1))
* **trakt:** fix db queries for postgresql ([70bc3ce](https://github.com/MunifTanjim/stremthru/commit/70bc3ce85623467b4d83187236968ab9d9accb25))
* **trakt:** use fallback when period is missing ([0c1809a](https://github.com/MunifTanjim/stremthru/commit/0c1809a19ce2babab60ac1c23a814aaa1abc26fb))

## [0.77.3](https://github.com/MunifTanjim/stremthru/compare/0.77.2...0.77.3) (2025-06-03)


### Bug Fixes

* **dmm_hashlist:** ignore invalid magnet hash ([0bf142e](https://github.com/MunifTanjim/stremthru/commit/0bf142e26d0f37545677b94bc9819ba315a7cdf3))
* **oauth:** fix save token query for postgresql ([a364ee4](https://github.com/MunifTanjim/stremthru/commit/a364ee4965a4370bbde01ef48ab91c2b5803ae6f))
* **store/premiumize:** fix 414 uri too long error for check magnet ([4672111](https://github.com/MunifTanjim/stremthru/commit/46721117858b47d3e88b04ffffe4599859fd6024))
* **torrent_info:** ignore invalid magnet hash ([ff6b5b0](https://github.com/MunifTanjim/stremthru/commit/ff6b5b00f62f0ef06b134677cf1f29c21aad1aa3))

## [0.77.2](https://github.com/MunifTanjim/stremthru/compare/0.77.1...0.77.2) (2025-06-02)


### Bug Fixes

* **anilist:** update months for season detection ([344ba9b](https://github.com/MunifTanjim/stremthru/commit/344ba9b32d62b0e1c3ae867abaee1230104ba44d))
* **stremio/list:** update type for mixed catalog ([e4930ae](https://github.com/MunifTanjim/stremthru/commit/e4930aeca91cc1052cdb6131880af077ba2ddb0f))

## [0.77.1](https://github.com/MunifTanjim/stremthru/compare/0.77.0...0.77.1) (2025-06-01)


### Bug Fixes

* **stremio/list:** display correct error when trakt.tv is disabled ([93f1263](https://github.com/MunifTanjim/stremthru/commit/93f1263a814d36e2aca0a588b95c78cda433a8b1))
* **stremio/list:** render list shuffle checkbox correctly ([12230c1](https://github.com/MunifTanjim/stremthru/commit/12230c158ab13b3a33329cbaba643a3a8ccec9eb))

## [0.77.0](https://github.com/MunifTanjim/stremthru/compare/0.76.0...0.77.0) (2025-05-31)


### Features

* **oauth:** add oauth http client ([e164ac5](https://github.com/MunifTanjim/stremthru/commit/e164ac5abce4d71f815c3956868e8b57a11a2224))
* **stremio/list:** add open button for list url ([3717bc1](https://github.com/MunifTanjim/stremthru/commit/3717bc163cc5cd1d51aacd7ea3ed0dd4b9172032))
* **stremio/list:** show supported services ([3131269](https://github.com/MunifTanjim/stremthru/commit/3131269b239d841afedb7c51efba9b9681823bda))
* **stremio/list:** support anilist named search lists ([733d601](https://github.com/MunifTanjim/stremthru/commit/733d601f94c3643e798027e87445849c4e850680))
* **stremio/list:** support genre filter for anilist ([4f5acac](https://github.com/MunifTanjim/stremthru/commit/4f5acac3560c80be45fe2ac1dd568082cc96b4b5))
* **stremio/list:** support shuffle per list ([a75ccff](https://github.com/MunifTanjim/stremthru/commit/a75ccfff461e7d47ef1c2d6ace840157a29afa2f))
* **stremio/list:** support trakt.tv ([2679d51](https://github.com/MunifTanjim/stremthru/commit/2679d51fb3d261204f0cfb9b7608f679da9db2a1))
* **stremio/list:** support trakt.tv recommendations ([39c098b](https://github.com/MunifTanjim/stremthru/commit/39c098b51430161f60683d39ec387ae7a9916eb6))
* **stremio/list:** support trakt.tv standard user lists ([b81fee6](https://github.com/MunifTanjim/stremthru/commit/b81fee6947280f2c155ec1d1b7186147a76a7775))


### Bug Fixes

* **anilist:** add mutex for list fetching ([d8e2fb1](https://github.com/MunifTanjim/stremthru/commit/d8e2fb18201918f7f09e6731fcf606d8dc66988e))
* **anilist:** use fallback for missing title ([08d1d76](https://github.com/MunifTanjim/stremthru/commit/08d1d76d392c7b03935ab08f2a8565b9ce5f4449))
* **anizip:** handle 404 response ([ebf7fa3](https://github.com/MunifTanjim/stremthru/commit/ebf7fa3ef1a9c98c136463b75e020a27d8949cfe))
* **stremio/list:** preserve config on error ([91341fc](https://github.com/MunifTanjim/stremthru/commit/91341fc77d1b57eff295f8d42404dee6a44b9ae2))
* **stremio/list:** use correct image for anilist poster ([bd413a6](https://github.com/MunifTanjim/stremthru/commit/bd413a6c19fe7bd7c01642abf126cd8991a6a7d6))
* **stremio/torz:** respect cached only config ([7987d93](https://github.com/MunifTanjim/stremthru/commit/7987d93afe913102d7170c74f585648303c04de1))
* **util:** handle empty RepeatJoin ([9c9e54f](https://github.com/MunifTanjim/stremthru/commit/9c9e54f485b8137ca35b5b0c3d49928afc617777))

## [0.76.0](https://github.com/MunifTanjim/stremthru/compare/0.75.0...0.76.0) (2025-05-24)


### Features

* **store/easydebrid:** handle account not premium error ([72d38c2](https://github.com/MunifTanjim/stremthru/commit/72d38c2f8162a0a720f8d45ec7f0ee51db361c26))
* **stremio/list:** fetch and use imdb title meta from mdblist ([8dd5d80](https://github.com/MunifTanjim/stremthru/commit/8dd5d805ca9d1bbd6f63954d308131038199ef6e))
* **stremio/list:** support anilist ([d0769d0](https://github.com/MunifTanjim/stremthru/commit/d0769d0c308160ee102e2221427223a6efbf422e))
* **stremio/torz:** priotize match using sid before filename for series ([73b43e8](https://github.com/MunifTanjim/stremthru/commit/73b43e8ef4371afe6f45bf5118fa37aabd6a2e80))
* **stremio/wrap:** rearrange configure form fields ([4c53e90](https://github.com/MunifTanjim/stremthru/commit/4c53e90057462779f26e6af0dca23e1f66d81993))
* **stremio/wrap:** support rpdb for catalogs ([4edcd78](https://github.com/MunifTanjim/stremthru/commit/4edcd78dd33abc7ece1711e4c941ce0b4d7b3b9a))


### Bug Fixes

* **stremio/list:** ignore mdblist items with missing id ([6c1153e](https://github.com/MunifTanjim/stremthru/commit/6c1153ea1b774389a7dd7f0e8d878e8f9032ebc4))
* **stremio/list:** resolve various data integrity issues ([a89a86d](https://github.com/MunifTanjim/stremthru/commit/a89a86d7b218268b12b0fe30c08cbcccb364b24d))
* **stremio/torz:** do not show non-video file in stream description ([abc2c15](https://github.com/MunifTanjim/stremthru/commit/abc2c1545fef84eb5e10f5d530179c1ba675f245))

## [0.75.0](https://github.com/MunifTanjim/stremthru/compare/0.74.1...0.75.0) (2025-05-20)


### Features

* **stremio/list:** dedupe lists when importing my lists ([f3e1e37](https://github.com/MunifTanjim/stremthru/commit/f3e1e37738f101e244fbf3ad2bbeba69e93c8f68))
* **stremio/list:** disable autocomplete for rpdb api key ([08cd7d7](https://github.com/MunifTanjim/stremthru/commit/08cd7d7d9457da7dd545c9bcda2e1b2e540d1034))
* **stremio/list:** improve empty lists validation ([00bebc4](https://github.com/MunifTanjim/stremthru/commit/00bebc430c13f276eabbdf796cafa198dc19a522))
* **stremio/list:** improve template for mdblist api key ([7efcc81](https://github.com/MunifTanjim/stremthru/commit/7efcc81b867da13d588d160ca4785f36d809c009))
* **stremio/list:** prepare to support multiple services ([e8bb0f1](https://github.com/MunifTanjim/stremthru/commit/e8bb0f1e0de7e68f58e2c69adb0152e208566deb))
* **stremio/list:** support custom list name ([e82d447](https://github.com/MunifTanjim/stremthru/commit/e82d447790d85d907062e3c692e0046eb894aab8))
* **stremio/list:** support saved userdata ([e0ec191](https://github.com/MunifTanjim/stremthru/commit/e0ec1912e7a82fe8d95fe02d633e471b1a297a0f))
* **stremio/sidekick:** support hiding catalog from board ([0d9cce8](https://github.com/MunifTanjim/stremthru/commit/0d9cce850f95f73b2cbcd9f738d3e4b9f430f4bb))


### Bug Fixes

* **stremio/list:** insert items for large lists in chunks ([17b67c9](https://github.com/MunifTanjim/stremthru/commit/17b67c9dc8ee04fef5784feedf05eed82f684716))

## [0.74.1](https://github.com/MunifTanjim/stremthru/compare/0.74.0...0.74.1) (2025-05-19)


### Bug Fixes

* **stremio/list:** add database migration for postgresql ([0e2dd36](https://github.com/MunifTanjim/stremthru/commit/0e2dd36d833d3a9d370848f6f40425ae82b25780))

## [0.74.0](https://github.com/MunifTanjim/stremthru/compare/0.73.3...0.74.0) (2025-05-18)


### Features

* **db:** add dialect specific Tx.Exec ([e5ceb31](https://github.com/MunifTanjim/stremthru/commit/e5ceb3172ca19366099ea23c7210b7bb03dec9a1))
* **stremio/list:** add auth ui for private instance ([d72fb22](https://github.com/MunifTanjim/stremthru/commit/d72fb2233664262567e315050f7d755faa7e591a))
* **stremio/list:** add rpdb poster support ([68ac0ed](https://github.com/MunifTanjim/stremthru/commit/68ac0ed47de4541d4095d92ff3d48fdf6db1e8b2))
* **stremio/list:** initial implementation ([4c93e24](https://github.com/MunifTanjim/stremthru/commit/4c93e24a4aa2989c0a5683a7b16d2c44961e05ab))
* **stremio/list:** support genre filter ([ccd8a87](https://github.com/MunifTanjim/stremthru/commit/ccd8a87bf1aed313e6bab66da36e33cf9db6721f))
* **stremio/list:** support mdblist import my lists ([7f294cf](https://github.com/MunifTanjim/stremthru/commit/7f294cf2e2f372e27fc011730db0812383288474))
* **stremio/list:** support shuffle ([ddb13fc](https://github.com/MunifTanjim/stremthru/commit/ddb13fc62e3b8c7cb354714f6045fc05bdd83843))
* **stremio/list:** validate mdblist api key on install ([578e3aa](https://github.com/MunifTanjim/stremthru/commit/578e3aad06f30e4023fbf08b6da89cebc00026b7))


### Bug Fixes

* **stremio/wrap:** auto-open auth modal on error ([6e0daad](https://github.com/MunifTanjim/stremthru/commit/6e0daadb810fac5a8fad01964aae87c363b1f716))

## [0.73.3](https://github.com/MunifTanjim/stremthru/compare/0.73.2...0.73.3) (2025-05-18)


### Bug Fixes

* **db:** break out of sqlite infinite retry loop ([b2ff6b6](https://github.com/MunifTanjim/stremthru/commit/b2ff6b67f41b8ab6b552e95368c84cb9b811b1c4))

## [0.73.2](https://github.com/MunifTanjim/stremthru/compare/0.73.1...0.73.2) (2025-05-17)


### Bug Fixes

* **stremio/torz:** ignore non-video files for stream ([96f25f4](https://github.com/MunifTanjim/stremthru/commit/96f25f428cb1e32a6672e83ef01306d31debdd2d))
* **stremio/wrap:** ignore non-video files for stream ([a73cafc](https://github.com/MunifTanjim/stremthru/commit/a73cafc73ecfae25193e9dc4bfeaaca124a9a0b6))

## [0.73.1](https://github.com/MunifTanjim/stremthru/compare/0.73.0...0.73.1) (2025-05-17)


### Bug Fixes

* **stremio/store:** ignore non-video files for stream ([3cc69ff](https://github.com/MunifTanjim/stremthru/commit/3cc69ffa45b9317d7db6c805d76986d97383bc21))

## [0.73.0](https://github.com/MunifTanjim/stremthru/compare/0.72.2...0.73.0) (2025-05-17)


### Features

* **store/realdebrid:** add list downloads endpoint to api client ([d6d5d3c](https://github.com/MunifTanjim/stremthru/commit/d6d5d3c2237a2a6aa9f2d43ce8941f5509c54024))
* **stremio/store:** add support for realdebrid webdl ([088af96](https://github.com/MunifTanjim/stremthru/commit/088af9624ddae3f7deea2177a5614e8275e2f977))
* **stremio/torz:** pull torrents from peer ([e41056c](https://github.com/MunifTanjim/stremthru/commit/e41056c925ffab669131cfb7fba3fa1ccf62e7ff))
* **stremio:** improve episode file matching using sid for playback ([46fd314](https://github.com/MunifTanjim/stremthru/commit/46fd31427e378fb2cb592bd4c5b67c9c29345f74))
* **stremio:** show stream proxy indicator consistently ([2aee50e](https://github.com/MunifTanjim/stremthru/commit/2aee50ea4037cb00181e8cb996ddf4031b669dd6))
* **torrent_info:** improve ListByStremId for season packs ([da36531](https://github.com/MunifTanjim/stremthru/commit/da365313254c82e6082c659ed7d6e62811b2f682))
* **torrent_info:** improve ListHashesByStremId for season packs ([7f1ae56](https://github.com/MunifTanjim/stremthru/commit/7f1ae567af35479da589280bb7cf9a3abea88eaf))


### Bug Fixes

* **stremio/sidekick:** fix modal close button ([f997f48](https://github.com/MunifTanjim/stremthru/commit/f997f48b9e88059281c1176e6f538e950d7fba00))
* **stremio/store:** clear rd downloads cache on action ([5fed2c2](https://github.com/MunifTanjim/stremthru/commit/5fed2c225a5fd705396a83ffb24ba1b58caf8b23))
* **stremio/store:** fix title detection for series episode ([bf00a78](https://github.com/MunifTanjim/stremthru/commit/bf00a78dcf4089cc0056a1ee9130670f0c87896b))
* **stremio:** resolve missing early return for errors ([7539fcd](https://github.com/MunifTanjim/stremthru/commit/7539fcdcc927b390f586af70ad9416f7f71b0b1c))
* **worker:** resolve torrent pusher memory leak ([6d6aaa9](https://github.com/MunifTanjim/stremthru/commit/6d6aaa91a24e9bfe741b8581bbcbe470a771df62))


### Performance Improvements

* **torrent_stream:** tweak pull torrent frequency ([6f538b5](https://github.com/MunifTanjim/stremthru/commit/6f538b5188863e569d41a8961ae11035e45efa3a))

## [0.72.2](https://github.com/MunifTanjim/stremthru/compare/0.72.1...0.72.2) (2025-05-16)


### Bug Fixes

* **stremio:** handle empty template ([6fb1632](https://github.com/MunifTanjim/stremthru/commit/6fb1632066d72f0bcf660b1544a74c358c40cd17))
* **util:** fix panic recovery ([805a952](https://github.com/MunifTanjim/stremthru/commit/805a9529774caefc655e832aeb953efff90f3674))
* **util:** handle nil error in panic recovery ([a789366](https://github.com/MunifTanjim/stremthru/commit/a789366bf7a46b66b8344f4ddcbe1398b7219d0a))

## [0.72.1](https://github.com/MunifTanjim/stremthru/compare/0.72.0...0.72.1) (2025-05-16)


### Bug Fixes

* **stremio/transformer:** add panic recovery for template exec ([31845df](https://github.com/MunifTanjim/stremthru/commit/31845df415e2783cd879ebc1db6163a84d6bc8ff))

## [0.72.0](https://github.com/MunifTanjim/stremthru/compare/0.71.0...0.72.0) (2025-05-15)


### Features

* **imdb_title:** support incremental sync ([d581386](https://github.com/MunifTanjim/stremthru/commit/d581386b9d2dd6c4de918fbb0c2ceecc05b262a6))
* **store/torbox:** add webdl endpoints to api client ([6e0e97f](https://github.com/MunifTanjim/stremthru/commit/6e0e97f47f20bc8b0a8b328b4dc45f670e698882))
* **stremio/sidekick:** increase session duration to 7 days ([4ec0c91](https://github.com/MunifTanjim/stremthru/commit/4ec0c918effef410fa814d5105d898b566a2cf22))
* **stremio/store:** add support for torbox webdl ([2f21977](https://github.com/MunifTanjim/stremthru/commit/2f2197787b757713683f63a03285b917c92512d6))
* **stremio/store:** make webdl opt-in ([d98dc94](https://github.com/MunifTanjim/stremthru/commit/d98dc944384c63057598ddd8b2d268c1de578bad))
* **stremio/torz:** initial implementation ([3bf342b](https://github.com/MunifTanjim/stremthru/commit/3bf342bbd1bc972e418ca4ad457bd9f5b8f35a83))
* **stremio:** do not show disabled addons in ui ([b1fd301](https://github.com/MunifTanjim/stremthru/commit/b1fd301251edf30a7ed08f6de91ebbe05c54c5ec))
* **stremio:** share admin authorization across addons ([19b2e01](https://github.com/MunifTanjim/stremthru/commit/19b2e01d45989e488e3d603d8db131474512e3b2))
* **torrent_info:** add parse method ([5705972](https://github.com/MunifTanjim/stremthru/commit/5705972718c4bc8d00494d76a80ea58dd318bdb9))
* **torrent_info:** upgrade go-ptt ([a6563e6](https://github.com/MunifTanjim/stremthru/commit/a6563e6856ccee72523b1ea447ab47bf2b117129))


### Bug Fixes

* **buddy:** handle upstream check manget limit ([0ae3a1d](https://github.com/MunifTanjim/stremthru/commit/0ae3a1ddffb58872f714764b74df5afe2b0f15ff))
* **store/torbox:** track uncached magnet in local db ([b7283c1](https://github.com/MunifTanjim/stremthru/commit/b7283c12004fd21d3c389c07e36b1fef7b34c55c))
* **stremio:** resolve some issues with transformer ([52aea2b](https://github.com/MunifTanjim/stremthru/commit/52aea2b74eb83d549cf64fc408b1d2a85bdc40e1))
* **torrent_stream:** ignore file with empty name ([c8295bf](https://github.com/MunifTanjim/stremthru/commit/c8295bf3137960111362df491bfd33029f1bde19))

## [0.71.0](https://github.com/MunifTanjim/stremthru/compare/0.70.10...0.71.0) (2025-05-10)


### Features

* **config:** add store client user agent ([84d8fe8](https://github.com/MunifTanjim/stremthru/commit/84d8fe86c334de82a13786c5c8264684b14fb997))
* **config:** allow unsetting peer uri ([07a96eb](https://github.com/MunifTanjim/stremthru/commit/07a96eb24581b35b4cf1a29eb6adc51d4ad59dd7))
* **config:** show details about tunnel ips ([58d8677](https://github.com/MunifTanjim/stremthru/commit/58d8677d538510c14a2c1ed6ac6694145b4ee5e8))
* **magnet_cache:** update stale time ([23f0ed1](https://github.com/MunifTanjim/stremthru/commit/23f0ed19f6f05405816bf7184fd9cd0b0f16febd))
* **proxy:** accept explicit filename for url ([21e104e](https://github.com/MunifTanjim/stremthru/commit/21e104efa61114482b94ae13327fc50f03504e28))
* **stremio/sidekick:** support renaming catalogs ([d746ac5](https://github.com/MunifTanjim/stremthru/commit/d746ac5744c8d52b2438da76e121fadf900dfd35))
* **stremio/store:** support hiding catalogs ([cd4bbb9](https://github.com/MunifTanjim/stremthru/commit/cd4bbb9956254688274d4962e46b474182c7ece0))
* **stremio/store:** support hiding streams ([cd5208e](https://github.com/MunifTanjim/stremthru/commit/cd5208eb23b25a9769a3ec094494bc75d446464c))
* **stremio/wrap:** document default stream sort config ([3eaa265](https://github.com/MunifTanjim/stremthru/commit/3eaa265b9e71686120698af57143cb1f6a2ae74f))
* **stremio:** revamp stream transformer ([0419abe](https://github.com/MunifTanjim/stremthru/commit/0419abebdc90d3840029589969ab5cb4e42c2716))


### Bug Fixes

* **stremio/wrap:** fix regression for resolution sort ([969522d](https://github.com/MunifTanjim/stremthru/commit/969522d3dba9e7912654f7a4f153359799e22bbc))
* **util:** fix ToSize conversion ([f485614](https://github.com/MunifTanjim/stremthru/commit/f48561496c5ceee31540ff87600a2438d44039fa))

## [0.70.10](https://github.com/MunifTanjim/stremthru/compare/0.70.9...0.70.10) (2025-05-06)


### Bug Fixes

* **stremio/sidekick:** extract disabled addon manifest url correctly ([005051a](https://github.com/MunifTanjim/stremthru/commit/005051a8766dfe240ea4b2414209bc8b0dd865b6))

## [0.70.9](https://github.com/MunifTanjim/stremthru/compare/0.70.8...0.70.9) (2025-05-05)


### Bug Fixes

* **stremio/wrap:** stop showing uncached content for easydebrid ([082c2cb](https://github.com/MunifTanjim/stremthru/commit/082c2cbbb8ade4da5b9ed0e870774ea0ca8f2213))

## [0.70.8](https://github.com/MunifTanjim/stremthru/compare/0.70.7...0.70.8) (2025-05-04)


### Bug Fixes

* **stremio/wrap:** fix typo in store limit check ([741ec4d](https://github.com/MunifTanjim/stremthru/commit/741ec4d541331612edf834bdb7a2a4d253855f17))

## [0.70.7](https://github.com/MunifTanjim/stremthru/compare/0.70.6...0.70.7) (2025-05-04)


### Bug Fixes

* **proxy:** move away from problematic Proxy-Authorization header ([845affd](https://github.com/MunifTanjim/stremthru/commit/845affdc0f07bec1ef6afab73d586dad75d41d64))

## [0.70.6](https://github.com/MunifTanjim/stremthru/compare/0.70.5...0.70.6) (2025-05-04)


### Bug Fixes

* **proxy:** accept req_headers for each url separately ([404a6bc](https://github.com/MunifTanjim/stremthru/commit/404a6bca85a9e0f99c6f9fbc72c4fa1fc9515f97))
* **proxy:** redact token in query param for request logs ([3e1e74e](https://github.com/MunifTanjim/stremthru/commit/3e1e74e6887122894dd1ace0dd40f4b4015f7ab1))

## [0.70.5](https://github.com/MunifTanjim/stremthru/compare/0.70.4...0.70.5) (2025-05-03)


### Bug Fixes

* **worker:** fix torrent_parser crash when dmm_hashlist is disabled ([9539c83](https://github.com/MunifTanjim/stremthru/commit/9539c8335c11c136a064f53ef19d8453f49a521b))

## [0.70.4](https://github.com/MunifTanjim/stremthru/compare/0.70.3...0.70.4) (2025-05-03)


### Bug Fixes

* **torrent_info:** upgrade go-ptt ([7472a07](https://github.com/MunifTanjim/stremthru/commit/7472a076fa8b91ca685b79fe9f634223c55f9459))
* **torznab:** do not send error for empty Search result ([b93aca6](https://github.com/MunifTanjim/stremthru/commit/b93aca67fe96a67043b64e0fa3359a042ec9db0c))

## [0.70.3](https://github.com/MunifTanjim/stremthru/compare/0.70.2...0.70.3) (2025-05-03)


### Bug Fixes

* **db:** escape double quote in PrepareFTS5Query ([944a165](https://github.com/MunifTanjim/stremthru/commit/944a165c6a5917f0ec1cc18046fbf087865dc40a))

## [0.70.2](https://github.com/MunifTanjim/stremthru/compare/0.70.1...0.70.2) (2025-05-03)


### Bug Fixes

* **torrent_info:** fix GetUnmappedHashes to only include parsed ones ([111fb56](https://github.com/MunifTanjim/stremthru/commit/111fb56019f9ffa801c2fb11edc58379caded6e1))

## [0.70.1](https://github.com/MunifTanjim/stremthru/compare/0.70.0...0.70.1) (2025-05-03)


### Bug Fixes

* **imdb_title:** fix SearchIds query for sqlite ([c8a9924](https://github.com/MunifTanjim/stremthru/commit/c8a9924a0b17915541b06f0e1e99f02f80bdadc8))

## [0.70.0](https://github.com/MunifTanjim/stremthru/compare/0.69.0...0.70.0) (2025-05-02)


### Features

* **config:** add config for data directory ([3f1cb0a](https://github.com/MunifTanjim/stremthru/commit/3f1cb0a5420ff6db2f21018c633c84c580df1b9e))
* **config:** add config to toggle specific feature ([0e54c2e](https://github.com/MunifTanjim/stremthru/commit/0e54c2e27615fe34acfe64ae4dcfba40c5a0deb8))
* **config:** add STREMTHRU_ENV config ([a4f8656](https://github.com/MunifTanjim/stremthru/commit/a4f86569ea9c0487f1cc27ff998b4edf40345624))
* **config:** merge STREMTHRU_STREMIO_ADDON into STREMTHRU_FEATURE ([3115fd6](https://github.com/MunifTanjim/stremthru/commit/3115fd6d216eaee5ece61594d17c8a7803902ade))
* **db:** do dialect detection eagerly at top level ([3e33088](https://github.com/MunifTanjim/stremthru/commit/3e33088b1e2ededf0aed30eff8d38f9c1b2a70be))
* **db:** increase sqlite busy timeout to 5s ([5667061](https://github.com/MunifTanjim/stremthru/commit/5667061524d9d12631d21c960eb887ccaa14fe18))
* **db:** retry Exec for sqlite3 busy error ([91f786b](https://github.com/MunifTanjim/stremthru/commit/91f786b1c5821c24d1e94f27e1d60de8bd291c49))
* **dmm_hashlist:** introduce dmm hashlist ([2f40853](https://github.com/MunifTanjim/stremthru/commit/2f408537165a65596803e637555ba2ddaf5755e7))
* **experiment:** add exclude_source param for zilean torrents endpoint ([33663ba](https://github.com/MunifTanjim/stremthru/commit/33663bafac005ca8a324d6ce0e53e3bf6ec2a3ec))
* **imdb_title:** add SearchIds function ([3c64469](https://github.com/MunifTanjim/stremthru/commit/3c644692572ef848630d57fb4a0831298b237e10))
* **imdb_title:** introduce imdb title ([c0d08ad](https://github.com/MunifTanjim/stremthru/commit/c0d08adaa7fd26ec80dd8a26aed6895f399b55da))
* **premiumize:** utilize torrent_info for name and size ([c9ed305](https://github.com/MunifTanjim/stremthru/commit/c9ed3054c3493714943437c5e4af0b8599a4be70))
* **proxy:** add endpoint to proxify links ([8db6b7c](https://github.com/MunifTanjim/stremthru/commit/8db6b7cebc5726a525d9c57fafcbe9f58173aa28))
* **proxy:** revamp endpoints ([20b01e7](https://github.com/MunifTanjim/stremthru/commit/20b01e728b74d7aa200d6370d5b165eb9fb4677f))
* **proxy:** support proxy link without encryption ([ef3c87a](https://github.com/MunifTanjim/stremthru/commit/ef3c87a912cf0b958ff060d3bfe6d3dff40e28bb))
* **shared/server:** respond for OPTIONS method in CORS middleware ([40c4e76](https://github.com/MunifTanjim/stremthru/commit/40c4e76034a2281f0b486d04c35057b169ad307f))
* **shared:** strip ip headers from req for proxy response ([aab82eb](https://github.com/MunifTanjim/stremthru/commit/aab82ebf3a738f730e1668e54e59ba331798e6b4))
* **shared:** support CreateProxyLink without expiration ([8e5450e](https://github.com/MunifTanjim/stremthru/commit/8e5450e7c42473b246f82c59796fe61a457c9149))
* **store/alldebrid:** update error codes ([6cdd911](https://github.com/MunifTanjim/stremthru/commit/6cdd9117debd2ce0e4582a3c50cb6c4a59976197))
* **store/debridlink:** update api client for latest updates ([c113560](https://github.com/MunifTanjim/stremthru/commit/c113560a302b5cdbdeb79d3c3f8c0a41ce33d3bc))
* **store/offcloud:** improve ListMagnets to go past first page ([e1e7876](https://github.com/MunifTanjim/stremthru/commit/e1e78769202fb3c357a4a6b5c8608c5d8842db52))
* **stremio/wrap:** log addon hostname for failed fetch streams ([eee0c1a](https://github.com/MunifTanjim/stremthru/commit/eee0c1a37506fa6d03edbe8f8ef646a911caf510))
* **stremio:** add support for semi-official verification ([154678e](https://github.com/MunifTanjim/stremthru/commit/154678ee6be022eb33c9ca792f1b67907c7845e7))
* **torrent_info:** update missing category in imdb torrent mapper worker ([4459aa8](https://github.com/MunifTanjim/stremthru/commit/4459aa8a962ae5583c36113382e904959636b828))
* **torrent_info:** use imdb torrent map for ListByStremId ([b182602](https://github.com/MunifTanjim/stremthru/commit/b18260255cc7ccbc79652eafe44aea2abaed32ad))
* **torznab:** add api endpoint ([0aa8c81](https://github.com/MunifTanjim/stremthru/commit/0aa8c8125d8c070a1d4112c38237bf680aa7bc00))
* **torznab:** support text search ([de7c401](https://github.com/MunifTanjim/stremthru/commit/de7c401297393ab1c8cc0557630c076588327011))
* **worker/store_crawler:** asynchronously crawl store when necessary ([c06215f](https://github.com/MunifTanjim/stremthru/commit/c06215fef9b844f549cc1c6dd88fe21a99a93ecf))
* **worker/torrent_parser:** do all unparsed items at once ([1f1112b](https://github.com/MunifTanjim/stremthru/commit/1f1112bbbbcb1287b6d5cd2a386978247865480a))
* **worker:** add mutual exclusion conditions for workers ([870c35d](https://github.com/MunifTanjim/stremthru/commit/870c35db169325b26b50ee23eb5d8ea21be297f6))
* **worker:** do not run sync_dmm_hashlist and torrent_parser together ([3004222](https://github.com/MunifTanjim/stremthru/commit/30042221946bc9864c58260d8955380191ad6cb2))
* **worker:** improve panic recovery ([7a1dcb9](https://github.com/MunifTanjim/stremthru/commit/7a1dcb90ea5dabb6b9613b1f6bb76333d6e7ab31))
* **worker:** map imdb tid to torrent hash ([723ed24](https://github.com/MunifTanjim/stremthru/commit/723ed24b4473c5bcd37e7fbdad1fc1c09ae74492))


### Bug Fixes

* **stremio/wrap:** decouple extractor from template ([9a59f9d](https://github.com/MunifTanjim/stremthru/commit/9a59f9d316b5802bfb8ae5c2c1cb0b8d5d364608))
* **stremio:** handle bad data type in Meta and MetaVideo ([c3381db](https://github.com/MunifTanjim/stremthru/commit/c3381db0d3464ae50ce311ea837486e9a3d03b4a))
* **stremio:** handle non-existent saved userdata id gracefully ([d1a0738](https://github.com/MunifTanjim/stremthru/commit/d1a07383cf16b55db5e873b1d979abdc0942405c))
* **torrent_info:** correct query in ListByStremId for series ([7ed8dde](https://github.com/MunifTanjim/stremthru/commit/7ed8dde36595604fb4bd513c4c0fc7626990b9d6))
* **worker/torrent_parser:** update go-ptt ([925b430](https://github.com/MunifTanjim/stremthru/commit/925b430638b46e9fd169390c3169f0fdc55d7ca6))
* **worker:** resolve nil pointer issue for JobTracker ([c66bea7](https://github.com/MunifTanjim/stremthru/commit/c66bea7e49a29b3fc447a2afbde8f4851f498483))


### Performance Improvements

* **stremio/store:** fetch streams in parallel ([2698c22](https://github.com/MunifTanjim/stremthru/commit/2698c2227bcbde5c0fb544f3973e3e1f5f9694bb))
* **stremio/store:** optimize meta fetching ([0eb4006](https://github.com/MunifTanjim/stremthru/commit/0eb4006517e7cd7da95c32bf8dc07f86fab00ef6))

## [0.69.0](https://github.com/MunifTanjim/stremthru/compare/0.68.1...0.69.0) (2025-04-23)


### Features

* **store:** log peer token validation failure ([bb1d774](https://github.com/MunifTanjim/stremthru/commit/bb1d774f7db4e166f8fa90a980b13707b50ae4f8))
* **stremio/sidekick:** display addon logo ([170e892](https://github.com/MunifTanjim/stremthru/commit/170e89274eaad065646c5f13254a9efb94495cfb))
* **stremio/sidekick:** support modifying logo ([8dee0a1](https://github.com/MunifTanjim/stremthru/commit/8dee0a1ab60dc66087b94177eb06c3a6a1d28bcf))
* **stremio/store:** add behaviorHints for streams ([42c2f15](https://github.com/MunifTanjim/stremthru/commit/42c2f155ce23416e0a04b577be146ba88ccd3118))
* **torrent_info:** support no_missing_size query param ([d6a4b89](https://github.com/MunifTanjim/stremthru/commit/d6a4b8962731241ea28d0b1100dbeb2d4474408f))


### Bug Fixes

* **core/error:** consistently add .request_id ([db7179b](https://github.com/MunifTanjim/stremthru/commit/db7179bf9da4258c45c8bba801086943eae62bf6))
* **core/error:** make .status_code consistent w/ .code ([84fd115](https://github.com/MunifTanjim/stremthru/commit/84fd115ab41ae19ba36a3d5fe81d4b5b1510eede))
* **store/torbox:** deal with inconsistent data type for error ([3f937df](https://github.com/MunifTanjim/stremthru/commit/3f937df3acc0dfae06917b306bf6f35447701996))
* **stremio/store:** explicitly set posterShape for catalog items ([58c3098](https://github.com/MunifTanjim/stremthru/commit/58c3098db56658f43313d934095254fc859625ae))
* **stremio/wrap:** handle empty store config gracefully ([f8902b3](https://github.com/MunifTanjim/stremthru/commit/f8902b3b083a5f595568d8f1e97518c2e020589b))
* **stremio:** remove stray event listener in htmx-modal ([dc29065](https://github.com/MunifTanjim/stremthru/commit/dc2906503ed1ac289df6aabb7077a2adc9a9fcdb))
* **stremio:** update type for MetaVideo.Rating ([8dcb423](https://github.com/MunifTanjim/stremthru/commit/8dcb423baa372f8e85cb43f03a7860f78cdcac26))
* **worker:** tweak torrent_pusher sid ([041808e](https://github.com/MunifTanjim/stremthru/commit/041808e07e567c4e63a3be154e0f02ca119bb61e))

## [0.68.1](https://github.com/MunifTanjim/stremthru/compare/0.68.0...0.68.1) (2025-04-22)


### Bug Fixes

* **torrent_info:** refine pull query ([7b6253d](https://github.com/MunifTanjim/stremthru/commit/7b6253d923924e893d5e65a6af4d3e35936ebf6a))

## [0.68.0](https://github.com/MunifTanjim/stremthru/compare/0.67.2...0.68.0) (2025-04-21)


### Features

* **store/torbox:** add usenet endpoints to api client ([80a2c79](https://github.com/MunifTanjim/stremthru/commit/80a2c798ad2c81001e975af3eb28be1cc3142c63))
* **store/torbox:** forward client ip ([6a42eea](https://github.com/MunifTanjim/stremthru/commit/6a42eea6f00841b5e592bc0954330b70a6b7966a))
* **stremio/store:** add support for torbox usenet ([5a4c9eb](https://github.com/MunifTanjim/stremthru/commit/5a4c9eb50b90de4a67a42125956502e0e05f3ea0))
* **stremio/usenet:** add torbox support ([51a6fa3](https://github.com/MunifTanjim/stremthru/commit/51a6fa302667f2ee1b861d7b777e9d41df8b4f8f))
* **stremio/wrap:** support copying saved userdata ([bfea0d5](https://github.com/MunifTanjim/stremthru/commit/bfea0d5decc0ad2460b0121011e3bcb562aab496))
* **torrent_info:** add endpoint for stats ([4e51c40](https://github.com/MunifTanjim/stremthru/commit/4e51c403d1f4ac76d4dc3a295ad15f7ef064e4f2))


### Bug Fixes

* **shared:** do not use url base as filename if missing extension ([1383686](https://github.com/MunifTanjim/stremthru/commit/13836868b7f663ab606360f1161280920641d9d9))
* **store/torbox:** fix total_items for list magnets ([c1d50d4](https://github.com/MunifTanjim/stremthru/commit/c1d50d4d3e9057dcbe19ad68b4b9ce9eff9140ac))

## [0.67.2](https://github.com/MunifTanjim/stremthru/compare/0.67.1...0.67.2) (2025-04-18)


### Bug Fixes

* **stremio/wrap:** fix stream endpoint for imdb ids ([4e6a702](https://github.com/MunifTanjim/stremthru/commit/4e6a702581c3826ebee5b04b03a932a5f74fade5))
* **torrent_info:** decrease trust for torrent title from torbox ([b7ef712](https://github.com/MunifTanjim/stremthru/commit/b7ef712853bc43e4c1db233b6a27e30d68d9a189))

## [0.67.1](https://github.com/MunifTanjim/stremthru/compare/0.67.0...0.67.1) (2025-04-18)


### Bug Fixes

* **stremio/wrap:** handle missing fields in built-in mediafusion extractor ([3541c31](https://github.com/MunifTanjim/stremthru/commit/3541c31e4319cb448451c3f0879612aa2c6421f0))

## [0.67.0](https://github.com/MunifTanjim/stremthru/compare/0.66.3...0.67.0) (2025-04-18)


### Features

* **experiment:** add torrents endpoint for zilean ingestion ([2a9a6e9](https://github.com/MunifTanjim/stremthru/commit/2a9a6e92ad6af28a00d0c355f68b3af52a57fb90))
* **stremio/wrap:** support empty extractor even with template ([084e0b8](https://github.com/MunifTanjim/stremthru/commit/084e0b888eb0b7c28973297f550433f367c5e8ff))


### Bug Fixes

* **stremio/wrap:** make default template consistent ([c461e9c](https://github.com/MunifTanjim/stremthru/commit/c461e9c043057b0ac8654d68519f7550191b68fb))

## [0.66.3](https://github.com/MunifTanjim/stremthru/compare/0.66.2...0.66.3) (2025-04-18)


### Bug Fixes

* **stremio/store:** support deprecated id format ([3ced695](https://github.com/MunifTanjim/stremthru/commit/3ced6952e12e174bb3185ccba48b08fff1f96d5b))

## [0.66.2](https://github.com/MunifTanjim/stremthru/compare/0.66.1...0.66.2) (2025-04-18)


### Bug Fixes

* **stremio/store:** fix id parser for backward compatibility ([146c78d](https://github.com/MunifTanjim/stremthru/commit/146c78d65aa6a8710211714c99b0fd71ef41c33c))

## [0.66.1](https://github.com/MunifTanjim/stremthru/compare/0.66.0...0.66.1) (2025-04-18)


### Bug Fixes

* **stremio/store:** add compatibility for older installation ([b69f905](https://github.com/MunifTanjim/stremthru/commit/b69f905977fc991655192103edbd1f9acd628c6f))

## [0.66.0](https://github.com/MunifTanjim/stremthru/compare/0.65.1...0.66.0) (2025-04-17)


### Features

* **store/premiumize:** improve error code detection ([1585318](https://github.com/MunifTanjim/stremthru/commit/1585318085783119fe9436cce4214b8e33fccc11))
* **stremio/store:** add fallback for parsed title ([7250851](https://github.com/MunifTanjim/stremthru/commit/725085197f98216865ccda50d091246075fc55e3))
* **stremio/store:** support multi store for st ([9ef6b37](https://github.com/MunifTanjim/stremthru/commit/9ef6b37bd0d238ca25841e9081ed23535408868f))


### Bug Fixes

* **store/alldebrid:** remove pointer from slice field ([0a1cbce](https://github.com/MunifTanjim/stremthru/commit/0a1cbce31a66bd8e0121c827a74123e1a0376d04))
* **torrent_info:** update go-ptt ([bfd57be](https://github.com/MunifTanjim/stremthru/commit/bfd57beca08d80460463f76af37dab12cbfaa7db))

## [0.65.1](https://github.com/MunifTanjim/stremthru/compare/0.65.0...0.65.1) (2025-04-17)


### Bug Fixes

* **torrent_stream:** fix query for GetStremIdByHashes ([115530e](https://github.com/MunifTanjim/stremthru/commit/115530e3e0300cbf13c7967afdc08f79fac031e2))

## [0.65.0](https://github.com/MunifTanjim/stremthru/compare/0.64.1...0.65.0) (2025-04-16)


### Features

* **torrent_info:** set up sharing ([a5f1e79](https://github.com/MunifTanjim/stremthru/commit/a5f1e79feaab76c08f87281bf0c341ecf5986e67))


### Bug Fixes

* **stremio/sidekick:** do not set configurable on reload ([a3d11fe](https://github.com/MunifTanjim/stremthru/commit/a3d11fe20b3241426b5c1b0dd0482d1ef8bc435b))
* **stremio:** normalize manifest url sceheme correctly ([2dbae6b](https://github.com/MunifTanjim/stremthru/commit/2dbae6b90d6e626a387fe381fa5b9ca970834d6c))

## [0.64.1](https://github.com/MunifTanjim/stremthru/compare/0.64.0...0.64.1) (2025-04-16)


### Bug Fixes

* **buddy:** skip bulk track for empty list ([44b90e6](https://github.com/MunifTanjim/stremthru/commit/44b90e61d2545227007659ba3d587876d3085c8a))
* **torrent_stream:** fix sql query to record streams ([2091966](https://github.com/MunifTanjim/stremthru/commit/2091966330c4d0268e3bb78ec300684e5ee488e6))

## [0.64.0](https://github.com/MunifTanjim/stremthru/compare/0.63.0...0.64.0) (2025-04-15)


### Features

* **store/pikpak:** add size to list magnet response when available ([bf94d30](https://github.com/MunifTanjim/stremthru/commit/bf94d30bfc579fcec1cc0dea96dc5e6bfdb2c8d3))
* **store/pikpak:** sort list magnet response by .addedAt ([ae7d37b](https://github.com/MunifTanjim/stremthru/commit/ae7d37bb91cb8fc3f6feba78d79df7eacde03aa5))
* **stremio/store:** add title, year, date in meta preview description ([f2fdd6f](https://github.com/MunifTanjim/stremthru/commit/f2fdd6fc0369e53d6cdf906bdc6e3af6d0e4435d))
* **stremio/store:** allow episode number without season ([887a00b](https://github.com/MunifTanjim/stremthru/commit/887a00b55a4e83ddec1466f73238d973653da7f9))
* **stremio/store:** always set parsed season and episode for videos ([494651a](https://github.com/MunifTanjim/stremthru/commit/494651a04bb5f43a7726f1a15f33ef8bd8e9448f))
* **stremio/store:** hide non-video files ([5eaba46](https://github.com/MunifTanjim/stremthru/commit/5eaba465d96a387ab4bff5801af6467d4217f770))
* **stremio/store:** increase catalog items cache time to 10m ([422e815](https://github.com/MunifTanjim/stremthru/commit/422e81576e9561c28f71a678625e678a0fce22ff))
* **torrent_info:** discard extracted data only for empty hash ([c73d9aa](https://github.com/MunifTanjim/stremthru/commit/c73d9aa8431ae48e7ab980bbf343adb9e9071789))
* **torrent_info:** extract data from mediafusion ([35f2d9f](https://github.com/MunifTanjim/stremthru/commit/35f2d9f81a651e7b832e7c519d908c4b2f1a8e19))


### Bug Fixes

* **config:** use default peer uri only if buddy uri is empty ([802c92b](https://github.com/MunifTanjim/stremthru/commit/802c92bf0b7c24320e4a604e0a9494da1fc92fbf))
* **torrent_info:** extract filename from title for torrentio correctly ([fb7cbcf](https://github.com/MunifTanjim/stremthru/commit/fb7cbcf2ee457310c9c10aeae626c40bf979b8c8))


### Performance Improvements

* **stremio/store:** cache response for fetch meta ([a9b14c7](https://github.com/MunifTanjim/stremthru/commit/a9b14c73c4d1ad0949d341c5641d50ee7d3060ef))

## [0.63.0](https://github.com/MunifTanjim/stremthru/compare/0.62.8...0.63.0) (2025-04-13)


### Features

* **store/debridlink:** forward client ip ([6561375](https://github.com/MunifTanjim/stremthru/commit/6561375509013908bec9588405e00f52388cc969))
* **stremio/store:** integrate directly into movie streams ([e632e17](https://github.com/MunifTanjim/stremthru/commit/e632e179bda3b73dec7575085dc7b292fe3034fb))
* **stremio/store:** integrate directly into series streams ([b82e978](https://github.com/MunifTanjim/stremthru/commit/b82e978fc6f2c841cdb44677373b30c1856f2783))
* **stremio/store:** support cinemeta metadata ([08305ee](https://github.com/MunifTanjim/stremthru/commit/08305eedf16a1567cce4b338cccbaa1a778788e7))
* **stremio/store:** support cinemeta metadata for series episodes ([ff100b2](https://github.com/MunifTanjim/stremthru/commit/ff100b28bf91cf935cef54b1f3ee69497435b06e))
* **stremio/store:** update catalog search strategy ([ffa6487](https://github.com/MunifTanjim/stremthru/commit/ffa6487a9b4630060e79cfec4df347ca028b182c))
* **stremio/store:** update templates for data ([d17cca7](https://github.com/MunifTanjim/stremthru/commit/d17cca783fce07e68eb0b618e26a604811816c20))


### Bug Fixes

* **stremio/store:** fix back button behavior ([cffba87](https://github.com/MunifTanjim/stremthru/commit/cffba87fd5b8f4cdcdad4557493c52fd54ee16cf))

## [0.62.8](https://github.com/MunifTanjim/stremthru/compare/0.62.7...0.62.8) (2025-04-11)


### Bug Fixes

* **torrent_info:** upgrade go-ptt ([04cc99b](https://github.com/MunifTanjim/stremthru/commit/04cc99bd4080439031b140f965999a426e9b93e8))

## [0.62.7](https://github.com/MunifTanjim/stremthru/compare/0.62.6...0.62.7) (2025-04-11)


### Bug Fixes

* **torrent_info:** upgrade go-ptt ([0654663](https://github.com/MunifTanjim/stremthru/commit/0654663dd7cf912db2fa2c142ad012e4ea3081ad))

## [0.62.6](https://github.com/MunifTanjim/stremthru/compare/0.62.5...0.62.6) (2025-04-11)


### Bug Fixes

* **torrent_info:** extract torrent info before transform ([89ec613](https://github.com/MunifTanjim/stremthru/commit/89ec613b6cae5e610ffd120d82385e01ed824746))

## [0.62.5](https://github.com/MunifTanjim/stremthru/compare/0.62.4...0.62.5) (2025-04-11)


### Bug Fixes

* **torrent_info:** log warning for failed to parse title ([21b74f4](https://github.com/MunifTanjim/stremthru/commit/21b74f400664791f0a534be0c9f419057b300cf8))

## [0.62.4](https://github.com/MunifTanjim/stremthru/compare/0.62.3...0.62.4) (2025-04-11)


### Bug Fixes

* **torrent_info:** discard bad torrent titles ([8ebd750](https://github.com/MunifTanjim/stremthru/commit/8ebd750cec6ce1fca0e213293797246035abb296))

## [0.62.3](https://github.com/MunifTanjim/stremthru/compare/0.62.2...0.62.3) (2025-04-11)


### Bug Fixes

* **torrent_info:** handle worker panic ([7748c97](https://github.com/MunifTanjim/stremthru/commit/7748c976bb3030eded9e1ef63d175a127f4932f1))

## [0.62.2](https://github.com/MunifTanjim/stremthru/compare/0.62.1...0.62.2) (2025-04-11)


### Bug Fixes

* upgrade Dockerfile golang version ([8767378](https://github.com/MunifTanjim/stremthru/commit/87673783ae0bf633f75721adfc0434b738fd6a0b))

## [0.62.1](https://github.com/MunifTanjim/stremthru/compare/0.62.0...0.62.1) (2025-04-11)


### Bug Fixes

* **store:** restore compatibility for older downstream version ([0e8923a](https://github.com/MunifTanjim/stremthru/commit/0e8923ab73a6cf46f4fe9014c3de6e033d8569ce))

## [0.62.0](https://github.com/MunifTanjim/stremthru/compare/0.61.1...0.62.0) (2025-04-11)


### Features

* make torrent_info and torrent_stream robust ([6a0aafc](https://github.com/MunifTanjim/stremthru/commit/6a0aafceaba5fd747c97f47bf0f38344dfab84e8))
* **store:** include magnet total size in response ([0230cc2](https://github.com/MunifTanjim/stremthru/commit/0230cc2c64e1cd1c47062cfa1398b3c1f267290a))
* **stremio/wrap:** add built-in peerflix extractor ([fc81408](https://github.com/MunifTanjim/stremthru/commit/fc814086f677e05bd2f08b60632e635e1aeefafb))
* **stremio/wrap:** improve built-in torrentio extractor ([91b2307](https://github.com/MunifTanjim/stremthru/commit/91b2307386b2e52f9c2f37120663c97e45708746))
* **stremio/wrap:** tag strem id for matched file ([0a4df3c](https://github.com/MunifTanjim/stremthru/commit/0a4df3c6713be92b39cf9a59d75b86258a955d27))
* **torrent_info:** add debug torrents endpoint ([173d10a](https://github.com/MunifTanjim/stremthru/commit/173d10a289027908bdfbded191a6773dc707cbba))
* **torrent_info:** collect torrent info from store operations ([5985d65](https://github.com/MunifTanjim/stremthru/commit/5985d65f5572908196c0d6ef41588e355ec69df6))
* **torrent_info:** collect torrent info from stremio/store ([0afc8e7](https://github.com/MunifTanjim/stremthru/commit/0afc8e732b7d11d7c17bf4d81c3139b05b7c81ef))
* **torrent_info:** collect torrent info from stremio/wrap ([bc5296f](https://github.com/MunifTanjim/stremthru/commit/bc5296f9b5dbb61c6b2111cdf285ee0ac16e1366))
* **torrent_info:** try to parse title at regular interval ([ca82daa](https://github.com/MunifTanjim/stremthru/commit/ca82daa96ad6a9474615f649f07c36a27b6df537))
* **torrent_stream:** rename magnet_cache_file to torrent_stream ([134316a](https://github.com/MunifTanjim/stremthru/commit/134316a032e84f20cf76ea837c163f30ab6ef9ef))
* upgrade to golang 1.24 ([80ca29e](https://github.com/MunifTanjim/stremthru/commit/80ca29ec7f9bd39f299a220e177c0cee1e61459c))


### Bug Fixes

* **magnet_cache:** do not track file with wrong sid ([b4d2892](https://github.com/MunifTanjim/stremthru/commit/b4d28921975738210b2cb3df671ea26b18299254))
* **store/debridlink:** add missing .path in add/get magnet response ([36867e0](https://github.com/MunifTanjim/stremthru/commit/36867e055b5b37dfed2f4254bff0d473ee901be1))
* **store/realdebrid:** add missing .name in add magnet response ([0c5d0aa](https://github.com/MunifTanjim/stremthru/commit/0c5d0aa0525ee06e0400b6126ef8fd22b8eee37e))
* **torrent_info:** resolve compatibility issues for postgresql ([0fca0b0](https://github.com/MunifTanjim/stremthru/commit/0fca0b08c95c3eb1639fcaa0cf371ba9010827f7))

## [0.61.1](https://github.com/MunifTanjim/stremthru/compare/0.61.0...0.61.1) (2025-03-31)


### Bug Fixes

* **stremio/wrap:** guard against invalid store config in userdata ([ecb489a](https://github.com/MunifTanjim/stremthru/commit/ecb489a65349aa01c73e191b9137ed2ebc14340d))

## [0.61.0](https://github.com/MunifTanjim/stremthru/compare/0.60.0...0.61.0) (2025-03-20)


### Features

* **stremio/wrap:** support saved userdata ([1e463d2](https://github.com/MunifTanjim/stremthru/commit/1e463d24cf1606eb5fab709caff7931b3ba6c23f))


### Bug Fixes

* **stremio/sidekick:** accept manifest url with query params ([ab6a9e8](https://github.com/MunifTanjim/stremthru/commit/ab6a9e8cea7a208325983bea7086972a486473cc))
* **stremio/wrap:** fix duplicate event listeners ([902e7f7](https://github.com/MunifTanjim/stremthru/commit/902e7f7d608865a8df3b10818f5ddb76a9d9fabc))

## [0.60.0](https://github.com/MunifTanjim/stremthru/compare/0.59.0...0.60.0) (2025-03-11)


### Features

* **stremio/sidekick:** support installing/uninstalling addon ([072a964](https://github.com/MunifTanjim/stremthru/commit/072a964e3220f6f967cefa54e2edfdecf83629f4))
* **stremio/sidekick:** support toggling configurable and protected ([d5dc313](https://github.com/MunifTanjim/stremthru/commit/d5dc313b0fa964da34b311b309d33e317d75726b))
* **stremio/wrap:** add built-in comet extractor ([eed8bb3](https://github.com/MunifTanjim/stremthru/commit/eed8bb33b7caa82ac5500ebf3a3839ab89739f09))
* **stremio/wrap:** expose no content proxy without explicit auth ([85f071f](https://github.com/MunifTanjim/stremthru/commit/85f071fe05d6362417fd9672c63093664e281b25))
* **stremio/wrap:** improve built-in torrentio extractor ([738c7bb](https://github.com/MunifTanjim/stremthru/commit/738c7bb9c2ba3c90c9d7c97d29d0ec68df89ceed))
* **stremio/wrap:** introduce admin user ([78e7346](https://github.com/MunifTanjim/stremthru/commit/78e7346758cb11cb30114cbc7c64cae4f8271fdf))
* **stremio:** update footer links ([a6b36da](https://github.com/MunifTanjim/stremthru/commit/a6b36da331d8b44c23f74872cefda27c3c11a721))


### Bug Fixes

* **stremio/wrap:** do not install without store configured ([109f07b](https://github.com/MunifTanjim/stremthru/commit/109f07b64ef76f05008de9c3094d6c2961e616fb))

## [0.59.0](https://github.com/MunifTanjim/stremthru/compare/0.58.0...0.59.0) (2025-03-09)


### Features

* **stremio/sidekick:** auto-correct manifest url on reload ([d925e51](https://github.com/MunifTanjim/stremthru/commit/d925e5115e1d62c47ea0b61d582e98899b8970df))
* **stremio/wrap:** improve some built-in extractors ([1f3ec8f](https://github.com/MunifTanjim/stremthru/commit/1f3ec8fb5626fe2ea203cf05005b5b5ba56b45e3))
* **stremio:** add common http headers for addon api calls ([6da69d4](https://github.com/MunifTanjim/stremthru/commit/6da69d4b72f36b44754688f66e244f5bc8b9f26b))

## [0.58.0](https://github.com/MunifTanjim/stremthru/compare/0.57.2...0.58.0) (2025-03-06)


### Features

* **config:** add default peer uri ([474d8e0](https://github.com/MunifTanjim/stremthru/commit/474d8e007a0c32300d9f5c3f93e796d12fa4df1c))
* **db:** add embedded schema migration ([af56775](https://github.com/MunifTanjim/stremthru/commit/af5677598bd1086994ba12175c183270bf591317))
* **db:** tweak schema migration logs ([ce2d188](https://github.com/MunifTanjim/stremthru/commit/ce2d188c9bba992f46730048de352505cf048e1d))
* **stremio/sidekick:** support name and description modification ([6927177](https://github.com/MunifTanjim/stremthru/commit/6927177f96d404053ba37d49af325296f5a95148))
* **stremio:** update links in ui ([0699c4b](https://github.com/MunifTanjim/stremthru/commit/0699c4bf2b8fd4b5bd17fe2b1aa416b4a9f0a5a1))


### Bug Fixes

* **buddy:** check only stale or missing hashes from peer ([041f484](https://github.com/MunifTanjim/stremthru/commit/041f484bb4812189a7714f196bc00c0a0db9a75c))

## [0.57.2](https://github.com/MunifTanjim/stremthru/compare/0.57.1...0.57.2) (2025-03-04)


### Bug Fixes

* **config:** do suffix match properly for STREMTHRU_TUNNEL ([89a4c6d](https://github.com/MunifTanjim/stremthru/commit/89a4c6dd1074a28d1fa1a5ba891d793d407556fa))

## [0.57.1](https://github.com/MunifTanjim/stremthru/compare/0.57.0...0.57.1) (2025-03-03)


### Bug Fixes

* **stremio/wrap:** escape filename in strem url ([cd93965](https://github.com/MunifTanjim/stremthru/commit/cd93965c3c2c56e433ef21618abc9ab83eb54e3b))

## [0.57.0](https://github.com/MunifTanjim/stremthru/compare/0.56.3...0.57.0) (2025-03-02)


### Features

* **kv:** support dynamic scope in type ([608a8a6](https://github.com/MunifTanjim/stremthru/commit/608a8a6dd5066b1bbc6db63f1ee1a7c3dbd7d2d8))
* **store:** add content proxy connection limit per user ([8a6fd00](https://github.com/MunifTanjim/stremthru/commit/8a6fd00e86251c4de6dc14762294fd77d9560f22))
* **store:** track content proxy connections per user ([2056b4b](https://github.com/MunifTanjim/stremthru/commit/2056b4b3045c7d73597e8f5707c3773a6c7983ea))


### Bug Fixes

* extract ip from r.RemoteAddr properly ([b2e40dc](https://github.com/MunifTanjim/stremthru/commit/b2e40dcb35a35e3c9b56c09d03a04b24bef9c18b))
* **store/premiumize:** handle not-premium error better ([494397b](https://github.com/MunifTanjim/stremthru/commit/494397b1b4d420942139a60aa5e8f1a791d52919))
* **store/premiumize:** isolate parent folder id cache properly ([634a0e1](https://github.com/MunifTanjim/stremthru/commit/634a0e10f67c8c6158df22b572c52bfe13676d27))

## [0.56.3](https://github.com/MunifTanjim/stremthru/compare/0.56.2...0.56.3) (2025-02-26)


### Bug Fixes

* **stremio/wrap:** set correct store hint in name ([d0e88e0](https://github.com/MunifTanjim/stremthru/commit/d0e88e0c93a836ccfa2c45165ca011690deff475))

## [0.56.2](https://github.com/MunifTanjim/stremthru/compare/0.56.1...0.56.2) (2025-02-24)


### Bug Fixes

* **stremio/wrap:** select store correctly in strem url ([81a11ee](https://github.com/MunifTanjim/stremthru/commit/81a11ee01de94ab8b9932342e3ec524f2aaabaf5))

## [0.56.1](https://github.com/MunifTanjim/stremthru/compare/0.56.0...0.56.1) (2025-02-23)


### Bug Fixes

* **stremio/wrap:** patch nil pointer dereference ([7e16ed2](https://github.com/MunifTanjim/stremthru/commit/7e16ed25a155551ced118fd55ce8bd9023b2ba23))

## [0.56.0](https://github.com/MunifTanjim/stremthru/compare/0.55.1...0.56.0) (2025-02-23)


### Features

* **store/easydebrid:** store magnet cache info in local db ([fede7bd](https://github.com/MunifTanjim/stremthru/commit/fede7bdcadab54a57a582edf2647f777d5c9e1ec))
* **stremio/wrap:** add raw template ([69707bb](https://github.com/MunifTanjim/stremthru/commit/69707bb4945c8d7eddae4b1b97f0770c3d991f92))
* **stremio/wrap:** include site in default template ([400bfe1](https://github.com/MunifTanjim/stremthru/commit/400bfe1848b42a05ca4eea28aedb39eb3f1be5bd))
* **stremio/wrap:** support multiple stores ([f0b791c](https://github.com/MunifTanjim/stremthru/commit/f0b791c87d6280c39426500f5b804cef90854fce))
* **stremio/wrap:** try to match series file using sid ([1bce88f](https://github.com/MunifTanjim/stremthru/commit/1bce88f1472be7f34131c5f4e21ead4568a41739))
* **stremio:** tweak manifest for addon catalog ([bb5bbfe](https://github.com/MunifTanjim/stremthru/commit/bb5bbfe85239f1b440b22e46aef3fb333a05bae2))
* use shorter request id ([ea4a83a](https://github.com/MunifTanjim/stremthru/commit/ea4a83a109a533df7a835a67572083a7cd18d10c))


### Bug Fixes

* **buddy:** always set local_only for peer check magnet ([968674b](https://github.com/MunifTanjim/stremthru/commit/968674b48b3fc69a9b93be7a623ce83e989c74b1))
* **stremio/wrap:** add missing space in cached stream name ([fadd97b](https://github.com/MunifTanjim/stremthru/commit/fadd97b0e3a25a809b194e8efe903f164e5cda4b))
* **stremio/wrap:** handle url encoded path in manifest url ([7ab2866](https://github.com/MunifTanjim/stremthru/commit/7ab2866e9169f4b9e38e394a6dded93484425a45))

## [0.55.1](https://github.com/MunifTanjim/stremthru/compare/0.55.0...0.55.1) (2025-02-16)


### Bug Fixes

* **cache:** make lru read thread-safe ([2c85350](https://github.com/MunifTanjim/stremthru/commit/2c8535095e2da9674d0a0d648f72708c296ea5b8))

## [0.55.0](https://github.com/MunifTanjim/stremthru/compare/0.54.2...0.55.0) (2025-02-15)


### Features

* **store/pikpak:** improve error construction ([3923386](https://github.com/MunifTanjim/stremthru/commit/3923386775ed34c8e1c5b08a111b8ec71828ea90))


### Bug Fixes

* **stremio/wrap:** do shallow copy before transform ([af676c1](https://github.com/MunifTanjim/stremthru/commit/af676c1c0c6f0c2f99f71b5652cc9e061a91c4a4))

## [0.54.2](https://github.com/MunifTanjim/stremthru/compare/0.54.1...0.54.2) (2025-02-14)


### Bug Fixes

* **stremio/wrap:** improve extractor for debridio ([e8c835d](https://github.com/MunifTanjim/stremthru/commit/e8c835de57657c43d8e79581e631d6583cb574ff))
* **stremio/wrap:** skip parsing catalog id for single addon ([41bec5b](https://github.com/MunifTanjim/stremthru/commit/41bec5b7afa51675abafc6537f2653dcc53e6250))

## [0.54.1](https://github.com/MunifTanjim/stremthru/compare/0.54.0...0.54.1) (2025-02-13)


### Bug Fixes

* **magnet_cache:** discard file idx for non-rd stores ([0881355](https://github.com/MunifTanjim/stremthru/commit/0881355825d016d34ff992ce48f8bf773a85cf38))

## [0.54.0](https://github.com/MunifTanjim/stremthru/compare/0.53.0...0.54.0) (2025-02-13)


### Features

* **buddy:** include store name in logs ([8db6749](https://github.com/MunifTanjim/stremthru/commit/8db6749eb5ace1ba1cfac891994ab7a7370e4f6d))


### Bug Fixes

* **store/torbox:** always do check magnet api call locally ([444839e](https://github.com/MunifTanjim/stremthru/commit/444839e8f9146ec6d0b1661cb78937f82a5e9819))

## [0.53.0](https://github.com/MunifTanjim/stremthru/compare/0.52.0...0.53.0) (2025-02-13)


### Features

* **stremio/sidekick:** add logo ([fd4f74c](https://github.com/MunifTanjim/stremthru/commit/fd4f74c977af5f06d83ca24ad639c93a52289ea8))
* **stremio/store:** add logo ([c990301](https://github.com/MunifTanjim/stremthru/commit/c9903010a3778de861229c22ee1440640c3ca146))
* **stremio/wrap:** add logo ([823c641](https://github.com/MunifTanjim/stremthru/commit/823c6417337241666a5e07d6c3bc1412a9567d9b))
* **stremio:** add logo for root addon ([3c02559](https://github.com/MunifTanjim/stremthru/commit/3c0255980e308ca83098f27537783cb011b9582b))


### Bug Fixes

* **stremio:** properly set root manifest id ([337defd](https://github.com/MunifTanjim/stremthru/commit/337defdcba1aa13562c4bf2999a2cbe08f64a879))

## [0.52.0](https://github.com/MunifTanjim/stremthru/compare/0.51.0...0.52.0) (2025-02-13)


### Features

* **stremio:** add addon catalog ([5967eb3](https://github.com/MunifTanjim/stremthru/commit/5967eb3ef9a8941d835dcc032874fa78390cc550))


### Bug Fixes

* **stremio/wrap:** allow clearing extractor/template ([9479cd5](https://github.com/MunifTanjim/stremthru/commit/9479cd5b4dde38fd368412e2c30ec1e7f3b312b1))

## [0.51.0](https://github.com/MunifTanjim/stremthru/compare/0.50.0...0.51.0) (2025-02-12)


### Features

* **store/torbox:** store magnet cache info in local db ([bb8ee7d](https://github.com/MunifTanjim/stremthru/commit/bb8ee7d10c0c9b24ef6ca7ac564886c62a03aa22))
* **stremio/sidekick:** add usage warning ([914a79d](https://github.com/MunifTanjim/stremthru/commit/914a79db7b572febef3335d5157caf83bfbccb4b))
* **stremio/sidekick:** support addons reset ([b8ba57b](https://github.com/MunifTanjim/stremthru/commit/b8ba57ba0c0ee3f9e125e4092c99d89f9fd962bc))
* **stremio/wrap:** add extractor for orion ([9e5a246](https://github.com/MunifTanjim/stremthru/commit/9e5a246faa91c6308f43db6798288eac88cb6832))
* **stremio/wrap:** always overwrite built-in transformer entitites ([6519ecb](https://github.com/MunifTanjim/stremthru/commit/6519ecb0e9d78c8095b20337a3ad4313f314999e))
* **stremio/wrap:** auto-correct manifest url suffix ([6e1a991](https://github.com/MunifTanjim/stremthru/commit/6e1a9911ea20054cd962ba50ed9839aa391ee408))
* **stremio/wrap:** improve mediafusion extractor ([78e68e1](https://github.com/MunifTanjim/stremthru/commit/78e68e155b2f7b76583a92ce556ad76fe45608ec))
* **stremio/wrap:** keep built-in transformer entities in-memory ([d210896](https://github.com/MunifTanjim/stremthru/commit/d2108965a2520ac75594731073a8de8a3814f495))


### Bug Fixes

* **buddy:** do not report unknown hashes as uncached ([a686ffa](https://github.com/MunifTanjim/stremthru/commit/a686ffada145d05745d1b1a74fc7edf306578696))
* **store/torbox:** extract file name from path ([6d030d2](https://github.com/MunifTanjim/stremthru/commit/6d030d23fadf5da27ce521e8f8604dc07e66637f))
* **stremio/sidekick:** fix response for addon move/reload ([49dc265](https://github.com/MunifTanjim/stremthru/commit/49dc2654788c2226663b0ab839aec0363d53152c))
* **stremio/wrap:** check for unconfigured addon ([880c17b](https://github.com/MunifTanjim/stremthru/commit/880c17b5ce38dc7688e666ea4b949795e70efb9d))
* **stremio/wrap:** do not use empty extracted values ([f142df0](https://github.com/MunifTanjim/stremthru/commit/f142df01fb2317818153e866f5dcb0caa42b27c3))

## [0.50.0](https://github.com/MunifTanjim/stremthru/compare/0.49.0...0.50.0) (2025-02-11)


### Features

* **server:** cleanup request logging ([5b82a27](https://github.com/MunifTanjim/stremthru/commit/5b82a277d4855b326306fa542f582aa686cd669a))
* **store/torbox:** chunk cached magnet check api call ([2059792](https://github.com/MunifTanjim/stremthru/commit/20597921613afb7e6b80167450e292555e6c2979))
* **store:** enforce max 500 items for check magnet ([6529f9d](https://github.com/MunifTanjim/stremthru/commit/6529f9de3e1cce876f08f1783f5e17724ea0ccbc))


### Bug Fixes

* **magnet_cache:** resolve too many sql variables issue ([8f2b41e](https://github.com/MunifTanjim/stremthru/commit/8f2b41e83682a7c408b580bbf60553e5f7a07d35))


### Performance Improvements

* **store:** improve check magnet performance for ad/dl/rd ([2ce8baa](https://github.com/MunifTanjim/stremthru/commit/2ce8baa13f68464b8f8ef3bab73cc08ad07e370b))

## [0.49.0](https://github.com/MunifTanjim/stremthru/compare/0.48.0...0.49.0) (2025-02-10)


### Features

* **store:** redact token from link access endpoint logss ([8c77a66](https://github.com/MunifTanjim/stremthru/commit/8c77a667912fe621953b0e28e294cc4701e49b43))
* **stremio/wrap:** update transformer seed entity ids ([2abd3b0](https://github.com/MunifTanjim/stremthru/commit/2abd3b03bac96e66fae3edb8c115146dc70e667a))
* **stremio:** change version placement in ui ([caa7f2c](https://github.com/MunifTanjim/stremthru/commit/caa7f2c0eb9954c7e6525b1af8c9b4ed6e8d7c73))


### Bug Fixes

* **stremio/sidekick:** fix response for addon toggle ([8431e5c](https://github.com/MunifTanjim/stremthru/commit/8431e5c39fd8eb83e785381f90fd9de5f3e647c8))
* **stremio/wrap:** fix file matching using pattern ([ab02b1c](https://github.com/MunifTanjim/stremthru/commit/ab02b1c599cf163031bd854d2251d65d817ed8b9))


### Performance Improvements

* **kv:** optimize queries ([6fdd737](https://github.com/MunifTanjim/stremthru/commit/6fdd737f5c97305b995d28e89693cb55084da155))

## [0.48.0](https://github.com/MunifTanjim/stremthru/compare/0.47.0...0.48.0) (2025-02-09)


### Features

* add better logging ([55b1419](https://github.com/MunifTanjim/stremthru/commit/55b14190b7cefc2126f42ab9cef25293d3cc864f))
* **stremio/wrap:** support multiple upstream addons for public instance ([4147999](https://github.com/MunifTanjim/stremthru/commit/41479999baa9f3a1cf3c649aeda33e6f1f489b92))
* **stremio/wrap:** update addon description in manifest ([ab1b672](https://github.com/MunifTanjim/stremthru/commit/ab1b6728b05cf8b7252b3ba35ca59cf631288fc7))
* **stremio/wrap:** use extracted data for cached streams grouping ([0252fd4](https://github.com/MunifTanjim/stremthru/commit/0252fd42c4d1ae36a61c675a9cf5f1710cd67314))
* **stremio:** add missing request_id in logs ([1ed2da2](https://github.com/MunifTanjim/stremthru/commit/1ed2da2b1825b913433378f6ad25fd86c350e48b))

## [0.47.0](https://github.com/MunifTanjim/stremthru/compare/0.46.3...0.47.0) (2025-02-08)


### Features

* **stremio/wrap:** allow addon w/ direct link w/o content proxy ([0832fa4](https://github.com/MunifTanjim/stremthru/commit/0832fa4279912cabd267c778a927a8e4118b345e))
* **stremio/wrap:** keep some manifest fields for single addon ([1df96dd](https://github.com/MunifTanjim/stremthru/commit/1df96dda68885b13c017457c3061ec48f40e9f45))
* **stremio/wrap:** support reconfiguring store ([d11271a](https://github.com/MunifTanjim/stremthru/commit/d11271a011c964ac96f64e6f877cf2d14ce4697b))


### Bug Fixes

* **stremio/wrap:** adjust spacing styles on configure page ([4aae7ca](https://github.com/MunifTanjim/stremthru/commit/4aae7ca4db32f76f0c7b670d87f1327907da27a7))

## [0.46.3](https://github.com/MunifTanjim/stremthru/compare/0.46.2...0.46.3) (2025-02-06)


### Bug Fixes

* **stremio/wrap:** fix public instance usage ([a8b6fda](https://github.com/MunifTanjim/stremthru/commit/a8b6fda65cfb06dfa35404cbe72547217fb9e4aa))

## [0.46.2](https://github.com/MunifTanjim/stremthru/compare/0.46.1...0.46.2) (2025-02-06)


### Bug Fixes

* **stremio/wrap:** handle transform failure gracefully ([1924c00](https://github.com/MunifTanjim/stremthru/commit/1924c004033cf465b88faf62b0770a379b05e70f))

## [0.46.1](https://github.com/MunifTanjim/stremthru/compare/0.46.0...0.46.1) (2025-02-06)


### Bug Fixes

* **stremio/wrap:** surface error for failed database operation ([594409e](https://github.com/MunifTanjim/stremthru/commit/594409e1d34102d8d9c30f4e9fa02114a39a261c))

## [0.46.0](https://github.com/MunifTanjim/stremthru/compare/0.45.1...0.46.0) (2025-02-06)


### Features

* **stremio/wrap:** add support for stream sort ([0d173a2](https://github.com/MunifTanjim/stremthru/commit/0d173a2ade440cd996f2cd95a082ad450ebd5921))

## [0.45.1](https://github.com/MunifTanjim/stremthru/compare/0.45.0...0.45.1) (2025-02-06)


### Bug Fixes

* **stremio/wrap:** cleanup dev codes ([881a861](https://github.com/MunifTanjim/stremthru/commit/881a86160824e87e634873af414837879514ee89))

## [0.45.0](https://github.com/MunifTanjim/stremthru/compare/0.44.0...0.45.0) (2025-02-06)


### Features

* **kv:** add type field ([fc4ae55](https://github.com/MunifTanjim/stremthru/commit/fc4ae55c34bbec48c441c837026551464e96f7fc))
* **stremio/wrap:** add support for transformer ([908c1a7](https://github.com/MunifTanjim/stremthru/commit/908c1a79faa209b8a5d4c4e063ab98567497c0c1))

## [0.44.0](https://github.com/MunifTanjim/stremthru/compare/0.43.1...0.44.0) (2025-02-06)


### Features

* **stremio/sidekick:** allow id/name change when reloading addon ([a6643d9](https://github.com/MunifTanjim/stremthru/commit/a6643d97aec97a5c057f87f792939ee5408df771))
* **stremio/wrap:** disable multi addons for public instance ([f153432](https://github.com/MunifTanjim/stremthru/commit/f1534324cccb3f03b5582588bfbf2cc0ec046a9f))
* **stremio/wrap:** support multiple upstream addons ([7777d27](https://github.com/MunifTanjim/stremthru/commit/7777d2740b3bc9ace93db4d11e0d1af97f1ab623))
* **stremio:** update types ([7210a3c](https://github.com/MunifTanjim/stremthru/commit/7210a3c0f39e7bd94ebf59c3c05b4e6184abb7d1))


### Bug Fixes

* **store/torbox:** fix type for torrent availability ([2c8f70c](https://github.com/MunifTanjim/stremthru/commit/2c8f70cd639f5ecfcce2bb83e64b6b30ccc2d6c1))
* **stremio/wrap:** return blank manifest without config ([222c07c](https://github.com/MunifTanjim/stremthru/commit/222c07cf104dd275a763ed0c1dfab7ff0a4aaff2))

## [0.43.1](https://github.com/MunifTanjim/stremthru/compare/0.43.0...0.43.1) (2025-02-01)


### Bug Fixes

* **stremio/sidekick:** do not escape html in json for backup ([3d09426](https://github.com/MunifTanjim/stremthru/commit/3d09426b77b6bebf5364cd37c9f9d6d01c08f18b))

## [0.43.0](https://github.com/MunifTanjim/stremthru/compare/0.42.1...0.43.0) (2025-01-29)


### Features

* **config:** try to sync TUNNEL with STORE_TUNNEL ([28f5794](https://github.com/MunifTanjim/stremthru/commit/28f579409f95edc0dea838af7bd2390a8bc24d94))
* **stremio/sidekick:** add library backup/restore ([c819b87](https://github.com/MunifTanjim/stremthru/commit/c819b87f711a694717518a206fa5856c0d34f4f1))

## [0.42.1](https://github.com/MunifTanjim/stremthru/compare/0.42.0...0.42.1) (2025-01-27)


### Bug Fixes

* **stremio/store:** unescape url path component properly ([e53cf95](https://github.com/MunifTanjim/stremthru/commit/e53cf95ed50a114242127bbc8e5b374b247bea5f))

## [0.42.0](https://github.com/MunifTanjim/stremthru/compare/0.41.0...0.42.0) (2025-01-27)


### Features

* **stremio/store:** support installation per store ([8d24803](https://github.com/MunifTanjim/stremthru/commit/8d24803f4152d10c96e2da210c96bdc4f6c1341a))


### Bug Fixes

* **stremio/store:** support stores without file index ([dc92a43](https://github.com/MunifTanjim/stremthru/commit/dc92a4387bec76033203203f806b67cd4746dc5c))

## [0.41.0](https://github.com/MunifTanjim/stremthru/compare/0.40.0...0.41.0) (2025-01-26)


### Features

* **stremio:** improve proxied addon request headers adjustment ([859dbb8](https://github.com/MunifTanjim/stremthru/commit/859dbb80efde698ea3260167e18b705950c84b77))

## [0.40.0](https://github.com/MunifTanjim/stremthru/compare/0.39.0...0.40.0) (2025-01-23)


### Features

* integrate tunnel config to content proxy ([b1d0d93](https://github.com/MunifTanjim/stremthru/commit/b1d0d93325a8b73c827d526142e364e260513b93))


### Bug Fixes

* **buddy:** detect and ignore duplicate magnet cache file ([9c9f54b](https://github.com/MunifTanjim/stremthru/commit/9c9f54b7ac13874d24d521a3915eec6b85ccf5d9))
* do not reuse http transport for multiple clients ([9e50f51](https://github.com/MunifTanjim/stremthru/commit/9e50f511bf1842fd0d2d6486a8e6fdd9948d849e))
* **store/torbox:** fix type for torrent progress ([6137698](https://github.com/MunifTanjim/stremthru/commit/6137698dfe48cff3d2d3c383aada7ce8d887adeb))

## [0.39.0](https://github.com/MunifTanjim/stremthru/compare/0.38.0...0.39.0) (2025-01-22)


### Features

* improve tunnel config ([d435748](https://github.com/MunifTanjim/stremthru/commit/d4357483881c3014ea4e94aecb50686699dae4a2))

## [0.38.0](https://github.com/MunifTanjim/stremthru/compare/0.37.1...0.38.0) (2025-01-19)


### Features

* **cache:** make lru cache thread-safe ([59392c3](https://github.com/MunifTanjim/stremthru/commit/59392c3772da7494ab64b4db42f540a484fbb537))
* **peer:** send stremthru version in header ([782a8f5](https://github.com/MunifTanjim/stremthru/commit/782a8f53fef73267dd77d947f624e5005987a5f3))
* **store/offcloud:** disable expensive file size query ([24b7b06](https://github.com/MunifTanjim/stremthru/commit/24b7b06d9208bd9e8194f35751f15102e153c311))
* **store/offcloud:** try not to add existing magnet ([ba0cc0c](https://github.com/MunifTanjim/stremthru/commit/ba0cc0c6127d2eca42d3b69e830efe209b4f3393))
* **store:** set missing magnet.added_at to unix 0 timestamp ([c8b30fa](https://github.com/MunifTanjim/stremthru/commit/c8b30fa4579dce0f2d2642fee5d4d2b6f4c24b1b))
* **stremio:** adjust proxied addon request headers ([9de9759](https://github.com/MunifTanjim/stremthru/commit/9de97599c58397b29ed33e9752f948fd5f70e43e))


### Bug Fixes

* **store/offcloud:** detect error for add magnet ([e5ec209](https://github.com/MunifTanjim/stremthru/commit/e5ec20959dd33a7de3c99dfac1e39927f9846edf))
* **store/offcloud:** set correct magnet file path ([cd8818f](https://github.com/MunifTanjim/stremthru/commit/cd8818fd79fc15a2e80d1c343f004089cbaa7964))


### Performance Improvements

* **stremio/wrap:** group duplicate fetch stream calls ([881f3a7](https://github.com/MunifTanjim/stremthru/commit/881f3a7b80f2e2e209b2d02291799bd53d3eb8b3))

## [0.37.1](https://github.com/MunifTanjim/stremthru/compare/0.37.0...0.37.1) (2025-01-17)


### Bug Fixes

* **peer:** fix check magnet retry after throttling ([9450dcf](https://github.com/MunifTanjim/stremthru/commit/9450dcf12ebe48deb89bdba0fc2250e45634cb29))

## [0.37.0](https://github.com/MunifTanjim/stremthru/compare/0.36.1...0.37.0) (2025-01-17)


### Features

* **stremio/store:** add static video feedback ([b251cca](https://github.com/MunifTanjim/stremthru/commit/b251cca3643b9bf43ddde1659095feae94294e55))


### Bug Fixes

* **store/offcloud:** deal with inconsistent json type ([85ea26c](https://github.com/MunifTanjim/stremthru/commit/85ea26c1971062b1d98b4ab2d8d25a9dc8c3dcf9))
* **store/torbox:** pass file_id correctly to generate link ([f00473a](https://github.com/MunifTanjim/stremthru/commit/f00473a1171d19c0380f0ba1c51d614fd76ee4c8))
* **stremio/store:** allow clear cache from mobile app ([703a93d](https://github.com/MunifTanjim/stremthru/commit/703a93d312e067f89a9bad03bb67393e5fb054b9))
* **stremio/store:** allow head request for stream ([c1a7b4d](https://github.com/MunifTanjim/stremthru/commit/c1a7b4d0648a1c2271251b203b3353a837e5fcf2))
* **stremio/wrap:** add log for request context error ([589ceb3](https://github.com/MunifTanjim/stremthru/commit/589ceb3a3dd4e33c0df94b1459f4857a2650013f))
* **stremio/wrap:** allow head request for stream ([ba17bd2](https://github.com/MunifTanjim/stremthru/commit/ba17bd255fbb74176259f4330cd80436aa6a691f))
* **stremio/wrap:** dedupe concurrent link generation ([431507d](https://github.com/MunifTanjim/stremthru/commit/431507dc5d9e79ad86b7c6adf2032d25b39d672d))

## [0.36.1](https://github.com/MunifTanjim/stremthru/compare/0.36.0...0.36.1) (2025-01-16)


### Bug Fixes

* **store:** enable cors for link access endpoint ([e695e55](https://github.com/MunifTanjim/stremthru/commit/e695e551f12677946527d847d94444009acb9733))
* **stremio:** remove duplicate header ([88252e7](https://github.com/MunifTanjim/stremthru/commit/88252e7c1e853028662767f3be8008068e8ba726))

## [0.36.0](https://github.com/MunifTanjim/stremthru/compare/0.35.1...0.36.0) (2025-01-16)


### Features

* **buddy:** make touching local magnet cache non-blocking ([a3f6055](https://github.com/MunifTanjim/stremthru/commit/a3f60554bb3857c4e779239f479ac1a033b2b450))
* **buddy:** make upstream track magnet non-blocking ([7e11b66](https://github.com/MunifTanjim/stremthru/commit/7e11b66af08f5fe5f955b2773d1c908dd9f38068))
* **store:** increase generated link lifetime to 12 hours ([2ddab33](https://github.com/MunifTanjim/stremthru/commit/2ddab33970ca264abbd3d3108a3e192c4be7a6ab))
* **stremio/wrap:** make track magnet cache non-blocking ([c5d0212](https://github.com/MunifTanjim/stremthru/commit/c5d0212450e750fe8d98ea45ca2244461f502190))
* **stremio/wrap:** pass stream id for tracking magnet cache ([e9f7642](https://github.com/MunifTanjim/stremthru/commit/e9f76428bfdd75ba7dcada6979c70dec03653222))

## [0.35.1](https://github.com/MunifTanjim/stremthru/compare/0.35.0...0.35.1) (2025-01-15)


### Bug Fixes

* enable http keep-alive for non-public deployment ([b314a2b](https://github.com/MunifTanjim/stremthru/commit/b314a2b1f01b42c001ba97c1378f7f60bd5937b6))

## [0.35.0](https://github.com/MunifTanjim/stremthru/compare/0.34.0...0.35.0) (2025-01-15)


### Features

* disable http keep-alive ([379e054](https://github.com/MunifTanjim/stremthru/commit/379e054237f5ba271c9374c6bdd3a9634cb2d788))
* **peer:** temporarily disable on slow response ([37c103a](https://github.com/MunifTanjim/stremthru/commit/37c103aab7c56be7f5720196c216faefb61ed430))

## [0.34.0](https://github.com/MunifTanjim/stremthru/compare/0.33.0...0.34.0) (2025-01-15)


### Features

* **buddy:** do not try to track if unauthorized ([af23e0e](https://github.com/MunifTanjim/stremthru/commit/af23e0e4165fe4567a6841ac688426c629cd5f35))
* **config:** panic if unresolved tunnel ip at startup ([16f12bc](https://github.com/MunifTanjim/stremthru/commit/16f12bc41b3e1c9cbd9ce6ff66f77b79d17ea53f))
* **stremio/disabled:** autoload addons on configure ([2860e37](https://github.com/MunifTanjim/stremthru/commit/2860e37a6980117f7b942a9459039319553b2296))
* update log for proxy connection close ([d14a28c](https://github.com/MunifTanjim/stremthru/commit/d14a28cc24dc4ea1d9dafc9a46622e0991708c5d))


### Bug Fixes

* **stremio/sidekick:** stop triggering multiple downloads ([f44805f](https://github.com/MunifTanjim/stremthru/commit/f44805fa486e0196692f6652a43c6d822a5c34a6))
* **stremio:** allow cors consistently ([c7d3010](https://github.com/MunifTanjim/stremthru/commit/c7d301047e33e3f8e3f3655f97f225188cbbcac1))

## [0.33.0](https://github.com/MunifTanjim/stremthru/compare/0.32.1...0.33.0) (2025-01-10)


### Features

* **store:** add toggle for content proxy ([87d6203](https://github.com/MunifTanjim/stremthru/commit/87d620392250c81de6939afe50050d74a8857890))
* **stremio/wrap:** support content proxy for usenet links ([adb6368](https://github.com/MunifTanjim/stremthru/commit/adb6368b326a666bcc99fb547952c90eb548888b))

## [0.32.1](https://github.com/MunifTanjim/stremthru/compare/0.32.0...0.32.1) (2025-01-10)


### Bug Fixes

* **stremio/sidekick:** fix addons load button click ([5b00287](https://github.com/MunifTanjim/stremthru/commit/5b0028774f93110b078be40247aad2f3842123e1))

## [0.32.0](https://github.com/MunifTanjim/stremthru/compare/0.31.1...0.32.0) (2025-01-09)


### Features

* **config:** show ip at startup ([f4ed73c](https://github.com/MunifTanjim/stremthru/commit/f4ed73cd3ab93b9adba48f7a68815746ff6b4cdc))
* **store/pikpak:** add pagination for list magnets ([9d1b5bc](https://github.com/MunifTanjim/stremthru/commit/9d1b5bc822c0a1d27c5e265fec3fa3289d5fe740))
* **store:** forward machine ip if stream tunnel is disabled ([bc15430](https://github.com/MunifTanjim/stremthru/commit/bc1543006fbc3722f79c9d39a4f5af30855a0efd))
* **stremio/sidekick:** add addons backup/restore ([2c250cc](https://github.com/MunifTanjim/stremthru/commit/2c250cc9b95e88892ae983db61fc8e86d35e5a06))


### Bug Fixes

* **store/pikpak:** do not add duplicate magnet ([93241f3](https://github.com/MunifTanjim/stremthru/commit/93241f387004349fbb777f212fe9e2bacda5b21f))
* **store/pikpak:** fix link generation for single file ([70c4619](https://github.com/MunifTanjim/stremthru/commit/70c461939c4c53e2369499aea1efeba313475841))
* **store/pikpak:** handle expired refresh token ([806680f](https://github.com/MunifTanjim/stremthru/commit/806680fc7159577eb2f366353c250bdb79df2959))
* **stremio/sidekick:** swap whole addons section to avoid duplication ([0e5cf0a](https://github.com/MunifTanjim/stremthru/commit/0e5cf0ad152bdc276687b271a4e0d4900a4e3eec))

## [0.31.1](https://github.com/MunifTanjim/stremthru/compare/0.31.0...0.31.1) (2025-01-08)


### Bug Fixes

* **stremio/wrap:** always return transformed streams ([40ce0e6](https://github.com/MunifTanjim/stremthru/commit/40ce0e685096268c88b160c71a25dc0fc227a3b1))

## [0.31.0](https://github.com/MunifTanjim/stremthru/compare/0.30.0...0.31.0) (2025-01-08)


### Features

* **kv:** add kv storage ([90be63b](https://github.com/MunifTanjim/stremthru/commit/90be63be06c8943c08acf3e60a37a1305c297f13))
* **store/pikpak:** add initial implementation ([d757e62](https://github.com/MunifTanjim/stremthru/commit/d757e62f33e783d26725fcfb943312cbbcbeec9a))
* **stremio:** add pikpak as store ([f2636e8](https://github.com/MunifTanjim/stremthru/commit/f2636e8bf6df9424475916eedf6a31b42ca6a475))

## [0.30.0](https://github.com/MunifTanjim/stremthru/compare/0.29.0...0.30.0) (2025-01-07)


### Features

* **stremio/wrap:** prioritize file matching by filename ([d489204](https://github.com/MunifTanjim/stremthru/commit/d489204d94d8e05a810c6b99b4cd91ada61b31d3))
* **stremio:** add navbar ([d3a486f](https://github.com/MunifTanjim/stremthru/commit/d3a486f2b47781097198031c0e51995e83214abc))


### Bug Fixes

* **stremio:** hide token description for empty option ([68823d7](https://github.com/MunifTanjim/stremthru/commit/68823d73a544f6dd03ee8d69cc408a0e9ff74f5f))

## [0.29.0](https://github.com/MunifTanjim/stremthru/compare/0.28.1...0.29.0) (2025-01-05)


### Features

* **stremio/disabled:** support configure button in stremio ([947ea39](https://github.com/MunifTanjim/stremthru/commit/947ea39ce54e573eab4e84f30fea92b16a9b2207))
* **stremio/sidekick:** add missing error logs ([706e3c4](https://github.com/MunifTanjim/stremthru/commit/706e3c46c8dc325fc60d8faf7ecad38d4943fd8c))
* **stremio/wrap:** improve config validation ([2d46275](https://github.com/MunifTanjim/stremthru/commit/2d462752ea1346d32594d8def72adf60f6e9a66c))
* **stremio/wrap:** pick largest file if file name/index missing ([486e7d7](https://github.com/MunifTanjim/stremthru/commit/486e7d71967a9c2aa85bbb1f64d56bdaf45a5769))
* **stremio/wrap:** reduce time to wait for download ([692122d](https://github.com/MunifTanjim/stremthru/commit/692122d7b9245d9b2718d1cf5e5257c3e9b534d5))
* **stremio:** add link for easydebrid api key ([2ffd31d](https://github.com/MunifTanjim/stremthru/commit/2ffd31d9de70bc50cafde8313d6e12494c8fe43c))
* **stremio:** do not try to parse non-json response ([49db8c5](https://github.com/MunifTanjim/stremthru/commit/49db8c5328444c712a965fe0b632d5307b162819))
* **stremio:** reduce addon client http timeout ([5a3e5cc](https://github.com/MunifTanjim/stremthru/commit/5a3e5cc737f8457e8924df440d31fbe79a8d8829))


### Bug Fixes

* **stremio/sidekick:** close reload modal on outside click ([60b29af](https://github.com/MunifTanjim/stremthru/commit/60b29af2f33af4be6175e15a4300baad7f81e92c))
* **stremio/sidekick:** resolve path escaping issue ([6c57f34](https://github.com/MunifTanjim/stremthru/commit/6c57f34509f6bca89e0cd5b032df66c3dd0f3586))

## [0.28.1](https://github.com/MunifTanjim/stremthru/compare/0.28.0...0.28.1) (2025-01-03)


### Bug Fixes

* **cache:** remove local cache for redis ([3bc1a20](https://github.com/MunifTanjim/stremthru/commit/3bc1a200fcda36a3991c0c5aa1c5f144b325debe))

## [0.28.0](https://github.com/MunifTanjim/stremthru/compare/0.27.1...0.28.0) (2025-01-03)


### Features

* **stremio/store:** hide stremthru store if not usable ([c3a77ae](https://github.com/MunifTanjim/stremthru/commit/c3a77ae6ae9e8666b6b21ec534fbda5d20bce243))
* **stremio/wrap:** add cache only config and sort ([472d937](https://github.com/MunifTanjim/stremthru/commit/472d937cd5e1a730dfc09aa12d76c278b3b4228a))
* **stremio/wrap:** add store hint in addon name ([6b9040b](https://github.com/MunifTanjim/stremthru/commit/6b9040b121a4e1ab5a8ddfbc14fb6a61a47a9327))
* **stremio/wrap:** hide stremthru store if not usable ([b291197](https://github.com/MunifTanjim/stremthru/commit/b29119718c05c7381375cc7294e5ca946ca2341f))


### Bug Fixes

* **magnet_cache:** skip db query for empty input ([4a9cfdf](https://github.com/MunifTanjim/stremthru/commit/4a9cfdf27e3764f25510685e3148e7c5cb1b239e))
* **stremio/store:** handle empty metas ([2c91c21](https://github.com/MunifTanjim/stremthru/commit/2c91c2164fc1e21cdd30a54968bdf334a0da0a45))

## [0.27.1](https://github.com/MunifTanjim/stremthru/compare/0.27.0...0.27.1) (2025-01-03)


### Bug Fixes

* **stremio/wrap:** remove double link generation ([80606c5](https://github.com/MunifTanjim/stremthru/commit/80606c50dd737d1621f93c14a8c3674a775cc798))

## [0.27.0](https://github.com/MunifTanjim/stremthru/compare/0.26.0...0.27.0) (2025-01-03)


### Features

* **stremio/wrap:** add easydebrid as store ([2f710b9](https://github.com/MunifTanjim/stremthru/commit/2f710b9d29c81bb6c3a0779feb10011940d69640))
* **stremio/wrap:** auto-correct manifest url scheme ([5a23b0a](https://github.com/MunifTanjim/stremthru/commit/5a23b0aa5c2a1b94f7955a522144099e3c3dffc2))
* update log for track magnet ([f880962](https://github.com/MunifTanjim/stremthru/commit/f88096275a8ddf49293a66711b7b59c4dd571be5))

## [0.26.0](https://github.com/MunifTanjim/stremthru/compare/0.25.0...0.26.0) (2025-01-02)


### Features

* **store/easydebrid:** add initial implementation ([bd6f579](https://github.com/MunifTanjim/stremthru/commit/bd6f5790f503d142192a28f5f43eccac0320065d))
* **stremio/sidekick:** allow either id or name to change in reload ([18870ce](https://github.com/MunifTanjim/stremthru/commit/18870cebceca4443364fd411d179076f16ded711))


### Bug Fixes

* update type to fix unexported field issue ([de5f5ba](https://github.com/MunifTanjim/stremthru/commit/de5f5ba07be4aee6f24aa7917c6e7bca298d63b8))

## [0.25.0](https://github.com/MunifTanjim/stremthru/compare/0.24.0...0.25.0) (2025-01-02)


### Features

* allow api only store tunnel ([1867ed5](https://github.com/MunifTanjim/stremthru/commit/1867ed5b83c8be070830b208c309b77855ed60cf))
* **buddy:** send imdb id for movies ([48280b5](https://github.com/MunifTanjim/stremthru/commit/48280b5af5e025c3dd08715d73fdb13467160577))
* decrease peer http timeout ([24cfdf4](https://github.com/MunifTanjim/stremthru/commit/24cfdf40dc2ad6bea990c3c00e40c6d44c7afe96))
* **magnet_cache:** preserve more specific sid for files ([0cc4e2d](https://github.com/MunifTanjim/stremthru/commit/0cc4e2d488dfd4453d0d8748a8db08ff2e42f156))
* print config at startup ([205f9e8](https://github.com/MunifTanjim/stremthru/commit/205f9e8c7b32935aa4ddec7b9930e8c204ecb624))

## [0.24.0](https://github.com/MunifTanjim/stremthru/compare/0.23.0...0.24.0) (2025-01-02)


### Features

* **stremio:** log packed error ([d16b617](https://github.com/MunifTanjim/stremthru/commit/d16b6172d883d828120a24eec2c820241b59acde))


### Bug Fixes

* **store/realdebrid:** fix type for .progress ([f5e5a0f](https://github.com/MunifTanjim/stremthru/commit/f5e5a0f2f2f6c6b4f316866b6646f46c4dc3ce95))

## [0.23.0](https://github.com/MunifTanjim/stremthru/compare/0.22.0...0.23.0) (2025-01-01)


### Features

* add log for check manget ([cc8dafa](https://github.com/MunifTanjim/stremthru/commit/cc8dafa20b23ed660f3e1d05b5f529ff30b14bfd))
* **buddy:** log packed error ([98a0ed1](https://github.com/MunifTanjim/stremthru/commit/98a0ed1e69906a16dcb8dcefcb0867945e3edbae))
* log unexpected errors ([1d6e780](https://github.com/MunifTanjim/stremthru/commit/1d6e7809250bbf6e60554e2c2cfb9b4e757aefaa))
* **magnet_cache:** adjust stale time ([e69f156](https://github.com/MunifTanjim/stremthru/commit/e69f156491edd2d30e8b7ab3d406e2d036a44ba2))
* set http client timeout ([0803e1e](https://github.com/MunifTanjim/stremthru/commit/0803e1e7e4a3349602b0b909d8577bfc2e8fb21b))
* **store:** add configurable user agent ([1e2d46c](https://github.com/MunifTanjim/stremthru/commit/1e2d46cd9dcea23503139cfea051e592145c3be2))
* **stremio/sidekick:** show server error in ui ([580d42d](https://github.com/MunifTanjim/stremthru/commit/580d42d455c9f65f63512ae1628884e5a6d6c209))
* **stremio/sidekick:** support login with auth token ([a9f2967](https://github.com/MunifTanjim/stremthru/commit/a9f29671c66bcc1a0c2fdabb6fd25fb5500ed423))
* **stremio/wrap:** track added magnet ([e4a6c2b](https://github.com/MunifTanjim/stremthru/commit/e4a6c2b8aa21418ba18a40a30a4e2af3ce076a6d))

## [0.22.0](https://github.com/MunifTanjim/stremthru/compare/0.21.0...0.22.0) (2024-12-31)


### Features

* **store:** add config for toggling tunnel ([b4ecc59](https://github.com/MunifTanjim/stremthru/commit/b4ecc59cd95fbd990fed5fa14b66630bdd1fb5ad))
* **store:** improve magnet cache check ([f144494](https://github.com/MunifTanjim/stremthru/commit/f144494b8d3e3f45d90d94eca81a18b5df88ce85))
* **stremio/wrap:** improve magnet cache check ([b19fbf2](https://github.com/MunifTanjim/stremthru/commit/b19fbf20d7495c30c7de4232c4811ac63bd8f463))

## [0.21.0](https://github.com/MunifTanjim/stremthru/compare/0.20.1...0.21.0) (2024-12-29)


### Features

* **stremio/sidekick:** log ignored errors ([29bf96a](https://github.com/MunifTanjim/stremthru/commit/29bf96adfbe82dc4ae87af2af586d3b9d93585bd))
* **stremio/store:** log ignored errors ([9d3f641](https://github.com/MunifTanjim/stremthru/commit/9d3f6419a40125851180364382837b00f1a93a89))
* **stremio/wrap:** add logs for static video redirects ([2231568](https://github.com/MunifTanjim/stremthru/commit/2231568c1c24fdeb5d8974c6bad884187d9ebaa3))
* **stremio/wrap:** log ignored errors ([1acbeac](https://github.com/MunifTanjim/stremthru/commit/1acbeac3eafa547dc61f195b369a4eff171ec595))

## [0.20.1](https://github.com/MunifTanjim/stremthru/compare/0.20.0...0.20.1) (2024-12-28)


### Bug Fixes

* **stremio:** marshal json correctly for Resource ([8e0a196](https://github.com/MunifTanjim/stremthru/commit/8e0a1964ebf4b680715e1ee977494a0a8c431cda))

## [0.20.0](https://github.com/MunifTanjim/stremthru/compare/0.19.1...0.20.0) (2024-12-28)


### Features

* **buddy:** forward client ip ([dee549b](https://github.com/MunifTanjim/stremthru/commit/dee549b8970286ae24ccee56714227e7bc8ac60d))
* **peer:** forward client ip ([13a555d](https://github.com/MunifTanjim/stremthru/commit/13a555d5874e589856ce6e248ee665817b72b288))
* **stremio/wrap:** forward client ip ([e8c4a5d](https://github.com/MunifTanjim/stremthru/commit/e8c4a5dbc7956015cab80fff9f8c40f2589a42bb))

## [0.19.1](https://github.com/MunifTanjim/stremthru/compare/0.19.0...0.19.1) (2024-12-28)


### Bug Fixes

* **stremio/wrap:** handle missing .behaviorHints ([808136f](https://github.com/MunifTanjim/stremthru/commit/808136fd0549925d3d7ff23774d8a8f8a1afc378))

## [0.19.0](https://github.com/MunifTanjim/stremthru/compare/0.18.0...0.19.0) (2024-12-27)


### Features

* **stremio/sidekick:** add configure button for addons ([74c375a](https://github.com/MunifTanjim/stremthru/commit/74c375adb10aed1f0678ea435a6c7bcb522a4339))
* **stremio/sidekick:** support reloading addon ([0f5c4a3](https://github.com/MunifTanjim/stremthru/commit/0f5c4a343f65482c956c3cdcc771693ea08c2577))

## [0.18.0](https://github.com/MunifTanjim/stremthru/compare/0.17.0...0.18.0) (2024-12-27)


### Features

* **stremio/wrap:** add configure button for upstream addon ([618e1df](https://github.com/MunifTanjim/stremthru/commit/618e1df549906a8b40471e57a2f44f24c4ad5c3a))
* **stremio/wrap:** forward client ip to upstream addon ([2ce883b](https://github.com/MunifTanjim/stremthru/commit/2ce883bba0a13178405b707bfe5b3cac13a6f0e4))
* **stremio:** add manifest validity check ([b619f10](https://github.com/MunifTanjim/stremthru/commit/b619f10007b46f8ba018e9a6c4f8d4365f35f699))


### Bug Fixes

* **stremio/sidekick:** fix double header on successful login ([62801c9](https://github.com/MunifTanjim/stremthru/commit/62801c92ed161c60d5342de317ee09f63f56caff))

## [0.17.0](https://github.com/MunifTanjim/stremthru/compare/0.16.0...0.17.0) (2024-12-26)


### Features

* **cache:** add method AddWithLifetime ([4bdf6b4](https://github.com/MunifTanjim/stremthru/commit/4bdf6b43cc4d44fe0580956d732eb2dc0e406e9a))
* **store:** add static videos ([ba0e514](https://github.com/MunifTanjim/stremthru/commit/ba0e514f09aba83a02fd6bce7b628e1996a47214))
* **store:** include filename in generated link ([85347ac](https://github.com/MunifTanjim/stremthru/commit/85347acb1f31fe742f124110303c2391a89244d8))
* **stremio/sidekick:** improve login ux ([c4e3e34](https://github.com/MunifTanjim/stremthru/commit/c4e3e34da9d45ef62f892656c176f1f3947730fd))
* **stremio/store:** update token field description ([2591e2f](https://github.com/MunifTanjim/stremthru/commit/2591e2fbb2ee31197448cab2d43a43fc6b38ed47))
* **stremio/wrap:** support magnet hash wrapping ([bd49120](https://github.com/MunifTanjim/stremthru/commit/bd491209afecef5e50556961d42ac3e9d4fdb722))


### Bug Fixes

* core.ParseBasicAuth .Token value ([1cd1240](https://github.com/MunifTanjim/stremthru/commit/1cd124069900a80e82e6d1969c8dfd8c3064179a))
* **stremio/store:** check allowed method correctly ([3a97a23](https://github.com/MunifTanjim/stremthru/commit/3a97a231aa93cc16af6005031acd9c7344efa3f1))

## [0.16.0](https://github.com/MunifTanjim/stremthru/compare/0.15.1...0.16.0) (2024-12-23)


### Features

* **request:** support passing query params ([f634ac7](https://github.com/MunifTanjim/stremthru/commit/f634ac7861fdef1a71eb8185760c413737482d24))
* **store/offcloud:** add initial implementation ([a7156f5](https://github.com/MunifTanjim/stremthru/commit/a7156f5d05195727814ae6a745a8929885504380))


### Bug Fixes

* **stremio/store:** allow trial subscription ([329781f](https://github.com/MunifTanjim/stremthru/commit/329781fb493b106f413f301c1ec2f4759312c33c))

## [0.15.1](https://github.com/MunifTanjim/stremthru/compare/0.15.0...0.15.1) (2024-12-21)


### Bug Fixes

* **stremio/wrap:** mark as wrapped only for proxy url ([d36a696](https://github.com/MunifTanjim/stremthru/commit/d36a69658cfd8f2637189960440bd0f0f015731a))
* **stremio:** add missing types for manifest ([0c25101](https://github.com/MunifTanjim/stremthru/commit/0c251011a628ba6385855f4ff5d992ab7559df80))

## [0.15.0](https://github.com/MunifTanjim/stremthru/compare/0.14.0...0.15.0) (2024-12-21)


### Features

* **stremio/sidekick:** improve button ux ([fc2928e](https://github.com/MunifTanjim/stremthru/commit/fc2928efce1283182ba23216b9799b450c66e434))
* **stremio/sidekick:** update login ui ([1176f5a](https://github.com/MunifTanjim/stremthru/commit/1176f5ade98fe6642ac3a8407485248fb973cec9))
* **stremio:** add description for addons ([e7f5758](https://github.com/MunifTanjim/stremthru/commit/e7f5758972b0f50f415dde928d9b81104025a02b))

## [0.14.0](https://github.com/MunifTanjim/stremthru/compare/0.13.1...0.14.0) (2024-12-20)


### Features

* **stremio/sidekick:** initial addon implementation ([1c88b4f](https://github.com/MunifTanjim/stremthru/commit/1c88b4fbf3b6cfadbb8d12a0963eda807c404d21))
* **stremio/sidekick:** support disabling addon ([e0ea92d](https://github.com/MunifTanjim/stremthru/commit/e0ea92d63cb74c4d475504d2d8ea3f662bd5b205))


### Bug Fixes

* **stremio:** use string body for addon client error ([87c764b](https://github.com/MunifTanjim/stremthru/commit/87c764bf847e6b60591058681c9e00c78a0d5f96))

## [0.13.1](https://github.com/MunifTanjim/stremthru/compare/0.13.0...0.13.1) (2024-12-19)


### Bug Fixes

* **stremio:** deduplicate id in configure page ([b56f934](https://github.com/MunifTanjim/stremthru/commit/b56f9344a00478a1ec61820dd702b68aadee34aa))
* **stremio:** stop loading indicator on failed request ([e370417](https://github.com/MunifTanjim/stremthru/commit/e3704178dfa013f91bb29ce02e62e793deafbcb3))

## [0.13.0](https://github.com/MunifTanjim/stremthru/compare/0.12.0...0.13.0) (2024-12-19)


### Features

* **stremio:** add addon - wrap ([bfc9e1c](https://github.com/MunifTanjim/stremthru/commit/bfc9e1c9ce1344568d6aae10edd097088780caeb))

## [0.12.0](https://github.com/MunifTanjim/stremthru/compare/0.11.1...0.12.0) (2024-12-19)


### Features

* add config for landing page ([e383a0d](https://github.com/MunifTanjim/stremthru/commit/e383a0dc13233b5604571e980b443f1401931ea5))
* **stremio:** improve landing page for store ([7a0638c](https://github.com/MunifTanjim/stremthru/commit/7a0638c48faed2f42757727764cbe578bd9a81ed))
* **stremio:** mention store name in manifest ([559467c](https://github.com/MunifTanjim/stremthru/commit/559467c76a249fb94abd9f94a3bbf8102fa2cddb))


### Bug Fixes

* **endpoint:** match landing page route exactly ([2d76b0e](https://github.com/MunifTanjim/stremthru/commit/2d76b0ed7433cce78608cb62cd93dd4f969225d7))

## [0.11.1](https://github.com/MunifTanjim/stremthru/compare/0.11.0...0.11.1) (2024-12-18)


### Bug Fixes

* **stremio:** malformed manifest for store ([886d2a3](https://github.com/MunifTanjim/stremthru/commit/886d2a342a40c0dd809cebe41d7688db73928f44))
* **stremio:** properly handle user data error for store ([ff6842d](https://github.com/MunifTanjim/stremthru/commit/ff6842d74a51db2aa55ecffac2d79c51f95610cc))

## [0.11.0](https://github.com/MunifTanjim/stremthru/compare/0.10.0...0.11.0) (2024-12-17)


### Features

* add landing page ([f499cbf](https://github.com/MunifTanjim/stremthru/commit/f499cbf722da4c84057e87e326272b316245191d))
* add version in health debug ([e9c1980](https://github.com/MunifTanjim/stremthru/commit/e9c1980ac17786be8015b67c164ec26345a17dbd))
* **stremio:** add addon - store ([39dca81](https://github.com/MunifTanjim/stremthru/commit/39dca81be9eed485877fa8b3c85c9aca1930181c))
* **stremio:** add config to toggle addons ([a6c06f8](https://github.com/MunifTanjim/stremthru/commit/a6c06f811a0b6e45a3a5b7faae47503b3907e926))

## [0.10.0](https://github.com/MunifTanjim/stremthru/compare/0.9.0...0.10.0) (2024-12-15)


### Features

* **store:** add added_at field for magnet list/get ([d772158](https://github.com/MunifTanjim/stremthru/commit/d772158053e4a519d43dc607125b4244afcc1ae0))

## [0.9.0](https://github.com/MunifTanjim/stremthru/compare/0.8.0...0.9.0) (2024-12-10)


### Features

* **db:** add 'heavy' tag for auto schema migration ([0d6b28f](https://github.com/MunifTanjim/stremthru/commit/0d6b28fd4cf98cb27e0fc1940a560e06c1f31b59))


### Bug Fixes

* **peer_token:** fix schema file for postgresql ([aad8e7b](https://github.com/MunifTanjim/stremthru/commit/aad8e7b37d504feaa749353d1937420b8607393b))

## [0.8.0](https://github.com/MunifTanjim/stremthru/compare/0.7.0...0.8.0) (2024-12-09)


### Features

* **db:** switch from libsql to sqlite3 ([dc9e0c8](https://github.com/MunifTanjim/stremthru/commit/dc9e0c86212ea1c050348415c9f04c1feab10c1d))
* **magnet_cache:** get rid of unnecessary transaction ([fb7b244](https://github.com/MunifTanjim/stremthru/commit/fb7b2441c1150d0499114183a891ffeabe1472c8))

## [0.7.0](https://github.com/MunifTanjim/stremthru/compare/0.6.0...0.7.0) (2024-12-07)


### Features

* **db:** handle connection and transaction better ([3c60920](https://github.com/MunifTanjim/stremthru/commit/3c609203f1953ac545549d562729c9c74c3688d6))
* **db:** log magnet_cache insert failure better ([0624b1a](https://github.com/MunifTanjim/stremthru/commit/0624b1a8460f83e48cd5c94bba79d112438159ee))
* **magnet_cache:** extract and fix db stuffs ([8fbeafb](https://github.com/MunifTanjim/stremthru/commit/8fbeafbb7c9a3099f203e1837d84adfbad9b0e2c))
* **store/realdebrid:** update error codes ([8a49941](https://github.com/MunifTanjim/stremthru/commit/8a499413edb220cfd32a124a2138797f1e7f28ad))

## [0.6.0](https://github.com/MunifTanjim/stremthru/compare/0.5.0...0.6.0) (2024-12-06)


### Features

* add support for uptream node ([f704542](https://github.com/MunifTanjim/stremthru/commit/f70454298382413dfe7b04d92799eaf376173cd9))
* **db:** add support for postgresql ([df3473c](https://github.com/MunifTanjim/stremthru/commit/df3473c461f9aae8a95d56a715befbfbd6461a6f))
* **db:** initial setup ([7371667](https://github.com/MunifTanjim/stremthru/commit/73716677b9a9301763a61e5f584da13f489e65f9))
* **db:** use wal mode for sqlite ([39f2b18](https://github.com/MunifTanjim/stremthru/commit/39f2b18e8c628c01a00d9c933d1b9ed16f8cdc5f))
* extract request stuffs ([031dd77](https://github.com/MunifTanjim/stremthru/commit/031dd77a09db0370e4344d682f9cd53e4c86a4d3))
* **peer:** introduce concept of peer ([18ced66](https://github.com/MunifTanjim/stremthru/commit/18ced66a55e6a72630767e8231eeeb783011212d))
* store magnet cache info in db ([7b32556](https://github.com/MunifTanjim/stremthru/commit/7b325560ac69f1a0e126df020feebccca8ca74c4))
* **store:** integrate upstream for check and track magnet cache ([f6bf4d7](https://github.com/MunifTanjim/stremthru/commit/f6bf4d7900c58d61b238fb075c58725f5bd158bc))
* **store:** update error code for invalid store name ([281041e](https://github.com/MunifTanjim/stremthru/commit/281041e978e2a6a66de37cc12b182df0b5ef9b4d))
* update header for buddy token ([45afd6d](https://github.com/MunifTanjim/stremthru/commit/45afd6dd4cf5df37fa2f4c248acf1ff0ffd598f6))


### Bug Fixes

* **config:** handle env var with empty value ([7a1abcf](https://github.com/MunifTanjim/stremthru/commit/7a1abcfee81d02fcf1c3128f4f2bb7733053f90e))

## [0.5.0](https://github.com/MunifTanjim/stremthru/compare/0.4.0...0.5.0) (2024-12-04)


### Features

* **store:** use local storage when buddy not available ([43fe0a3](https://github.com/MunifTanjim/stremthru/commit/43fe0a308af600fd44df7a680ecafd5163c466f0))


### Bug Fixes

* **store:** pass client ip only for non-proxy-authorized requests ([7f89bc3](https://github.com/MunifTanjim/stremthru/commit/7f89bc3dd889100529e71b29b675f395c4fa7668))

## [0.4.0](https://github.com/MunifTanjim/stremthru/compare/0.3.0...0.4.0) (2024-12-03)


### Features

* **buddy:** add auth token config ([f830911](https://github.com/MunifTanjim/stremthru/commit/f8309119fb8a469662027961c413cb10a00bab1e))
* **buddy:** add local cache ([73b869e](https://github.com/MunifTanjim/stremthru/commit/73b869ee810fd3547088794a4b500f55948ad755))
* **core:** rename magnet invalid error ([0b6be1f](https://github.com/MunifTanjim/stremthru/commit/0b6be1f7b0264c878da5ce0a7464eda999f460f1))
* **store/realdebrid:** support passing client ip ([1265f1b](https://github.com/MunifTanjim/stremthru/commit/1265f1bc8d1c897bfd27239d591f3793435eb751))
* **store:** add support for buddy ([5243279](https://github.com/MunifTanjim/stremthru/commit/5243279eac80290843c2243223b5d3c9213afcb3))
* **store:** integrate buddy with all stores ([cd4998d](https://github.com/MunifTanjim/stremthru/commit/cd4998d1543d72f17cdc14fca83082ea8216db0d))
* support redis cache ([3bfbe70](https://github.com/MunifTanjim/stremthru/commit/3bfbe70a7dfe16f12cb6689d5772e63eece4da8f))


### Bug Fixes

* handle upstream service unavailable ([80d69ab](https://github.com/MunifTanjim/stremthru/commit/80d69abc7266234c205eff726db300a0070e467d))
* **store:** nil-error for buddy ([1d597ab](https://github.com/MunifTanjim/stremthru/commit/1d597ab7d4e2f440fe966e09b824c00c89bfd613))

## [0.3.0](https://github.com/MunifTanjim/stremthru/compare/0.2.0...0.3.0) (2024-11-24)


### Features

* improve errors ([dcbe689](https://github.com/MunifTanjim/stremthru/commit/dcbe689d057a0b1714d4fb68b245f3dd8d3a9fa7))
* **store/premiumize:** improve types ([6d92bd9](https://github.com/MunifTanjim/stremthru/commit/6d92bd9c3d77381530f2ff02c6d63846a2586dfe))

## [0.2.0](https://github.com/MunifTanjim/stremthru/compare/0.1.0...0.2.0) (2024-11-23)


### Features

* **store:** support pagination for list magnets ([0869539](https://github.com/MunifTanjim/stremthru/commit/0869539a3ac4ac2e447af87658efc0612f05ec30))


### Bug Fixes

* **store/torbox:** handle 404 for list torrents ([9730b8a](https://github.com/MunifTanjim/stremthru/commit/9730b8a52bcba39a6c42180c2f2ce8f900b83441))
* **store/torbox:** handle extra item for list torrents ([a43167d](https://github.com/MunifTanjim/stremthru/commit/a43167d10b12046e452b6a879d92318839e16b4b))

## 0.1.0 (2024-11-21)


### Features

* add .env.example ([9f564f7](https://github.com/MunifTanjim/stremthru/commit/9f564f760f2878cccb7e281f15dfa55adea1a667))
* add Dockerfile ([ab4d4db](https://github.com/MunifTanjim/stremthru/commit/ab4d4db4a0fbe1cbd302430e965370243752808e))
* add health/__debug__ endpoint ([94c4268](https://github.com/MunifTanjim/stremthru/commit/94c4268b9d986b624a04647ff785a962e4d2da05))
* **core:** improve cache initialization ([8c31e5b](https://github.com/MunifTanjim/stremthru/commit/8c31e5bc5123fa4ecd9e74c68c49423abbde50e6))
* initial implementation ([054a20f](https://github.com/MunifTanjim/stremthru/commit/054a20f1ab84725f1221c9047c767db4d4db938a))
* pass X-StremThru-Store-Name request header to response ([010f626](https://github.com/MunifTanjim/stremthru/commit/010f62680aff744f41dddcb45c10325e5b7c41ac))
* **store/premiumize:** improve magnet status detection ([81f1f2a](https://github.com/MunifTanjim/stremthru/commit/81f1f2a07e220f605f1471d355b5d98a7ec41f14))
* **store/realdebrid:** improve add magnet ([0e9a3ca](https://github.com/MunifTanjim/stremthru/commit/0e9a3cab32d439e789fb99b54218530423570947))
* **store:** add .hash for GetMagnet and ListMagnets ([aa93af5](https://github.com/MunifTanjim/stremthru/commit/aa93af5f8fed38d2dd6ff8118e3d49893127cff6))
* **store:** add cache for torbox store ([dc2f26a](https://github.com/MunifTanjim/stremthru/commit/dc2f26a8e8f3abec69504e8ea8a19b688688a0eb))
* **store:** add enum for UserSubscriptionStatus ([5e9a0c9](https://github.com/MunifTanjim/stremthru/commit/5e9a0c956b83695b05b0fb16f2b7bb58c483602b))
* **store:** expose lowercase .hash for magnet ([709ec45](https://github.com/MunifTanjim/stremthru/commit/709ec45a85892c2c8b98e2a9d8fce261f49ee1f6))
* **store:** initial alldebrid integration ([8e80efe](https://github.com/MunifTanjim/stremthru/commit/8e80efe5eb14b16277a4dce35b8de42ea3d965b6))
* **store:** initial debridlink integration ([c31f836](https://github.com/MunifTanjim/stremthru/commit/c31f836f1bd7e0bba0ae6b62d6d64a7e90fb3a9d))
* **store:** initial premiumize integration ([d73fa42](https://github.com/MunifTanjim/stremthru/commit/d73fa426f233d8d76875545c7162cb56bbd04f6c))
* **store:** initial realdebrid integration ([440cab2](https://github.com/MunifTanjim/stremthru/commit/440cab237e5264df16b8655f2131f294a48cf5c0))
* **store:** initial torbox integration ([23d5cfd](https://github.com/MunifTanjim/stremthru/commit/23d5cfdddb6dc06b58c56e2fff3ca4731914b60d))
* **store:** support json payload in request body ([aa73c7e](https://github.com/MunifTanjim/stremthru/commit/aa73c7e58700cbeb26415c8b5de76ffd432ecd03))
* support fallback store auth config ([8a6cbd8](https://github.com/MunifTanjim/stremthru/commit/8a6cbd8a89844d6b8f77b92f38e8668c1b644cce))
* support proxy auth ([9659c05](https://github.com/MunifTanjim/stremthru/commit/9659c05c1629d2325664ff92500b1197c65ca426))


### Bug Fixes

* **core:** handle empty body for 204 status ([21417f1](https://github.com/MunifTanjim/stremthru/commit/21417f11107ea7f3a412e2829d2aa0eef49eada6))
* **core:** remove empty dn query in ParseMagnet ([2aa59ff](https://github.com/MunifTanjim/stremthru/commit/2aa59ffbc2e381d06487f35f78768ebb237e9080))
* **endpoint:** add missing early return ([274efee](https://github.com/MunifTanjim/stremthru/commit/274efeea4fc338e016103a824c7c566e2d2d5bab))
* **endpoint:** do not send null for empty array ([93edc4d](https://github.com/MunifTanjim/stremthru/commit/93edc4d99ea1d004f4d4aeb958385d53930f360c))
* **endpoint:** do not send null for empty array ([a2aba63](https://github.com/MunifTanjim/stremthru/commit/a2aba633506284cb7e534fb4c057ea6536dcebc0))
* **endpoint:** expose delete magnet ([8171a29](https://github.com/MunifTanjim/stremthru/commit/8171a29effe709a3d366a71c5896d98ecdafeb9d))
* **store/alldebrid:** ensure non-null .files for GetMagnet ([784ee1f](https://github.com/MunifTanjim/stremthru/commit/784ee1fa5eb637b782c296a7c6e01e69224e815f))
* **store/debridlink:** handle not found for GetMagnet ([5cb1fb7](https://github.com/MunifTanjim/stremthru/commit/5cb1fb7f20876e897a0794b904327dfe131fd831))
* **store/debridlink:** pass query params for ListSeedboxTorrents ([8a10e26](https://github.com/MunifTanjim/stremthru/commit/8a10e26519108b899ad65072af2b01687a0a21d9))
* **store/premiumize:** handle not found for GetMagnet ([77dc312](https://github.com/MunifTanjim/stremthru/commit/77dc31288f3bf084af2197dde5ed61506eca6e2b))
* **store/premiumize:** prefix file path with / ([a3eb584](https://github.com/MunifTanjim/stremthru/commit/a3eb5844b78612d0f6beac25c8bf508924627545))
* **store/realdebrid:** deal with inconsistent type in response ([5f22bfb](https://github.com/MunifTanjim/stremthru/commit/5f22bfb9d351619de0388a7c69bf58d4f3869b1a))
* **store/torbox:** error handling for get magnet ([e28e401](https://github.com/MunifTanjim/stremthru/commit/e28e401263ea0113dc5787ffad228eb640c0d82a))
* **store:** store name in error ([fee51a2](https://github.com/MunifTanjim/stremthru/commit/fee51a26dcab67cd3cfd0ca5791906c2de3c3167))


### Performance Improvements

* **store:** cache access link token verification ([0db97d2](https://github.com/MunifTanjim/stremthru/commit/0db97d2f8c235ce1f57ffa68e4db509bf645e0ef))


### Continuous Integration

* add release job ([d6bdd2e](https://github.com/MunifTanjim/stremthru/commit/d6bdd2ea57153ae03483cb8bc6639ea04bd913cc))
