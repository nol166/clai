# Changelog

## [0.6.0](https://github.com/nol166/clai/compare/v0.5.0...v0.6.0) (2026-12-27)


### Features

* OpenAI Responses API and gateway auth header support ([22f1f2d](https://github.com/nol166/clai/commit/22f1f2dfb6f0602da2703d7337bd42a70258033a))

## [0.5.0](https://github.com/nol166/clai/compare/v0.4.0...v0.5.0) (2026-08-17)


### Features

* add config profile update subcommand ([41bac73](https://github.com/nol166/clai/commit/41bac7365a2f9a24f7aba8edb444a4ab5173ca6b))
* add openrouter provider ([1a4dc7d](https://github.com/nol166/clai/commit/1a4dc7d0fd7866fcc100364393acb38e4e718359))
* add openrouter provider ([59276e6](https://github.com/nol166/clai/commit/59276e648971d63832e9db8b6f5a36e29df602d0))

## [0.4.0](https://github.com/nol166/clai/compare/v0.3.1...v0.4.0) (2026-08-05)


### Features

* add configurable api_key_header for anthropic provider ([73fa6a4](https://github.com/nol166/clai/commit/73fa6a4c13af8a4a0d5a0ebd04a1eca06367ca77))
* allow custom base URL for anthropic provider ([80666de](https://github.com/nol166/clai/commit/80666de85bc6d866a8899667f946e4c3e7ecd619))
* custom base URL and configurable api_key_header for anthropic provider ([1dfd456](https://github.com/nol166/clai/commit/1dfd456b45336df4a6099ac5a5659389182a610b))

## [0.3.1](https://github.com/nol166/clai/compare/v0.3.0...v0.3.1) (2026-07-11)


### Bug Fixes

* clipboard support on Windows and WSL ([a98e380](https://github.com/nol166/clai/commit/a98e3809a9238a270597b5a45c8f3d8c738199f8))
* clipboard support on Windows and WSL ([7a606c1](https://github.com/nol166/clai/commit/7a606c1d7f7ad22fd78e2a0b979e52c2e02917f5))

## [0.3.0](https://github.com/nol166/clai/compare/v0.2.2...v0.3.0) (2026-06-13)


### Features

* named provider profiles with active switching ([3563c5c](https://github.com/nol166/clai/commit/3563c5cea2e6bea3a6046e95ecd16f44b005edc3))
* named provider profiles with active switching ([30cff1a](https://github.com/nol166/clai/commit/30cff1acc4a8f89078e370f86890067e3857f207)), closes [#11](https://github.com/nol166/clai/issues/11)

## [0.2.2](https://github.com/nol166/clai/compare/v0.2.1...v0.2.2) (2026-04-26)


### Bug Fixes

* use PAT for release-please so CI triggers on release PRs ([d4a564c](https://github.com/nol166/clai/commit/d4a564c4ff1543abbf77f03756f5182cefd1c982))

## [0.2.1](https://github.com/nol166/clai/compare/v0.2.0...v0.2.1) (2026-04-26)


### Bug Fixes

* remove redundant CI push trigger on release-please branch ([b50fba0](https://github.com/nol166/clai/commit/b50fba087a88492bfbc24e31af9f38e7e4b01538))
* remove redundant push trigger on release-please branch from CI ([f4e3101](https://github.com/nol166/clai/commit/f4e31011d997f57cffb90abb4030373c95c14c9a))

## [0.2.0](https://github.com/nol166/clai/compare/v0.1.4...v0.2.0) (2026-04-26)


### Features

* show version under logo in help output ([451eeb2](https://github.com/nol166/clai/commit/451eeb229b806cf87341695749e6092e333fe0c0))


### Bug Fixes

* remove API key when setting different provider; fix model select… ([d47d6e9](https://github.com/nol166/clai/commit/d47d6e994e47fb7390ffb3a72ae218bc607d855e))
* remove API key when setting different provider; fix model selection by showing a list of models instead of hardcoding defaults ([6015d42](https://github.com/nol166/clai/commit/6015d42de6a5b18769caffc783ce9388e5c0034c))
* run CI on release-please branch so build check reports on release PRs ([0eec578](https://github.com/nol166/clai/commit/0eec5786a343ca91321b4f4c46dfb439fbabcfcf))

## [0.1.4](https://github.com/nol166/clai/compare/v0.1.3...v0.1.4) (2026-04-26)


### Bug Fixes

* show module version when installed via go install ([450a326](https://github.com/nol166/clai/commit/450a32638eb455a8827cb6a741e7e8be4f448e86))
* show module version when installed via go install ([c800f1f](https://github.com/nol166/clai/commit/c800f1f97689aa10db95ce684ca3b79efbc98155))

## [0.1.3](https://github.com/nol166/clai/compare/v0.1.2...v0.1.3) (2026-04-26)


### Bug Fixes

* checkout tagged commit for goreleaser build ([8a449da](https://github.com/nol166/clai/commit/8a449da46510c042a67b44731262551169c734a1))
* remove double-evaluation in goreleaser if condition ([1c3182a](https://github.com/nol166/clai/commit/1c3182aca2aa2f906cc283e2b9f8d74288bd4ec7))
* run goreleaser from release-please job to bypass GITHUB_TOKEN restriction ([0f4c6ac](https://github.com/nol166/clai/commit/0f4c6ace17cb6e6bfa75d019216a39a9b05c87b8))
* run goreleaser from release-please job to bypass GITHUB_TOKEN restriction ([1877380](https://github.com/nol166/clai/commit/1877380623127229112974655994140413cdb3ad))

## [0.1.2](https://github.com/nol166/clai/compare/v0.1.1...v0.1.2) (2026-04-26)


### Bug Fixes

* trigger goreleaser on release created not tag push ([fc331dc](https://github.com/nol166/clai/commit/fc331dc6a2fe17e770cd84b826afb7c2eec0a49c))
* trigger goreleaser on release created not tag push ([3cfc6bd](https://github.com/nol166/clai/commit/3cfc6bdea2269dc488f7c22a2155ce6f470c66f5))

## [0.1.1](https://github.com/nol166/clai/compare/v0.1.0...v0.1.1) (2026-04-26)


### Bug Fixes

* remove redundant newline in config_cmd Println ([6d9e8f4](https://github.com/nol166/clai/commit/6d9e8f43488bac829d13b86e4441db992731c9d9))
