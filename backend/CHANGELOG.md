# Changelog

## [0.16.0](https://github.com/andreistefanciprian/phrasely/compare/backend-v0.15.0...backend-v0.16.0) (2026-12-26)


### Features

* **auth:** add dedicated plugin reviewer sign-in ([#366](https://github.com/andreistefanciprian/phrasely/issues/366)) ([09a6d63](https://github.com/andreistefanciprian/phrasely/commit/09a6d63692e14230cfd8a29074b53e1ebcf390ab))

## [0.15.0](https://github.com/andreistefanciprian/phrasely/compare/backend-v0.14.0...backend-v0.15.0) (2026-12-20)


### Features

* rebrand as Living Vocabulary ([#359](https://github.com/andreistefanciprian/phrasely/issues/359)) ([ea70fc7](https://github.com/andreistefanciprian/phrasely/commit/ea70fc78393539e778db9ee2d6dbe39f141abf40))

## [0.14.0](https://github.com/andreistefanciprian/phrasely/compare/backend-v0.13.3...backend-v0.14.0) (2026-12-07)


### Features

* **infra:** complete GCP production cutover ([cb60c9d](https://github.com/andreistefanciprian/phrasely/commit/cb60c9d73ea66d259979c489f82d9d0b999001e3))

## [0.13.3](https://github.com/andreistefanciprian/phrasely/compare/backend-v0.13.2...backend-v0.13.3) (2026-09-15)


### Bug Fixes

* **auth:** fail closed for magic-link logging ([d545c9d](https://github.com/andreistefanciprian/phrasely/commit/d545c9d8a73fa167d34f110cf3f6c79f6a11fb80))
* **auth:** hash magic-link tokens at rest ([70af3c1](https://github.com/andreistefanciprian/phrasely/commit/70af3c134fe2fd6ce3999d0919c9e1fa90f7a495))

## [0.13.2](https://github.com/andreistefanciprian/phrasely/compare/backend-v0.13.1...backend-v0.13.2) (2026-09-14)


### Bug Fixes

* **auth:** preserve verified users on rollback ([69838e4](https://github.com/andreistefanciprian/phrasely/commit/69838e421adca9712083755afbbe4fe21d983d7f))

## [0.13.1](https://github.com/andreistefanciprian/phrasely/compare/backend-v0.13.0...backend-v0.13.1) (2026-09-14)


### Bug Fixes

* **auth:** defer user creation until verification ([b25c9a9](https://github.com/andreistefanciprian/phrasely/commit/b25c9a956b38307eb0474e2c7b16999223e84716))
* **auth:** validate magic-link email requests ([e9acb9f](https://github.com/andreistefanciprian/phrasely/commit/e9acb9fa65234d2ae705ac7ea3bf0a600d99b9a1))

## [0.13.0](https://github.com/andreistefanciprian/phrasely/compare/backend-v0.12.0...backend-v0.13.0) (2026-09-12)


### Features

* **audio:** log shuffle listen lifecycle ([26fc890](https://github.com/andreistefanciprian/phrasely/commit/26fc89049847f26431661ad521a911c202e2b0f3))

## [0.12.0](https://github.com/andreistefanciprian/phrasely/compare/backend-v0.11.0...backend-v0.12.0) (2026-09-11)


### Features

* **backend:** add authenticated phrase audio endpoint ([646d1fb](https://github.com/andreistefanciprian/phrasely/commit/646d1fb97d5eb646bfad95e90e0a3024cf119524))
* **backend:** add ElevenLabs speech adapter ([bdc8c14](https://github.com/andreistefanciprian/phrasely/commit/bdc8c146c525fc9158eca21887cda608d1af9c4d))
* **backend:** add R2 audio cache adapter ([450878f](https://github.com/andreistefanciprian/phrasely/commit/450878f441c58fb800e8c77d835d625bc5599461))


### Bug Fixes

* **backend:** bound R2 cache requests ([f2dd0ad](https://github.com/andreistefanciprian/phrasely/commit/f2dd0ad5535c8e002ea969ee630a39736b4460df))
* **backend:** harden phrase audio endpoint ([e230402](https://github.com/andreistefanciprian/phrasely/commit/e230402ba9ebf9dbb96f9ff7639385dacf12811d))
* **backend:** include audio package in Docker build ([7b24a49](https://github.com/andreistefanciprian/phrasely/commit/7b24a49e98608901765d90ce836f00efd8e17b01))

## [0.11.0](https://github.com/andreistefanciprian/phrasely/compare/backend-v0.10.0...backend-v0.11.0) (2026-09-09)


### ⚠ BREAKING CHANGES

* phrase headwords are now structured objects and source_urls is removed from the API contract.

### Features

* implement structured headwords ([5ddcab2](https://github.com/andreistefanciprian/phrasely/commit/5ddcab2fdb1ae880265084805ee8cbde12f131b5))

## [0.10.0](https://github.com/andreistefanciprian/phrasely/compare/backend-v0.9.0...backend-v0.10.0) (2026-09-03)


### Features

* add system-aware dark mode ([5f547cc](https://github.com/andreistefanciprian/phrasely/commit/5f547cc818cdac3c1d745069306a4f486b86a540))
* **backend:** add phrase digest dark mode ([ae194ff](https://github.com/andreistefanciprian/phrasely/commit/ae194ff2425a7a725463a828c7a89a0c1847e435))


### Bug Fixes

* **backend:** keep digest CTA rounded in dark mode ([fb6f2b4](https://github.com/andreistefanciprian/phrasely/commit/fb6f2b4163a9074cd9230dd2db7aef9713865dee))

## [0.9.0](https://github.com/andreistefanciprian/phrasely/compare/backend-v0.8.0...backend-v0.9.0) (2026-09-03)


### Features

* **backend:** redesign phrase digest email ([b431091](https://github.com/andreistefanciprian/phrasely/commit/b43109157812dd9427675c5d29411783acf5a98c))

## [0.8.0](https://github.com/andreistefanciprian/phrasely/compare/backend-v0.7.4...backend-v0.8.0) (2026-09-01)


### Features

* **backend:** add waitlist signup endpoint ([96669cf](https://github.com/andreistefanciprian/phrasely/commit/96669cf0db78d88e5fccce6f3ffea10337f3a866))


### Bug Fixes

* **backend:** validate waitlist source values, drop unused struct ([8906c14](https://github.com/andreistefanciprian/phrasely/commit/8906c14d49e4131b7aca615156f0127e153c9f61))
* **frontend:** align empty collection states ([324fde0](https://github.com/andreistefanciprian/phrasely/commit/324fde05c751f3d755314e33155a63dc1a8a4efe))

## [0.7.4](https://github.com/andreistefanciprian/phrasely/compare/backend-v0.7.3...backend-v0.7.4) (2026-08-16)


### Bug Fixes

* **oauth:** preserve MCP resource indicators ([2683a24](https://github.com/andreistefanciprian/phrasely/commit/2683a24d2d1dc4298d7e69d0cb564ed245697568))

## [0.7.3](https://github.com/andreistefanciprian/phrasely/compare/backend-v0.7.2...backend-v0.7.3) (2026-08-16)


### Bug Fixes

* **mcp:** expose OAuth tools to ChatGPT ([68839f4](https://github.com/andreistefanciprian/phrasely/commit/68839f41be71470c1dd1eb4e83c608a31a579082))

## [0.7.2](https://github.com/andreistefanciprian/phrasely/compare/backend-v0.7.1...backend-v0.7.2) (2026-08-07)


### Bug Fixes

* prevent curator from generating markdown in curated phrases ([04ec23c](https://github.com/andreistefanciprian/phrasely/commit/04ec23ceefab50e6083aa691925de39e3689c866)), closes [#173](https://github.com/andreistefanciprian/phrasely/issues/173)

## [0.7.1](https://github.com/andreistefanciprian/phrasely/compare/backend-v0.7.0...backend-v0.7.1) (2026-07-08)


### Bug Fixes

* **backend:** use ?? as the curate placeholder instead of (?) ([0169cf8](https://github.com/andreistefanciprian/phrasely/commit/0169cf8b21a18b94a5f42af0ea27768a34d12248))

## [0.7.0](https://github.com/andreistefanciprian/phrasely/compare/backend-v0.6.1...backend-v0.7.0) (2026-06-26)


### Features

* **backend:** deep-link phrase digest email to the specific phrase ([b9645b2](https://github.com/andreistefanciprian/phrasely/commit/b9645b2b163e54d17bed98463aed0964c9a6ee02))

## [0.6.1](https://github.com/andreistefanciprian/phrasely/compare/backend-v0.6.0...backend-v0.6.1) (2026-06-22)


### Bug Fixes

* **phrasedigest:** remove fixed UTC hour gate ([c9a51c9](https://github.com/andreistefanciprian/phrasely/commit/c9a51c9362dd70c4d3b0e8f834718bd52c254126))

## [0.6.0](https://github.com/andreistefanciprian/phrasely/compare/backend-v0.5.0...backend-v0.6.0) (2026-06-21)


### Features

* **backend,frontend:** add Phrase Digest email feature ([90d719f](https://github.com/andreistefanciprian/phrasely/commit/90d719f713f62c4654016fe62515012610dc773d))


### Bug Fixes

* **docs:** align phrase-digest worker schedule description with actual cron ([7707ccd](https://github.com/andreistefanciprian/phrasely/commit/7707ccd596fdebf11f9ce642fbe355f8da0cd7a8))

## [0.5.0](https://github.com/andreistefanciprian/phrasely/compare/backend-v0.4.0...backend-v0.5.0) (2026-06-20)


### Features

* **backend,frontend:** add related phrases and rename shuffle page ([427302a](https://github.com/andreistefanciprian/phrasely/commit/427302a8fddb7c0b8e41e2321481c9bd4bb1983f))

## [0.4.0](https://github.com/andreistefanciprian/phrasely/compare/backend-v0.3.0...backend-v0.4.0) (2026-06-20)


### Features

* **backend,mcp:** add sample_phrases tool and GET /api/v1/phrases/random endpoint ([c7cbb17](https://github.com/andreistefanciprian/phrasely/commit/c7cbb17310a8662c32a8765a4c199a5bc5320112)), closes [#134](https://github.com/andreistefanciprian/phrasely/issues/134)


### Bug Fixes

* **mcp,backend:** address code review findings on sample_phrases ([3d05873](https://github.com/andreistefanciprian/phrasely/commit/3d05873e71b420223abdfdaf84103e23dc91af90))

## [0.3.0](https://github.com/andreistefanciprian/phrasely/compare/backend-v0.2.2...backend-v0.3.0) (2026-06-20)


### Features

* **backend+mcp:** add phrases summary endpoint and update list_phrases tool ([693fa1a](https://github.com/andreistefanciprian/phrasely/commit/693fa1a06b0aedf754e1f521b05098428942ca04)), closes [#133](https://github.com/andreistefanciprian/phrasely/issues/133)
* **backend+mcp:** restore headword filter on summary endpoint and fix test shape assertion ([75a24ca](https://github.com/andreistefanciprian/phrasely/commit/75a24ca4e0101177e5d64812a48e4367e7e6a1bd))

## [0.2.2](https://github.com/andreistefanciprian/phrasely/compare/backend-v0.2.1...backend-v0.2.2) (2026-06-19)


### Bug Fixes

* **backend:** make OAuth access token TTL configurable via OAUTH_ACCESS_TOKEN_TTL ([633615b](https://github.com/andreistefanciprian/phrasely/commit/633615bfc03852f7bda0e3b6384f7663c011dae9))
* **backend:** update oauth handler tests for OAUTH_ACCESS_TOKEN_TTL param ([3114ff0](https://github.com/andreistefanciprian/phrasely/commit/3114ff03323cf96841cfc48ce0b3fd33118576e7))

## [0.2.1](https://github.com/andreistefanciprian/phrasely/compare/backend-v0.2.0...backend-v0.2.1) (2026-06-18)


### Bug Fixes

* **backend:** make embed-backfill async with per-phrase progress logging ([8255dfb](https://github.com/andreistefanciprian/phrasely/commit/8255dfb3a59032df2ba1d4aeaa89cc352631f9d3))

## [0.2.0](https://github.com/andreistefanciprian/phrasely/compare/backend-v0.1.0...backend-v0.2.0) (2026-06-18)


### Features

* **backend:** add semantic phrase search endpoint ([7799ea4](https://github.com/andreistefanciprian/phrasely/commit/7799ea4dec9d1dd7a57f3dcff224ef5b5f73ba7f))


### Bug Fixes

* **backend:** trim and cap search query in semantic search handler ([5b069e5](https://github.com/andreistefanciprian/phrasely/commit/5b069e5bab24ee3eeb9bc95bed1a9113f83ef943))
* **frontend:** restore empty-state message when user has no phrases ([5b069e5](https://github.com/andreistefanciprian/phrasely/commit/5b069e5bab24ee3eeb9bc95bed1a9113f83ef943))

## [0.1.0](https://github.com/andreistefanciprian/phrasely/compare/backend-v0.0.10...backend-v0.1.0) (2026-06-17)


### Features

* **backend:** add pgvector foundation for semantic phrase search ([#102](https://github.com/andreistefanciprian/phrasely/issues/102)) ([27ae101](https://github.com/andreistefanciprian/phrasely/commit/27ae101f360819d1e156a5ab75cc9ba5cf5cfe4f))

## [0.0.10](https://github.com/andreistefanciprian/phrasely/compare/backend-v0.0.9...backend-v0.0.10) (2026-06-17)


### Features

* **mcp:** implement RFC 7009 token revocation endpoint ([c585c2b](https://github.com/andreistefanciprian/phrasely/commit/c585c2b7a4f2757735ccc7472d747e2ef8948689))


### Bug Fixes

* **frontend:** improve logging, comments and test coverage for token revocation ([0174a04](https://github.com/andreistefanciprian/phrasely/commit/0174a042f2a9add82cfb0081461de5ba5d920626))
* **frontend:** revoke OAuth tokens when user denies consent ([44153c1](https://github.com/andreistefanciprian/phrasely/commit/44153c1f113c69bf089e7a6f32ea147e21da50e8))

## [0.0.9](https://github.com/andreistefanciprian/phrasely/compare/backend-v0.0.8...backend-v0.0.9) (2026-06-16)


### Features

* **backend:** add configurable log level via LOG_LEVEL env var ([#77](https://github.com/andreistefanciprian/phrasely/issues/77)) ([e3d05ff](https://github.com/andreistefanciprian/phrasely/commit/e3d05ff638ac44acf42fb2b7a2e7f1a854d9e888))

## [0.0.8](https://github.com/andreistefanciprian/phrasely/compare/backend-v0.0.7...backend-v0.0.8) (2026-06-16)


### Features

* **backend:** add refresh_token grant with rotation ([#71](https://github.com/andreistefanciprian/phrasely/issues/71)) ([24f9f93](https://github.com/andreistefanciprian/phrasely/commit/24f9f93fdfc81465d55445d33bf57a8767b59917))
* **mcp:** thread per-request OAuth JWT into MCP tools ([#73](https://github.com/andreistefanciprian/phrasely/issues/73)) ([6cc03ab](https://github.com/andreistefanciprian/phrasely/commit/6cc03ab83833b0b9a84231bdeb00b381416c0f02))

## [0.0.7](https://github.com/andreistefanciprian/phrasely/compare/backend-v0.0.6...backend-v0.0.7) (2026-06-16)


### Features

* **backend:** add OAuth 2.1 token endpoint with PKCE verification ([#67](https://github.com/andreistefanciprian/phrasely/issues/67)) ([4f9cf54](https://github.com/andreistefanciprian/phrasely/commit/4f9cf540a91177867aeb9f512f1508cb2d2a0d12))

## [0.0.6](https://github.com/andreistefanciprian/phrasely/compare/backend-v0.0.5...backend-v0.0.6) (2026-06-16)


### Features

* **frontend:** add OAuth 2.1 consent screen at /authorize ([#64](https://github.com/andreistefanciprian/phrasely/issues/64)) ([456c3c3](https://github.com/andreistefanciprian/phrasely/commit/456c3c3a5abe430662db504734b6e1ac91ec8141))

## [0.0.5](https://github.com/andreistefanciprian/phrasely/compare/backend-v0.0.4...backend-v0.0.5) (2026-06-16)


### Features

* **backend:** add internal OAuth authorize endpoint ([a42cdd1](https://github.com/andreistefanciprian/phrasely/commit/a42cdd1695af0f5b6b28f7d8f8358e89a103ee49))
* **mcp:** add OAuth 2.1 discovery and dynamic client registration proxy ([e62f196](https://github.com/andreistefanciprian/phrasely/commit/e62f196304af50c54b6a785c39cbd022c086ca46))

## [0.0.4](https://github.com/andreistefanciprian/phrasely/compare/backend-v0.0.3...backend-v0.0.4) (2026-06-16)


### Features

* **backend:** add Dynamic Client Registration internal endpoint ([e8022c3](https://github.com/andreistefanciprian/phrasely/commit/e8022c39b01983bd4e5e5a047747aa33763ce2df))


### Bug Fixes

* **backend:** narrow internal route exemption to /internal/oauth/ ([09a1119](https://github.com/andreistefanciprian/phrasely/commit/09a1119ab8a33b93fe1f3515acd9a3840186a2d2))

## [0.0.3](https://github.com/andreistefanciprian/phrasely/compare/backend-v0.0.2...backend-v0.0.3) (2026-06-15)


### Bug Fixes

* **backend:** improve curate prompt for idiom dictionary links ([0185a92](https://github.com/andreistefanciprian/phrasely/commit/0185a92b66189281d5ce0fa40520049a964c811b))
* **backend:** improve curate prompt for idiom dictionary links ([36168d5](https://github.com/andreistefanciprian/phrasely/commit/36168d56d2d80e45403ba3840a2565ab0f2045d2))

## [0.0.2](https://github.com/andreistefanciprian/phrasely/compare/backend-v0.0.1...backend-v0.0.2) (2026-06-12)


### Features

* **backend:** make magic link and JWT expiry configurable ([e805887](https://github.com/andreistefanciprian/phrasely/commit/e80588786ce9d85c79f09938aa80ebdb31b4d7ec))

## 0.0.1 (2026-06-12)


### Bug Fixes

* **backend:** reject blank headword strings ([499fcfd](https://github.com/andreistefanciprian/phrasely/commit/499fcfd6391729012329c2cbbb24fad97fdbf1db))
* **backend:** reject blank headword strings ([cb7b826](https://github.com/andreistefanciprian/phrasely/commit/cb7b8269f2c8c708bf92a77e6ff5791bdac18272))
