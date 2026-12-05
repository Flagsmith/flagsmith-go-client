# Changelog

## [5.7.1](https://github.com/Flagsmith/flagsmith-go-client/compare/v5.7.0...v5.7.1) (2026-12-05)


### CI

* Keep the Go workflow working with a read-only default GITHUB_TOKEN ([#267](https://github.com/Flagsmith/flagsmith-go-client/issues/267)) ([dca2de0](https://github.com/Flagsmith/flagsmith-go-client/commit/dca2de0e99c67d2cf76e963199126e2713afcb5e))
* Publish from a protected environment and pin actions ([#268](https://github.com/Flagsmith/flagsmith-go-client/issues/268)) ([2f1b7a6](https://github.com/Flagsmith/flagsmith-go-client/commit/2f1b7a609067c7d44c030e923f71dbfb3bb4c1c3))
* Update sdk-spec to v0.10.1 ([#269](https://github.com/Flagsmith/flagsmith-go-client/issues/269)) ([2992cd5](https://github.com/Flagsmith/flagsmith-go-client/commit/2992cd5adcde9b67f373fa84fd6b6f9d938d452f))


### Other

* Use the shared Renovate preset ([#262](https://github.com/Flagsmith/flagsmith-go-client/issues/262)) ([8c8a622](https://github.com/Flagsmith/flagsmith-go-client/commit/8c8a6225f231f97818b09ed1fd884b03a4c74da9))

## [5.7.0](https://github.com/Flagsmith/flagsmith-go-client/compare/v5.6.0...v5.7.0) (2026-11-20)


### Features

* Every SDK includes `reason` in responses for identity and environment flags ([#258](https://github.com/Flagsmith/flagsmith-go-client/issues/258)) ([0ef6d32](https://github.com/Flagsmith/flagsmith-go-client/commit/0ef6d32ca3d006f9b725003ac33a166a32b0cfff))

## [5.6.0](https://github.com/Flagsmith/flagsmith-go-client/compare/v5.5.0...v5.6.0) (2026-11-13)


### Features

* Retry event delivery and flush on close ([#254](https://github.com/Flagsmith/flagsmith-go-client/issues/254)) ([3cc0973](https://github.com/Flagsmith/flagsmith-go-client/commit/3cc0973587a276a3a3d5a2c190b5f6aa6420d6cb))


### Dependency Updates

* update dependency flagengine/engine-test-data to v3.13.2 ([#244](https://github.com/Flagsmith/flagsmith-go-client/issues/244)) ([0a40fc7](https://github.com/Flagsmith/flagsmith-go-client/commit/0a40fc7e943a40cb0e9aa75f8965f0c55f3e539b))

## [5.5.0](https://github.com/Flagsmith/flagsmith-go-client/compare/v5.4.0...v5.5.0) (2026-11-06)


### Features

* Record exposures under local evaluation ([#246](https://github.com/Flagsmith/flagsmith-go-client/issues/246)) ([4ef3277](https://github.com/Flagsmith/flagsmith-go-client/commit/4ef3277f386e32d38a9bbc45c634b863bfefb22b))


### Other

* Let Renovate keep updating spec bumps the webhook handler commits to ([#249](https://github.com/Flagsmith/flagsmith-go-client/issues/249)) ([b8b7e88](https://github.com/Flagsmith/flagsmith-go-client/commit/b8b7e88e3aa8c610ee9d9a0486f65a2f0512c096))

## [5.4.0](https://github.com/Flagsmith/flagsmith-go-client/compare/v5.3.0...v5.4.0) (2026-11-04)


### Features

* **CI:** Set up CodSpeed ([#239](https://github.com/Flagsmith/flagsmith-go-client/issues/239)) ([adc44cb](https://github.com/Flagsmith/flagsmith-go-client/commit/adc44cb6a9f02e19029fbcc8b840a494c7218b49))
* **Flag Dependency:** Evaluate flags that depend on other flags ([#238](https://github.com/Flagsmith/flagsmith-go-client/issues/238)) ([ac1d574](https://github.com/Flagsmith/flagsmith-go-client/commit/ac1d574d3b2082eb86c1a28524526987d66462e3))


### CI

* Label Renovate's SDK spec bump PRs ([#236](https://github.com/Flagsmith/flagsmith-go-client/issues/236)) ([626676c](https://github.com/Flagsmith/flagsmith-go-client/commit/626676cee775405a4593ba0a42a222421deb9ba8))
* Run the Flagsmith SDK behavioural spec ([#232](https://github.com/Flagsmith/flagsmith-go-client/issues/232)) ([5026d1a](https://github.com/Flagsmith/flagsmith-go-client/commit/5026d1aa6e89d25c555d054e0665fce5058f0994))


### Dependency Updates

* update dependency flagsmith/sdk-spec to v0.6.0 ([#237](https://github.com/Flagsmith/flagsmith-go-client/issues/237)) ([cd7e433](https://github.com/Flagsmith/flagsmith-go-client/commit/cd7e433c2e32a4c75e0ad31d9590cfe6340e13c5))


### Tests

* Assert the results of pending flushes when one batch fails ([#233](https://github.com/Flagsmith/flagsmith-go-client/issues/233)) ([4156489](https://github.com/Flagsmith/flagsmith-go-client/commit/415648983c35936a04e8b0d5ad0e9604705afdf8))

## [5.3.0](https://github.com/Flagsmith/flagsmith-go-client/compare/v5.2.0...v5.3.0) (2026-10-05)


### Features

* experimentation support (experiment flags and events) ([#229](https://github.com/Flagsmith/flagsmith-go-client/issues/229)) ([e22b3f5](https://github.com/Flagsmith/flagsmith-go-client/commit/e22b3f5759d4bc9d8c05d702b2afc6c2867b3feb))


### CI

* Add release-please configuration ([#223](https://github.com/Flagsmith/flagsmith-go-client/issues/223)) ([f190ee3](https://github.com/Flagsmith/flagsmith-go-client/commit/f190ee398b48115d9eb26c9b8ebd245b22cc2718))


### Dependency Updates

* update module github.com/stretchr/testify to v1.12.0 ([#224](https://github.com/Flagsmith/flagsmith-go-client/issues/224)) ([72a2639](https://github.com/Flagsmith/flagsmith-go-client/commit/72a263967867e7b1b1394cf14394a45cc2786105))
* update module golang.org/x/net to v0.58.0 ([#218](https://github.com/Flagsmith/flagsmith-go-client/issues/218)) ([ca9da26](https://github.com/Flagsmith/flagsmith-go-client/commit/ca9da26a66d1c525297d55b414403e38c6df0962))
