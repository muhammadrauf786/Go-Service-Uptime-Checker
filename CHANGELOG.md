# Changelog

## [0.1.0] - 2026-12-27

Initial public release, published 2026-12-27.

Repository created: 2026-08-02. First commit committer date: 2026-06-07, which predates repository creation and is labelled here for honesty, not as the release date.

### Added

- Go health checker library: concurrent URL polling on a ticker, shared client timeout, aggregated JSON health report with 200 and 503 semantics
- Two tests covering mixed 200 and 500 aggregation and timeout handling, read on 2026-12-27, not run in the checking environment because Go was unavailable there
- Professional README and community files, with verified limitations including empty list reporting healthy and double Stop panic
