# Changelog

## [2.0.3](https://github.com/grafana/plugin-ci-workflows/compare/plugins-release-please/v2.0.2...plugins-release-please/v2.0.3) (2026-12-24)


### 🔧 Chores

* **deps:** update googleapis/release-please-action action to v5.0.2 ([#1496](https://github.com/grafana/plugin-ci-workflows/issues/1496)) ([5df29d8](https://github.com/grafana/plugin-ci-workflows/commit/5df29d8dc6c29717d9f2fd61f0eb84d5f24be0ea))
* **deps:** update googleapis/release-please-action action to v5.0.4 ([#1512](https://github.com/grafana/plugin-ci-workflows/issues/1512)) ([7c8793e](https://github.com/grafana/plugin-ci-workflows/commit/7c8793e6b8a49139e755784b0165d5528d39196f))
* **deps:** update grafana/shared-workflows/create-github-app-token action to v1.0 ([#1086](https://github.com/grafana/plugin-ci-workflows/issues/1086)) ([d29e4f7](https://github.com/grafana/plugin-ci-workflows/commit/d29e4f74f644dde21b5681045c0f68035d6ecfa5))

## [2.0.2](https://github.com/grafana/plugin-ci-workflows/compare/plugins-release-please/v2.0.1...plugins-release-please/v2.0.2) (2026-08-19)


### 🔧 Chores

* **deps:** update actions/checkout action to v6.0.3 ([#773](https://github.com/grafana/plugin-ci-workflows/issues/773)) ([feb7de9](https://github.com/grafana/plugin-ci-workflows/commit/feb7de9055df9e767976f25faffb29512900c69a))
* **deps:** update actions/checkout action to v6.1.0 ([#902](https://github.com/grafana/plugin-ci-workflows/issues/902)) ([99fedb9](https://github.com/grafana/plugin-ci-workflows/commit/99fedb9ba38aa16f7cff3260c4c5a9a0ff54e24e))
* **deps:** update googleapis/release-please-action action to v5 - abandoned ([#794](https://github.com/grafana/plugin-ci-workflows/issues/794)) ([fed734f](https://github.com/grafana/plugin-ci-workflows/commit/fed734feafc3d3f8d123b791aeb708a263d19a30))
* **deps:** update grafana/shared-workflows/create-github-app-token action to v0.3.1 ([#792](https://github.com/grafana/plugin-ci-workflows/issues/792)) ([33ca773](https://github.com/grafana/plugin-ci-workflows/commit/33ca773178b13fb9db12e756117fde47ded6b48e))

## [2.0.1](https://github.com/grafana/plugin-ci-workflows/compare/plugins-release-please/v2.0.0...plugins-release-please/v2.0.1) (2026-05-20)


### 🐛 Bug Fixes

* fix GATB app name in release-please workflow ([#732](https://github.com/grafana/plugin-ci-workflows/issues/732)) ([86c9535](https://github.com/grafana/plugin-ci-workflows/commit/86c9535c0b206c45990f53ece10840230e21b471))

## [2.0.0](https://github.com/grafana/plugin-ci-workflows/compare/plugins-release-please/v1.0.1...plugins-release-please/v2.0.0) (2026-05-20)


### ⚠ BREAKING CHANGES

* **security:** migrate release-please workflow to GitHub App auth to GATB ([#729](https://github.com/grafana/plugin-ci-workflows/issues/729))

### 🎉 Features

* **security:** migrate release-please workflow to GitHub App auth to GATB ([#729](https://github.com/grafana/plugin-ci-workflows/issues/729)) ([a3744ba](https://github.com/grafana/plugin-ci-workflows/commit/a3744ba1073c7edc9e949a481ec26934e62f62a2))


### 📝 Documentation

* improve release-please example and action description ([#710](https://github.com/grafana/plugin-ci-workflows/issues/710)) ([f4af5b2](https://github.com/grafana/plugin-ci-workflows/commit/f4af5b22a36a52882782c308bf482f6e712a0a4a))


### ♻️ Code Refactoring

* **security:** mask and unexport secrets when necessary ([#625](https://github.com/grafana/plugin-ci-workflows/issues/625)) ([54e4c09](https://github.com/grafana/plugin-ci-workflows/commit/54e4c0970bbcb4925dfaed840a92a3a79d4f8d88))


### 🔧 Chores

* **deps:** update actions/checkout action to v5.0.1 ([#413](https://github.com/grafana/plugin-ci-workflows/issues/413)) ([8c591cd](https://github.com/grafana/plugin-ci-workflows/commit/8c591cdfe41c0ead6a235dcdb51f5e74af15642d))
* **deps:** update actions/checkout action to v6 ([#437](https://github.com/grafana/plugin-ci-workflows/issues/437)) ([949a63c](https://github.com/grafana/plugin-ci-workflows/commit/949a63c075e5e00352872d5447919635da59c2f2))
* **deps:** update actions/checkout action to v6.0.1 ([#455](https://github.com/grafana/plugin-ci-workflows/issues/455)) ([aec5016](https://github.com/grafana/plugin-ci-workflows/commit/aec5016c9a2acddc606cb728b5abfbc53eebe6e3))
* **deps:** update actions/checkout action to v6.0.2 ([#529](https://github.com/grafana/plugin-ci-workflows/issues/529)) ([352ce11](https://github.com/grafana/plugin-ci-workflows/commit/352ce11438654fcca4c009130595750fa979903c))
* **deps:** update actions/create-github-app-token action to v2.2.0 ([#435](https://github.com/grafana/plugin-ci-workflows/issues/435)) ([5b2407c](https://github.com/grafana/plugin-ci-workflows/commit/5b2407c17df02b33f6c4ff83de1ec363d4f44fe7))
* **deps:** update actions/create-github-app-token action to v2.2.1 ([#475](https://github.com/grafana/plugin-ci-workflows/issues/475)) ([eeaa07a](https://github.com/grafana/plugin-ci-workflows/commit/eeaa07abac7139e34586f25eba499b819d6b09ea))
* **deps:** update actions/create-github-app-token action to v3 ([#632](https://github.com/grafana/plugin-ci-workflows/issues/632)) ([6ff19d7](https://github.com/grafana/plugin-ci-workflows/commit/6ff19d747fc0f8e1c22828dcec87ddeaef1788e1))
* **deps:** update googleapis/release-please-action action to v4.4.1 ([#666](https://github.com/grafana/plugin-ci-workflows/issues/666)) ([79423d6](https://github.com/grafana/plugin-ci-workflows/commit/79423d674224b48afd5ff81fbe8a2ba5d90c3e5b))
* **deps:** update grafana/shared-workflows/get-vault-secrets action to v1.3.1 ([#587](https://github.com/grafana/plugin-ci-workflows/issues/587)) ([331d439](https://github.com/grafana/plugin-ci-workflows/commit/331d439bf063c73583d6aa9d094d971bdbf1ae46))

## [1.0.1](https://github.com/grafana/plugin-ci-workflows/compare/plugins-release-please/v1.0.0...plugins-release-please/v1.0.1) (2025-11-21)


### 🔧 Chores

* **deps:** update googleapis/release-please-action action to v4.4.0 ([#374](https://github.com/grafana/plugin-ci-workflows/issues/374)) ([5f3d206](https://github.com/grafana/plugin-ci-workflows/commit/5f3d206183ce3d29f184219d30bd990a36138b3f))

## 1.0.0 (2025-10-15)


### 🎉 Features

* add release please ([#322](https://github.com/grafana/plugin-ci-workflows/issues/322)) ([292a5b7](https://github.com/grafana/plugin-ci-workflows/commit/292a5b7f676356b5ba5b7ba3e2a548d1cf4e4289))
