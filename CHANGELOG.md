# Changelog

## [5.8.1](https://github.com/Flagsmith/flagsmith-go-client/compare/v5.8.0...v5.8.1) (2026-12-22)


### Dependency Updates

* Update golangci/golangci-lint-action action to v10 ([#274](https://github.com/Flagsmith/flagsmith-go-client/issues/274)) ([c5dec04](https://github.com/Flagsmith/flagsmith-go-client/commit/c5dec04aa398818360b8c1ca108a71bd0c13bfa1))

## [5.8.0](https://github.com/Flagsmith/flagsmith-go-client/compare/v5.7.0...v5.8.0) (2026-12-18)


### Features

* Add `EventOptions.Timestamp` ([#270](https://github.com/Flagsmith/flagsmith-go-client/issues/270)) ([07fd4b4](https://github.com/Flagsmith/flagsmith-go-client/commit/07fd4b410d66d2b4ab25dd218f0d1d4a7b4cde54))


### Bug Fixes

* API errors are not wrapped ([#230](https://github.com/Flagsmith/flagsmith-go-client/issues/230)) ([2c1f5ba](https://github.com/Flagsmith/flagsmith-go-client/commit/2c1f5baec29a98f0a13064202d2206ac68bd220e))
* use the configured HTTP client for the realtime stream ([#261](https://github.com/Flagsmith/flagsmith-go-client/issues/261)) ([bf6decb](https://github.com/Flagsmith/flagsmith-go-client/commit/bf6decb526acf53a0e05ea791d63a01b4c805a8b))


### CI

* Keep the Go workflow working with a read-only default GITHUB_TOKEN ([#267](https://github.com/Flagsmith/flagsmith-go-client/issues/267)) ([dca2de0](https://github.com/Flagsmith/flagsmith-go-client/commit/dca2de0e99c67d2cf76e963199126e2713afcb5e))
* Publish from a protected environment and pin actions ([#268](https://github.com/Flagsmith/flagsmith-go-client/issues/268)) ([2f1b7a6](https://github.com/Flagsmith/flagsmith-go-client/commit/2f1b7a609067c7d44c030e923f71dbfb3bb4c1c3))
* Stop Renovate bumping the SDK version in the spec harness ([#273](https://github.com/Flagsmith/flagsmith-go-client/issues/273)) ([b736082](https://github.com/Flagsmith/flagsmith-go-client/commit/b736082e5e9c18811c7160585404464b3b9c2754))
* Update sdk-spec to v0.10.1 ([#269](https://github.com/Flagsmith/flagsmith-go-client/issues/269)) ([2992cd5](https://github.com/Flagsmith/flagsmith-go-client/commit/2992cd5adcde9b67f373fa84fd6b6f9d938d452f))


### Dependency Updates

* pre-commit autoupdate ([#209](https://github.com/Flagsmith/flagsmith-go-client/issues/209)) ([4b3afc6](https://github.com/Flagsmith/flagsmith-go-client/commit/4b3afc6425ae8caa4ad98198ed08d956a2671bf0))
* Update actions/checkout action to v7 ([#219](https://github.com/Flagsmith/flagsmith-go-client/issues/219)) ([8dec774](https://github.com/Flagsmith/flagsmith-go-client/commit/8dec774230baffea92dc8d52b1eb8f4c60f84029))
* Update actions/setup-go action to v7.1.0 ([#220](https://github.com/Flagsmith/flagsmith-go-client/issues/220)) ([f13ed6c](https://github.com/Flagsmith/flagsmith-go-client/commit/f13ed6caed9f0ac94cdfa454a8469cbafd7ab54c))
* Update CodSpeedHQ/action action to v5.8.3 ([#241](https://github.com/Flagsmith/flagsmith-go-client/issues/241)) ([ccec2cb](https://github.com/Flagsmith/flagsmith-go-client/commit/ccec2cb7d042f68efdcef783e4885d2fd974cda2))
* Update module github.com/ohler55/ojg to v1.28.10 ([#215](https://github.com/Flagsmith/flagsmith-go-client/issues/215)) ([475e30d](https://github.com/Flagsmith/flagsmith-go-client/commit/475e30d3db0d8297044a4e84dbe07750392531fe))
* Update module github.com/stretchr/testify to v1.12.1 ([#225](https://github.com/Flagsmith/flagsmith-go-client/issues/225)) ([2f55dd7](https://github.com/Flagsmith/flagsmith-go-client/commit/2f55dd7622b0d76a699a36f5e6a9e6e1d7e0bdc3))
* Update module go.yaml.in/yaml/v3 to v3.0.6 ([#271](https://github.com/Flagsmith/flagsmith-go-client/issues/271)) ([b248db7](https://github.com/Flagsmith/flagsmith-go-client/commit/b248db7bd170c1d5de96e011afddfc217e37174b))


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
