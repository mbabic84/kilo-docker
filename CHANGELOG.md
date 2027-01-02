## [3.106.0](https://github.com/mbabic84/kilo-docker/compare/v3.105.1...v3.106.0) (2027-01-02)

### Features

* bump Kilo CLI to v7.11.5 ([e42f541](https://github.com/mbabic84/kilo-docker/commit/e42f541890cd9ae7e56639d213997b7ffaea4f92))

## [3.105.1](https://github.com/mbabic84/kilo-docker/compare/v3.105.0...v3.105.1) (2027-01-02)

### Bug Fixes

* **ci:** use GITHUB_TOKEN for Kilo version bump PRs ([aa7f74b](https://github.com/mbabic84/kilo-docker/commit/aa7f74bac98de0405041fe011a52a9f065a0c75a))

## [3.105.0](https://github.com/mbabic84/kilo-docker/compare/v3.104.0...v3.105.0) (2026-12-27)

### Features

* **sync:** add manual sync pull and push commands ([13a0442](https://github.com/mbabic84/kilo-docker/commit/13a04424e7aef908648c638353e1ae02088df146))
* **sync:** add status column and local-only rows to sync ls ([2273d0e](https://github.com/mbabic84/kilo-docker/commit/2273d0ee23ac5b664def2c9041713f354d4d5626))

### Bug Fixes

* **sync:** paginate document listing and canonicalize paths ([64649dc](https://github.com/mbabic84/kilo-docker/commit/64649dcf224b1829ebbabf15d6b24e5745f62fdb))

## [3.104.0](https://github.com/mbabic84/kilo-docker/compare/v3.103.0...v3.104.0) (2026-12-24)

### Features

* bump Kilo CLI to v7.11.3 ([7172ac0](https://github.com/mbabic84/kilo-docker/commit/7172ac06ee5d8f52e1e52943c044cbadabfebbfc))

## [3.103.0](https://github.com/mbabic84/kilo-docker/compare/v3.102.0...v3.103.0) (2026-12-23)

### Features

* bump Kilo CLI to v7.11.2 ([fa86937](https://github.com/mbabic84/kilo-docker/commit/fa8693784e4f03619222e3eab5773f6eb8a0ce94))

## [3.102.0](https://github.com/mbabic84/kilo-docker/compare/v3.101.0...v3.102.0) (2026-12-19)

### Features

* bump Kilo CLI to v7.10.0 ([ebddaea](https://github.com/mbabic84/kilo-docker/commit/ebddaeaac4f35c704e7a2d01b90c859dd9747945))

### Reverts

* **wrapper:** remove workspace-local tmpdir policy ([4cd99f5](https://github.com/mbabic84/kilo-docker/commit/4cd99f526f8fcad824077777228299aadd413cbf))

## [3.101.0](https://github.com/mbabic84/kilo-docker/compare/v3.100.0...v3.101.0) (2026-12-16)

### Features

* bump Kilo CLI to v7.9.0 ([455207c](https://github.com/mbabic84/kilo-docker/commit/455207cfdc0010a904cfe6b586d296ba84178eeb))

## [3.100.0](https://github.com/mbabic84/kilo-docker/compare/v3.99.2...v3.100.0) (2026-12-14)

### Features

* **entrypoint:** encrypt stores with the host key ([3b8919c](https://github.com/mbabic84/kilo-docker/commit/3b8919c3e76273f6e058f8e2e7b5c488aa4b5964))
* **entrypoint:** materialize config secrets as files ([5f9d60b](https://github.com/mbabic84/kilo-docker/commit/5f9d60b146f515ff5152fd02fff167a9b6e34898))
* **entrypoint:** replace token CLIs with secrets command ([e30efc3](https://github.com/mbabic84/kilo-docker/commit/e30efc3cc11a9482138a374a3b4811e62a9e4aab))
* **kilo-docker:** mount host-generated secrets key ([d9ace51](https://github.com/mbabic84/kilo-docker/commit/d9ace516ad35e134cca4409114c6af61c29e4fde))
* **wrapper:** materialize secrets instead of exporting env ([35e5a79](https://github.com/mbabic84/kilo-docker/commit/35e5a7931da841af299016934811b08075b93a24))

### Bug Fixes

* **lint:** exempt secrets_cli from gosec G304 ([efaa79a](https://github.com/mbabic84/kilo-docker/commit/efaa79aa3d51df68c7b88ea0ae89ba00205d3770))
* **secrets:** no-op migrate before container init ([2ba0ce7](https://github.com/mbabic84/kilo-docker/commit/2ba0ce7cdaf4bc315d11b3cdf58429861ee99856))

## [3.99.2](https://github.com/mbabic84/kilo-docker/compare/v3.99.1...v3.99.2) (2026-12-12)

### Bug Fixes

* **entrypoint:** surface service progress and drop budget ([5406a50](https://github.com/mbabic84/kilo-docker/commit/5406a501c96197bee98a0b0761ba732f7cec4b7d))
* **services:** install golangci-lint from verified release tarball ([714436d](https://github.com/mbabic84/kilo-docker/commit/714436dc9bf966d533bcbcf205379637d86607bc))

## [3.99.1](https://github.com/mbabic84/kilo-docker/compare/v3.99.0...v3.99.1) (2026-12-08)

### Bug Fixes

* **sync:** push files modified since last sync on startup ([216ecc6](https://github.com/mbabic84/kilo-docker/commit/216ecc6367edd9ec8a9ade434280ddef453a3834))
* **sync:** skip backup copies during content sync ([c2692a2](https://github.com/mbabic84/kilo-docker/commit/c2692a221fc0cbeff2bc037b4ba94a1eeee8cb26))

## [3.99.0](https://github.com/mbabic84/kilo-docker/compare/v3.98.0...v3.99.0) (2026-12-08)

### Features

* **flags:** accept --version as a long flag ([ac61cd5](https://github.com/mbabic84/kilo-docker/commit/ac61cd5aa783d21c1d04e54538ccbe13cc6609c8))

### Bug Fixes

* **locale:** forward a locale the runtime image provides ([0bad817](https://github.com/mbabic84/kilo-docker/commit/0bad817cfb028aeb696cf4a76ddbbde2434e1adc))

## [3.98.0](https://github.com/mbabic84/kilo-docker/compare/v3.97.2...v3.98.0) (2026-12-03)

### Features

* **services:** auto-update versioned tools on start ([e754b78](https://github.com/mbabic84/kilo-docker/commit/e754b78a024289382fca8fb98950713fe3991ef1))

### Bug Fixes

* **init:** cap version checks with a time budget ([b03a8a2](https://github.com/mbabic84/kilo-docker/commit/b03a8a2af24a0edda3c7fabcf7b1e8d579b65e24))

## [3.97.2](https://github.com/mbabic84/kilo-docker/compare/v3.97.1...v3.97.2) (2026-12-03)

### Bug Fixes

* **session:** prefer exact workspace match over prefix ([e8df748](https://github.com/mbabic84/kilo-docker/commit/e8df74895fcb288b44aa0d18edd2c08ea0340886))

## [3.97.1](https://github.com/mbabic84/kilo-docker/compare/v3.97.0...v3.97.1) (2026-12-03)

### Bug Fixes

* **docker:** preinstall CPU-baseline LanceDB for indexing ([8427696](https://github.com/mbabic84/kilo-docker/commit/8427696b0ba7f828b3dcab51b0cfafb0602c66e5)), closes [#223](https://github.com/mbabic84/kilo-docker/issues/223)

## [3.97.0](https://github.com/mbabic84/kilo-docker/compare/v3.96.0...v3.97.0) (2026-11-27)

### Features

* bump Kilo CLI to v7.8.40 ([5d195f7](https://github.com/mbabic84/kilo-docker/commit/5d195f759e2e29ef1069cc14a963390d4d6ac630))

## [3.96.0](https://github.com/mbabic84/kilo-docker/compare/v3.95.0...v3.96.0) (2026-11-27)

### Features

* install gh-stack extension with --gh ([eef6048](https://github.com/mbabic84/kilo-docker/commit/eef60484c18e0fae3c796328c5ecc1e0c3b461fe))

## [3.95.0](https://github.com/mbabic84/kilo-docker/compare/v3.94.1...v3.95.0) (2026-11-23)

### Features

* bump Kilo CLI to v7.8.32 ([8159a4b](https://github.com/mbabic84/kilo-docker/commit/8159a4b07cf0af975c845dd7000e2072a8cdf44f))

## [3.94.1](https://github.com/mbabic84/kilo-docker/compare/v3.94.0...v3.94.1) (2026-11-12)

### Bug Fixes

* apply updates reliably and prompt on stale session attach ([fdd8700](https://github.com/mbabic84/kilo-docker/commit/fdd8700a652ebca19dc3c6990ed3e45ff942896d))

## [3.94.0](https://github.com/mbabic84/kilo-docker/compare/v3.93.0...v3.94.0) (2026-11-05)

### Features

* bump Kilo CLI to v7.8.27 ([b1f93f1](https://github.com/mbabic84/kilo-docker/commit/b1f93f194c52a208e4b6ba1d52155bc57ec7caed))

## [3.93.0](https://github.com/mbabic84/kilo-docker/compare/v3.92.0...v3.93.0) (2026-10-27)

### Features

* add Gitea service with tea and gitea-mcp ([29e2086](https://github.com/mbabic84/kilo-docker/commit/29e20864387564c58e9f38309876adddbf47cd2a))

## [3.92.0](https://github.com/mbabic84/kilo-docker/compare/v3.91.0...v3.92.0) (2026-10-26)

### Features

* bump Kilo CLI to v7.8.18 ([20a75c1](https://github.com/mbabic84/kilo-docker/commit/20a75c1696644c3f52283342f7a6c621cfdde546))

## [3.91.0](https://github.com/mbabic84/kilo-docker/compare/v3.90.0...v3.91.0) (2026-10-23)

### Features

* bump Kilo CLI to v7.8.17 ([7ebd57c](https://github.com/mbabic84/kilo-docker/commit/7ebd57ce1c8913e84f6ced8cfa821cfb35de9b4a))

## [3.90.0](https://github.com/mbabic84/kilo-docker/compare/v3.89.1...v3.90.0) (2026-10-20)

### Features

* bump Kilo CLI to v7.8.15 ([3714fc2](https://github.com/mbabic84/kilo-docker/commit/3714fc2a83d2c9b1c635f7461bf9e64ddbb91892))

## [3.89.1](https://github.com/mbabic84/kilo-docker/compare/v3.89.0...v3.89.1) (2026-10-17)

### Bug Fixes

* **entrypoint:** stop JSONC line comments swallowing the config tail ([bb94411](https://github.com/mbabic84/kilo-docker/commit/bb94411812b64f8e7e7f057f05c52dcdab44ccb3))

## [3.89.0](https://github.com/mbabic84/kilo-docker/compare/v3.88.1...v3.89.0) (2026-10-16)

### Features

* **build:** use latest stable Kilo CLI in build.sh ([3f55d31](https://github.com/mbabic84/kilo-docker/commit/3f55d315f83b26657ac8e547cd02df6e563cee73))

## [3.88.1](https://github.com/mbabic84/kilo-docker/compare/v3.88.0...v3.88.1) (2026-10-16)

### Bug Fixes

* resolve service versions without the GitHub API ([145abb8](https://github.com/mbabic84/kilo-docker/commit/145abb8ac5cf271783eb073bfd1013207729ad4e))
* retry login and recover from leaked user-init marker ([90e6208](https://github.com/mbabic84/kilo-docker/commit/90e6208e37903594e0406317188f28f7c5dcadd2))

## [3.88.0](https://github.com/mbabic84/kilo-docker/compare/v3.87.0...v3.88.0) (2026-10-15)

### Features

* bump Kilo CLI to v7.8.12 ([42dad54](https://github.com/mbabic84/kilo-docker/commit/42dad544d0521be6cf1a6253a327bbf585459677))

## [3.87.0](https://github.com/mbabic84/kilo-docker/compare/v3.86.0...v3.87.0) (2026-10-07)

### Features

* bump Kilo CLI to v7.8.8 ([589ea4c](https://github.com/mbabic84/kilo-docker/commit/589ea4c64fbdc5c3608825cc6936cd7d86acbdc4))

## [3.86.0](https://github.com/mbabic84/kilo-docker/compare/v3.85.0...v3.86.0) (2026-10-02)

### Features

* bump Kilo CLI to v7.8.3 ([da3f4cf](https://github.com/mbabic84/kilo-docker/commit/da3f4cf9dfa3cc5a0486965594e8209b6f616240))

## [3.85.0](https://github.com/mbabic84/kilo-docker/compare/v3.84.0...v3.85.0) (2026-09-25)

### Features

* bump Kilo CLI to v7.8.1 ([22f6408](https://github.com/mbabic84/kilo-docker/commit/22f6408745712c317cbb3226a60e298ce6a2438c))

## [3.84.0](https://github.com/mbabic84/kilo-docker/compare/v3.83.0...v3.84.0) (2026-09-23)

### Features

* bump Kilo CLI to v7.7.9 ([bb87100](https://github.com/mbabic84/kilo-docker/commit/bb87100122076cf0d88035bc4cd5d3bea9295dac))

## [3.83.0](https://github.com/mbabic84/kilo-docker/compare/v3.82.0...v3.83.0) (2026-09-23)

### Features

* bump Kilo CLI to v7.7.7 ([edd8ccd](https://github.com/mbabic84/kilo-docker/commit/edd8ccdeec089f44d23dfdd6107a7f7cb0926cb6))

## [3.82.0](https://github.com/mbabic84/kilo-docker/compare/v3.81.0...v3.82.0) (2026-09-21)

### Features

* bump Kilo CLI to v7.7.6 ([5c7b707](https://github.com/mbabic84/kilo-docker/commit/5c7b7075d4a3c9715a04c2b4c74ffba8cd2d7e6a))

## [3.81.0](https://github.com/mbabic84/kilo-docker/compare/v3.80.1...v3.81.0) (2026-09-18)

### Features

* bump Kilo CLI to v7.7.5 ([493dad1](https://github.com/mbabic84/kilo-docker/commit/493dad17d91df66af9aeac7f7b42a74a24ff827c))

## [3.80.1](https://github.com/mbabic84/kilo-docker/compare/v3.80.0...v3.80.1) (2026-09-18)

### Bug Fixes

* detect host timezone across Ubuntu 22.04-26.04 ([b7708eb](https://github.com/mbabic84/kilo-docker/commit/b7708eb6d3dbc5bf1e75fc7ec7cd4497619b63d0))

## [3.80.0](https://github.com/mbabic84/kilo-docker/compare/v3.79.0...v3.80.0) (2026-09-18)

### Features

* bump Kilo CLI to v7.7.4 ([fdbd28b](https://github.com/mbabic84/kilo-docker/commit/fdbd28bbc7f8f88d6c9985426d9ec1bb4ce0edb9))

## [3.79.0](https://github.com/mbabic84/kilo-docker/compare/v3.78.0...v3.79.0) (2026-09-17)

### Features

* bump Kilo CLI to v7.7.3 ([819e979](https://github.com/mbabic84/kilo-docker/commit/819e979b9f9dfbdbae64c00d8fd5a95ab8bb8f22))

## [3.78.0](https://github.com/mbabic84/kilo-docker/compare/v3.77.0...v3.78.0) (2026-09-15)

### Features

* bump Kilo CLI to v7.7.2 ([c7b6e56](https://github.com/mbabic84/kilo-docker/commit/c7b6e565ef2b88eca7b605dd1ce9dfc09e56f972))

## [3.77.0](https://github.com/mbabic84/kilo-docker/compare/v3.76.0...v3.77.0) (2026-09-11)

### Features

* bump Kilo CLI to v7.6.2 ([6492906](https://github.com/mbabic84/kilo-docker/commit/6492906a1938358b0a137b3ca916a90f54076cc8))

## [3.76.0](https://github.com/mbabic84/kilo-docker/compare/v3.75.0...v3.76.0) (2026-09-10)

### Features

* bump Kilo CLI to v7.6.0 ([a9aa361](https://github.com/mbabic84/kilo-docker/commit/a9aa36122d13ad923814c719c91ec5e80825157c))

## [3.75.0](https://github.com/mbabic84/kilo-docker/compare/v3.74.0...v3.75.0) (2026-09-08)

### Features

* bump Kilo CLI to v7.5.16 ([3177edd](https://github.com/mbabic84/kilo-docker/commit/3177edd1e4ac9b4ca084ad315f54e1b9e720f55b))

## [3.74.0](https://github.com/mbabic84/kilo-docker/compare/v3.73.0...v3.74.0) (2026-09-06)

### Features

* bump Kilo CLI to v7.5.15 ([d29df16](https://github.com/mbabic84/kilo-docker/commit/d29df16d07ecbf2ea58844c2f69fb93df3842dbd))

## [3.73.0](https://github.com/mbabic84/kilo-docker/compare/v3.72.0...v3.73.0) (2026-09-02)

### Features

* bump Kilo CLI to v7.5.9 ([ad7efe7](https://github.com/mbabic84/kilo-docker/commit/ad7efe72b74a709e09249e6d7f461e845b93d1ef))

## [3.72.0](https://github.com/mbabic84/kilo-docker/compare/v3.71.0...v3.72.0) (2026-08-29)

### Features

* bump Kilo CLI to v7.5.6 ([5c03b63](https://github.com/mbabic84/kilo-docker/commit/5c03b633e01f79cb56f5d0c67383e3ee15fb1463))

## [3.71.0](https://github.com/mbabic84/kilo-docker/compare/v3.70.0...v3.71.0) (2026-08-26)

### Features

* bump Kilo CLI to v7.5.5 ([aa823db](https://github.com/mbabic84/kilo-docker/commit/aa823dbfc4fd79d5e0d899706479ce67867af69b))

## [3.70.0](https://github.com/mbabic84/kilo-docker/compare/v3.69.0...v3.70.0) (2026-08-20)

### Features

* bump Kilo CLI to v7.4.23 ([420ef54](https://github.com/mbabic84/kilo-docker/commit/420ef54e0616bcf8959b2ee318bdbd6f9340df6c))

## [3.69.0](https://github.com/mbabic84/kilo-docker/compare/v3.68.0...v3.69.0) (2026-08-18)

### Features

* **services:** add gitleaks to diagnostics tools ([cfdeaf7](https://github.com/mbabic84/kilo-docker/commit/cfdeaf76f6209301cffe53920ed054b408568704))

## [3.68.0](https://github.com/mbabic84/kilo-docker/compare/v3.67.0...v3.68.0) (2026-08-14)

### Features

* bump Kilo CLI to v7.4.22 ([d9f9d4a](https://github.com/mbabic84/kilo-docker/commit/d9f9d4ad23537ff32f187eb11980de0e03393778))

## [3.67.0](https://github.com/mbabic84/kilo-docker/compare/v3.66.0...v3.67.0) (2026-08-13)

### Features

* **services:** add xxd to diagnostics tools ([67bdfd1](https://github.com/mbabic84/kilo-docker/commit/67bdfd147d79c1ca167bfdab31c4ff85d66fd28b))

## [3.66.0](https://github.com/mbabic84/kilo-docker/compare/v3.65.2...v3.66.0) (2026-08-11)

### Features

* bump Kilo CLI to v7.4.21 ([b11d2ff](https://github.com/mbabic84/kilo-docker/commit/b11d2ffe8a63c4d754d723dc0674270659470c64))

## [3.65.2](https://github.com/mbabic84/kilo-docker/compare/v3.65.1...v3.65.2) (2026-08-10)

### Bug Fixes

* **ci:** pin conventional-changelog-conventionalcommits to v9 ([4fffe55](https://github.com/mbabic84/kilo-docker/commit/4fffe55b4683d451962692c55b1ac6264116faa2)), closes [semantic-release/release-notes-generator#992](https://github.com/semantic-release/release-notes-generator/issues/992) [semantic-release/commit-analyzer#921](https://github.com/semantic-release/commit-analyzer/issues/921)

## [3.65.1](https://github.com/mbabic84/kilo-docker/compare/v3.65.0...v3.65.1) (2026-08-10)

## [3.65.0](https://github.com/mbabic84/kilo-docker/compare/v3.64.0...v3.65.0) (2026-08-10)

## [3.64.0](https://github.com/mbabic84/kilo-docker/compare/v3.63.0...v3.64.0) (2026-08-09)

### Features

* expose kilo-docker identity context via env vars ([ebedf31](https://github.com/mbabic84/kilo-docker/commit/ebedf3172c57daa54a766d5b41368b19e6215bb8))

## [3.63.0](https://github.com/mbabic84/kilo-docker/compare/v3.62.0...v3.63.0) (2026-08-04)

### Features

* bump Kilo CLI to v7.4.20 ([92c56f1](https://github.com/mbabic84/kilo-docker/commit/92c56f1e016d9296c6b2a31b8b9cbccd5e0d1553))

## [3.62.0](https://github.com/mbabic84/kilo-docker/compare/v3.61.0...v3.62.0) (2026-08-04)

### Features

* bump Kilo CLI to v7.4.19 ([0fd7c37](https://github.com/mbabic84/kilo-docker/commit/0fd7c3749d531fa7cb355b823636bce3b7573240))

## [3.61.0](https://github.com/mbabic84/kilo-docker/compare/v3.60.0...v3.61.0) (2026-07-31)

### Features

* bump Kilo CLI to v7.4.18 ([8573a39](https://github.com/mbabic84/kilo-docker/commit/8573a391e8476c0c6d8679af788f9eafc3c06a3f))

## [3.60.0](https://github.com/mbabic84/kilo-docker/compare/v3.59.0...v3.60.0) (2026-07-29)

### Features

* redirect Kilo CLI temp dir to <cwd>/tmp via the kilo wrapper ([c305a68](https://github.com/mbabic84/kilo-docker/commit/c305a688a6bd699d445ea097a001f03341594762))

### Bug Fixes

* **dockerfile:** remove stray placeholder; ci: drop redundant smoke step ([50f3df2](https://github.com/mbabic84/kilo-docker/commit/50f3df21e20e759039cfb02c7fc060a26bed8fd5))
* **scripts:** use ${var:?} to silence SC2115 in build.sh ([e1284f9](https://github.com/mbabic84/kilo-docker/commit/e1284f938c881894d8404b3c6947df2635b32ab9))
* **wrapper:** restructure gitignore update to satisfy shellcheck ([93b923a](https://github.com/mbabic84/kilo-docker/commit/93b923a80fdee736dad76b88a77198f13eb01d6c))
* **wrapper:** source lib from install path, fall back to sibling ([f658f39](https://github.com/mbabic84/kilo-docker/commit/f658f3911a6306164a07f98fc147c80e5fd1fd34))

## [3.59.0](https://github.com/mbabic84/kilo-docker/compare/v3.58.0...v3.59.0) (2026-07-29)

### Features

* bump Kilo CLI to v7.4.17 ([f71d99a](https://github.com/mbabic84/kilo-docker/commit/f71d99ae9ad2f28c78d8d7b54ae42350b6813693))

## [3.58.0](https://github.com/mbabic84/kilo-docker/compare/v3.57.0...v3.58.0) (2026-07-27)

### Features

* extend --diagnostics with dnsutils, htop, sysstat, iotop, mtr, ncdu, tree, file, tracepath ([f81ad22](https://github.com/mbabic84/kilo-docker/commit/f81ad225f4d4ec3eb197a50a0f67c2973aee67e6))

## [3.57.0](https://github.com/mbabic84/kilo-docker/compare/v3.56.0...v3.57.0) (2026-07-25)

### Features

* bump Kilo CLI to v7.4.16 ([bc82b1c](https://github.com/mbabic84/kilo-docker/commit/bc82b1cdcda9f678fb9512b5796fd88e951d76f6))

## [3.56.0](https://github.com/mbabic84/kilo-docker/compare/v3.55.1...v3.56.0) (2026-07-22)

### Features

* bump Kilo CLI to v7.4.15 ([47e8606](https://github.com/mbabic84/kilo-docker/commit/47e86064d40253aeba23eb5e5d015baad9f212fa))

## [3.55.1](https://github.com/mbabic84/kilo-docker/compare/v3.55.0...v3.55.1) (2026-07-17)

### Bug Fixes

* avoid ETXTBSY when upgrading gh-mcp extension in parallel containers ([c2fb337](https://github.com/mbabic84/kilo-docker/commit/c2fb337bb7d0079ba094bc3f9c14fceac11970de))

## [3.55.0](https://github.com/mbabic84/kilo-docker/compare/v3.54.0...v3.55.0) (2026-07-17)

### Features

* bump Kilo CLI to v7.4.11 ([73f0e9e](https://github.com/mbabic84/kilo-docker/commit/73f0e9ea601454fb782090a9d89bd1e640469330))

## [3.54.0](https://github.com/mbabic84/kilo-docker/compare/v3.53.0...v3.54.0) (2026-07-15)

### Features

* bump Kilo CLI to v7.4.9 ([9f8e82f](https://github.com/mbabic84/kilo-docker/commit/9f8e82faab046187d8cd7fb5b57e5f231d080b92))

## [3.53.0](https://github.com/mbabic84/kilo-docker/compare/v3.52.1...v3.53.0) (2026-07-15)

### Features

* bump Kilo CLI to v7.4.8 ([c6cfd9c](https://github.com/mbabic84/kilo-docker/commit/c6cfd9cebee1d645c31c1406052459c8b464b4f5))

## [3.52.1](https://github.com/mbabic84/kilo-docker/compare/v3.52.0...v3.52.1) (2026-07-14)

### Bug Fixes

* add missing newline in custom-envs get output ([460aa15](https://github.com/mbabic84/kilo-docker/commit/460aa15d40b51f70037168a3f20d7623f4e80742))

## [3.52.0](https://github.com/mbabic84/kilo-docker/compare/v3.51.0...v3.52.0) (2026-07-14)

### Features

* add kilo-entrypoint shell completion support ([704c95f](https://github.com/mbabic84/kilo-docker/commit/704c95f6a93c90e4e433f004bc6e95522a69b334))

### Bug Fixes

* use fixed-length mask in custom-envs list output ([7155fc2](https://github.com/mbabic84/kilo-docker/commit/7155fc28709870e8615833cf581a03938561c23c))

## [3.51.0](https://github.com/mbabic84/kilo-docker/compare/v3.50.1...v3.51.0) (2026-07-13)

### Features

* bump Kilo CLI to v7.4.7 ([8129a73](https://github.com/mbabic84/kilo-docker/commit/8129a73818f296ec3dabd1ff4644201ba0b07a5e))

## [3.50.1](https://github.com/mbabic84/kilo-docker/compare/v3.50.0...v3.50.1) (2026-07-13)

### Bug Fixes

* detect and clean up failed container after docker run -d ([4b7d805](https://github.com/mbabic84/kilo-docker/commit/4b7d8058eeecb64e4505e09497e86b7954424920))

## [3.50.0](https://github.com/mbabic84/kilo-docker/compare/v3.49.1...v3.50.0) (2026-07-13)

### Features

* add full network_mode support (none, container:<name>) ([e893d9c](https://github.com/mbabic84/kilo-docker/commit/e893d9c796f5814219369381db389ae0b9086481))

## [3.49.1](https://github.com/mbabic84/kilo-docker/compare/v3.49.0...v3.49.1) (2026-07-12)

### Bug Fixes

* set HOME from user config for sync and log path resolution ([46c9c23](https://github.com/mbabic84/kilo-docker/commit/46c9c234864f66f0fb03de63e56eb6102946fb3c)), closes [#245](https://github.com/mbabic84/kilo-docker/issues/245) [#246](https://github.com/mbabic84/kilo-docker/issues/246)

## [3.49.0](https://github.com/mbabic84/kilo-docker/compare/v3.48.0...v3.49.0) (2026-07-09)

### Features

* copy bundled bwrap binary for sandbox support ([4e3aad1](https://github.com/mbabic84/kilo-docker/commit/4e3aad17e87f2e0ea5b0bc40b5d303da759f8d97))

## [3.48.0](https://github.com/mbabic84/kilo-docker/compare/v3.47.0...v3.48.0) (2026-07-09)

### Features

* **entrypoint:** resilient sync watcher with auto-restart and smarter auth expiry ([8cbd893](https://github.com/mbabic84/kilo-docker/commit/8cbd8934a1c7295d4e12c40e10a03f001e0446be))

## [3.47.0](https://github.com/mbabic84/kilo-docker/compare/v3.46.0...v3.47.0) (2026-07-09)

### Features

* bump Kilo CLI to v7.4.5 ([22e3508](https://github.com/mbabic84/kilo-docker/commit/22e350808b478e0ac0bc3f38e5afc1166937cfdd))

## [3.46.0](https://github.com/mbabic84/kilo-docker/compare/v3.45.5...v3.46.0) (2026-07-09)

### Features

* bump Kilo CLI to v7.4.4 ([9614cbf](https://github.com/mbabic84/kilo-docker/commit/9614cbfb63c112506d02b8906347b6b5e085876d))

## [3.45.5](https://github.com/mbabic84/kilo-docker/compare/v3.45.4...v3.45.5) (2026-07-09)

### Bug Fixes

* **ci:** parenthesize jq expression to fix operator precedence in check-kilo-version ([3b8db17](https://github.com/mbabic84/kilo-docker/commit/3b8db1771cc465c792c0dd666ac6adc8de0e35ac))
* **entrypoint:** strip JSONC comments before parsing kilo.jsonc ([06c0f0a](https://github.com/mbabic84/kilo-docker/commit/06c0f0aaaa0ff74aa6b7e75c6c065a091d7490a4))

## [3.45.4](https://github.com/mbabic84/kilo-docker/compare/v3.45.3...v3.45.4) (2026-07-09)

### Bug Fixes

* **completions:** add update config subcommand to shell completions ([c81b334](https://github.com/mbabic84/kilo-docker/commit/c81b3343259ce4adbcacf28cdba1eba0bd52ed51))

## [3.45.3](https://github.com/mbabic84/kilo-docker/compare/v3.45.2...v3.45.3) (2026-07-09)

### Bug Fixes

* **profile:** add overwrite confirmation and missing diagnostics flag ([3a94c57](https://github.com/mbabic84/kilo-docker/commit/3a94c57e637399326b2daed937a7ed4b8620718f))
* **profile:** add tab completion for profile subcommand ([5080f20](https://github.com/mbabic84/kilo-docker/commit/5080f20e403da68b0d7ff83f1e49f32685ef5793))

## [3.45.2](https://github.com/mbabic84/kilo-docker/compare/v3.45.1...v3.45.2) (2026-07-07)

### Bug Fixes

* start ainstruct sync watcher on container re-attach ([cebe1a7](https://github.com/mbabic84/kilo-docker/commit/cebe1a7ec7fcf250ae7c531e41614c92fc2c1b47)), closes [#231](https://github.com/mbabic84/kilo-docker/issues/231)

## [3.45.1](https://github.com/mbabic84/kilo-docker/compare/v3.45.0...v3.45.1) (2026-07-03)

### Bug Fixes

* skip config file write in updateMCPEnabledStates when no changes needed ([99bdc38](https://github.com/mbabic84/kilo-docker/commit/99bdc388de05fbe70b6efd018b7a80fa3e71ef04))
* use unlocked hash functions in sync_fileLocked and createDocument ([8b2eceb](https://github.com/mbabic84/kilo-docker/commit/8b2ecebb23736737721ab0bb352b54b37692f733))

## [3.45.0](https://github.com/mbabic84/kilo-docker/compare/v3.44.0...v3.45.0) (2026-07-03)

### Features

* add cross-container flock coordination and local hash skip ([4407619](https://github.com/mbabic84/kilo-docker/commit/4407619c2997b576176408f1bc5f7e7f809c0f9d))

### Bug Fixes

* handle errcheck in flock test defer ([3a583f1](https://github.com/mbabic84/kilo-docker/commit/3a583f11a5e84dbb28ef3f6305ffbcc17f5e25eb))
* prevent duplicate sync documents from concurrent sessions ([da3e416](https://github.com/mbabic84/kilo-docker/commit/da3e416423d2e63bec422d76ca4abe2308537f43))

## [3.44.0](https://github.com/mbabic84/kilo-docker/compare/v3.43.0...v3.44.0) (2026-07-03)

### Features

* bump Kilo CLI to v7.4.1 ([d198442](https://github.com/mbabic84/kilo-docker/commit/d198442f983fbe2acb3381fea19bbeeebcdd112f))

## [3.43.0](https://github.com/mbabic84/kilo-docker/compare/v3.42.1...v3.43.0) (2026-07-03)

### Features

* add session auto-completion and shell completion scripts ([678749a](https://github.com/mbabic84/kilo-docker/commit/678749a136ffbaf51454938bfff0d664015eda59))

## [3.42.1](https://github.com/mbabic84/kilo-docker/compare/v3.42.0...v3.42.1) (2026-06-29)

### Bug Fixes

* update Context7 auth header from Bearer to CONTEXT7_API_KEY ([f78d6c3](https://github.com/mbabic84/kilo-docker/commit/f78d6c3854848a70a5b90f31a77c7c27061a8d9c))

## [3.42.0](https://github.com/mbabic84/kilo-docker/compare/v3.41.1...v3.42.0) (2026-06-27)

### Features

* add --diagnostics service for on-demand system diagnostic tools ([ce1bbc3](https://github.com/mbabic84/kilo-docker/commit/ce1bbc38f3d7a4edb6454ae6b8d2ac4d3973dce2))

## [3.41.1](https://github.com/mbabic84/kilo-docker/compare/v3.41.0...v3.41.1) (2026-06-23)

### Bug Fixes

* preserve NVM/UV bashrc blocks across concurrent sessions ([a6d4e78](https://github.com/mbabic84/kilo-docker/commit/a6d4e7829085bcdddad42f19c5e7b9deedfbd0e6))

## [3.41.0](https://github.com/mbabic84/kilo-docker/compare/v3.40.0...v3.41.0) (2026-06-23)

### Features

* bump Kilo CLI to v7.3.54 ([3f37adb](https://github.com/mbabic84/kilo-docker/commit/3f37adb597af3bc03dd5e6fca32eeaee2eaa1e4b))

## [3.40.0](https://github.com/mbabic84/kilo-docker/compare/v3.39.1...v3.40.0) (2026-06-22)

### Features

* bump Kilo CLI to v7.3.53 ([970c771](https://github.com/mbabic84/kilo-docker/commit/970c77177c55a77d7134bd0444f25f2e06a87369))

## [3.39.1](https://github.com/mbabic84/kilo-docker/compare/v3.39.0...v3.39.1) (2026-06-22)

### Bug Fixes

* **services:** add version checking for gh CLI and fix gh-mcp upgrade ([9106b61](https://github.com/mbabic84/kilo-docker/commit/9106b6189f562055420e7a16f17b6c47c26e5577))
* **services:** always write services marker after installServices run ([14c2424](https://github.com/mbabic84/kilo-docker/commit/14c24244e0de406c05c5df977abd712f8f18fcc5))

## [3.39.0](https://github.com/mbabic84/kilo-docker/compare/v3.38.2...v3.39.0) (2026-06-19)

### Features

* bump Kilo CLI to v7.3.50 ([4cf7347](https://github.com/mbabic84/kilo-docker/commit/4cf734712484795ea8ecaf6d7a65cc5f4cf0a81f))

### Bug Fixes

* remove models-snapshot.json COPY (dropped from Kilo v7.3.50 tarball) ([42205b6](https://github.com/mbabic84/kilo-docker/commit/42205b6bb91c1c1918fff18d79424a87906e164f))

## [3.38.2](https://github.com/mbabic84/kilo-docker/compare/v3.38.1...v3.38.2) (2026-06-19)

### Bug Fixes

* **docker:** copy all Kilo tarball assets into container image ([ad26d15](https://github.com/mbabic84/kilo-docker/commit/ad26d1561cc5453e645881012a7d315866da313d))

## [3.38.1](https://github.com/mbabic84/kilo-docker/compare/v3.38.0...v3.38.1) (2026-06-19)

### Bug Fixes

* **services:** skip gh-mcp reinstall when already at latest version ([ba74ba4](https://github.com/mbabic84/kilo-docker/commit/ba74ba4d50907913a53dcc8d0b1c8220217042b4))

## [3.38.0](https://github.com/mbabic84/kilo-docker/compare/v3.37.0...v3.38.0) (2026-06-19)

### Features

* add GitHub MCP server support and auto-insert missing MCP entries ([3cf8067](https://github.com/mbabic84/kilo-docker/commit/3cf80671badd77ada7d4dbbdaa4ea782653ace4d))

## [3.37.0](https://github.com/mbabic84/kilo-docker/compare/v3.36.1...v3.37.0) (2026-06-18)

### Features

* **help:** update help logic for kilo-entrypoint and fix kilo-docker profile routing ([9a5a6ff](https://github.com/mbabic84/kilo-docker/commit/9a5a6ff60e2b3ba3a9053024b4f61f1d42c7d8ed))

## [3.36.1](https://github.com/mbabic84/kilo-docker/compare/v3.36.0...v3.36.1) (2026-06-16)

### Bug Fixes

* **services:** install gh from GitHub releases and remove redundant python3 ([2118367](https://github.com/mbabic84/kilo-docker/commit/211836754e41521d62b63720fb8ca83e926a2314))

## [3.36.0](https://github.com/mbabic84/kilo-docker/compare/v3.35.0...v3.36.0) (2026-06-16)

### Features

* add --legacy and --needs-update flags to sessions stop and cleanup ([7b3c8ff](https://github.com/mbabic84/kilo-docker/commit/7b3c8ff71be6bad3c9d51198d29f022d4a2aaede))
* add install-dev subcommand ([96311a4](https://github.com/mbabic84/kilo-docker/commit/96311a44a87d6d314ef04789781ba029ac306418))
* indicate sessions needing update in session list ([64d696d](https://github.com/mbabic84/kilo-docker/commit/64d696d434550600045e4400e5e5e85220132383))
* remove auto-confirm from cleanup, add per-step confirmation and audit summary ([48b4a66](https://github.com/mbabic84/kilo-docker/commit/48b4a66e036386983442c596c4e9836856c77aff))

### Bug Fixes

* normalize argument comparison to handle flag reordering ([f58ff8a](https://github.com/mbabic84/kilo-docker/commit/f58ff8a16802031403a5b587cb27ef67d89f60fa))

## [3.35.0](https://github.com/mbabic84/kilo-docker/compare/v3.34.1...v3.35.0) (2026-06-15)

### Features

* bump Kilo CLI to v7.3.46 ([d239714](https://github.com/mbabic84/kilo-docker/commit/d23971408445d00b9f1c26776e3b1772804be1a4))

## [3.34.1](https://github.com/mbabic84/kilo-docker/compare/v3.34.0...v3.34.1) (2026-06-14)

### Bug Fixes

* handle flags-only invocation by routing to runContainer ([a8513af](https://github.com/mbabic84/kilo-docker/commit/a8513af8936b0673e15358df52c8406d31cd32a6))

## [3.34.0](https://github.com/mbabic84/kilo-docker/compare/v3.33.0...v3.34.0) (2026-06-14)

### Features

* add flag overrides for sessions recreate and make --network additive in profiles ([8711845](https://github.com/mbabic84/kilo-docker/commit/8711845d9921a592474d145692bbff51c8a04c8c))

## [3.33.0](https://github.com/mbabic84/kilo-docker/compare/v3.32.1...v3.33.0) (2026-06-14)

### Features

* add config profiles and migrate paths to kilo-docker namespace ([2f25b71](https://github.com/mbabic84/kilo-docker/commit/2f25b719b752d9d8bbf299294b6c9be7a3688b12))

### Bug Fixes

* reject unknown subcommands with error instead of starting session ([87e27cd](https://github.com/mbabic84/kilo-docker/commit/87e27cde2e624657bb5d15cca33098915676426b))

## [3.32.1](https://github.com/mbabic84/kilo-docker/compare/v3.32.0...v3.32.1) (2026-06-13)

### Bug Fixes

* remove --python service (already covered by uv) ([a508300](https://github.com/mbabic84/kilo-docker/commit/a508300eb513a076b4ccebf350be7a60dd81ba2e))

## [3.32.0](https://github.com/mbabic84/kilo-docker/compare/v3.31.1...v3.32.0) (2026-06-12)

### Features

* bump Kilo CLI to v7.3.45 ([fd31b46](https://github.com/mbabic84/kilo-docker/commit/fd31b46fa082f1f806f6b04f24efccd93f2582e4))

## [3.31.1](https://github.com/mbabic84/kilo-docker/compare/v3.31.0...v3.31.1) (2026-06-11)

### Bug Fixes

* skip --hostname in host network mode ([a2aff0f](https://github.com/mbabic84/kilo-docker/commit/a2aff0f6e3f5ea367b563028e893e42433972e3b))

## [3.31.0](https://github.com/mbabic84/kilo-docker/compare/v3.30.0...v3.31.0) (2026-06-11)

### Features

* scope data volumes by workspace and username ([4a24287](https://github.com/mbabic84/kilo-docker/commit/4a242871124ea954da5efaf8555edcbff98abb0f))
* scope data volumes per user with automatic migration from legacy shared volume ([61c51eb](https://github.com/mbabic84/kilo-docker/commit/61c51ebc145cbce7fbf99a474bfe368c9259484b))

## [3.30.0](https://github.com/mbabic84/kilo-docker/compare/v3.29.0...v3.30.0) (2026-06-11)

### Features

* scope container names by workspace and username ([63a26b1](https://github.com/mbabic84/kilo-docker/commit/63a26b1cc5287abe54f32865b3c162339238e126))

## [3.29.0](https://github.com/mbabic84/kilo-docker/compare/v3.28.0...v3.29.0) (2026-06-10)

### Features

* add custom-envs CLI for user-defined encrypted environment variables ([7572d33](https://github.com/mbabic84/kilo-docker/commit/7572d3331401c995f056b1d8886cafc8bffdc167))

## [3.28.0](https://github.com/mbabic84/kilo-docker/compare/v3.27.0...v3.28.0) (2026-06-10)

### Features

* **network:** support --network host mode ([2184864](https://github.com/mbabic84/kilo-docker/commit/2184864c0a28b674b2e1ef8925cdce460ada25be))

## [3.27.0](https://github.com/mbabic84/kilo-docker/compare/v3.26.0...v3.27.0) (2026-06-10)

### Features

* **zellij:** include hostname in session name ([668d2b9](https://github.com/mbabic84/kilo-docker/commit/668d2b9cf4cb1d60a90dc23f6fe92b901f48cb19))

## [3.26.0](https://github.com/mbabic84/kilo-docker/compare/v3.25.0...v3.26.0) (2026-06-09)

### Features

* bump Kilo CLI to v7.3.41 ([a2448db](https://github.com/mbabic84/kilo-docker/commit/a2448dbf07dcd6218862099c15676a7a20890167))

## [3.25.0](https://github.com/mbabic84/kilo-docker/compare/v3.24.1...v3.25.0) (2026-06-06)

### Features

* bump Kilo CLI to v7.3.40 ([62b581f](https://github.com/mbabic84/kilo-docker/commit/62b581f917f9f62d85045e44a56a14da7c2134df))

## [3.24.1](https://github.com/mbabic84/kilo-docker/compare/v3.24.0...v3.24.1) (2026-06-02)

### Bug Fixes

* **nvm:** use nvm --version for existing installation detection ([8050d28](https://github.com/mbabic84/kilo-docker/commit/8050d2830fd25505c09520b86eda4984bae0ef20))

## [3.24.0](https://github.com/mbabic84/kilo-docker/compare/v3.23.1...v3.24.0) (2026-06-02)

### Features

* bump Kilo CLI to v7.3.21 ([95db7a0](https://github.com/mbabic84/kilo-docker/commit/95db7a0948643549980595358d20403d5a3765dd))

## [3.23.1](https://github.com/mbabic84/kilo-docker/compare/v3.23.0...v3.23.1) (2026-05-31)

### Bug Fixes

* **nvm:** ensure NVM is accessible in all shell contexts ([9281025](https://github.com/mbabic84/kilo-docker/commit/9281025197af2827b8d24fdff92d04b5fc37a5b8))

## [3.23.0](https://github.com/mbabic84/kilo-docker/compare/v3.22.0...v3.23.0) (2026-05-30)

### Features

* bump Kilo CLI to v7.3.16 ([0197443](https://github.com/mbabic84/kilo-docker/commit/019744300ba986ea3c4f65ed9e8b12b8bec55cf9))

## [3.22.0](https://github.com/mbabic84/kilo-docker/compare/v3.21.0...v3.22.0) (2026-05-27)

### Features

* bump Kilo CLI to v7.3.12 ([7f67bcd](https://github.com/mbabic84/kilo-docker/commit/7f67bcd416379f84eb85313bb09dca3224f9651c))

## [3.21.0](https://github.com/mbabic84/kilo-docker/compare/v3.20.0...v3.21.0) (2026-05-20)

### Features

* bump Kilo CLI to v7.3.1 ([9b02af9](https://github.com/mbabic84/kilo-docker/commit/9b02af9588a6c47858db9a3bda9ef97d851f4763))

## [3.20.0](https://github.com/mbabic84/kilo-docker/compare/v3.19.1...v3.20.0) (2026-05-15)

### Features

* bump Kilo CLI to v7.3.0 ([0a0b56b](https://github.com/mbabic84/kilo-docker/commit/0a0b56bc65b31cb9e5be32663037f8e8c50c1aad))

## [3.19.1](https://github.com/mbabic84/kilo-docker/compare/v3.19.0...v3.19.1) (2026-05-14)

### Bug Fixes

* check port conflicts when starting sessions via 'kilo-docker sessions' ([e072c5c](https://github.com/mbabic84/kilo-docker/commit/e072c5cfcfb0124393a8e1b509b31720ce66fa5c))

## [3.19.0](https://github.com/mbabic84/kilo-docker/compare/v3.18.0...v3.19.0) (2026-05-14)

### Features

* add port conflict detection for sessions ([1deb716](https://github.com/mbabic84/kilo-docker/commit/1deb7168eec6ff462f0e210a940715acef8f3852))
* add sessions stop subcommand ([ace33e6](https://github.com/mbabic84/kilo-docker/commit/ace33e6ac7ea6c6e60415ef606a383ded8b1add6))

### Bug Fixes

* handle exited session re-attach via docker start ([7863f20](https://github.com/mbabic84/kilo-docker/commit/7863f208c213995cb3fd919905dd86be60dd8caa))

## [3.18.0](https://github.com/mbabic84/kilo-docker/compare/v3.17.0...v3.18.0) (2026-05-13)

### Features

* replace service groups with host supplementary groups (PGIDS); add gitnexus service ([6df1d41](https://github.com/mbabic84/kilo-docker/commit/6df1d41dbe08129b8c70d03c5ce3e112f7518905))

## [3.17.0](https://github.com/mbabic84/kilo-docker/compare/v3.16.0...v3.17.0) (2026-05-12)

### Features

* migrate Docker image from Alpine to Debian Bookworm ([00658dc](https://github.com/mbabic84/kilo-docker/commit/00658dcd47cdcc037640517828ce3984936b1d60))

## [3.16.0](https://github.com/mbabic84/kilo-docker/compare/v3.15.0...v3.16.0) (2026-05-12)

### Features

* use workspace directory name as Zellij session name ([a34b44a](https://github.com/mbabic84/kilo-docker/commit/a34b44a4b27a024132afcc530b5ee57e59e6fb9f))

## [3.15.0](https://github.com/mbabic84/kilo-docker/compare/v3.14.0...v3.15.0) (2026-05-12)

### Features

* bump Kilo CLI to v7.2.52 ([724ff79](https://github.com/mbabic84/kilo-docker/commit/724ff790e6f1a2a56aac9f9ea8f725777b921025))

## [3.14.0](https://github.com/mbabic84/kilo-docker/compare/v3.13.0...v3.14.0) (2026-05-11)

### Features

* bump Kilo CLI to v7.2.49 ([8025023](https://github.com/mbabic84/kilo-docker/commit/80250233381eb08e13859772dc7bc09d211725c2))

## [3.13.0](https://github.com/mbabic84/kilo-docker/compare/v3.12.0...v3.13.0) (2026-05-06)

### Features

* bump Kilo CLI to v7.2.40 ([440a1bc](https://github.com/mbabic84/kilo-docker/commit/440a1bc7c5faef1f1104cfd1cbf34c63ac9f13e3))

## [3.12.0](https://github.com/mbabic84/kilo-docker/compare/v3.11.0...v3.12.0) (2026-05-05)

### Features

* replace s5cmd with rclone as optional S3 service ([f93620c](https://github.com/mbabic84/kilo-docker/commit/f93620cc32affe1e069421e19f15be9dede5fd98))

## [3.11.0](https://github.com/mbabic84/kilo-docker/compare/v3.10.0...v3.11.0) (2026-05-05)

### Features

* add s5cmd as optional --s5cmd service ([01e2e7b](https://github.com/mbabic84/kilo-docker/commit/01e2e7b7bfc5b53448fc35c117b43dd61dc2e47f))

## [3.10.0](https://github.com/mbabic84/kilo-docker/compare/v3.9.1...v3.10.0) (2026-05-04)

### Features

* bump Kilo CLI to v7.2.34 ([4a66567](https://github.com/mbabic84/kilo-docker/commit/4a6656710c8088faf39715bcc70e68806a81f6c8))

## [3.9.1](https://github.com/mbabic84/kilo-docker/compare/v3.9.0...v3.9.1) (2026-04-30)

### Bug Fixes

* **entrypoint:** move init waiting into entrypoint with configurable timeout ([93b5120](https://github.com/mbabic84/kilo-docker/commit/93b5120bab903ff9bd1891337edd5625733c151d))

## [3.9.0](https://github.com/mbabic84/kilo-docker/compare/v3.8.1...v3.9.0) (2026-04-29)

### Features

* bump Kilo CLI to v7.2.31 ([1f1872c](https://github.com/mbabic84/kilo-docker/commit/1f1872c14e7c973098f61366dfd3dd852386d606))

## [3.8.1](https://github.com/mbabic84/kilo-docker/compare/v3.8.0...v3.8.1) (2026-04-28)

### Bug Fixes

* **entrypoint:** restore groups and fail on inaccessible workspace ([eaa9fce](https://github.com/mbabic84/kilo-docker/commit/eaa9fce7118bfbc5bdcb844103d5b4a8b31a06fa))

## [3.8.0](https://github.com/mbabic84/kilo-docker/compare/v3.7.1...v3.8.0) (2026-04-28)

### Features

* bump Kilo CLI to v7.2.25 ([fa954e8](https://github.com/mbabic84/kilo-docker/commit/fa954e870e11abf92f696ffa83a75e7871ecee8f))

## [3.7.1](https://github.com/mbabic84/kilo-docker/compare/v3.7.0...v3.7.1) (2026-04-26)

### Bug Fixes

* resolve golangci-lint findings ([d147021](https://github.com/mbabic84/kilo-docker/commit/d1470217d193c665ba598bc6df73155f1e8b330b))

## [3.7.0](https://github.com/mbabic84/kilo-docker/compare/v3.6.0...v3.7.0) (2026-04-26)

### Features

* add --build option for on-demand build-base installation ([405eda4](https://github.com/mbabic84/kilo-docker/commit/405eda4a7b758b0c0ba9f6456f9d0028cc8753c8))

## [3.6.0](https://github.com/mbabic84/kilo-docker/compare/v3.5.0...v3.6.0) (2026-04-25)

### Features

* bump Kilo CLI to v7.2.24 ([44e0e5d](https://github.com/mbabic84/kilo-docker/commit/44e0e5dca750eaa107681eaba50d8ecf76a8f63d))

## [3.5.0](https://github.com/mbabic84/kilo-docker/compare/v3.4.0...v3.5.0) (2026-04-24)

### Features

* bump Kilo CLI to v7.2.22 ([0a04d93](https://github.com/mbabic84/kilo-docker/commit/0a04d930d311068aa6d4860cc18f205b20f5d8f8))

## [3.4.0](https://github.com/mbabic84/kilo-docker/compare/v3.3.2...v3.4.0) (2026-04-22)

### Features

* bump Kilo CLI to v7.2.20 ([5ebacf3](https://github.com/mbabic84/kilo-docker/commit/5ebacf36cac5ee24a9c582b52ad22949bb62d595))

## [3.3.2](https://github.com/mbabic84/kilo-docker/compare/v3.3.1...v3.3.2) (2026-04-20)

### Bug Fixes

* require confirmation before bulk session cleanup ([97877bd](https://github.com/mbabic84/kilo-docker/commit/97877bdefc9c76da3602e47adc62a8c95144d2a7))

## [3.3.1](https://github.com/mbabic84/kilo-docker/compare/v3.3.0...v3.3.1) (2026-04-19)

### Bug Fixes

* make MCP tools default to ask not allow\n\nRemove broad allow rules for MCP namespaces (ainstruct_*, context7_*, playwright_*). Global "*": "ask" now covers all tools including MCP, ensuring confirmation prompts for MCP operations by default. Safer default behavior.\n\nNo other permission changes. ([f06f144](https://github.com/mbabic84/kilo-docker/commit/f06f1446fbd17061443b409cc7ac9dcaa6251f9c))

## [3.3.0](https://github.com/mbabic84/kilo-docker/compare/v3.2.0...v3.3.0) (2026-04-19)

### Features

* migrate config from opencode.json to kilo.jsonc ([77449cd](https://github.com/mbabic84/kilo-docker/commit/77449cd59e686f7d2b962a583c3552591b83a785))

### Bug Fixes

* update tests for kilo.jsonc sync paths ([11f6fdd](https://github.com/mbabic84/kilo-docker/commit/11f6fdd80ccba94da5c1b8fa2fdd9dbf70f70c11))

## [3.2.0](https://github.com/mbabic84/kilo-docker/compare/v3.1.2...v3.2.0) (2026-04-18)

### Features

* bump Kilo CLI to v7.2.14 ([35884e1](https://github.com/mbabic84/kilo-docker/commit/35884e1a7389069b0fd5e937ab09294b01201bad))

## [3.1.2](https://github.com/mbabic84/kilo-docker/compare/v3.1.1...v3.1.2) (2026-04-17)

### Bug Fixes

* hide default kilo-shared network in flag mismatch display ([8bca4ff](https://github.com/mbabic84/kilo-docker/commit/8bca4ff1f006a0c9a40e40f6b67ca249570440b6))

## [3.1.1](https://github.com/mbabic84/kilo-docker/compare/v3.1.0...v3.1.1) (2026-04-17)

### Bug Fixes

* add tzdata package to fix timezone sync with host ([9478148](https://github.com/mbabic84/kilo-docker/commit/947814827280c581a305f8bc14250aa45b7fd9dc))

## [3.1.0](https://github.com/mbabic84/kilo-docker/compare/v3.0.1...v3.1.0) (2026-04-17)

### Features

* **logs:** add instance identifier to shared log output ([2af8c2e](https://github.com/mbabic84/kilo-docker/commit/2af8c2efcdd35b039a58ef89dedf2c81da33cc8c))

## [3.0.1](https://github.com/mbabic84/kilo-docker/compare/v3.0.0...v3.0.1) (2026-04-17)

### Bug Fixes

* **ainstruct-sync:** watch parent dirs of whitelisted files for atomic replace ([e2734d5](https://github.com/mbabic84/kilo-docker/commit/e2734d58fbbe590e1c6166f0537cdb0895a0920d))

## [3.0.0](https://github.com/mbabic84/kilo-docker/compare/v2.18.0...v3.0.0) (2026-04-16)

### ⚠ BREAKING CHANGES

* kilo containers now always attach to the implicit kilo-shared network, which can change behavior for existing sessions created with previous networking assumptions.

### Features

* add shared network and persistent Playwright runtime ([33cddca](https://github.com/mbabic84/kilo-docker/commit/33cddca4d23e85fae19f0adac7a6fc0038a0a95d))

## [2.18.0](https://github.com/mbabic84/kilo-docker/compare/v2.17.1...v2.18.0) (2026-04-16)

### Features

* bump Kilo CLI to v7.2.10 ([ab0bdd6](https://github.com/mbabic84/kilo-docker/commit/ab0bdd642b61f7b2ba57e2c30174fd3408744e3f))

## [2.17.1](https://github.com/mbabic84/kilo-docker/compare/v2.17.0...v2.17.1) (2026-04-10)

### Bug Fixes

* do not persist --yes flag when user confirms recreation dialog ([75403c3](https://github.com/mbabic84/kilo-docker/commit/75403c3de60749edc2da9e667e45d49b62a592eb))

## [2.17.0](https://github.com/mbabic84/kilo-docker/compare/v2.16.0...v2.17.0) (2026-04-09)

### Features

* add --remember flag for persistent Ainstruct login ([4b15f0e](https://github.com/mbabic84/kilo-docker/commit/4b15f0ebd7b59000b942066f9e54a68fecae408d))
* refactor CLI flag parsing with declarative flag definitions ([9c815c7](https://github.com/mbabic84/kilo-docker/commit/9c815c742246c25a21838e1f66991c35fb07ae1a))

### Bug Fixes

* prevent race condition in token refresh with mutex ([7b26e46](https://github.com/mbabic84/kilo-docker/commit/7b26e466befa16f49c33902864a237d1075f6eef))

## [2.16.0](https://github.com/mbabic84/kilo-docker/compare/v2.15.0...v2.16.0) (2026-04-08)

### Features

* bump Kilo CLI to v7.2.1 ([54c5b61](https://github.com/mbabic84/kilo-docker/commit/54c5b6126b8f26311dfb19139bee873bf1fe74a6))

## [2.15.0](https://github.com/mbabic84/kilo-docker/compare/v2.14.5...v2.15.0) (2026-04-08)

### Features

* add sync ls and sync rm subcommands ([4256b39](https://github.com/mbabic84/kilo-docker/commit/4256b39296e571a688fcb1ee8b3a0198c2ba0b9c))

## [2.14.5](https://github.com/mbabic84/kilo-docker/compare/v2.14.4...v2.14.5) (2026-04-08)

### Bug Fixes

* remove MCP token prompt from initialization steps ([399f213](https://github.com/mbabic84/kilo-docker/commit/399f213d626a776d2d4aa420d140fd36687c1a60))

## [2.14.4](https://github.com/mbabic84/kilo-docker/compare/v2.14.3...v2.14.4) (2026-04-08)

### Bug Fixes

* remove --help and --version flags, use subcommands instead ([5e2662c](https://github.com/mbabic84/kilo-docker/commit/5e2662c1741d9967f11f6ab13c480c7ad7fda173))

## [2.14.3](https://github.com/mbabic84/kilo-docker/compare/v2.14.2...v2.14.3) (2026-04-08)

### Bug Fixes

* detect .profile PATH configuration in install script ([937b303](https://github.com/mbabic84/kilo-docker/commit/937b3030b1d30c41d1b87b24629cc9b052aa18aa))

## [2.14.2](https://github.com/mbabic84/kilo-docker/compare/v2.14.1...v2.14.2) (2026-04-08)

### Bug Fixes

* add PATH warning to install script ([ab8f384](https://github.com/mbabic84/kilo-docker/commit/ab8f384f3d5368caf396f12f16b431ab8bf4a9fd))

## [2.14.1](https://github.com/mbabic84/kilo-docker/compare/v2.14.0...v2.14.1) (2026-04-08)

### Bug Fixes

* correct logging prefixes and visibility ([f8438c6](https://github.com/mbabic84/kilo-docker/commit/f8438c698421a1c0a5bcf8515fd1393708579ac7))

## [2.14.0](https://github.com/mbabic84/kilo-docker/compare/v2.13.2...v2.14.0) (2026-04-08)

### Features

* bump Kilo CLI to v7.2.0 ([bfa2dbc](https://github.com/mbabic84/kilo-docker/commit/bfa2dbc57e5cafcc8506e4a5f3b7ee9c719052f7))

## [2.13.2](https://github.com/mbabic84/kilo-docker/compare/v2.13.1...v2.13.2) (2026-04-07)

### Bug Fixes

* add [kilo-docker] prefix to all user-visible logs ([0862a9b](https://github.com/mbabic84/kilo-docker/commit/0862a9bfec62bc6a1b08df40d9d5114c942bc88a))

## [2.13.1](https://github.com/mbabic84/kilo-docker/compare/v2.13.0...v2.13.1) (2026-04-07)

### Bug Fixes

* add missing context prefix to setup.go log ([6e45100](https://github.com/mbabic84/kilo-docker/commit/6e45100d30efc2ce57151be5c3184da5ea425bde))

## [2.13.0](https://github.com/mbabic84/kilo-docker/compare/v2.12.0...v2.13.0) (2026-04-07)

### Features

* add context identifiers to log messages ([9f419e2](https://github.com/mbabic84/kilo-docker/commit/9f419e2f4cfe01dfe6caad4193cbae68dff62313))

## [2.12.0](https://github.com/mbabic84/kilo-docker/compare/v2.11.0...v2.12.0) (2026-04-07)

### Features

* add file-only logging option with WithOutput() ([11a77a1](https://github.com/mbabic84/kilo-docker/commit/11a77a19729a4358124805b97ed089af804df4b2))

## [2.11.0](https://github.com/mbabic84/kilo-docker/compare/v2.10.2...v2.11.0) (2026-04-07)

### Features

* bump Kilo CLI to v7.1.23 ([291e64a](https://github.com/mbabic84/kilo-docker/commit/291e64a5341dc69c4cda7b5126df5280d80fbdbb))

## [2.10.2](https://github.com/mbabic84/kilo-docker/compare/v2.10.1...v2.10.2) (2026-04-07)

### Bug Fixes

* ainstruct sync not watching individual files and missing new files on startup ([d658f66](https://github.com/mbabic84/kilo-docker/commit/d658f66ceda775fcaba1737c215fc0ef663e13d3))

## [2.10.1](https://github.com/mbabic84/kilo-docker/compare/v2.10.0...v2.10.1) (2026-04-07)

### Bug Fixes

* skip docker pull when already on latest version ([3978793](https://github.com/mbabic84/kilo-docker/commit/397879397e296f00f8246d80c6a8efc8a512a8cf))

## [2.10.0](https://github.com/mbabic84/kilo-docker/compare/v2.9.0...v2.10.0) (2026-04-07)

### Features

* add version status to update command ([8cd0496](https://github.com/mbabic84/kilo-docker/commit/8cd04963702916eb14a2d93dcfa40de2dabb8d5d))

## [2.9.0](https://github.com/mbabic84/kilo-docker/compare/v2.8.2...v2.9.0) (2026-04-07)

### Features

* add versions step and create .versions file on release ([61993dc](https://github.com/mbabic84/kilo-docker/commit/61993dc126a82c52082a34a5381ee870671eb73d))

## [2.8.2](https://github.com/mbabic84/kilo-docker/compare/v2.8.1...v2.8.2) (2026-04-07)

### Bug Fixes

* resolve all linting errors and remove dead code ([ba019ff](https://github.com/mbabic84/kilo-docker/commit/ba019ffc4cc92e56f41d5e56f911c41efb0b8e0e))

## [2.8.1](https://github.com/mbabic84/kilo-docker/compare/v2.8.0...v2.8.1) (2026-04-07)

### Bug Fixes

* make mcp-config read tokens from encrypted storage only ([79c6473](https://github.com/mbabic84/kilo-docker/commit/79c64739be988487036fbc6e7847bde2a1349bf9))

## [2.8.0](https://github.com/mbabic84/kilo-docker/compare/v2.7.2...v2.8.0) (2026-04-07)

### Features

* enable copy_on_select in zellij config ([752a6b2](https://github.com/mbabic84/kilo-docker/commit/752a6b2495b06b10050238931f3dc110819b9d05))

## [2.7.2](https://github.com/mbabic84/kilo-docker/compare/v2.7.1...v2.7.2) (2026-04-07)

### Bug Fixes

* check remote before copying opencode.json template ([741e90b](https://github.com/mbabic84/kilo-docker/commit/741e90bc3fa3041953778d25a5d38a18b3c2a431))

## [2.7.1](https://github.com/mbabic84/kilo-docker/compare/v2.7.0...v2.7.1) (2026-04-06)

### Bug Fixes

* update test expectations for 5 go install commands ([751424a](https://github.com/mbabic84/kilo-docker/commit/751424ae22944650f838a9c53fb494edc93d4e1b))

## [2.7.0](https://github.com/mbabic84/kilo-docker/compare/v2.6.0...v2.7.0) (2026-04-06)

### Features

* add --workspace/-w flag for custom workspace path ([c78c9bd](https://github.com/mbabic84/kilo-docker/commit/c78c9bda57edba7400ff7042477a596512f3b83d))

## [2.6.0](https://github.com/mbabic84/kilo-docker/compare/v2.5.0...v2.6.0) (2026-04-06)

### Features

* bump Kilo CLI to v7.1.22 ([da04c09](https://github.com/mbabic84/kilo-docker/commit/da04c09db2178e3fc0685c6d10e33acc5374f65b))

## [2.5.0](https://github.com/mbabic84/kilo-docker/compare/v2.4.0...v2.5.0) (2026-04-06)

### Features

* add --volume flag for manual volume mounts ([8b39dc8](https://github.com/mbabic84/kilo-docker/commit/8b39dc8e74acc65fbbdc936d593ca0f958a356f2))

## [2.4.0](https://github.com/mbabic84/kilo-docker/compare/v2.3.3...v2.4.0) (2026-04-05)

### Features

* add docker-buildx plugin installation to docker service ([c8a9df8](https://github.com/mbabic84/kilo-docker/commit/c8a9df8c61a9c7402a392fe54d9a2bbfd2c40c8b))
* bump Kilo CLI to v7.1.21 ([3a8cdde](https://github.com/mbabic84/kilo-docker/commit/3a8cdde19e444a3dd44c0f533cb44726549c5c56))

### Bug Fixes

* rename config templates to avoid system config override ([9b88325](https://github.com/mbabic84/kilo-docker/commit/9b883251a7b8fbd0ce4f19014f903a1132f3e7e1))

## [2.3.3](https://github.com/mbabic84/kilo-docker/compare/v2.3.2...v2.3.3) (2026-04-05)

### Bug Fixes

* trim command output in joinServiceGroups log ([b182689](https://github.com/mbabic84/kilo-docker/commit/b1826890746e3ad325a6b80b0943d0ed078338b3))

## [2.3.2](https://github.com/mbabic84/kilo-docker/compare/v2.3.1...v2.3.2) (2026-04-05)

### Bug Fixes

* add user to correct group for Docker socket access ([e4ed393](https://github.com/mbabic84/kilo-docker/commit/e4ed3936a9fa36bbb7aa4dffe2e1b0add0f64265))

## [2.3.1](https://github.com/mbabic84/kilo-docker/compare/v2.3.0...v2.3.1) (2026-04-05)

### Bug Fixes

* refactor MCP config sync to use env vars and run once ([19c5286](https://github.com/mbabic84/kilo-docker/commit/19c52868b64a6b6561efe24a20ed6c57dfb536ab))

## [2.3.0](https://github.com/mbabic84/kilo-docker/compare/v2.2.3...v2.3.0) (2026-04-05)

### Features

* add version checking and improved logging for user-scoped services ([81d0d6d](https://github.com/mbabic84/kilo-docker/commit/81d0d6d77927e141565bf7616adda2fb661af9a5))

### Bug Fixes

* update nvm UserInstall count in tests (2 -> 1) ([8a92ce3](https://github.com/mbabic84/kilo-docker/commit/8a92ce3c4507c84570ec2c7206f76ae77d7c689b))

## [2.2.3](https://github.com/mbabic84/kilo-docker/compare/v2.2.2...v2.2.3) (2026-04-05)

### Bug Fixes

* use correct homeDir when syncing MCP config on session attach ([163b497](https://github.com/mbabic84/kilo-docker/commit/163b49751ee5f8c8fcda07af421cc35fd5b8f56d))

## [2.2.2](https://github.com/mbabic84/kilo-docker/compare/v2.2.1...v2.2.2) (2026-04-05)

### Bug Fixes

* remove hardcoded http:// prefix from ainstruct URL ([1445ca6](https://github.com/mbabic84/kilo-docker/commit/1445ca6931063ca2af0ee40da9ca7bb0d03519c6))

## [2.2.1](https://github.com/mbabic84/kilo-docker/compare/v2.2.0...v2.2.1) (2026-04-05)

### Bug Fixes

* **zellij:** disable auto copy on select ([7b94357](https://github.com/mbabic84/kilo-docker/commit/7b94357b3607202e785c39ee0209351b9c0aef48))

## [2.2.0](https://github.com/mbabic84/kilo-docker/compare/v2.1.0...v2.2.0) (2026-04-05)

### Features

* remove --mcp flag, auto-enable MCP based on token presence ([af884c7](https://github.com/mbabic84/kilo-docker/commit/af884c76700ba10a5acbe30bf9a05d64bef02f8a))

## [2.1.0](https://github.com/mbabic84/kilo-docker/compare/v2.0.4...v2.1.0) (2026-04-04)

### Features

* add help subcommand to kilo-entrypoint ([628fbb9](https://github.com/mbabic84/kilo-docker/commit/628fbb9968a696c505d3fe0e7672561b649f6e8b))
* add help subcommand to kilo-entrypoint ([9fe7e25](https://github.com/mbabic84/kilo-docker/commit/9fe7e2573f1318112cb2732086ef5330214a1e49))

## [2.0.4](https://github.com/mbabic84/kilo-docker/compare/v2.0.3...v2.0.4) (2026-04-04)

### Bug Fixes

* sessions cleanup requires -y flag, add shared logging ([418ff02](https://github.com/mbabic84/kilo-docker/commit/418ff020930ba37e087685efdaba72217ebeed40))

## [2.0.3](https://github.com/mbabic84/kilo-docker/compare/v2.0.2...v2.0.3) (2026-04-04)

### Bug Fixes

* clean up log lines and token status output ([793bf64](https://github.com/mbabic84/kilo-docker/commit/793bf64e60ccbadf57db87f9ba593b98a8d12ee1))

## [2.0.2](https://github.com/mbabic84/kilo-docker/compare/v2.0.1...v2.0.2) (2026-04-04)

### Bug Fixes

* redact sensitive IDs from logs ([24ddda5](https://github.com/mbabic84/kilo-docker/commit/24ddda5ea01cb6fe8d7e6a0a945f95d7439f7ef0))

## [2.0.1](https://github.com/mbabic84/kilo-docker/compare/v2.0.0...v2.0.1) (2026-04-04)

### Bug Fixes

* pass host user and hostname for PAT label ([c998fa4](https://github.com/mbabic84/kilo-docker/commit/c998fa4575e56c0bc0b0a77c1d66d9c0f80a563b))

## [2.0.0](https://github.com/mbabic84/kilo-docker/compare/v1.48.0...v2.0.0) (2026-04-04)

### ⚠ BREAKING CHANGES

* changed fs structure

* Merge pull request [#104](https://github.com/mbabic84/kilo-docker/issues/104) from mbabic84/feat/containerize-authentication ([06eed7c](https://github.com/mbabic84/kilo-docker/commit/06eed7c3e0d978fdd6d3123b9d3487ff5f8ca5b7))

### Features

* add container-side authentication and token management ([6d99743](https://github.com/mbabic84/kilo-docker/commit/6d9974314e68dea21a7a120f79211b12c623e1b8))

## [1.48.0](https://github.com/mbabic84/kilo-docker/compare/v1.47.0...v1.48.0) (2026-04-03)

### Features

* add flag mismatch detection and clear zellij sessions on recreate ([41a5e97](https://github.com/mbabic84/kilo-docker/commit/41a5e972ed45466ba2adba47363d294d7c7c85af))

### Bug Fixes

* update lodash and lodash-es to 4.18.1 to resolve Dependabot vulnerabilities ([5379655](https://github.com/mbabic84/kilo-docker/commit/53796551df33719b5ce9aefd2f59005592661a93))

## [1.47.0](https://github.com/mbabic84/kilo-docker/compare/v1.46.0...v1.47.0) (2026-04-03)

### Features

* make Zellij the default session instead of bash ([62b0a09](https://github.com/mbabic84/kilo-docker/commit/62b0a09dfb2838dfa26199e9f345928fe2e94c47))
* **zellij:** start in locked mode by default ([bc5bc75](https://github.com/mbabic84/kilo-docker/commit/bc5bc75df7953e806b34c77b0f9da711a13bb7ea))

### Bug Fixes

* reset terminal and show exit messages after session ends ([e5a34c2](https://github.com/mbabic84/kilo-docker/commit/e5a34c278203b87ee4bbe1da8a85adc85f0d4c0b))
* **zellij:** hide status bar shortcuts and simplify UI ([ba449d1](https://github.com/mbabic84/kilo-docker/commit/ba449d19bbc2c377b3606326ccdadf22f7de4e6d))
* **zellij:** remove Ctrl+q binding to allow container detach ([6c02d11](https://github.com/mbabic84/kilo-docker/commit/6c02d11664452c507067f82697b38a3ca4b99808))

## [1.46.0](https://github.com/mbabic84/kilo-docker/compare/v1.45.1...v1.46.0) (2026-04-03)

### Features

* bump Kilo CLI to v7.1.20 ([5f4f64b](https://github.com/mbabic84/kilo-docker/commit/5f4f64b48d6565da294c017352871f49dc1d13b5))

## [1.45.1](https://github.com/mbabic84/kilo-docker/compare/v1.45.0...v1.45.1) (2026-04-02)

### Bug Fixes

* resolve permission issues with volume directories ([3d9b6ff](https://github.com/mbabic84/kilo-docker/commit/3d9b6ff40d122134d28b31aef86c3f107d442165))

## [1.45.0](https://github.com/mbabic84/kilo-docker/compare/v1.44.1...v1.45.0) (2026-04-02)

### Features

* **entrypoint:** add resync subcommand and refactor config path handling ([810e54c](https://github.com/mbabic84/kilo-docker/commit/810e54c6659bd1e8d6d5783c1778a7daef0f01cb))

## [1.44.1](https://github.com/mbabic84/kilo-docker/compare/v1.44.0...v1.44.1) (2026-04-02)

### Bug Fixes

* **--docker:** install latest stable docker version dynamically ([55cf479](https://github.com/mbabic84/kilo-docker/commit/55cf479d8eeafd9313b193a95ce7126d9f6df1ef))

## [1.44.0](https://github.com/mbabic84/kilo-docker/compare/v1.43.0...v1.44.0) (2026-04-02)

### Features

* bump Kilo CLI to v7.1.18 ([4503f2a](https://github.com/mbabic84/kilo-docker/commit/4503f2a4ecf555345930b14ee2d51133a0dff3b5))

## [1.43.0](https://github.com/mbabic84/kilo-docker/compare/v1.42.0...v1.43.0) (2026-04-02)

### Features

* **nvm:** use unofficial builds mirror for musl Node.js binaries ([cf9fbdb](https://github.com/mbabic84/kilo-docker/commit/cf9fbdbe07c0fbe30898c47483d9719824a57f39))

## [1.42.0](https://github.com/mbabic84/kilo-docker/compare/v1.41.1...v1.42.0) (2026-04-02)

### Features

* add NVM service and make bash default shell ([665a200](https://github.com/mbabic84/kilo-docker/commit/665a200b859d26d6a56d95b928557c81766b6317))

## [1.41.1](https://github.com/mbabic84/kilo-docker/compare/v1.41.0...v1.41.1) (2026-04-02)

### Bug Fixes

* show --ssh flag instead of ssh-agent in session args ([07950d7](https://github.com/mbabic84/kilo-docker/commit/07950d736d273b079697c13dcc866eac3b3827a3))

## [1.41.0](https://github.com/mbabic84/kilo-docker/compare/v1.40.4...v1.41.0) (2026-04-02)

### Features

* add --port/-p option for Docker port mapping ([cca98b5](https://github.com/mbabic84/kilo-docker/commit/cca98b567180a7ca98b1bc3e24b437f725b785bb))

## [1.40.4](https://github.com/mbabic84/kilo-docker/compare/v1.40.3...v1.40.4) (2026-04-01)

### Bug Fixes

* resolve Dependabot security alerts (14 of 16) ([423ca8a](https://github.com/mbabic84/kilo-docker/commit/423ca8a893ad513d93ad52a946b9d30088e6bccb))

## [1.40.3](https://github.com/mbabic84/kilo-docker/compare/v1.40.2...v1.40.3) (2026-04-01)

### Bug Fixes

* use real GitHub path in Go module declaration ([be32db6](https://github.com/mbabic84/kilo-docker/commit/be32db63a6967dcb86956e2e27d32e4ba8ec02ab))

## [1.40.2](https://github.com/mbabic84/kilo-docker/compare/v1.40.1...v1.40.2) (2026-04-01)

### Bug Fixes

* handle non-zero exit code on docker session detach ([c616e9e](https://github.com/mbabic84/kilo-docker/commit/c616e9e01d6ae5faa4194ba7273270cd94e0ee80))

## [1.40.1](https://github.com/mbabic84/kilo-docker/compare/v1.40.0...v1.40.1) (2026-04-01)

### Bug Fixes

* skip service installation on subsequent container starts ([2beae36](https://github.com/mbabic84/kilo-docker/commit/2beae36be9c07c1945130978c64943abe11bf1fe))

## [1.40.0](https://github.com/mbabic84/kilo-docker/compare/v1.39.3...v1.40.0) (2026-04-01)

### Features

* bump Kilo CLI to v7.1.17 ([2f6c696](https://github.com/mbabic84/kilo-docker/commit/2f6c6961c82655a685f19388b7391b6039f1dc94))

## [1.39.3](https://github.com/mbabic84/kilo-docker/compare/v1.39.2...v1.39.3) (2026-04-01)

### Bug Fixes

* handle stale ssh-agent socket directory before container restart ([097fced](https://github.com/mbabic84/kilo-docker/commit/097fced5519d50082bbad5e74ab85924dfe357fa))

## [1.39.2](https://github.com/mbabic84/kilo-docker/compare/v1.39.1...v1.39.2) (2026-04-01)

### Bug Fixes

* read kilo version from Dockerfile instead of using kilo-docker version ([f2e5095](https://github.com/mbabic84/kilo-docker/commit/f2e5095074ed14a59117631e823ad09e694b7fcb))

## [1.39.1](https://github.com/mbabic84/kilo-docker/compare/v1.39.0...v1.39.1) (2026-04-01)

### Bug Fixes

* remove incorrect KILO_VERSION build arg from docker build ([b93f292](https://github.com/mbabic84/kilo-docker/commit/b93f292d3fef7db2e69a16ed1e481d1bf82d29ad))

## [1.39.0](https://github.com/mbabic84/kilo-docker/compare/v1.38.0...v1.39.0) (2026-04-01)

### Features

* add version command to print kilo-docker and kilo versions ([de4857f](https://github.com/mbabic84/kilo-docker/commit/de4857f270bf27d3d1e5a72310d22059918c197d))

## [1.38.0](https://github.com/mbabic84/kilo-docker/compare/v1.37.0...v1.38.0) (2026-04-01)

### Features

* bump Kilo CLI to v7.1.14 ([cdd773b](https://github.com/mbabic84/kilo-docker/commit/cdd773b8d79da7f5684bdb1b25a3236b3813cd2f))
* extract shared constants and utils packages ([b76b99d](https://github.com/mbabic84/kilo-docker/commit/b76b99dc010fe642d4cba16848a1a5075d13c28d))
* **services:** add shared pkg/services package with uv support ([a5aa384](https://github.com/mbabic84/kilo-docker/commit/a5aa3844ba86bc9bc5c8c49f9b6cbf83be66b071))

### Bug Fixes

* copy pkg/ directory in Dockerfile for shared packages ([2105101](https://github.com/mbabic84/kilo-docker/commit/2105101006162bc87e6decaacfb3a61553e7d45c))

## [1.37.0](https://github.com/mbabic84/kilo-docker/compare/v1.36.0...v1.37.0) (2026-04-01)

### Features

* add gh service for GitHub CLI ([643eae2](https://github.com/mbabic84/kilo-docker/commit/643eae2c2b9ab88eedd56ea0afa36a21842981c1))

## [1.36.0](https://github.com/mbabic84/kilo-docker/compare/v1.35.0...v1.36.0) (2026-04-01)

### Features

* bump Kilo CLI to v7.1.12 ([3c85d3b](https://github.com/mbabic84/kilo-docker/commit/3c85d3baf5c46b8a0d2cbbc0b6bd9946aeaea33d))

## [1.35.0](https://github.com/mbabic84/kilo-docker/compare/v1.34.0...v1.35.0) (2026-04-01)

### Features

* add sync paths whitelist for file watching ([10a2e4f](https://github.com/mbabic84/kilo-docker/commit/10a2e4ff8fa5d82475b5075762cc368fcecb8ce4))

### Bug Fixes

* handle stale SSH agent socket on startup ([d8f6b8d](https://github.com/mbabic84/kilo-docker/commit/d8f6b8dfd76468ea919f13b4b8c3cf5833b2406c))
* preserve workspace and env vars after sudo user switch ([222cf1a](https://github.com/mbabic84/kilo-docker/commit/222cf1ae7a0987e3db0e80a7232c3289c1d1bdb0))

## [1.34.0](https://github.com/mbabic84/kilo-docker/compare/v1.33.0...v1.34.0) (2026-03-31)

### Features

* add Go 1.26.1 as optional service via --go flag ([196409a](https://github.com/mbabic84/kilo-docker/commit/196409ac8fba9e380f41440273bff055dac1a35f))
* add Node.js LTS as optional service via --node flag ([faf1df1](https://github.com/mbabic84/kilo-docker/commit/faf1df1ea472dd81c3ee945f589182e026970787))

## [1.33.0](https://github.com/mbabic84/kilo-docker/compare/v1.32.0...v1.33.0) (2026-03-31)

### Features

* **services:** add data-driven service architecture ([d81c5d9](https://github.com/mbabic84/kilo-docker/commit/d81c5d9cb7f76904a9832f526717a145a118e361))

## [1.32.0](https://github.com/mbabic84/kilo-docker/compare/v1.31.3...v1.32.0) (2026-03-31)

### Features

* **sessions:** add recreate command and fix attach/start error handling ([01da946](https://github.com/mbabic84/kilo-docker/commit/01da9467099ec241fa5eb9a63a39758771c3dd1f))

## [1.31.3](https://github.com/mbabic84/kilo-docker/compare/v1.31.2...v1.31.3) (2026-03-31)

### Bug Fixes

* remove kilo-docker install command, simplify install.sh flow ([2f9568e](https://github.com/mbabic84/kilo-docker/commit/2f9568e13256be02c39e80cd0145422e8be89bd5))

## [1.31.2](https://github.com/mbabic84/kilo-docker/compare/v1.31.1...v1.31.2) (2026-03-31)

### Bug Fixes

* download kilo-docker binary from GitHub releases on update ([ca40087](https://github.com/mbabic84/kilo-docker/commit/ca40087474840810fa2e1c55f0621c230c0913d5))

## [1.31.1](https://github.com/mbabic84/kilo-docker/compare/v1.31.0...v1.31.1) (2026-03-31)

### Bug Fixes

* ainstruct-sync INVALID_TOKEN retry, hash errors, watcher, config safety ([b257770](https://github.com/mbabic84/kilo-docker/commit/b257770e9af86297b0d6dd1b0c0305293b4708b2))

## [1.31.0](https://github.com/mbabic84/kilo-docker/compare/v1.30.3...v1.31.0) (2026-03-31)

### Features

* bump Kilo CLI to v7.1.11 ([f604693](https://github.com/mbabic84/kilo-docker/commit/f604693bfce867037399b227410bda80dff44708))

## [1.30.3](https://github.com/mbabic84/kilo-docker/compare/v1.30.2...v1.30.3) (2026-03-31)

### Bug Fixes

* MCP token storage and loading for encrypted volumes ([5c034df](https://github.com/mbabic84/kilo-docker/commit/5c034df746ed4376503a2bad807d291d7524f99a))

## [1.30.2](https://github.com/mbabic84/kilo-docker/compare/v1.30.1...v1.30.2) (2026-03-31)

### Bug Fixes

* SSH agent key loading, logging, and socket permissions ([f5e73ef](https://github.com/mbabic84/kilo-docker/commit/f5e73efe4876fb9a46d0fbeedcebf5949e29fae8))

## [1.30.1](https://github.com/mbabic84/kilo-docker/compare/v1.30.0...v1.30.1) (2026-03-31)

### Bug Fixes

* harden install.sh and handleInstall/handleUpdate error handling ([21c9dce](https://github.com/mbabic84/kilo-docker/commit/21c9dceb404f7848e3958f76a276e0dcecb2709a))

## [1.30.0](https://github.com/mbabic84/kilo-docker/compare/v1.29.0...v1.30.0) (2026-03-31)

### Features

* add --yes/-y flag and auto-confirm for piped installs ([f63320b](https://github.com/mbabic84/kilo-docker/commit/f63320b239952bf9b8f70e1692d1af87abe7d4aa))

## [1.29.0](https://github.com/mbabic84/kilo-docker/compare/v1.28.1...v1.29.0) (2026-03-31)

### Features

* add sessions cleanup -a flag to auto-remove exited sessions ([2c0d41c](https://github.com/mbabic84/kilo-docker/commit/2c0d41c8fff5b700e2067c3b8f6621d032d18c89))
* migrate from bash to Go ([ce3dbd0](https://github.com/mbabic84/kilo-docker/commit/ce3dbd01d05b5274887caa602c8959035c0d3b57))

### Bug Fixes

* docker argument construction and container init ([d9c7b66](https://github.com/mbabic84/kilo-docker/commit/d9c7b669bb432880498296b8f6903a31646c3d54))
* pass through unknown commands to exec instead of erroring ([198d711](https://github.com/mbabic84/kilo-docker/commit/198d711f72411b4ce85d8577dd483d104de71a6d))
* prompt for MCP tokens after ainstruct login completes ([7b1898c](https://github.com/mbabic84/kilo-docker/commit/7b1898c74dba1761c7734947b51c8e78d91d2a41))
* refresh MCP token variables after prompting user ([b0be148](https://github.com/mbabic84/kilo-docker/commit/b0be148ec8bc9b520fd9c26261f4180ea6269fe5))
* skip interactive prompts in sessions cleanup -y ([e10baf0](https://github.com/mbabic84/kilo-docker/commit/e10baf080daa59342e31e91dafeb42d6c2d26baa))

## [1.28.1](https://github.com/mbabic84/kilo-docker/compare/v1.28.0...v1.28.1) (2026-03-30)

### Bug Fixes

* add --mcp flag and fix token prompting ([c9a94d9](https://github.com/mbabic84/kilo-docker/commit/c9a94d91cf38e598b459015485a127fe21433d4c))
* prompt for each missing MCP token individually ([a3ef440](https://github.com/mbabic84/kilo-docker/commit/a3ef44040abcdef342d1bc7da2b8dd6527f9dd62))

## [1.28.0](https://github.com/mbabic84/kilo-docker/compare/v1.27.0...v1.28.0) (2026-03-30)

### Features

* require --ssh flag for SSH agent forwarding ([e112317](https://github.com/mbabic84/kilo-docker/commit/e11231767a06718a0140fdefc4b912c86a4c4c65))

## [1.27.0](https://github.com/mbabic84/kilo-docker/compare/v1.26.0...v1.27.0) (2026-03-30)

### Features

* use ~/.config/kilo/ for all Kilo subdirectories ([58d0b6b](https://github.com/mbabic84/kilo-docker/commit/58d0b6bdfa61c7040b57cedc46ec8388cae06f83))

## [1.26.0](https://github.com/mbabic84/kilo-docker/compare/v1.25.1...v1.26.0) (2026-03-30)

### Features

* add automatic SSH agent forwarding ([f7ae1f1](https://github.com/mbabic84/kilo-docker/commit/f7ae1f187b654bd90079aec6a2643d653ef8f68b))

## [1.25.1](https://github.com/mbabic84/kilo-docker/compare/v1.25.0...v1.25.1) (2026-03-30)

### Bug Fixes

* resolve ainstruct-sync collection initialization failure ([1930c48](https://github.com/mbabic84/kilo-docker/commit/1930c48871ec4308615253c19e7be7587ecc661f))

## [1.25.0](https://github.com/mbabic84/kilo-docker/compare/v1.24.0...v1.25.0) (2026-03-30)

### Features

* add session management with persistent containers ([252c780](https://github.com/mbabic84/kilo-docker/commit/252c78074eb4e2587f547a01db50176590d2906a))
* add sessions cleanup subcommand with -y flag ([e3a2554](https://github.com/mbabic84/kilo-docker/commit/e3a25546207d8793bca7318483a9ee5c763527cc))

## [1.24.0](https://github.com/mbabic84/kilo-docker/compare/v1.23.0...v1.24.0) (2026-03-30)

### Features

* add ainstruct file sync with push/pull and KD_ env var prefix ([4feb139](https://github.com/mbabic84/kilo-docker/commit/4feb13980cea110c0fa5cc2b7253c3cbe5d44e1e))
* rewrite ainstruct-sync from bash to Go ([d44e31f](https://github.com/mbabic84/kilo-docker/commit/d44e31f29c6f015929311f479f313800d997419d))

### Bug Fixes

* resolve review issues from PR [#58](https://github.com/mbabic84/kilo-docker/issues/58) ([b946969](https://github.com/mbabic84/kilo-docker/commit/b9469695b8b75ec14780813eb2ab97513ae7d0d7))

## [1.23.0](https://github.com/mbabic84/kilo-docker/compare/v1.22.0...v1.23.0) (2026-03-28)

### Features

* bump Kilo CLI to v7.1.9 ([a8f1f0f](https://github.com/mbabic84/kilo-docker/commit/a8f1f0f4f7a8dbca04313a28c93efa11b3c776fe))

## [1.22.0](https://github.com/mbabic84/kilo-docker/compare/v1.21.0...v1.22.0) (2026-03-27)

### Features

* add --volume flag to restore command for specifying target volume ([730790e](https://github.com/mbabic84/kilo-docker/commit/730790efd827589831bf36cc4ab65a010a993aa1))
* add backup and restore commands for volume management ([e35912f](https://github.com/mbabic84/kilo-docker/commit/e35912f1307ff2ec8cb96b8d683e72205af8e20b))
* randomize container user home from /home/kilo to /home/kilo-t8x3m7kp ([07fd6df](https://github.com/mbabic84/kilo-docker/commit/07fd6df69cdb1529f3f0cb1f53adb24700801f87))

### Bug Fixes

* remove incorrect path translation and misleading breaking change from help ([9774aa9](https://github.com/mbabic84/kilo-docker/commit/9774aa91a5b4292d9697821fdf046d1bed7d0efc))

## [1.21.0](https://github.com/mbabic84/kilo-docker/compare/v1.20.0...v1.21.0) (2026-03-27)

### Features

* **zellij:** limit bottom menu to only Ctrl+G and Ctrl+T ([8e01f08](https://github.com/mbabic84/kilo-docker/commit/8e01f08d93b16dd98ebe21026d68b112ed22d700))

## [1.20.0](https://github.com/mbabic84/kilo-docker/compare/v1.19.1...v1.20.0) (2026-03-27)

### Features

* download latest Docker client and Compose from official sources ([4f0b756](https://github.com/mbabic84/kilo-docker/commit/4f0b756eb82838264a5e41df9fdc045ce8f6c9bc))
* use alpine:latest for base image ([fece42f](https://github.com/mbabic84/kilo-docker/commit/fece42fb2be9da27a9b72548c686e6d893efdafb))

## [1.19.1](https://github.com/mbabic84/kilo-docker/compare/v1.19.0...v1.19.1) (2026-03-27)

### Bug Fixes

* quote workdir argument and remove redundant WORKDIR from Dockerfile ([ffd513c](https://github.com/mbabic84/kilo-docker/commit/ffd513c7a47140aeaaaf2dc5d2089ed21d396e12))

## [1.19.0](https://github.com/mbabic84/kilo-docker/compare/v1.18.0...v1.19.0) (2026-03-27)

### Features

* bump Kilo CLI to v7.1.8 ([3c64e73](https://github.com/mbabic84/kilo-docker/commit/3c64e73393c52e4e1d47e3f834b9a19171d5255d))

### Bug Fixes

* mount workspace to /mnt/<project-name> for correct docker compose project detection ([fbb5c9a](https://github.com/mbabic84/kilo-docker/commit/fbb5c9a95d1d0fb248f3d9dca017b0f95c0af2f5))

## [1.18.0](https://github.com/mbabic84/kilo-docker/compare/v1.17.0...v1.18.0) (2026-03-26)

### Features

* add --zellij flag for terminal multiplexer sessions ([a278056](https://github.com/mbabic84/kilo-docker/commit/a278056ee7cf05fd0fd8d89423abcea764bb6400))

## [1.17.0](https://github.com/mbabic84/kilo-docker/compare/v1.16.0...v1.17.0) (2026-03-26)

### Features

* bump Kilo CLI to v7.1.6 ([631da62](https://github.com/mbabic84/kilo-docker/commit/631da620287a521a30f4186a186bba2cdeb23645))

## [1.16.0](https://github.com/mbabic84/kilo-docker/compare/v1.15.0...v1.16.0) (2026-03-26)

### Features

* add --docker flag for Docker socket access ([c3d51c5](https://github.com/mbabic84/kilo-docker/commit/c3d51c54f832454b2d102e5a65bced4c84e63e96))

## [1.15.0](https://github.com/mbabic84/kilo-docker/compare/v1.14.3...v1.15.0) (2026-03-26)

### Features

* reduce first-time password setup from 3 prompts to 2 ([30f8bec](https://github.com/mbabic84/kilo-docker/commit/30f8bec7db8045c4c09b2dddac0a2e038dfaa73a))

## [1.14.3](https://github.com/mbabic84/kilo-docker/compare/v1.14.2...v1.14.3) (2026-03-26)

### Bug Fixes

* persist config and state across container recreation ([b887bb1](https://github.com/mbabic84/kilo-docker/commit/b887bb1d1fdda00fcb7bffc0b686092ea4071d5b))

## [1.14.2](https://github.com/mbabic84/kilo-docker/compare/v1.14.1...v1.14.2) (2026-03-26)

### Bug Fixes

* skip password confirmation for existing volumes ([dba49df](https://github.com/mbabic84/kilo-docker/commit/dba49dfa3a696fad1dd2c11032d979388887593a))

## [1.14.1](https://github.com/mbabic84/kilo-docker/compare/v1.14.0...v1.14.1) (2026-03-26)

### Bug Fixes

* support install command when running via pipe ([73826c4](https://github.com/mbabic84/kilo-docker/commit/73826c4fac482b91ca732da7cf888038f9dd077f))

## [1.14.0](https://github.com/mbabic84/kilo-docker/compare/v1.13.1...v1.14.0) (2026-03-25)

### Features

* add install and update commands for global script management ([676ca4b](https://github.com/mbabic84/kilo-docker/commit/676ca4bda13ecc46b9a72ca2df9dcc9b1926cffc))

## [1.13.1](https://github.com/mbabic84/kilo-docker/compare/v1.13.0...v1.13.1) (2026-03-25)

### Bug Fixes

* enable MCP servers when tokens are present ([1285e49](https://github.com/mbabic84/kilo-docker/commit/1285e49ec30ea5461c5f2bc396ee06238cb84c54))

## [1.13.0](https://github.com/mbabic84/kilo-docker/compare/v1.12.1...v1.13.0) (2026-03-25)

### Features

* add --password flag for volume encryption and non-discoverable volume names ([58c32d5](https://github.com/mbabic84/kilo-docker/commit/58c32d5b607e0e4ffc8f3796d4473d2b399a4785))

## [1.12.1](https://github.com/mbabic84/kilo-docker/compare/v1.12.0...v1.12.1) (2026-03-25)

### Bug Fixes

* pass --help/-h to Kilo CLI and fix TTY for args with TUI ([284c076](https://github.com/mbabic84/kilo-docker/commit/284c076432317c6933dbf43c81e433252b91381a))

## [1.12.0](https://github.com/mbabic84/kilo-docker/compare/v1.11.2...v1.12.0) (2026-03-25)

### Features

* add --playwright flag for Playwright MCP sidecar ([72a9070](https://github.com/mbabic84/kilo-docker/commit/72a9070b628d0b076b6e9a67f5fff1fcae244459))
* bump Kilo CLI to v7.1.4 ([23e6283](https://github.com/mbabic84/kilo-docker/commit/23e6283b8e0b5efeb2c1772ddc85a469d0d3ecae))

## [1.11.2](https://github.com/mbabic84/kilo-docker/compare/v1.11.1...v1.11.2) (2026-03-24)

### Bug Fixes

* correct playwright MCP config and remove unused docker-compose.yml ([609b88a](https://github.com/mbabic84/kilo-docker/commit/609b88a92f2b5db5e396649cd31174d61c804758))

## [1.11.1](https://github.com/mbabic84/kilo-docker/compare/v1.11.0...v1.11.1) (2026-03-24)

### Bug Fixes

* use build-push-action for full image to fix shell syntax error ([3f156f6](https://github.com/mbabic84/kilo-docker/commit/3f156f6128a3f10491c0f70793921479cfa23e68))

## [1.11.0](https://github.com/mbabic84/kilo-docker/compare/v1.10.0...v1.11.0) (2026-03-24)

### Features

* add full image variant with Chromium and Playwright ([bdf3956](https://github.com/mbabic84/kilo-docker/commit/bdf39566efce1f0adbd0240ca18217eb18d14417))

### Bug Fixes

* use GHCR image tag in Dockerfile.full to avoid re-tagging ([906c951](https://github.com/mbabic84/kilo-docker/commit/906c95109185ef28fddaf928be7ae1833961bd56))

## [1.10.0](https://github.com/mbabic84/kilo-docker/compare/v1.9.0...v1.10.0) (2026-03-24)

### Features

* bump Kilo CLI to v7.1.3 ([f37ecd8](https://github.com/mbabic84/kilo-docker/commit/f37ecd8193e85e4e51f2a6c41234f1032a12848c))

## [1.9.0](https://github.com/mbabic84/kilo-docker/compare/v1.8.0...v1.9.0) (2026-03-24)

### Features

* dynamically disable MCP servers when tokens are missing ([92d5fac](https://github.com/mbabic84/kilo-docker/commit/92d5fac1a5dc7956df1cbc92e0a09f4c081799b4))

## [1.8.0](https://github.com/mbabic84/kilo-docker/compare/v1.7.0...v1.8.0) (2026-03-24)

### Features

* allow kilo user to install packages via sudo ([283eadc](https://github.com/mbabic84/kilo-docker/commit/283eadcc81a92f04046efa5eb918e397e50e0dc1))

## [1.7.0](https://github.com/mbabic84/kilo-docker/compare/v1.6.0...v1.7.0) (2026-03-24)

### Features

* add automated Kilo CLI version bump workflow ([e112792](https://github.com/mbabic84/kilo-docker/commit/e1127929ab2a684224df61beb70514614b418b15))
* bump Kilo CLI to v7.1.2 ([e22b980](https://github.com/mbabic84/kilo-docker/commit/e22b980d3d20c8fc7eb6d8532330b20e3b6b9e74))

### Bug Fixes

* use PAT token and update create-pull-request to v8 in version check workflow ([d2c7a04](https://github.com/mbabic84/kilo-docker/commit/d2c7a049bba08a828150d4c02d2a256daf0e9c2b))

## [1.6.0](https://github.com/mbabic84/kilo-docker/compare/v1.5.0...v1.6.0) (2026-03-24)

### Features

* add --network flag with interactive picker and networks subcommand ([561f72f](https://github.com/mbabic84/kilo-docker/commit/561f72f6bfd9484a1ebffde769b7b6a7559bda4a))

### Bug Fixes

* split readonly declaration to avoid masking return values ([fe20a28](https://github.com/mbabic84/kilo-docker/commit/fe20a28a9fd82a69abeb2d3304220d4660ff84c7))

## [1.5.0](https://github.com/mbabic84/kilo-docker/compare/v1.4.10...v1.5.0) (2026-03-22)

### Features

* replace Node.js image with minimal Alpine binary distribution ([0137bf5](https://github.com/mbabic84/kilo-docker/commit/0137bf58f7602952f31bd7f4a6b85c26cc0ec255))

## [1.4.10](https://github.com/mbabic84/kilo-docker/compare/v1.4.9...v1.4.10) (2026-03-22)

### Bug Fixes

* move kilo binary to /usr/local/bin to resolve permission denied ([2d2b603](https://github.com/mbabic84/kilo-docker/commit/2d2b60315ca2a9fee0cc5d58d59a382092240b4f))

## [1.4.9](https://github.com/mbabic84/kilo-docker/compare/v1.4.8...v1.4.9) (2026-03-22)

### Bug Fixes

* use official installer instead of direct binary download ([97f42c2](https://github.com/mbabic84/kilo-docker/commit/97f42c26d6e988419596e7c7f305e02e7d9d8e94))

## [1.4.8](https://github.com/mbabic84/kilo-docker/compare/v1.4.7...v1.4.8) (2026-03-22)

### Bug Fixes

* add gcompat for musl terminal handling ([c880661](https://github.com/mbabic84/kilo-docker/commit/c8806611b89fed30582155acea3da6305396a38a))

## [1.4.7](https://github.com/mbabic84/kilo-docker/compare/v1.4.6...v1.4.7) (2026-03-22)

### Bug Fixes

* set LANG env and revert forced TERM/COLORTERM defaults ([1fb0c0d](https://github.com/mbabic84/kilo-docker/commit/1fb0c0d49e3c050f09a02d9b1480079cb6ff104e)), closes [#19](https://github.com/mbabic84/kilo-docker/issues/19)

## [1.4.6](https://github.com/mbabic84/kilo-docker/compare/v1.4.5...v1.4.6) (2026-03-22)

### Bug Fixes

* pass TERM/COLORTERM to container for proper TUI formatting ([5e9bed1](https://github.com/mbabic84/kilo-docker/commit/5e9bed132dbba722ed6c891ca6d538f620099b5a))

## [1.4.5](https://github.com/mbabic84/kilo-docker/compare/v1.4.4...v1.4.5) (2026-03-22)

### Bug Fixes

* add missing CLI tool dependencies for Kilo agent ([ab2ad5b](https://github.com/mbabic84/kilo-docker/commit/ab2ad5be7a71ca9fd53b8fb5cc554c505c19585c))

## [1.4.4](https://github.com/mbabic84/kilo-docker/compare/v1.4.3...v1.4.4) (2026-03-22)

### Bug Fixes

* add Node.js setup and remove duplicate latest tag in release workflow ([c7295cc](https://github.com/mbabic84/kilo-docker/commit/c7295cc2f6d0fe6ae413503b321db0fe7ef9aaac))

## [1.4.3](https://github.com/mbabic84/kilo-docker/compare/v1.4.2...v1.4.3) (2026-03-22)

### Bug Fixes

* install project dependencies before semantic-release action ([8c0ccc0](https://github.com/mbabic84/kilo-docker/commit/8c0ccc0f60229e7196662004761daa8790f3f583))
* use semantic-release action with proper step outputs for Docker build gating ([d5c16c7](https://github.com/mbabic84/kilo-docker/commit/d5c16c7bce2d24d1a8d74ecac31856286d33a574))

## [1.4.2](https://github.com/mbabic84/kilo-docker/compare/v1.4.1...v1.4.2) (2026-03-21)

### Bug Fixes

* build Docker image only when semantic-release publishes a release ([6c61a66](https://github.com/mbabic84/kilo-docker/commit/6c61a663dc5315b9141358e8c3ce3ebc71814a7e))

## [1.4.1](https://github.com/mbabic84/kilo-docker/compare/v1.4.0...v1.4.1) (2026-03-21)

### Bug Fixes

* address Copilot review feedback ([8b5e8f8](https://github.com/mbabic84/kilo-docker/commit/8b5e8f87c003fadbf751c49110b1f1fb1db814cf))

## [1.4.0](https://github.com/mbabic84/kilo-docker/compare/v1.3.0...v1.4.0) (2026-03-21)

### Features

* add --once flag and cleanup command ([9a751cd](https://github.com/mbabic84/kilo-docker/commit/9a751cd1cb1681b105155a6999b51ce5080e1352))

## [1.3.0](https://github.com/mbabic84/kilo-docker/compare/v1.2.0...v1.3.0) (2026-03-21)

### Features

* add kilo-docker script with token persistence ([276475d](https://github.com/mbabic84/kilo-docker/commit/276475d39f94875bafa72bff0049bf63b1beba23))

## [1.2.0](https://github.com/mbabic84/kilo-docker/compare/v1.1.0...v1.2.0) (2026-03-21)

### Features

* persist database across container restarts via volume ([efc19fb](https://github.com/mbabic84/kilo-docker/commit/efc19fb758206b1a4adb44353742c593b81c108f))

## [1.1.0](https://github.com/mbabic84/kilo-docker/compare/v1.0.2...v1.1.0) (2026-03-21)

### Features

* add default MCP servers (context7, ainstruct) to Docker image ([eacc61a](https://github.com/mbabic84/kilo-docker/commit/eacc61a2b58cd2f8cfc3ed4243d69e1b5e70a9e0))

## [1.0.2](https://github.com/mbabic84/kilo-docker/compare/v1.0.1...v1.0.2) (2026-03-21)

### Bug Fixes

* resolve docker workflow annotations ([7586f08](https://github.com/mbabic84/kilo-docker/commit/7586f08a7ef223d30c7e56fe80fca7df160f76f6))

## [1.0.1](https://github.com/mbabic84/kilo-docker/compare/v1.0.0...v1.0.1) (2026-03-21)

### Bug Fixes

* support arbitrary UID and remove default --help command [#patch](https://github.com/mbabic84/kilo-docker/issues/patch) ([67b4030](https://github.com/mbabic84/kilo-docker/commit/67b4030f58749506485cb81f49d2baa0e2a44df6))

## 1.0.0 (2026-03-21)

### Features

* add kilo-docker with semantic-release and GitHub Actions workflows ([92402b8](https://github.com/mbabic84/kilo-docker/commit/92402b8e5401147fdfa5998967f489fd853b502c))

### Bug Fixes

* add package-lock.json and missing changelog dependency for release workflow ([faa82c1](https://github.com/mbabic84/kilo-docker/commit/faa82c16024bd269fd147bc842824e878acbd7e2))
* replace semantic-release action with npx and add missing conventionalcommits dep [#patch](https://github.com/mbabic84/kilo-docker/issues/patch) ([f4bbe96](https://github.com/mbabic84/kilo-docker/commit/f4bbe96f97ea517fb837060190120f65f2b2b4a6))
* use existing node user instead of creating kilo user ([e54d01b](https://github.com/mbabic84/kilo-docker/commit/e54d01bba81670a7933f6d353661b38be5c3cb54))
