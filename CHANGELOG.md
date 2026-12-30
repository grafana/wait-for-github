# Changelog

## [1.7.5](https://github.com/grafana/wait-for-github/compare/v1.7.4...v1.7.5) (2026-12-30)


### 🐛 Bug Fixes

* **deps:** bump Go build image to 1.27.5 ([#702](https://github.com/grafana/wait-for-github/issues/702)) ([b55a6f7](https://github.com/grafana/wait-for-github/commit/b55a6f756ca8f8a90ee8435af775ea5da5816ade))
* **deps:** update module github.com/urfave/cli/v3 to v3.15.0 ([#697](https://github.com/grafana/wait-for-github/issues/697)) ([97f137e](https://github.com/grafana/wait-for-github/commit/97f137eae824535fb0edebf463792305e1d1dfdf))
* **deps:** update module github.com/urfave/cli/v3 to v3.16.0 ([#698](https://github.com/grafana/wait-for-github/issues/698)) ([fc0ef06](https://github.com/grafana/wait-for-github/commit/fc0ef0681a06a8020a85bae2f357fbbc98279be3))
* **deps:** update module golang.org/x/term to v0.49.0 ([#694](https://github.com/grafana/wait-for-github/issues/694)) ([71b5cbc](https://github.com/grafana/wait-for-github/commit/71b5cbc95649232ff34fc90304c2fb7b1e42d983))
* **security/unknown/:** update go toolchain directive to v1.27.5 [security] ([#691](https://github.com/grafana/wait-for-github/issues/691)) ([be1926f](https://github.com/grafana/wait-for-github/commit/be1926f15b21b09afadc92dc8085366b0b866d59))


### 🔧 Miscellaneous Chores

* **deps:** update github/codeql-action action to v4.39.7 ([#688](https://github.com/grafana/wait-for-github/issues/688)) ([1a49cf7](https://github.com/grafana/wait-for-github/commit/1a49cf7c6cc34779ceeacbea8309c1a8abadec46))
* **deps:** update googleapis/release-please-action action to v5.0.4 ([#692](https://github.com/grafana/wait-for-github/issues/692)) ([031f6f9](https://github.com/grafana/wait-for-github/commit/031f6f900d677092ef2985cac54e890b2901e12c))

## [1.7.4](https://github.com/grafana/wait-for-github/compare/v1.7.3...v1.7.4) (2026-12-02)


### 🐛 Bug Fixes

* **ci:** infer check run type from workflow run instead of app ([#671](https://github.com/grafana/wait-for-github/issues/671)) ([c3088e7](https://github.com/grafana/wait-for-github/commit/c3088e74ab9bd606d83d7dbca2a0816f14ee336e)), closes [#668](https://github.com/grafana/wait-for-github/issues/668)
* **deps:** update module golang.org/x/oauth2 to v0.38.0 ([#678](https://github.com/grafana/wait-for-github/issues/678)) ([62c661d](https://github.com/grafana/wait-for-github/commit/62c661dd5ae91700fee411cf51f6d2e2f736c40d))
* **deps:** update module golang.org/x/term to v0.48.0 ([#682](https://github.com/grafana/wait-for-github/issues/682)) ([882bb5c](https://github.com/grafana/wait-for-github/commit/882bb5ca3eef90fbcd75ca95e816ad876cbe370e))
* **deps:** update module golang.org/x/text to v0.44.0 ([#683](https://github.com/grafana/wait-for-github/issues/683)) ([4ec0d47](https://github.com/grafana/wait-for-github/commit/4ec0d477c50e7a5453bd1e7797e125de3b5bc99b))
* keep waiting when PR CI status is unavailable ([#689](https://github.com/grafana/wait-for-github/issues/689)) ([350ee3d](https://github.com/grafana/wait-for-github/commit/350ee3d30c7da8759b5e1a56ab1d6e0a4c5de298))
* **security/unknown/:** update go toolchain directive to v1.27.4 [security] ([#679](https://github.com/grafana/wait-for-github/issues/679)) ([0a9a5eb](https://github.com/grafana/wait-for-github/commit/0a9a5eb5290cb6a7c2a37a95b03ae83bfa5cfaa6))


### 🔧 Miscellaneous Chores

* **deps:** update actions/setup-go action to v7.1.0 ([#685](https://github.com/grafana/wait-for-github/issues/685)) ([2a513cf](https://github.com/grafana/wait-for-github/commit/2a513cfa0208cae809756f7df8d8f6c9064d402b))
* **deps:** update ca trust base images [security] ([#665](https://github.com/grafana/wait-for-github/issues/665)) ([eb873eb](https://github.com/grafana/wait-for-github/commit/eb873ebb35e8c1c46d908e269c8623721b4b1ba9))
* **deps:** update ca trust base images [security] ([#681](https://github.com/grafana/wait-for-github/issues/681)) ([c933acd](https://github.com/grafana/wait-for-github/commit/c933acdadc85397b9134314b2eabf6e337670754))
* **deps:** update gcr.io/distroless/static-debian13 docker digest to 4488103 [security] ([#672](https://github.com/grafana/wait-for-github/issues/672)) ([dceaa4c](https://github.com/grafana/wait-for-github/commit/dceaa4c9012f2c8df73495c88640f2f4d286ac89))
* **deps:** update gcr.io/distroless/static-debian13 docker digest to 4c2cd1d [security] ([#686](https://github.com/grafana/wait-for-github/issues/686)) ([8851b90](https://github.com/grafana/wait-for-github/commit/8851b90d1ce3eeb8fd2ed63cac747945b8f8612c))
* **deps:** update github/codeql-action action to v4.39.1 ([#666](https://github.com/grafana/wait-for-github/issues/666)) ([d3d156a](https://github.com/grafana/wait-for-github/commit/d3d156a5948e6ce39bba526efaf1bfc3762e38de))
* **deps:** update github/codeql-action action to v4.39.3 ([#677](https://github.com/grafana/wait-for-github/issues/677)) ([9add469](https://github.com/grafana/wait-for-github/commit/9add469b9cf7097b46771582b7f18bac546da062))
* **deps:** update github/codeql-action action to v4.39.4 ([#687](https://github.com/grafana/wait-for-github/issues/687)) ([921b16c](https://github.com/grafana/wait-for-github/commit/921b16c77231fa3848021a0f89eb66270fd41c5c))
* **deps:** update golang docker tag to v1.27.4 [security] ([#680](https://github.com/grafana/wait-for-github/issues/680)) ([024114c](https://github.com/grafana/wait-for-github/commit/024114cf5d5fb6071765db8eeef75c17fc34c6f8))
* **deps:** update golang:1.27.3-alpine3.23 docker digest to 5d51133 [security] ([#676](https://github.com/grafana/wait-for-github/issues/676)) ([a59a406](https://github.com/grafana/wait-for-github/commit/a59a406ec25267b1755f2f5cb9f561adf2c3fa53))
* **deps:** update module github.com/goccy/go-json to v0.12.0 ([#673](https://github.com/grafana/wait-for-github/issues/673)) ([64051ba](https://github.com/grafana/wait-for-github/commit/64051bae2379e5d312efff536906c0d137795ff2))

## [1.7.3](https://github.com/grafana/wait-for-github/compare/v1.7.2...v1.7.3) (2026-10-23)


### 🔧 Miscellaneous Chores

* **deps:** update ca trust base images [security] ([#663](https://github.com/grafana/wait-for-github/issues/663)) ([1748ff8](https://github.com/grafana/wait-for-github/commit/1748ff89b886fe501b28b36667e480dec6e7a2f8))

## [1.7.2](https://github.com/grafana/wait-for-github/compare/v1.7.1...v1.7.2) (2026-10-21)


### 🐛 Bug Fixes

* **deps:** explicitly update ca-certificates in build stage ([#661](https://github.com/grafana/wait-for-github/issues/661)) ([03e6291](https://github.com/grafana/wait-for-github/commit/03e62910f3a61d7a2115effc419a656fe3a71c68))

## [1.7.1](https://github.com/grafana/wait-for-github/compare/v1.7.0...v1.7.1) (2026-10-21)


### 🐛 Bug Fixes

* **deps:** update module github.com/google/go-github/v89 to v93 ([#657](https://github.com/grafana/wait-for-github/issues/657)) ([2a8e463](https://github.com/grafana/wait-for-github/commit/2a8e463d07f19506f85fdbb40d417020f679a2d9))
* **deps:** update module github.com/lmittmann/tint to v1.2.1 ([#588](https://github.com/grafana/wait-for-github/issues/588)) ([22a34ed](https://github.com/grafana/wait-for-github/commit/22a34edd01136cfb5a590542e507d5a015f27131))
* **deps:** update module github.com/olekukonko/tablewriter to v1.1.5 ([#637](https://github.com/grafana/wait-for-github/issues/637)) ([fd70bc7](https://github.com/grafana/wait-for-github/commit/fd70bc72f75e9ee03ffe9a7ecffbdbcab0168a0c))
* **deps:** update module github.com/urfave/cli/v3 to v3.14.0 ([#643](https://github.com/grafana/wait-for-github/issues/643)) ([b67ba1e](https://github.com/grafana/wait-for-github/commit/b67ba1ef79307ddb9b042ad6aa2e845695a77e36))
* **deps:** update module golang.org/x/term to v0.47.0 ([#652](https://github.com/grafana/wait-for-github/issues/652)) ([55d20ce](https://github.com/grafana/wait-for-github/commit/55d20ce8f60238c6a536f9a54c0f7468dbc958e1))
* **deps:** update module golang.org/x/text to v0.43.0 ([#653](https://github.com/grafana/wait-for-github/issues/653)) ([0b91ed4](https://github.com/grafana/wait-for-github/commit/0b91ed45fe8e11a8a43bcc2100126df4bfd3cedb))
* **pr:** wait until auto-merge is allowed ([#630](https://github.com/grafana/wait-for-github/issues/630)) ([adc49b7](https://github.com/grafana/wait-for-github/commit/adc49b7868f5a0b6150512d438e4844e530562c9))
* **security/unknown/:** update go toolchain directive to v1.27.2 [security] ([#645](https://github.com/grafana/wait-for-github/issues/645)) ([6c6c3a9](https://github.com/grafana/wait-for-github/commit/6c6c3a9bc56def8b42e37cce28ab5aeda5e74e23))
* **security/unknown/:** update go toolchain directive to v1.27.3 [security] ([#658](https://github.com/grafana/wait-for-github/issues/658)) ([5495cb2](https://github.com/grafana/wait-for-github/commit/5495cb2d94081445cb7abc216e7f9d80995a4a94))


### 🔧 Miscellaneous Chores

* **deps:** update github/codeql-action action to v4.39.0 ([#650](https://github.com/grafana/wait-for-github/issues/650)) ([058be94](https://github.com/grafana/wait-for-github/commit/058be94a908b1387c24784900a1f72bcb17a27c5))
* **deps:** update go toolchain directive to v1.27.1 ([#609](https://github.com/grafana/wait-for-github/issues/609)) ([04c6a8f](https://github.com/grafana/wait-for-github/commit/04c6a8f907f0623ff8ce5521189bbc564cb8dcdc))
* **deps:** update golang docker tag to v1.27.2 ([#651](https://github.com/grafana/wait-for-github/issues/651)) ([c3b8e10](https://github.com/grafana/wait-for-github/commit/c3b8e1080377f34404ebef22a3dbbec109b941bc))
* **deps:** update golang:1.27.1-alpine3.23 docker digest to 0908ac9 ([#640](https://github.com/grafana/wait-for-github/issues/640)) ([59a965e](https://github.com/grafana/wait-for-github/commit/59a965efe39ab05fc7634da2ea1b22dcc4f75f8c))
* **deps:** update golang.org/x/exp digest to f0251eb ([#621](https://github.com/grafana/wait-for-github/issues/621)) ([adf1808](https://github.com/grafana/wait-for-github/commit/adf18089d1a29838d0af163857aea2285da0a0ad))
* **deps:** update grafana/shared-workflows digest to cdfa828 ([#636](https://github.com/grafana/wait-for-github/issues/636)) ([37c211f](https://github.com/grafana/wait-for-github/commit/37c211fb3287c6fd3787489a2246cab670b5f1d7))
* **deps:** update module github.com/goccy/go-json to v0.11.2 ([#641](https://github.com/grafana/wait-for-github/issues/641)) ([f5e8e12](https://github.com/grafana/wait-for-github/commit/f5e8e12448f597fb63a5c6cd4bad79cd6cbfe800))
* **deps:** update module github.com/mattn/go-colorable to v0.1.16 ([#646](https://github.com/grafana/wait-for-github/issues/646)) ([1734528](https://github.com/grafana/wait-for-github/commit/1734528e072e9c8fc48ca4659b06665c1711dbeb))
* **deps:** update module github.com/mattn/go-runewidth to v0.0.31 ([#649](https://github.com/grafana/wait-for-github/issues/649)) ([3e4b15c](https://github.com/grafana/wait-for-github/commit/3e4b15c57a059ce185be84b2660f450af14b72f0))
* **deps:** update module github.com/olekukonko/ll to v0.1.9 ([#647](https://github.com/grafana/wait-for-github/issues/647)) ([6c35d28](https://github.com/grafana/wait-for-github/commit/6c35d28350047dd76f1db3902fcbafd4f6903735))
* update Dockerfile to golang:1.27.3 ([#659](https://github.com/grafana/wait-for-github/issues/659)) ([f855461](https://github.com/grafana/wait-for-github/commit/f85546154ad0ac7b263a6d449afca7e22162141e))
* update to distroless:debian13 ([#660](https://github.com/grafana/wait-for-github/issues/660)) ([f11d324](https://github.com/grafana/wait-for-github/commit/f11d32456c354e5738964a671080fd75cc223436))

## [1.7.0](https://github.com/grafana/wait-for-github/compare/v1.6.3...v1.7.0) (2026-10-01)


### 🎉 Features

* add --ignore-failed-ci ([#441](https://github.com/grafana/wait-for-github/issues/441)) ([8554fa5](https://github.com/grafana/wait-for-github/commit/8554fa5bbdbdad0a4ea4f90041f3cf41c507c67f))
* **pr:** add --exit-on-conflict to stop waiting on unmergeable PRs ([#620](https://github.com/grafana/wait-for-github/issues/620)) ([c22345f](https://github.com/grafana/wait-for-github/commit/c22345ff75d8e558a1281138ee312b865cbf9061))


### 🐛 Bug Fixes

* **ci:** publish image via GAR Docker Hub mirror ([#642](https://github.com/grafana/wait-for-github/issues/642)) ([02f5486](https://github.com/grafana/wait-for-github/commit/02f5486cab9fd9ba85acfcf8e08e506c5a541760))
* **deps:** update module github.com/bradleyfalzon/ghinstallation/v2 to v2.19.0 ([#549](https://github.com/grafana/wait-for-github/issues/549)) ([e4f4a82](https://github.com/grafana/wait-for-github/commit/e4f4a8251206ebe9e1e1789963e28f62bea0dca7))
* **deps:** update module github.com/google/go-github/v86 to v88 ([#538](https://github.com/grafana/wait-for-github/issues/538)) ([d3f0e41](https://github.com/grafana/wait-for-github/commit/d3f0e41cdfcf7e70bff8f9282a5dacf09f3b28a9))
* **deps:** update module github.com/google/go-github/v88 to v89 ([#580](https://github.com/grafana/wait-for-github/issues/580)) ([7030884](https://github.com/grafana/wait-for-github/commit/7030884030c415bf1c7f45c8a4ee33cc456637b4))
* **deps:** update module github.com/stretchr/testify to v1.12.0 ([#611](https://github.com/grafana/wait-for-github/issues/611)) ([771ffaf](https://github.com/grafana/wait-for-github/commit/771ffafed8511c5f5902c38bcf2dcdb11c173444))
* **deps:** update module github.com/stretchr/testify to v1.12.1 ([#614](https://github.com/grafana/wait-for-github/issues/614)) ([1d13ace](https://github.com/grafana/wait-for-github/commit/1d13ace942356792bd67b693e4de7306ff8645ad))
* **deps:** update module github.com/urfave/cli/v3 to v3.10.0 ([#550](https://github.com/grafana/wait-for-github/issues/550)) ([dcb2c1a](https://github.com/grafana/wait-for-github/commit/dcb2c1a2c60d41d0b162a9bfd194a7aa1a023797))
* **deps:** update module github.com/urfave/cli/v3 to v3.10.1 ([#564](https://github.com/grafana/wait-for-github/issues/564)) ([d6b731f](https://github.com/grafana/wait-for-github/commit/d6b731f541b81833b5e8d5599a956acb2438a52f))
* **deps:** update module github.com/urfave/cli/v3 to v3.11.0 ([#613](https://github.com/grafana/wait-for-github/issues/613)) ([9269712](https://github.com/grafana/wait-for-github/commit/9269712ac900901863bd1509b1beaf960a885ef5))
* **deps:** update module github.com/urfave/cli/v3 to v3.13.0 ([#634](https://github.com/grafana/wait-for-github/issues/634)) ([5397038](https://github.com/grafana/wait-for-github/commit/53970385c9d68a79c8416a368b9191f03282ec86))
* **deps:** update module github.com/urfave/cli/v3 to v3.9.0 ([#526](https://github.com/grafana/wait-for-github/issues/526)) ([4e0dc98](https://github.com/grafana/wait-for-github/commit/4e0dc98133e5ba7d2782ccf0d197357cecc7c7b3))
* **deps:** update module github.com/urfave/cli/v3 to v3.9.1 ([#547](https://github.com/grafana/wait-for-github/issues/547)) ([fd284d7](https://github.com/grafana/wait-for-github/commit/fd284d7ee6e3524d4f7d6535e87abbaa9facccef))
* **deps:** update module golang.org/x/oauth2 to v0.37.0 ([#631](https://github.com/grafana/wait-for-github/issues/631)) ([8dca655](https://github.com/grafana/wait-for-github/commit/8dca6555ee6c4a6e4577a021d6daaa1c762af8db))
* **deps:** update module golang.org/x/term to v0.44.0 ([#545](https://github.com/grafana/wait-for-github/issues/545)) ([13e1c36](https://github.com/grafana/wait-for-github/commit/13e1c36a78595bfa7314e44225d1c37c115bd87e))
* **deps:** update module golang.org/x/term to v0.45.0 ([#583](https://github.com/grafana/wait-for-github/issues/583)) ([0a0c0b1](https://github.com/grafana/wait-for-github/commit/0a0c0b1bea763f8264a5f6fa008b587c6b4c6d8f))
* **deps:** update module golang.org/x/term to v0.46.0 ([#632](https://github.com/grafana/wait-for-github/issues/632)) ([56f778f](https://github.com/grafana/wait-for-github/commit/56f778f4ce59a679eabc334426d4463ab0681381))
* **deps:** update module golang.org/x/text to v0.38.0 ([#546](https://github.com/grafana/wait-for-github/issues/546)) ([ec5f5c1](https://github.com/grafana/wait-for-github/commit/ec5f5c17a3ea0183247670a87653a6a3effaf30e))
* **deps:** update module golang.org/x/text to v0.39.0 ([#573](https://github.com/grafana/wait-for-github/issues/573)) ([19661f7](https://github.com/grafana/wait-for-github/commit/19661f7573ca3143d1f7d69c646e5d1e32d908bb))
* **deps:** update module golang.org/x/text to v0.40.0 ([#584](https://github.com/grafana/wait-for-github/issues/584)) ([e3e0a7e](https://github.com/grafana/wait-for-github/commit/e3e0a7e14de0c3ee50508f5b8386f675cae3648d))
* **deps:** update module golang.org/x/text to v0.41.0 ([#610](https://github.com/grafana/wait-for-github/issues/610)) ([0459447](https://github.com/grafana/wait-for-github/commit/04594478282e421d284bd27846a7a876219670c9))
* **deps:** update module golang.org/x/text to v0.42.0 ([#633](https://github.com/grafana/wait-for-github/issues/633)) ([bff90cd](https://github.com/grafana/wait-for-github/commit/bff90cd5c068cbfcccec6b511c0dd8ac736dc8cf))
* **security/unknown/:** update go toolchain directive to v1.26.4 [security] ([#541](https://github.com/grafana/wait-for-github/issues/541)) ([41248e9](https://github.com/grafana/wait-for-github/commit/41248e96f374f9084c3a4929eef2c991fdd0294a))
* **security/unknown/:** update go toolchain directive to v1.26.5 [security] ([#576](https://github.com/grafana/wait-for-github/issues/576)) ([56624c3](https://github.com/grafana/wait-for-github/commit/56624c3cfe72ae117e80e57d23a91b1899f7d2ef))
* **security/unknown/:** update go toolchain directive to v1.26.6 [security] ([#608](https://github.com/grafana/wait-for-github/issues/608)) ([2d074e7](https://github.com/grafana/wait-for-github/commit/2d074e7a03ede7905f9d01745e04847d6f7c3e37))
* **security/unknown:** update module golang.org/x/crypto to v0.52.0 [security] ([#530](https://github.com/grafana/wait-for-github/issues/530)) ([c39a076](https://github.com/grafana/wait-for-github/commit/c39a076d186ae0567ad8f3cfdde1fb5fad038041))


### 🔧 Miscellaneous Chores

* **deps:** update actions/checkout action to v6.0.3 ([#543](https://github.com/grafana/wait-for-github/issues/543)) ([56b9c10](https://github.com/grafana/wait-for-github/commit/56b9c10a252a787df18d380e98f2d5630fc9fd3c))
* **deps:** update actions/checkout action to v7 ([#551](https://github.com/grafana/wait-for-github/issues/551)) ([297d1e8](https://github.com/grafana/wait-for-github/commit/297d1e8c57e89a7b98972dde1f0b57822496dbc2))
* **deps:** update actions/checkout action to v7.0.1 ([#595](https://github.com/grafana/wait-for-github/issues/595)) ([4fd251e](https://github.com/grafana/wait-for-github/commit/4fd251eb13804c8693c498839c2f03a4aea343fd))
* **deps:** update actions/setup-go action to v6.5.0 ([#563](https://github.com/grafana/wait-for-github/issues/563)) ([0daac48](https://github.com/grafana/wait-for-github/commit/0daac489aa0957e1fd64b1ee1d1cb582792034db))
* **deps:** update actions/setup-go action to v7 ([#590](https://github.com/grafana/wait-for-github/issues/590)) ([39b0a86](https://github.com/grafana/wait-for-github/commit/39b0a86ec85615db5c4bf5ca6ec45ca719d1bca6))
* **deps:** update dependency golangci/golangci-lint to v2.13.1 ([#617](https://github.com/grafana/wait-for-github/issues/617)) ([5eec83f](https://github.com/grafana/wait-for-github/commit/5eec83f1ac6f52ba07c858ea92fc483584357bc8))
* **deps:** update gcr.io/distroless/static-debian12 docker digest to 22fd79f ([#577](https://github.com/grafana/wait-for-github/issues/577)) ([d830405](https://github.com/grafana/wait-for-github/commit/d8304051c3af09e1521d3549b5dfb2887da40edd))
* **deps:** update gcr.io/distroless/static-debian12 docker digest to 61b7cce ([#587](https://github.com/grafana/wait-for-github/issues/587)) ([1e6c8c0](https://github.com/grafana/wait-for-github/commit/1e6c8c041b7c2e82b370cd405ae8ed525a8ca56f))
* **deps:** update gcr.io/distroless/static-debian12 docker digest to 6447365 ([#607](https://github.com/grafana/wait-for-github/issues/607)) ([f40216b](https://github.com/grafana/wait-for-github/commit/f40216b50360d7db38ce19df7ddb042ea0442621))
* **deps:** update gcr.io/distroless/static-debian12 docker digest to 9c346e4 ([#532](https://github.com/grafana/wait-for-github/issues/532)) ([dcc9acf](https://github.com/grafana/wait-for-github/commit/dcc9acff4b21806ae2fb56efe9f4fa018844d903))
* **deps:** update gcr.io/distroless/static-debian12 docker digest to a9fcaed ([#593](https://github.com/grafana/wait-for-github/issues/593)) ([8e73571](https://github.com/grafana/wait-for-github/commit/8e73571c1ce54cf618dce11201e383fb1326f1c4))
* **deps:** update github/codeql-action action to v4.36.0 ([#535](https://github.com/grafana/wait-for-github/issues/535)) ([b215fa7](https://github.com/grafana/wait-for-github/commit/b215fa7feec630680d0229bbf2c746219c919895))
* **deps:** update github/codeql-action action to v4.36.2 ([#542](https://github.com/grafana/wait-for-github/issues/542)) ([1977da3](https://github.com/grafana/wait-for-github/commit/1977da35307c26e97988670720d997b2c3da47d1))
* **deps:** update github/codeql-action action to v4.36.3 ([#572](https://github.com/grafana/wait-for-github/issues/572)) ([e32b191](https://github.com/grafana/wait-for-github/commit/e32b191f2c7c0ec1ac87b7bef5fc3d97c48a08a9))
* **deps:** update github/codeql-action action to v4.37.0 ([#582](https://github.com/grafana/wait-for-github/issues/582)) ([c81985e](https://github.com/grafana/wait-for-github/commit/c81985e33b4e3f74a63a496dd41d9f5aa22b50ba))
* **deps:** update github/codeql-action action to v4.37.1 ([#592](https://github.com/grafana/wait-for-github/issues/592)) ([1d5951c](https://github.com/grafana/wait-for-github/commit/1d5951cc045d277d53d066cd5c74be664cfb2977))
* **deps:** update github/codeql-action action to v4.37.3 ([#597](https://github.com/grafana/wait-for-github/issues/597)) ([4edda31](https://github.com/grafana/wait-for-github/commit/4edda315c0925195b63febd284e97fd4db504354))
* **deps:** update github/codeql-action action to v4.37.4 ([#601](https://github.com/grafana/wait-for-github/issues/601)) ([d7c62be](https://github.com/grafana/wait-for-github/commit/d7c62beadd598a19e8cf642f5c4b060866add8c5))
* **deps:** update github/codeql-action action to v4.37.7 ([#603](https://github.com/grafana/wait-for-github/issues/603)) ([0e3e297](https://github.com/grafana/wait-for-github/commit/0e3e2978d0a23fbaa07e7fd257b8087461b6a537))
* **deps:** update github/codeql-action action to v4.37.8 ([#619](https://github.com/grafana/wait-for-github/issues/619)) ([ed44ca9](https://github.com/grafana/wait-for-github/commit/ed44ca969014c4332e8c9704360dd0fdef2be38c))
* **deps:** update github/codeql-action action to v4.38.0 ([#623](https://github.com/grafana/wait-for-github/issues/623)) ([3c1b857](https://github.com/grafana/wait-for-github/commit/3c1b85747cb2a71e7accaecac2fee7b1898036b7))
* **deps:** update github/codeql-action action to v4.38.2 ([#639](https://github.com/grafana/wait-for-github/issues/639)) ([d7b26d3](https://github.com/grafana/wait-for-github/commit/d7b26d3797603b8e492f865b4e5280a872944d9f))
* **deps:** update golang docker tag to v1.26.4 ([#544](https://github.com/grafana/wait-for-github/issues/544)) ([9aaa480](https://github.com/grafana/wait-for-github/commit/9aaa48053dd2cdf0d8df3b78444cf699ea408ffd))
* **deps:** update golang docker tag to v1.26.5 ([#586](https://github.com/grafana/wait-for-github/issues/586)) ([45f93df](https://github.com/grafana/wait-for-github/commit/45f93df00e1e5cfa36969d640358321a1d83155a))
* **deps:** update golang docker tag to v1.26.6 ([#612](https://github.com/grafana/wait-for-github/issues/612)) ([cc2a691](https://github.com/grafana/wait-for-github/commit/cc2a69123034bec218e720d9ea608a0bf0e9033a))
* **deps:** update golang docker tag to v1.27.0 ([#618](https://github.com/grafana/wait-for-github/issues/618)) ([5585b75](https://github.com/grafana/wait-for-github/commit/5585b75106b380d2a97010b8f4e8cd624cf0fbf0))
* **deps:** update golang docker tag to v1.27.1 ([#626](https://github.com/grafana/wait-for-github/issues/626)) ([f729853](https://github.com/grafana/wait-for-github/commit/f7298536a431e08fe07719732e9fdf4eb8662244))
* **deps:** update golang:1.26.4-alpine3.23 docker digest to 18b460d ([#552](https://github.com/grafana/wait-for-github/issues/552)) ([a02e878](https://github.com/grafana/wait-for-github/commit/a02e8789697afb52ef82f99ab85d6deee463c960))
* **deps:** update golang:1.27.1-alpine3.23 docker digest to 96a6b03 ([#638](https://github.com/grafana/wait-for-github/issues/638)) ([d520c4b](https://github.com/grafana/wait-for-github/commit/d520c4bc7a9219af5ccd77c2d1d23ac629b5f7ae))
* **deps:** update golang.org/x/exp digest to 764159d ([#594](https://github.com/grafana/wait-for-github/issues/594)) ([a3b2228](https://github.com/grafana/wait-for-github/commit/a3b22282f75c4b8f193a1433d5929ffd4a88bd6b))
* **deps:** update golang.org/x/exp digest to 9ea1abe ([#585](https://github.com/grafana/wait-for-github/issues/585)) ([fe553e7](https://github.com/grafana/wait-for-github/commit/fe553e76abb4d23187379d71381d79ff5b37c3be))
* **deps:** update golang.org/x/exp digest to c1d0aac ([#600](https://github.com/grafana/wait-for-github/issues/600)) ([9fe74f8](https://github.com/grafana/wait-for-github/commit/9fe74f8ea93bd8eab425dd56a930c8aa2f7c5d21))
* **deps:** update golang.org/x/exp digest to c48552f ([#553](https://github.com/grafana/wait-for-github/issues/553)) ([10406e5](https://github.com/grafana/wait-for-github/commit/10406e573398f49585abe4ff686431829e941c93))
* **deps:** update golang.org/x/exp digest to ca53665 ([#616](https://github.com/grafana/wait-for-github/issues/616)) ([fbbe505](https://github.com/grafana/wait-for-github/commit/fbbe505d4625dc0267dc2361211252d02f880fc0))
* **deps:** update golangci/golangci-lint-action action to v9.2.1 ([#534](https://github.com/grafana/wait-for-github/issues/534)) ([bcdb8ed](https://github.com/grafana/wait-for-github/commit/bcdb8edcff8c781436b279ee46851b322cdaf848))
* **deps:** update golangci/golangci-lint-action action to v9.3.0 ([#567](https://github.com/grafana/wait-for-github/issues/567)) ([1941f1b](https://github.com/grafana/wait-for-github/commit/1941f1bec53226f605c2caee2e8406d6f4ade07a))
* **deps:** update grafana/shared-workflows/ action to ([#533](https://github.com/grafana/wait-for-github/issues/533)) ([db60eef](https://github.com/grafana/wait-for-github/commit/db60eefd8879f7c4ef73aa9d67d7fb199e62062a))
* **deps:** update grafana/shared-workflows/ action to ([#562](https://github.com/grafana/wait-for-github/issues/562)) ([60393a8](https://github.com/grafana/wait-for-github/commit/60393a852660fa1cfb400f7110bed814f58b1074))
* **deps:** update grafana/shared-workflows/ action to ([#566](https://github.com/grafana/wait-for-github/issues/566)) ([ce0e4a7](https://github.com/grafana/wait-for-github/commit/ce0e4a76090746dde0138de837b2cd472bf64839))
* **deps:** update grafana/shared-workflows/lint-pr-title action to v1.2.3 ([#548](https://github.com/grafana/wait-for-github/issues/548)) ([176d9f8](https://github.com/grafana/wait-for-github/commit/176d9f8a8afc9eaa950e8166a9de3db209696588))
* **deps:** update grafana/shared-workflows/lint-pr-title action to v1.2.4 ([#596](https://github.com/grafana/wait-for-github/issues/596)) ([85a9bc8](https://github.com/grafana/wait-for-github/commit/85a9bc8aa8a2e660c9f112f2bb54d92f127ea652))
* **deps:** update module github.com/clipperhouse/displaywidth to v0.11.0 ([#559](https://github.com/grafana/wait-for-github/issues/559)) ([08a514e](https://github.com/grafana/wait-for-github/commit/08a514eac8226e6d312fa602e5f2c13c680dd113))
* **deps:** update module github.com/goccy/go-json to v0.10.6 ([#578](https://github.com/grafana/wait-for-github/issues/578)) ([1655dda](https://github.com/grafana/wait-for-github/commit/1655ddab529cc9ac45d2ac1cdfb99cd78b649825))
* **deps:** update module github.com/goccy/go-yaml to v1.19.2 ([#561](https://github.com/grafana/wait-for-github/issues/561)) ([b644621](https://github.com/grafana/wait-for-github/commit/b64462170ce4a6bfe42ca3d3322dd4f77515f3e2))
* **deps:** update module github.com/mattn/go-colorable to v0.1.15 ([#555](https://github.com/grafana/wait-for-github/issues/555)) ([6e8f795](https://github.com/grafana/wait-for-github/commit/6e8f7952de7b839c40132e86055209e6a807b639))
* **deps:** update module github.com/mattn/go-isatty to v0.0.22 ([#556](https://github.com/grafana/wait-for-github/issues/556)) ([f6567eb](https://github.com/grafana/wait-for-github/commit/f6567eb95f138013e8bca056857539d38a274431))
* **deps:** update module github.com/mattn/go-isatty to v0.0.23 ([#591](https://github.com/grafana/wait-for-github/issues/591)) ([f60ad4c](https://github.com/grafana/wait-for-github/commit/f60ad4c6149b35b158f8d656958481879d1b9384))
* **deps:** update module github.com/mattn/go-isatty to v0.0.24 ([#598](https://github.com/grafana/wait-for-github/issues/598)) ([0a76d04](https://github.com/grafana/wait-for-github/commit/0a76d043dda68bc2e8d7e13422fa0afc901b56e9))
* **deps:** update module github.com/mattn/go-runewidth to v0.0.24 ([#557](https://github.com/grafana/wait-for-github/issues/557)) ([0325767](https://github.com/grafana/wait-for-github/commit/03257676053771599974b05f9cece6549908b784))
* **deps:** update module github.com/mattn/go-runewidth to v0.0.27 ([#599](https://github.com/grafana/wait-for-github/issues/599)) ([650d2a5](https://github.com/grafana/wait-for-github/commit/650d2a5d062c321519893083eecc95e4a1e784e9))
* **deps:** update module github.com/mattn/go-runewidth to v0.0.28 ([#615](https://github.com/grafana/wait-for-github/issues/615)) ([d829398](https://github.com/grafana/wait-for-github/commit/d829398f6ca3350396345598c0e5d3c8bac57f3c))
* **deps:** update module github.com/mattn/go-runewidth to v0.0.30 ([#625](https://github.com/grafana/wait-for-github/issues/625)) ([5fd74be](https://github.com/grafana/wait-for-github/commit/5fd74bed1e3db7649d757420679e89f92a528b02))
* **deps:** update module github.com/olekukonko/errors to v1.3.0 ([#568](https://github.com/grafana/wait-for-github/issues/568)) ([438ddc4](https://github.com/grafana/wait-for-github/commit/438ddc4c68b7985bdb6872ff92f5414c2d00ed78))
* **deps:** update module github.com/olekukonko/ll to v0.1.8 ([#558](https://github.com/grafana/wait-for-github/issues/558)) ([929f039](https://github.com/grafana/wait-for-github/commit/929f039d3f1eaadf9bfb0fd901b3cad7077562c9))
* **deps:** update module github.com/rogpeppe/go-internal to v1.15.0 ([#569](https://github.com/grafana/wait-for-github/issues/569)) ([355dbd4](https://github.com/grafana/wait-for-github/commit/355dbd4082945e5ab7d56a0f9c109416bbfc4715))
* **deps:** update module github.com/rogpeppe/go-internal to v1.16.0 ([#602](https://github.com/grafana/wait-for-github/issues/602)) ([6f0aa0c](https://github.com/grafana/wait-for-github/commit/6f0aa0ccec5566e0b35f1aacbd71461bd55ec3be))
* **deps:** update module golang.org/x/sys to v0.47.0 ([#575](https://github.com/grafana/wait-for-github/issues/575)) ([ae38a68](https://github.com/grafana/wait-for-github/commit/ae38a68aad7b75408bce753c5e8a9232a88217af))
* **deps:** update module golang.org/x/sys to v0.48.0 ([#628](https://github.com/grafana/wait-for-github/issues/628)) ([c094f9d](https://github.com/grafana/wait-for-github/commit/c094f9d1c211e69b9b0d87d26c4e7dbbf3b0d7a5))
* **deps:** update module golang.org/x/time to v0.15.0 ([#570](https://github.com/grafana/wait-for-github/issues/570)) ([8d6a082](https://github.com/grafana/wait-for-github/commit/8d6a082112a66ed96eb5018a3cf5137e3fab0f7a))
* **deps:** update module golang.org/x/time to v0.16.0 ([#629](https://github.com/grafana/wait-for-github/issues/629)) ([2295c3c](https://github.com/grafana/wait-for-github/commit/2295c3cb708a14b1d7f34616008c0d93885b191f))
* **renovate:** use go preset ([#622](https://github.com/grafana/wait-for-github/issues/622)) ([2046964](https://github.com/grafana/wait-for-github/commit/20469649968f3db08d49c71adedd14a2c935163d))

## [1.6.3](https://github.com/grafana/wait-for-github/compare/v1.6.2...v1.6.3) (2026-05-13)


### 🔧 Miscellaneous Chores

* add toolchain directive to go.mod ([#527](https://github.com/grafana/wait-for-github/issues/527)) ([dcd009a](https://github.com/grafana/wait-for-github/commit/dcd009aa657f0b12736256f77c4a585f6813a33d))

## [1.6.2](https://github.com/grafana/wait-for-github/compare/v1.6.1...v1.6.2) (2026-05-13)


### 🐛 Bug Fixes

* **deps:** update module github.com/google/go-github/v85 to v86 ([#522](https://github.com/grafana/wait-for-github/issues/522)) ([1ceae66](https://github.com/grafana/wait-for-github/commit/1ceae669e4d20081ca9fa54cae9cb633b65f40ac))


### 🔧 Miscellaneous Chores

* **deps:** update golang docker tag to v1.26.3 ([#521](https://github.com/grafana/wait-for-github/issues/521)) ([5708b5a](https://github.com/grafana/wait-for-github/commit/5708b5ae56c222ace1d9ef5686a1b690cb209a56))

## [1.6.1](https://github.com/grafana/wait-for-github/compare/v1.6.0...v1.6.1) (2026-05-08)


### 🐛 Bug Fixes

* handle rate-limiting more gracefully ([#509](https://github.com/grafana/wait-for-github/issues/509)) ([85bb9cf](https://github.com/grafana/wait-for-github/commit/85bb9cf3156ce2d43f9791fbf81dcc13db3145a4))
* pin golangci-lint and replace deprecated pointer helpers ([#517](https://github.com/grafana/wait-for-github/issues/517)) ([2c086a7](https://github.com/grafana/wait-for-github/commit/2c086a7c2f6ed7521ef8403a99f3028fb23db451))


### 🏗️ Build System

* bump Go to 1.26.2 and Alpine to 3.23 ([#518](https://github.com/grafana/wait-for-github/issues/518)) ([b880112](https://github.com/grafana/wait-for-github/commit/b88011249fcd3ccf2ff94e14e79e94c303d2ca64))


### 🔧 Miscellaneous Chores

* **deps:** update github/codeql-action action to v4.35.3 ([#516](https://github.com/grafana/wait-for-github/issues/516)) ([ffdc68c](https://github.com/grafana/wait-for-github/commit/ffdc68caa1fd5f6eaa13e7990eab77b250d0fd7f))
* **deps:** update grafana/shared-workflows/lint-pr-title action to v1.2.2 ([#519](https://github.com/grafana/wait-for-github/issues/519)) ([fe1e495](https://github.com/grafana/wait-for-github/commit/fe1e495c39dd516e599024b9b8884212aa5f6e79))

## [1.6.0](https://github.com/grafana/wait-for-github/compare/v1.5.1...v1.6.0) (2026-04-27)


### 🎉 Features

* **pr:** add --auto-merge-method to choose merge method ([#514](https://github.com/grafana/wait-for-github/issues/514)) ([a908827](https://github.com/grafana/wait-for-github/commit/a908827615404298c26731426cfe6e60b1476a7e))


### 🐛 Bug Fixes

* **deps:** update module github.com/google/go-github/v84 to v85 ([#510](https://github.com/grafana/wait-for-github/issues/510)) ([79ebbe0](https://github.com/grafana/wait-for-github/commit/79ebbe071350e9df59e4fa88ebcb661847e6c10f))


### 🔧 Miscellaneous Chores

* **deps:** update googleapis/release-please-action action to v5 ([#513](https://github.com/grafana/wait-for-github/issues/513)) ([907b623](https://github.com/grafana/wait-for-github/commit/907b623890f0f8534f9f2db5305194e9f8f1f60a))
* mark test private-key as such ([#511](https://github.com/grafana/wait-for-github/issues/511)) ([f61d57c](https://github.com/grafana/wait-for-github/commit/f61d57c8c4eb4336f85c856bac3ef3201b657214))

## [1.5.1](https://github.com/grafana/wait-for-github/compare/v1.5.0...v1.5.1) (2026-04-20)


### 🐛 Bug Fixes

* **deps:** update module golang.org/x/term to v0.42.0 ([#503](https://github.com/grafana/wait-for-github/issues/503)) ([c0055e6](https://github.com/grafana/wait-for-github/commit/c0055e6a23f7be6a1b431a3caa2bf329fb6635fb))
* **deps:** update module golang.org/x/text to v0.36.0 ([#504](https://github.com/grafana/wait-for-github/issues/504)) ([98fba4d](https://github.com/grafana/wait-for-github/commit/98fba4df83fc3699813ab517178d9aa1541300a1))
* handle error-state status contexts in --exclude flag ([#483](https://github.com/grafana/wait-for-github/issues/483)) ([2a43f05](https://github.com/grafana/wait-for-github/commit/2a43f057c2170ec11a8b86b1fc8256b0789f5c0f))


### 🔧 Miscellaneous Chores

* **deps:** update github/codeql-action action to v4.35.2 ([#507](https://github.com/grafana/wait-for-github/issues/507)) ([e1aa8b8](https://github.com/grafana/wait-for-github/commit/e1aa8b8c75c240f6960a10da1eee344938015137))
* **deps:** update googleapis/release-please-action action to v4.4.1 ([#506](https://github.com/grafana/wait-for-github/issues/506)) ([2ee6b22](https://github.com/grafana/wait-for-github/commit/2ee6b229a19888f8e94297db65943b67398bb0a5))

## [1.5.0](https://github.com/grafana/wait-for-github/compare/v1.4.0...v1.5.0) (2026-04-08)


### 🎉 Features

* **pr:** add --auto-merge flag to merge PR when CI passes ([#501](https://github.com/grafana/wait-for-github/issues/501)) ([aeca03c](https://github.com/grafana/wait-for-github/commit/aeca03c73adc10ba13f6ec8e56c72615fa004b3b))


### 🐛 Bug Fixes

* **deps:** update github.com/shurcool/graphql digest to 7ee5256 ([#468](https://github.com/grafana/wait-for-github/issues/468)) ([9292626](https://github.com/grafana/wait-for-github/commit/9292626de29c0495a1ce95f8497d6d0c6e12a71d))
* **deps:** update module github.com/bradleyfalzon/ghinstallation/v2 to v2.18.0 ([#490](https://github.com/grafana/wait-for-github/issues/490)) ([6620fa2](https://github.com/grafana/wait-for-github/commit/6620fa26c3ef273302f8c6d0a95178e314eb6b38))
* **deps:** update module github.com/fatih/color to v1.19.0 ([#495](https://github.com/grafana/wait-for-github/issues/495)) ([65a3e8e](https://github.com/grafana/wait-for-github/commit/65a3e8e8ca5a4d9988a379d4171a35f8e9286a81))
* **deps:** update module github.com/google/go-github/v82 to v84 ([#480](https://github.com/grafana/wait-for-github/issues/480)) ([8ffbca4](https://github.com/grafana/wait-for-github/commit/8ffbca46d0dbe4968c7958d800d2356f1821015b))
* **deps:** update module github.com/olekukonko/tablewriter to v1.1.4 ([#487](https://github.com/grafana/wait-for-github/issues/487)) ([cd77582](https://github.com/grafana/wait-for-github/commit/cd77582450f1da15b07a1549128d0fc5d4a2427c))
* **deps:** update module github.com/urfave/cli/v3 to v3.7.0 ([#481](https://github.com/grafana/wait-for-github/issues/481)) ([8cd55af](https://github.com/grafana/wait-for-github/commit/8cd55af1e2d0e984d53a2a8419032829d06a2e78))
* **deps:** update module github.com/urfave/cli/v3 to v3.8.0 ([#498](https://github.com/grafana/wait-for-github/issues/498)) ([3190f79](https://github.com/grafana/wait-for-github/commit/3190f79607019bd2820bcb41eac035d1052df64a))
* **deps:** update module golang.org/x/oauth2 to v0.36.0 ([#484](https://github.com/grafana/wait-for-github/issues/484)) ([2a61a03](https://github.com/grafana/wait-for-github/commit/2a61a03e54247158a3681b36bea0a4d01cdd9ba0))
* **deps:** update module golang.org/x/term to v0.40.0 ([#469](https://github.com/grafana/wait-for-github/issues/469)) ([1c9485a](https://github.com/grafana/wait-for-github/commit/1c9485a71653ab893ecf6d8529744569228b997f))
* **deps:** update module golang.org/x/term to v0.41.0 ([#488](https://github.com/grafana/wait-for-github/issues/488)) ([3a20546](https://github.com/grafana/wait-for-github/commit/3a205460df1e45c4c704cb3ef61c64bc9da94a5f))
* **deps:** update module golang.org/x/text to v0.34.0 ([#470](https://github.com/grafana/wait-for-github/issues/470)) ([e545f9f](https://github.com/grafana/wait-for-github/commit/e545f9f23e8fe630a448b0e5456646221cc35e41))
* **deps:** update module golang.org/x/text to v0.35.0 ([#489](https://github.com/grafana/wait-for-github/issues/489)) ([7b9f631](https://github.com/grafana/wait-for-github/commit/7b9f6317d617d4081be15d9be33b60c200a24900))


### 🔧 Miscellaneous Chores

* **deps:** update actions/setup-go action to v6.3.0 ([#479](https://github.com/grafana/wait-for-github/issues/479)) ([b6a1ba6](https://github.com/grafana/wait-for-github/commit/b6a1ba65e1a55abff63398894ce78fe8823fef25))
* **deps:** update actions/setup-go action to v6.4.0 ([#499](https://github.com/grafana/wait-for-github/issues/499)) ([5ad9887](https://github.com/grafana/wait-for-github/commit/5ad98876f9590f3e8f98472e09af3d242ab0f095))
* **deps:** update github/codeql-action action to v4.32.3 ([#474](https://github.com/grafana/wait-for-github/issues/474)) ([8074025](https://github.com/grafana/wait-for-github/commit/80740256d987552effea07b0c36b4723d29292db))
* **deps:** update github/codeql-action action to v4.32.4 ([#476](https://github.com/grafana/wait-for-github/issues/476)) ([c652cad](https://github.com/grafana/wait-for-github/commit/c652cad5ae4e8b63291608650040c317deeb67b8))
* **deps:** update github/codeql-action action to v4.32.5 ([#482](https://github.com/grafana/wait-for-github/issues/482)) ([159d067](https://github.com/grafana/wait-for-github/commit/159d067ba8be135f015dcaddbd55be01d53beb55))
* **deps:** update github/codeql-action action to v4.32.6 ([#485](https://github.com/grafana/wait-for-github/issues/485)) ([755aaa5](https://github.com/grafana/wait-for-github/commit/755aaa56d547276927dc329b64325dcad5caa00d))
* **deps:** update github/codeql-action action to v4.33.0 ([#494](https://github.com/grafana/wait-for-github/issues/494)) ([9c2a74d](https://github.com/grafana/wait-for-github/commit/9c2a74d51fdeffed2afd0011c64d73b82b103479))
* **deps:** update github/codeql-action action to v4.34.1 ([#496](https://github.com/grafana/wait-for-github/issues/496)) ([8e1515a](https://github.com/grafana/wait-for-github/commit/8e1515a5c1617e6ca18f6ddc5cbacfd19e36166b))
* **deps:** update github/codeql-action action to v4.35.1 ([#500](https://github.com/grafana/wait-for-github/issues/500)) ([ef0f2d1](https://github.com/grafana/wait-for-github/commit/ef0f2d15074d5601f7799cd6e6002647442088fb))
* **deps:** update grafana/shared-workflows/ action to ([#464](https://github.com/grafana/wait-for-github/issues/464)) ([327ad6e](https://github.com/grafana/wait-for-github/commit/327ad6e9b9163853a93acb5a40d849c3203b3ce6))
* **deps:** update grafana/shared-workflows/ action to ([#472](https://github.com/grafana/wait-for-github/issues/472)) ([b4541a2](https://github.com/grafana/wait-for-github/commit/b4541a2cff1160dc3f84d84992f2079d42c661b8))
* **deps:** update grafana/shared-workflows/ action to ([#477](https://github.com/grafana/wait-for-github/issues/477)) ([5af6821](https://github.com/grafana/wait-for-github/commit/5af68210810ddfa3fbb2c83f590cabf04543b39a))
* **deps:** update grafana/shared-workflows/ action to ([#478](https://github.com/grafana/wait-for-github/issues/478)) ([831a588](https://github.com/grafana/wait-for-github/commit/831a5881ef1d1e7d607e8e48701a900a21e5b60e))
* **deps:** update grafana/shared-workflows/ action to ([#486](https://github.com/grafana/wait-for-github/issues/486)) ([9e095ff](https://github.com/grafana/wait-for-github/commit/9e095ff1c9504d202be2209d407c38171dee9a99))
* **deps:** update grafana/shared-workflows/ action to ([#491](https://github.com/grafana/wait-for-github/issues/491)) ([72e2c23](https://github.com/grafana/wait-for-github/commit/72e2c23504be8cdf051e054ac0e86667d5fd6543))
* **deps:** update grafana/shared-workflows/ action to ([#492](https://github.com/grafana/wait-for-github/issues/492)) ([e384d50](https://github.com/grafana/wait-for-github/commit/e384d509e646fffbd9b95574d66b39364a48ff35))
* **deps:** update grafana/shared-workflows/ action to ([#493](https://github.com/grafana/wait-for-github/issues/493)) ([1c246ef](https://github.com/grafana/wait-for-github/commit/1c246eff8a7c39da3847a6b15a83444a098fd2e7))
* **deps:** update grafana/shared-workflows/ action to ([#497](https://github.com/grafana/wait-for-github/issues/497)) ([28ee42f](https://github.com/grafana/wait-for-github/commit/28ee42f3aab2b1687c0ff985290a7fa4aad3689f))

## [1.4.0](https://github.com/grafana/wait-for-github/compare/v1.3.0...v1.4.0) (2026-02-12)


### 🎉 Features

* add `--action-retries` option to ci ([47c25da](https://github.com/grafana/wait-for-github/commit/47c25da100c303a022bf236958865a8106c59587))


### 🐛 Bug Fixes

* **deps:** update module github.com/google/go-github/v81 to v82 ([6b1d9a9](https://github.com/grafana/wait-for-github/commit/6b1d9a9c0e15c598c592b933a5b173e67fcd9aa4))
* **deps:** update module github.com/lmittmann/tint to v1.1.3 ([bc15909](https://github.com/grafana/wait-for-github/commit/bc1590959c879476003d54d494450ae7546423af))
* **deps:** update module golang.org/x/oauth2 to v0.35.0 ([81a4a82](https://github.com/grafana/wait-for-github/commit/81a4a822ce566848a6da5d7428aa714c10ea05ad))
* don't exit immediately when no concluded workflow runs to retry ([#465](https://github.com/grafana/wait-for-github/issues/465)) ([13eabae](https://github.com/grafana/wait-for-github/commit/13eabae4a23a6040b1936e1458ba2b779672caf0))


### 🔧 Miscellaneous Chores

* **deps:** update actions/checkout action to v6.0.2 ([0b8d70a](https://github.com/grafana/wait-for-github/commit/0b8d70a2c52ca975412cac842dde3e157b3a9071))
* **deps:** update github/codeql-action action to v4.31.11 ([39ea2b1](https://github.com/grafana/wait-for-github/commit/39ea2b1e5e8211f8852f1017b2d8c4916ae8f734))
* **deps:** update github/codeql-action action to v4.32.1 ([0a919f9](https://github.com/grafana/wait-for-github/commit/0a919f930192d843ea92b762fd127c63fc9dadbb))
* **deps:** update github/codeql-action action to v4.32.2 ([ab9fcec](https://github.com/grafana/wait-for-github/commit/ab9fcec757f17cdb0313d95bb35eebdd42fee306))
* **deps:** update grafana/shared-workflows/ action to ([a6afa8c](https://github.com/grafana/wait-for-github/commit/a6afa8cd5853c6ecea9c2e15a8bbe8de69e972c7))
* **deps:** update grafana/shared-workflows/ action to ([065f654](https://github.com/grafana/wait-for-github/commit/065f654be1496d4fd8568a1161a659326afafe80))
* **deps:** update grafana/shared-workflows/ action to ([ac027a2](https://github.com/grafana/wait-for-github/commit/ac027a2dd471119b6a41907f2992407973f99286))
* **deps:** update grafana/shared-workflows/ action to ([fd0a456](https://github.com/grafana/wait-for-github/commit/fd0a4564341dc6b7d0086d4c59c4ceeec5414e47))

## [1.3.0](https://github.com/grafana/wait-for-github/compare/v1.2.0...v1.3.0) (2026-01-21)


### 🎉 Features

* add "--action-retries" option ([084b69d](https://github.com/grafana/wait-for-github/commit/084b69d033bea74d88c7133bd540f2f627948d4c))


### 🐛 Bug Fixes

* **deps:** update module github.com/google/go-github/v77 to v78 ([3aa6e81](https://github.com/grafana/wait-for-github/commit/3aa6e81e061efe1211d9d8800fe43c38025895c5))
* **deps:** update module github.com/google/go-github/v78 to v79 ([17ca7ea](https://github.com/grafana/wait-for-github/commit/17ca7ea217ff9001bcdff00fda7717c32695aa8b))
* **deps:** update module github.com/google/go-github/v79 to v80 ([dcf59b1](https://github.com/grafana/wait-for-github/commit/dcf59b15d59f1c3bff38b4286d994edcc415ecb2))
* **deps:** update module github.com/google/go-github/v80 to v81 ([b862bea](https://github.com/grafana/wait-for-github/commit/b862bea202a631813e55c1aff3ea1a78ce8f527c))
* **deps:** update module github.com/olekukonko/tablewriter to v1.1.2 ([62a506b](https://github.com/grafana/wait-for-github/commit/62a506b6f50937ec4676b3d6ab8d16f21834f681))
* **deps:** update module github.com/olekukonko/tablewriter to v1.1.3 ([0bd900e](https://github.com/grafana/wait-for-github/commit/0bd900e92861802bfb9e4a833cfae75c583bde94))
* **deps:** update module github.com/urfave/cli/v3 to v3.6.1 ([62033cc](https://github.com/grafana/wait-for-github/commit/62033cc9739578ba30cdf843d313589f1c7cd74a))
* **deps:** update module github.com/urfave/cli/v3 to v3.6.2 ([daeb40f](https://github.com/grafana/wait-for-github/commit/daeb40fc0c3c7eb4b8f3bfe8d5d488c512f510b1))
* **deps:** update module golang.org/x/oauth2 to v0.34.0 ([34e74e6](https://github.com/grafana/wait-for-github/commit/34e74e68b82b8a5017b6a291011fc4b68bb6e783))
* **deps:** update module golang.org/x/term to v0.37.0 ([b4db5eb](https://github.com/grafana/wait-for-github/commit/b4db5eb94d7354ea85501f73e2c309daf5795cf0))
* **deps:** update module golang.org/x/term to v0.39.0 ([ce98ed8](https://github.com/grafana/wait-for-github/commit/ce98ed815a68f141fe7fbd183122029c10e1abad))
* **deps:** update module golang.org/x/text to v0.31.0 ([77dd3c9](https://github.com/grafana/wait-for-github/commit/77dd3c99e2a1014586814bea4f34f33d7710d8a3))
* **deps:** update module golang.org/x/text to v0.33.0 ([775f749](https://github.com/grafana/wait-for-github/commit/775f74942878146643c67b234f14f758802b594b))


### 🔧 Miscellaneous Chores

* **deps:** update actions/checkout action to v5.0.1 ([ff168d5](https://github.com/grafana/wait-for-github/commit/ff168d5a2bb15ce4b1e282a30c5dadb13df1a35a))
* **deps:** update actions/checkout action to v6 ([889f706](https://github.com/grafana/wait-for-github/commit/889f70642064bb56b8f4434f170b901b15ff9290))
* **deps:** update actions/checkout action to v6.0.1 ([b740807](https://github.com/grafana/wait-for-github/commit/b740807abe1f65641ae722fcb32053fe746931b8))
* **deps:** update actions/setup-go action to v6.1.0 ([502c374](https://github.com/grafana/wait-for-github/commit/502c3744dadb88047f1d7e8e480fad18b989ddb3))
* **deps:** update actions/setup-go action to v6.2.0 ([37cee20](https://github.com/grafana/wait-for-github/commit/37cee20e4baf7013b0508b40721c4e2b1580a477))
* **deps:** update gcr.io/distroless/static-debian12 docker digest to 4b2a093 ([bc6fc2e](https://github.com/grafana/wait-for-github/commit/bc6fc2e6595142acb8a3e6dea191ce0179969f2d))
* **deps:** update gcr.io/distroless/static-debian12 docker digest to cd64bec ([74c229c](https://github.com/grafana/wait-for-github/commit/74c229c19650435baa788dc018a5ce24a45eae0e))
* **deps:** update github/codeql-action action to v4.31.10 ([9e26c65](https://github.com/grafana/wait-for-github/commit/9e26c65bf9db55d2a3fe9a4d9e7773b356552ea8))
* **deps:** update github/codeql-action action to v4.31.3 ([8a09862](https://github.com/grafana/wait-for-github/commit/8a09862ecc07a534bee00bc05b1edfbc67c17b3a))
* **deps:** update github/codeql-action action to v4.31.4 ([14bb779](https://github.com/grafana/wait-for-github/commit/14bb77934cfbf91417ccff9cc3b78062d35826ff))
* **deps:** update github/codeql-action action to v4.31.5 ([011ee37](https://github.com/grafana/wait-for-github/commit/011ee379fd607ab9e546b71b486d3d04a8042fe7))
* **deps:** update github/codeql-action action to v4.31.6 ([7e6e8ad](https://github.com/grafana/wait-for-github/commit/7e6e8add70c1c4f1896396eb97fced3057a5d17b))
* **deps:** update github/codeql-action action to v4.31.7 ([3520b49](https://github.com/grafana/wait-for-github/commit/3520b4931ed5db288a7a938f18d99cb76e81b7b3))
* **deps:** update github/codeql-action action to v4.31.9 ([f605a5e](https://github.com/grafana/wait-for-github/commit/f605a5e47f0e353f39226d3e825c1780b9aefd0d))
* **deps:** update golang docker tag to v1.25.5 ([1e9fc23](https://github.com/grafana/wait-for-github/commit/1e9fc23bb9a10b6fbd90368fe249658106bee3c8))
* **deps:** update golangci/golangci-lint-action action to v9.1.0 ([da60da7](https://github.com/grafana/wait-for-github/commit/da60da7e697e10f803a4c0dec32080670e5d37df))
* **deps:** update golangci/golangci-lint-action action to v9.2.0 ([5c9414a](https://github.com/grafana/wait-for-github/commit/5c9414a2dfd167d453841dc4c1398dd2b75168d6))
* **deps:** update grafana/shared-workflows/ action to ([3f05537](https://github.com/grafana/wait-for-github/commit/3f055372f74aca2db0b3dc4f1768b600e0694fe0))
* **deps:** update grafana/shared-workflows/ action to ([5f7a2d9](https://github.com/grafana/wait-for-github/commit/5f7a2d9daa73b519651adfb64e5f0b94e6dbd520))
* **deps:** update grafana/shared-workflows/ action to ([2e6294a](https://github.com/grafana/wait-for-github/commit/2e6294a865bf33580b30ddfadc40c14db8d83061))
* **deps:** update grafana/shared-workflows/ action to ([88d85e4](https://github.com/grafana/wait-for-github/commit/88d85e4ff0b24aed3580c4548e5f770699f33f08))
* **deps:** update grafana/shared-workflows/ action to ([06234e8](https://github.com/grafana/wait-for-github/commit/06234e8c21d93b7460ebc0d92711f38c9a047030))
* **deps:** update grafana/shared-workflows/ action to ([44d1bc1](https://github.com/grafana/wait-for-github/commit/44d1bc1212a8747963d45ccafd6a2ca97177700f))
* **deps:** update grafana/shared-workflows/ action to ([0de2a90](https://github.com/grafana/wait-for-github/commit/0de2a907304efe0719fb00a74b3ffe5d86327207))
* **deps:** update grafana/shared-workflows/ action to ([07ba6b6](https://github.com/grafana/wait-for-github/commit/07ba6b611cc55e7b4ca851a9933d88aacf3a654c))
* **deps:** update grafana/shared-workflows/ action to ([d8d671e](https://github.com/grafana/wait-for-github/commit/d8d671efc29190f030184c49ca31f084d5c40aad))
* **deps:** update grafana/shared-workflows/ action to ([4808b22](https://github.com/grafana/wait-for-github/commit/4808b222550022af7ff174f22d1e821174eaba72))
* **deps:** update module golang.org/x/crypto to v0.43.0 [security] ([a83c4ec](https://github.com/grafana/wait-for-github/commit/a83c4ecfde7f8ac910bfdb63fbe26713abf234ba))
* **deps:** update module golang.org/x/crypto to v0.45.0 [security] ([b9855fb](https://github.com/grafana/wait-for-github/commit/b9855fb6adae0441b1426e7d7721c3f5cec64bdd))

## [1.2.0](https://github.com/grafana/wait-for-github/compare/v1.1.1...v1.2.0) (2025-11-12)


### 🎉 Features

* port to `tablewriter` 1.0.4 ([7eecb18](https://github.com/grafana/wait-for-github/commit/7eecb18919b5d1fc98620cbe20d9b2dfc1f3fa8a))


### 🐛 Bug Fixes

* **ci:** sanitize composite action input ([f3424e7](https://github.com/grafana/wait-for-github/commit/f3424e7e840dddf3802b2513ba3eb7df6c5d8898))
* **cli:** fix `--log-level` flag being ignored ([cfd4171](https://github.com/grafana/wait-for-github/commit/cfd417193fbdeaba9897e574f0a1e003535e32e1))
* **deps:** update module github.com/google/go-github/v73 to v74 ([1fe4130](https://github.com/grafana/wait-for-github/commit/1fe41308a0387c04417793bbd1d325942328d9ff))
* **deps:** update module github.com/google/go-github/v73 to v75 ([396e2fe](https://github.com/grafana/wait-for-github/commit/396e2fe28e6a62538c96f0741cc8c843c2ec026e))
* **deps:** update module github.com/google/go-github/v75 to v76 ([6320738](https://github.com/grafana/wait-for-github/commit/6320738ee9aa1e8630a3c328fdceef75460fe11a))
* **deps:** update module github.com/google/go-github/v76 to v77 ([e3ed53e](https://github.com/grafana/wait-for-github/commit/e3ed53e1aff4c8567af5af3fd0419473a427751c))
* **deps:** update module github.com/migueleliasweb/go-github-mock to v1.5.0 ([168a72c](https://github.com/grafana/wait-for-github/commit/168a72c082f1dd3696def245b6a108fd16afd08a))
* **deps:** update module github.com/olekukonko/tablewriter to v1.1.1 ([32c7c8c](https://github.com/grafana/wait-for-github/commit/32c7c8c4fb1ab55f4704974340515b7383b2ec32))
* **deps:** update module github.com/stretchr/testify to v1.11.0 ([71df25e](https://github.com/grafana/wait-for-github/commit/71df25e9058281d39149c3621a603f947d8ffc45))
* **deps:** update module github.com/stretchr/testify to v1.11.1 ([aa55fae](https://github.com/grafana/wait-for-github/commit/aa55fae1e0e5e3b354e296045a2e6b5d6f646180))
* **deps:** update module github.com/urfave/cli/v3 to v3.6.0 ([0cbb120](https://github.com/grafana/wait-for-github/commit/0cbb1209529ddda8a6c749544395d38a10a08d84))
* **deps:** update module golang.org/x/oauth2 to v0.32.0 ([d06f9c0](https://github.com/grafana/wait-for-github/commit/d06f9c05ec073a8126fa29be291b5ad07fd02bf5))
* **deps:** update module golang.org/x/oauth2 to v0.33.0 ([133e627](https://github.com/grafana/wait-for-github/commit/133e627044f645a2236b3a7c752fc1ab764e1f8e))
* **deps:** update module golang.org/x/term to v0.34.0 ([a51091d](https://github.com/grafana/wait-for-github/commit/a51091d8a00e66a12f20aa36ffcf7571ccc889c7))
* **deps:** update module golang.org/x/term to v0.35.0 ([7e71b0b](https://github.com/grafana/wait-for-github/commit/7e71b0b8475f9ea0a211df42caad88dce2f91ccf))
* **deps:** update module golang.org/x/text to v0.28.0 ([4e66cc8](https://github.com/grafana/wait-for-github/commit/4e66cc897933dad2808346b7bac20e14c0028697))
* **deps:** update module golang.org/x/text to v0.29.0 ([1132003](https://github.com/grafana/wait-for-github/commit/1132003d65998c8acc39c64dccb99dfc11eb4de0))
* **deps:** update module golang.org/x/text to v0.30.0 ([23b0e04](https://github.com/grafana/wait-for-github/commit/23b0e04cf4cc9f85c822220cd7ddf9b35ab31dad))
* don't share non-thread-safe ANSITransformer instance ([4014dfd](https://github.com/grafana/wait-for-github/commit/4014dfd34acf05233d60935f0ea59cd6d601a1ca))


### 🏗️ Build System

* **deps:** bump actions/setup-go from 5.3.0 to 5.4.0 ([909d166](https://github.com/grafana/wait-for-github/commit/909d166f1cc93f3f5770a016806879faf657c9cf))
* **deps:** bump actions/setup-go from 5.4.0 to 5.5.0 ([be2f69a](https://github.com/grafana/wait-for-github/commit/be2f69a87e7bc9f92b766dc4aed3266892c14e3b))
* **deps:** bump distroless/static-debian12 from `3d0f463` to `d9f9472` ([517adda](https://github.com/grafana/wait-for-github/commit/517adda2455ed2e4236d1d75a5e21b6631d26c05))
* **deps:** bump distroless/static-debian12 from `3f2b64e` to `95ea148` ([a8f06ac](https://github.com/grafana/wait-for-github/commit/a8f06ac58f54ff909ef97d7704f8f42396fca4ae))
* **deps:** bump distroless/static-debian12 from `95ea148` to `3d0f463` ([26a5224](https://github.com/grafana/wait-for-github/commit/26a5224e5c281bb84f11e6c43aa198d27edf342b))
* **deps:** bump distroless/static-debian12 from `b7b9a69` to `2e114d2` ([0a001b9](https://github.com/grafana/wait-for-github/commit/0a001b911acd2f0dbb080ac0a6b7e676f7451f32))
* **deps:** bump distroless/static-debian12 from `d9f9472` to `b7b9a69` ([8d58b7c](https://github.com/grafana/wait-for-github/commit/8d58b7c387084198ab661bd24d806284a66b7f4b))
* **deps:** bump github.com/bradleyfalzon/ghinstallation/v2 ([4fe15bd](https://github.com/grafana/wait-for-github/commit/4fe15bd4a89a96349e3b287b992a68634c2b23e2))
* **deps:** bump github.com/bradleyfalzon/ghinstallation/v2 ([c8ea677](https://github.com/grafana/wait-for-github/commit/c8ea677fc4d8d200e79131c9053ed52287e28836))
* **deps:** bump github.com/bradleyfalzon/ghinstallation/v2 ([66adb78](https://github.com/grafana/wait-for-github/commit/66adb788669eb74b30b476d898677b46436a8318))
* **deps:** bump github.com/cloudflare/circl from 1.3.7 to 1.6.1 ([038ce96](https://github.com/grafana/wait-for-github/commit/038ce96dd5dc5546b6560a4aa9152ed60a38eaaf))
* **deps:** bump github.com/golang-jwt/jwt/v4 from 4.5.1 to 4.5.2 ([84e3298](https://github.com/grafana/wait-for-github/commit/84e3298ea5144c9c188415af453cb64dabd02acb))
* **deps:** bump github.com/hashicorp/go-retryablehttp ([f6e2f21](https://github.com/grafana/wait-for-github/commit/f6e2f21c87cd15e09bcff56fe165880bf68df0a3))
* **deps:** bump github.com/lmittmann/tint from 1.0.7 to 1.1.0 ([8ef1977](https://github.com/grafana/wait-for-github/commit/8ef19777f1a4fc0e1bf723ab58d6948425e7bc60))
* **deps:** bump github.com/lmittmann/tint from 1.1.0 to 1.1.1 ([c9434af](https://github.com/grafana/wait-for-github/commit/c9434af95a92edddcc844ab4de4f3e855cf0243f))
* **deps:** bump github.com/lmittmann/tint from 1.1.1 to 1.1.2 ([1490b05](https://github.com/grafana/wait-for-github/commit/1490b05ad06b6fdbae29d50aab9dd35d620dc5fa))
* **deps:** bump github.com/migueleliasweb/go-github-mock ([20eb2ee](https://github.com/grafana/wait-for-github/commit/20eb2ee742c0a11e820748e1129b59275c62782c))
* **deps:** bump github.com/migueleliasweb/go-github-mock ([d9d8ed2](https://github.com/grafana/wait-for-github/commit/d9d8ed2c95017ca7f348586f18b63377592892bc))
* **deps:** bump github.com/olekukonko/tablewriter ([d55c8e6](https://github.com/grafana/wait-for-github/commit/d55c8e66e3ae3eb9f3b02b8d94218cfc7bc8aaca))
* **deps:** bump github.com/olekukonko/tablewriter from 1.0.4 to 1.0.5 ([bdee2d1](https://github.com/grafana/wait-for-github/commit/bdee2d180a5c88be659836fe9d32474e99d36daf))
* **deps:** bump github.com/olekukonko/tablewriter from 1.0.5 to 1.0.6 ([77dd38e](https://github.com/grafana/wait-for-github/commit/77dd38ef13f4bac62c1b9b3658903bfd9a3b767a))
* **deps:** bump github.com/olekukonko/tablewriter from 1.0.6 to 1.0.7 ([43c8d13](https://github.com/grafana/wait-for-github/commit/43c8d13b60bbbc050a548e1a6295eee247caea79))
* **deps:** bump github.com/olekukonko/tablewriter from 1.0.7 to 1.0.8 ([2494019](https://github.com/grafana/wait-for-github/commit/2494019d3ae9531b630a93e98c529552e962b243))
* **deps:** bump github.com/olekukonko/tablewriter from 1.0.8 to 1.0.9 ([4ac6230](https://github.com/grafana/wait-for-github/commit/4ac62300d64101b4f4321fcb7bb601fea8ad260b))
* **deps:** bump github.com/olekukonko/tablewriter from 1.0.9 to 1.1.0 ([44efe3b](https://github.com/grafana/wait-for-github/commit/44efe3b27b210c6b74012a6a833f18b5c20f2cd9))
* **deps:** bump github.com/urfave/cli/v2 from 2.27.6 to 2.27.7 ([df0f37e](https://github.com/grafana/wait-for-github/commit/df0f37ecf617e360d98fbf9eb35fa381eba97173))
* **deps:** bump github.com/urfave/cli/v3 from 3.3.8 to 3.4.1 ([ff3ff92](https://github.com/grafana/wait-for-github/commit/ff3ff92eafcfcdb06dfa32f26e6e0ada0e1b05e1))
* **deps:** bump github.com/urfave/cli/v3 from 3.4.1 to 3.5.0 ([1469cad](https://github.com/grafana/wait-for-github/commit/1469cad81cd898d85cd597d67169c5f816f407c3))
* **deps:** bump github/codeql-action from 3.28.11 to 3.28.12 ([9d572c3](https://github.com/grafana/wait-for-github/commit/9d572c3bea7a5300140301af484d2ae61832cc4c))
* **deps:** bump github/codeql-action from 3.28.12 to 3.28.13 ([28bd767](https://github.com/grafana/wait-for-github/commit/28bd7674eaf836d58921b9886a7f6d35ab679c66))
* **deps:** bump github/codeql-action from 3.28.13 to 3.28.15 ([aace8a5](https://github.com/grafana/wait-for-github/commit/aace8a527a76e76fdf380fc90800192650af29be))
* **deps:** bump github/codeql-action from 3.28.15 to 3.28.17 ([625b9b6](https://github.com/grafana/wait-for-github/commit/625b9b6ec917bf120504670d14076d16c084385a))
* **deps:** bump github/codeql-action from 3.28.17 to 3.28.18 ([3fc5829](https://github.com/grafana/wait-for-github/commit/3fc582926c7062ad663a7626f054e1fe7f72cc11))
* **deps:** bump github/codeql-action from 3.28.18 to 3.28.19 ([0ed6d0e](https://github.com/grafana/wait-for-github/commit/0ed6d0e93705b04b68ed5ddebfc08d1aeebf25db))
* **deps:** bump github/codeql-action from 3.28.19 to 3.29.0 ([5d93f64](https://github.com/grafana/wait-for-github/commit/5d93f6405165566e574af9634025b3e5f0075a9c))
* **deps:** bump github/codeql-action from 3.29.0 to 3.29.1 ([3335aa7](https://github.com/grafana/wait-for-github/commit/3335aa7d1c1720a320d4a1cbb2c8be228fe4ed70))
* **deps:** bump github/codeql-action from 3.29.1 to 3.29.2 ([a7ddbef](https://github.com/grafana/wait-for-github/commit/a7ddbef12fdace8d777278d79eae552c2729e704))
* **deps:** bump github/codeql-action from 3.30.0 to 3.30.1 ([56ac241](https://github.com/grafana/wait-for-github/commit/56ac241b95a2b286f37a093f850c382e16efef04))
* **deps:** bump github/codeql-action from 3.30.3 to 3.30.5 ([5067190](https://github.com/grafana/wait-for-github/commit/5067190548f78e7523b7eb39abf5d0d1b765fae2))
* **deps:** bump github/codeql-action from 3.30.5 to 4.30.8 ([c0073d9](https://github.com/grafana/wait-for-github/commit/c0073d9e5f854adf0a60340ebedc287a152ae5ba))
* **deps:** bump github/codeql-action from 4.30.8 to 4.30.9 ([b698752](https://github.com/grafana/wait-for-github/commit/b698752e18045714282b485fd97218226461f623))
* **deps:** bump github/codeql-action from 4.30.9 to 4.31.0 ([3120d3d](https://github.com/grafana/wait-for-github/commit/3120d3dbf15d70615ae5cb14eb660c3a022ea32d))
* **deps:** bump golang from `2c9684d` to `0c9f3e0` ([3aac75d](https://github.com/grafana/wait-for-github/commit/3aac75de39123ad44f8268c8e9e9c6dc4a832745))
* **deps:** bump golang from `72ff633` to `6edc205` ([bdea564](https://github.com/grafana/wait-for-github/commit/bdea564265c7df613d54beff964f16b516c9479d))
* **deps:** bump golang from `933e5a0` to `72ff633` ([ce2e952](https://github.com/grafana/wait-for-github/commit/ce2e95283dcce94dd219d20ba095c7a52def467d))
* **deps:** bump golang from 1.24.1-alpine3.21 to 1.24.2-alpine3.21 ([2dd8948](https://github.com/grafana/wait-for-github/commit/2dd894829d58a887aebf510975f686623fef93c4))
* **deps:** bump golang from 1.24.2-alpine3.21 to 1.24.3-alpine3.21 ([bcc235d](https://github.com/grafana/wait-for-github/commit/bcc235d73cf3ecbcf6e8e11e34d8e56a189c81cd))
* **deps:** bump golang from 1.24.3-alpine3.21 to 1.24.4-alpine3.21 ([bee1401](https://github.com/grafana/wait-for-github/commit/bee140142eb760d6195c697e4797a914db67f87b))
* **deps:** bump golang from 1.24.4-alpine3.21 to 1.24.5-alpine3.21 ([4752c3e](https://github.com/grafana/wait-for-github/commit/4752c3e49fa6dc174630ce9c088d4c8b0bf7b81f))
* **deps:** bump golang from 1.25.1-alpine3.21 to 1.25.2-alpine3.21 ([d338fd4](https://github.com/grafana/wait-for-github/commit/d338fd4618c63f0202577f496100d235c2870af8))
* **deps:** bump golang from 1.25.2-alpine3.21 to 1.25.3-alpine3.21 ([8fefac0](https://github.com/grafana/wait-for-github/commit/8fefac0dd0892f8f07bd08ffc44e29335277fc8e))
* **deps:** bump golang.org/x/crypto from 0.31.0 to 0.35.0 ([fef5ee6](https://github.com/grafana/wait-for-github/commit/fef5ee6fde4640e0cc6ebe43ccb8b4789fc0b88e))
* **deps:** bump golang.org/x/oauth2 from 0.28.0 to 0.29.0 ([aa0ae2a](https://github.com/grafana/wait-for-github/commit/aa0ae2a229c7b08eafa193604b8869d718be55d8))
* **deps:** bump golang.org/x/oauth2 from 0.29.0 to 0.30.0 ([c01763e](https://github.com/grafana/wait-for-github/commit/c01763ec6f06b63b18e704347ac3d30d3f70daef))
* **deps:** bump golang.org/x/oauth2 from 0.30.0 to 0.31.0 ([33c2082](https://github.com/grafana/wait-for-github/commit/33c20823bb4614f406e1d357e90e75d9af6154ad))
* **deps:** bump golang.org/x/term from 0.30.0 to 0.32.0 ([14efdc8](https://github.com/grafana/wait-for-github/commit/14efdc871582dbf48a05504c703d17aaf358b92d))
* **deps:** bump golang.org/x/term from 0.32.0 to 0.33.0 ([f1aac8c](https://github.com/grafana/wait-for-github/commit/f1aac8c18a694314a0a82a8a226750916f36cb1d))
* **deps:** bump golang.org/x/term from 0.35.0 to 0.36.0 ([89cc7f0](https://github.com/grafana/wait-for-github/commit/89cc7f03823ee06495500744e0771c08c36b1afd))
* **deps:** bump golang.org/x/text from 0.23.0 to 0.24.0 ([06ef51a](https://github.com/grafana/wait-for-github/commit/06ef51a4f7632fc7bd0347f18eeda03157b30fe0))
* **deps:** bump golang.org/x/text from 0.24.0 to 0.25.0 ([fe2ce06](https://github.com/grafana/wait-for-github/commit/fe2ce068fcf215003c6019cb406cb6fce02d5727))
* **deps:** bump golang.org/x/text from 0.25.0 to 0.26.0 ([9c13e15](https://github.com/grafana/wait-for-github/commit/9c13e154c649290a9bb07a75f351cca8330a67a1))
* **deps:** bump golang.org/x/text from 0.26.0 to 0.27.0 ([b4287a4](https://github.com/grafana/wait-for-github/commit/b4287a42708e6b6f6d8a4ec3fed5b09ba0b84880))
* **deps:** bump golangci/golangci-lint-action from 6.5.0 to 6.5.1 ([420ae75](https://github.com/grafana/wait-for-github/commit/420ae75d0e527f348a07b15f1a0f96270ae0b207))
* **deps:** bump golangci/golangci-lint-action from 6.5.1 to 6.5.2 ([954c43d](https://github.com/grafana/wait-for-github/commit/954c43d04b0328304c0694411c962ad5ae2ffa6a))
* **deps:** bump golangci/golangci-lint-action from 6.5.2 to 7.0.0 ([b90a7a0](https://github.com/grafana/wait-for-github/commit/b90a7a0376e3ca7c19c4387601c75ea06073573e))
* **deps:** bump golangci/golangci-lint-action from 7.0.0 to 8.0.0 ([f2ca5f2](https://github.com/grafana/wait-for-github/commit/f2ca5f2d8b0ba0551db360c40e9613ece77a5697))
* **deps:** update grafana/shared-workflows requirement to 402975d84dd3fac9ba690f994f412d0ee2f51cf4 ([9b30c83](https://github.com/grafana/wait-for-github/commit/9b30c835d5929f614958c55cc973b44f1ca8c7be))
* **docker:** optimise build performance with cache mounts ([71e31ef](https://github.com/grafana/wait-for-github/commit/71e31ef09f3745e7bd6e37adfe54532e6cea10bc))


### 🤖 Continuous Integration

* multi-arch docker builds via shared-workflow ([b62bd84](https://github.com/grafana/wait-for-github/commit/b62bd848b46685743277d16aa42b8bf8aa49d2d2))
* use github hosted runners for multiarch docker builds ([003b5d0](https://github.com/grafana/wait-for-github/commit/003b5d01a9ca92c369bc0d755f8cb54debe2a2da))
* utilize github.CheckResponse to handle API errors ([082c278](https://github.com/grafana/wait-for-github/commit/082c27843e00dd94eee1399d0ebbbf99620037ae))


### 🔧 Miscellaneous Chores

* cli/v3 unfortunately does not allow parallel runs ([572b61e](https://github.com/grafana/wait-for-github/commit/572b61e9a763b69be1b2e23d5b96881043842e7b))
* **deps:** update actions/checkout action to v4.3.0 ([5281b83](https://github.com/grafana/wait-for-github/commit/5281b83292c64f34b0d1ad6ccd100146a03d3af9))
* **deps:** update actions/checkout action to v5 ([401bf17](https://github.com/grafana/wait-for-github/commit/401bf17269b4c2f5b173af13bb3a151ea470c36f))
* **deps:** update actions/setup-go action to v6 ([1d58eba](https://github.com/grafana/wait-for-github/commit/1d58eba363134b95caa44a4542229af6d878f762))
* **deps:** update gcr.io/distroless/static-debian12 docker digest to 87bce11 ([250c40e](https://github.com/grafana/wait-for-github/commit/250c40ef0b24b53116d87f372ee43a957c13cabb))
* **deps:** update gcr.io/distroless/static-debian12 docker digest to f2ff10a ([846e5d2](https://github.com/grafana/wait-for-github/commit/846e5d226517203cea4a94ddbd9366fc1df5f4fa))
* **deps:** update github/codeql-action action to v3.29.10 ([4e2b42f](https://github.com/grafana/wait-for-github/commit/4e2b42fe122af227482690eb8a7aecb0dd66c50d))
* **deps:** update github/codeql-action action to v3.29.11 ([c93aa23](https://github.com/grafana/wait-for-github/commit/c93aa23120a3deb2e20437a7e1b66d101de5dc4e))
* **deps:** update github/codeql-action action to v3.29.3 ([9487789](https://github.com/grafana/wait-for-github/commit/9487789b294520c251d0fc0fb612d0c8fe305482))
* **deps:** update github/codeql-action action to v3.29.4 ([0717b5a](https://github.com/grafana/wait-for-github/commit/0717b5a68ef7369c6f7b1e0507b5e50c64caf7d3))
* **deps:** update github/codeql-action action to v3.29.5 ([f1d997e](https://github.com/grafana/wait-for-github/commit/f1d997e41ceabd718e97097c47ba37c0ebd19bb2))
* **deps:** update github/codeql-action action to v3.29.9 ([5871e2d](https://github.com/grafana/wait-for-github/commit/5871e2d571229a90262b86b6d0a3b8d0de2647c7))
* **deps:** update github/codeql-action action to v3.30.0 ([2e875e1](https://github.com/grafana/wait-for-github/commit/2e875e10b9fa1e2e7ee7a30679461a3cd2703b22))
* **deps:** update github/codeql-action action to v3.30.2 ([c1cd296](https://github.com/grafana/wait-for-github/commit/c1cd296e2e914b15c7e593e476ceba9ff958f82b))
* **deps:** update github/codeql-action action to v3.30.3 ([60a2fd7](https://github.com/grafana/wait-for-github/commit/60a2fd7e9f91edf8b772824c1a739ee5ec8be2fc))
* **deps:** update github/codeql-action action to v3.30.4 ([672cf34](https://github.com/grafana/wait-for-github/commit/672cf34f7c6328af3365ab484468d6a5f5b0d380))
* **deps:** update github/codeql-action action to v4.31.2 ([a6f56c7](https://github.com/grafana/wait-for-github/commit/a6f56c75e21cc7e5ad0cc0be9dd3740696ca2b23))
* **deps:** update golang docker tag to v1.24.6 ([fa5fc07](https://github.com/grafana/wait-for-github/commit/fa5fc0759d235d35cbad8a5b9f91723653346840))
* **deps:** update golang docker tag to v1.25.0 ([7d074a5](https://github.com/grafana/wait-for-github/commit/7d074a52332078150973f255cc0289621f9ca248))
* **deps:** update golang docker tag to v1.25.1 ([41f9926](https://github.com/grafana/wait-for-github/commit/41f992637e43262a1e95222d684ecd97663ed16e))
* **deps:** update golang docker tag to v1.25.4 ([4666bf2](https://github.com/grafana/wait-for-github/commit/4666bf2e4b60f324327f3b060e4e3dea91b508ff))
* **deps:** update golang:1.25.1-alpine3.21 docker digest to 331bde4 ([b8230eb](https://github.com/grafana/wait-for-github/commit/b8230ebbca58a0eb2fb97bf63f4ec3fc14083575))
* **deps:** update golang:1.25.1-alpine3.21 docker digest to a887c10 ([767ecb5](https://github.com/grafana/wait-for-github/commit/767ecb5257421ed27a4406d2015a4e8d2e07b200))
* **deps:** update golang:1.25.2-alpine3.21 docker digest to 0134653 ([8df6d15](https://github.com/grafana/wait-for-github/commit/8df6d15cad7d49fc0120e22188410b669e62a12b))
* **deps:** update golang:1.25.2-alpine3.21 docker digest to 0ae17b3 ([547aedc](https://github.com/grafana/wait-for-github/commit/547aedc1008b48f4dc0c8cf0d2804a2635444606))
* **deps:** update golang:1.25.2-alpine3.21 docker digest to 7300a8d ([a8db15f](https://github.com/grafana/wait-for-github/commit/a8db15f1a1f35cf16ae344addc625a0dcf9013da))
* **deps:** update golangci/golangci-lint-action action to v9 ([1bc19ae](https://github.com/grafana/wait-for-github/commit/1bc19ae1015a3e4763959c9b8557a935e1a400b2))
* **deps:** update googleapis/release-please-action action to v4.3.0 ([ed6f167](https://github.com/grafana/wait-for-github/commit/ed6f167e6b15d2fac6642c2dda7fc04345ef09ba))
* **deps:** update googleapis/release-please-action action to v4.4.0 ([ceb90d7](https://github.com/grafana/wait-for-github/commit/ceb90d71139337492188860c4f27ca3bc82dcd4d))
* **deps:** update grafana/shared-workflows digest to b483872 ([3b77f43](https://github.com/grafana/wait-for-github/commit/3b77f4396f66565d6c502d22dcaaf1b99255cdea))
* **deps:** update grafana/shared-workflows digest to b483872 ([7d790d8](https://github.com/grafana/wait-for-github/commit/7d790d8a39b28788449fbf482047b69f17c8f5f7))
* **deps:** update grafana/shared-workflows/ action to ([7ab1815](https://github.com/grafana/wait-for-github/commit/7ab1815bf69c46d6a8834c4d98ec933ab1642153))
* **deps:** update grafana/shared-workflows/ action to ([09af118](https://github.com/grafana/wait-for-github/commit/09af11815df6e8aed64f00bfdbf4f324d05b532d))
* **deps:** update grafana/shared-workflows/ action to ([8a1cb77](https://github.com/grafana/wait-for-github/commit/8a1cb77ee5e1ffb9a32aa9f0c3714302c422e6bd))
* **deps:** update grafana/shared-workflows/ action to ([56852a1](https://github.com/grafana/wait-for-github/commit/56852a119d584cf23180899330ec1b8201f86520))
* **deps:** update grafana/shared-workflows/ action to ([c1e9ff6](https://github.com/grafana/wait-for-github/commit/c1e9ff68d070a7a8608137952f8ec8dad6590425))
* **deps:** update grafana/shared-workflows/ action to ([4f6e203](https://github.com/grafana/wait-for-github/commit/4f6e20377d8bbf1239c4c06282d951fde9e8f8af))
* **deps:** update grafana/shared-workflows/ action to ([989743d](https://github.com/grafana/wait-for-github/commit/989743da074269db7b8ac21fa7d443d56c703841))
* **deps:** update grafana/shared-workflows/ action to ([7d36e20](https://github.com/grafana/wait-for-github/commit/7d36e2090b9bc9e802c802fa0a00e4bbe7a8fe8a))
* **deps:** update grafana/shared-workflows/build-push-to-dockerhub action to v0.2.0 ([03d6ae9](https://github.com/grafana/wait-for-github/commit/03d6ae9cd81ef105529c8eb9f829ed26b39e5a6c))
* **deps:** update grafana/shared-workflows/build-push-to-dockerhub action to v0.3.0 ([3e1b677](https://github.com/grafana/wait-for-github/commit/3e1b6771e8f0357653458cefeb44fd043f7ec24b))
* **deps:** update grafana/shared-workflows/lint-pr-title action to v1.2.1 ([2559a40](https://github.com/grafana/wait-for-github/commit/2559a40c57e5bc8e0bc0bf6ca9a60a2b804e938f))
* **deps:** update module github.com/google/go-github/v52 to v73 ([55309e0](https://github.com/grafana/wait-for-github/commit/55309e0ced1adad78fcbfb2e97132cf5907edde0))
* **deps:** update module github.com/google/go-github/v52 to v73 ([aea95e8](https://github.com/grafana/wait-for-github/commit/aea95e8b198eafca361af7d1c838095af86f9be5))
* **deps:** update module github.com/urfave/cli/v2 to v3 ([10912c3](https://github.com/grafana/wait-for-github/commit/10912c3af5cefc64f8b3fe612cf07df2aab564f4))
* disable unnecessary logging again ([e81c183](https://github.com/grafana/wait-for-github/commit/e81c183b6994be58e724b5c69ed02c2bfe7f911d))
* go mod tidy and manually update v52 refs to v73 ([42e850f](https://github.com/grafana/wait-for-github/commit/42e850fb18f8e37b1d7280a66e1bccf728c05695))
* switch from dependabot to renovate ([670c965](https://github.com/grafana/wait-for-github/commit/670c96543289db9bde969d482d85c10400d93195))
* update lint-pr-title to v1.2.0 ([a8e571f](https://github.com/grafana/wait-for-github/commit/a8e571f16ed4252fca002b226182744ad648cb25))
* use cli/v3 within the code ([7c0e22d](https://github.com/grafana/wait-for-github/commit/7c0e22d369999def7b648bf9fee24584ea673cee))

## [1.1.1](https://github.com/grafana/wait-for-github/compare/v1.1.0...v1.1.1) (2025-03-11)


### 🤖 Continuous Integration

* fix release-please output and context ([7622ff3](https://github.com/grafana/wait-for-github/commit/7622ff32aec3acf85b12093331b0aa34608c1647))

## [1.1.0](https://github.com/grafana/wait-for-github/compare/v1.0.0...v1.1.0) (2025-03-11)


### 🎉 Features

* add advanced codeql workflow ([e0854ff](https://github.com/grafana/wait-for-github/commit/e0854ffdac35c33a82c3401cd898bdd962d562c2))
* add option to ignore specific checks ([a4812a5](https://github.com/grafana/wait-for-github/commit/a4812a530c146753b2cd19db98ab020cbfc3b26d))
* **ci:** add `ci list` subcommand to list CI checks ([0239f23](https://github.com/grafana/wait-for-github/commit/0239f23b0729b1ebf2d76786e39a206df2618684))
* **ci:** add release-please and prepare project for versioning ([425a4f9](https://github.com/grafana/wait-for-github/commit/425a4f9b3462906c5acc588b0866b3e161ede170))
* **ci:** updated GetCIStatus to use GraphQL API for CI status checks ([7151b52](https://github.com/grafana/wait-for-github/commit/7151b52a53becb98caf329b3c4e9d6af38abb521))
* **logs:** migrate logging to slog for consistent and structured logging ([74b442c](https://github.com/grafana/wait-for-github/commit/74b442c6a7fbaaeb529ccf6176a3e54f4b61ed92))


### 🐛 Bug Fixes

* **ci:** build docker image on tags ([4e6f21b](https://github.com/grafana/wait-for-github/commit/4e6f21b1ed14d1ee8284f4f917153bd541342394))
* **ci:** remove recheckInterval from Check interface and downstream logs ([90885c0](https://github.com/grafana/wait-for-github/commit/90885c0b95bf3b87d7c85ae47b5e93fa99c4f50c)), closes [#67](https://github.com/grafana/wait-for-github/issues/67)
* **ci:** wait for checks too when waiting for all CI ([792e911](https://github.com/grafana/wait-for-github/commit/792e911567a8dba152d4e9fe8e67923fc3a73547))
* use the correct version ([1ecdc2a](https://github.com/grafana/wait-for-github/commit/1ecdc2a7737f509002fc632f96522d92cb727b9d))


### 📝 Documentation

* document permissions required for token ([2969055](https://github.com/grafana/wait-for-github/commit/29690556b747e8f373cb7d267c5bb573db022712)), closes [#71](https://github.com/grafana/wait-for-github/issues/71)
* **permissions:** document `actions:read` permission required for counts ([4ea234a](https://github.com/grafana/wait-for-github/commit/4ea234a652eb509aec811e07516ffcf644377974))


### 🏗️ Build System

* **deps:** bump actions/checkout from 4.1.2 to 4.1.3 ([9e80517](https://github.com/grafana/wait-for-github/commit/9e805174e59f56d4b62dfd617217c60f85923ca0))
* **deps:** bump actions/checkout from 4.1.3 to 4.1.4 ([42ab75c](https://github.com/grafana/wait-for-github/commit/42ab75c3c37dae87125e8588252ac4d5f35d6016))
* **deps:** bump actions/checkout from 4.1.4 to 4.1.5 ([#137](https://github.com/grafana/wait-for-github/issues/137)) ([632f504](https://github.com/grafana/wait-for-github/commit/632f504857f55fe7b6899c494d2d3c3fdd8e11db))
* **deps:** bump actions/checkout from 4.1.5 to 4.1.6 ([13d652d](https://github.com/grafana/wait-for-github/commit/13d652d529b4a3a85afb9fe99657c74983fc9ae4))
* **deps:** bump actions/checkout from 4.1.6 to 4.1.7 ([e00a8f8](https://github.com/grafana/wait-for-github/commit/e00a8f80f8495fbbb8d6afd51130d65321a7fa4a))
* **deps:** bump actions/checkout from 4.1.7 to 4.2.0 ([#166](https://github.com/grafana/wait-for-github/issues/166)) ([be3d4fd](https://github.com/grafana/wait-for-github/commit/be3d4fd6ae6105d28e332630c5c81de036a4ab31))
* **deps:** bump actions/checkout from 4.2.0 to 4.2.1 ([e804e2c](https://github.com/grafana/wait-for-github/commit/e804e2ca32774bc6a42962e03fe4f9c9b7d8d67b))
* **deps:** bump actions/checkout from 4.2.1 to 4.2.2 ([956b8ba](https://github.com/grafana/wait-for-github/commit/956b8ba1178e74b1f82067b6437381c6964729d5))
* **deps:** bump actions/setup-go from 5.0.0 to 5.0.1 ([#133](https://github.com/grafana/wait-for-github/issues/133)) ([d63b1d8](https://github.com/grafana/wait-for-github/commit/d63b1d8ce7e1a4ee595108ee15c8a263b4e8e496))
* **deps:** bump actions/setup-go from 5.0.1 to 5.0.2 ([#149](https://github.com/grafana/wait-for-github/issues/149)) ([d5feb42](https://github.com/grafana/wait-for-github/commit/d5feb4252245c6265f1b63be4bbca9a2a2ebe63a))
* **deps:** bump actions/setup-go from 5.0.2 to 5.1.0 ([f417a75](https://github.com/grafana/wait-for-github/commit/f417a75f12149eba9ed0a6e505df81064c4196d3))
* **deps:** bump actions/setup-go from 5.1.0 to 5.2.0 ([26e624d](https://github.com/grafana/wait-for-github/commit/26e624d7f924c0e10591f2f075efcaac62294eb5))
* **deps:** bump actions/setup-go from 5.2.0 to 5.3.0 ([28ef579](https://github.com/grafana/wait-for-github/commit/28ef5794264b0121bd0cec1aa8c69e1956c1fe27))
* **deps:** bump docker/setup-buildx-action from 3.3.0 to 3.4.0 ([#148](https://github.com/grafana/wait-for-github/issues/148)) ([366878a](https://github.com/grafana/wait-for-github/commit/366878a4d29ecca798a499ca01ba48dbe6f1b7ca))
* **deps:** bump docker/setup-buildx-action from 3.4.0 to 3.5.0 ([#152](https://github.com/grafana/wait-for-github/issues/152)) ([e481c3d](https://github.com/grafana/wait-for-github/commit/e481c3d62cfe0ed6cae46c1e693ee1049fc5c386))
* **deps:** bump docker/setup-buildx-action from 3.5.0 to 3.6.1 ([#155](https://github.com/grafana/wait-for-github/issues/155)) ([7483bf8](https://github.com/grafana/wait-for-github/commit/7483bf84a8b3d6dff6a34e2e860692bd9e0e08fe))
* **deps:** bump docker/setup-buildx-action from 3.6.1 to 3.7.1 ([551d745](https://github.com/grafana/wait-for-github/commit/551d745365d5de13d04e8c5e1b989b7712161a36))
* **deps:** bump docker/setup-buildx-action from 3.7.1 to 3.8.0 ([0d74e4d](https://github.com/grafana/wait-for-github/commit/0d74e4df321aa688fc28b27fe210fcf6a583581f))
* **deps:** bump docker/setup-buildx-action from 3.8.0 to 3.9.0 ([421d4cc](https://github.com/grafana/wait-for-github/commit/421d4ccf7f5fa30527c8a671977cc44d5ce0539a))
* **deps:** bump docker/setup-buildx-action from 3.9.0 to 3.10.0 ([b6ca17b](https://github.com/grafana/wait-for-github/commit/b6ca17b55624f12d5bd3c2012d3362bb97d93446))
* **deps:** bump github.com/bradleyfalzon/ghinstallation/v2 ([d09698a](https://github.com/grafana/wait-for-github/commit/d09698a3c62345e4d3a160afdf75ef29fbbb604e))
* **deps:** bump github.com/bradleyfalzon/ghinstallation/v2 ([6d9f32d](https://github.com/grafana/wait-for-github/commit/6d9f32df6f5af0da83950cf90955aedb881ecab5))
* **deps:** bump github.com/bradleyfalzon/ghinstallation/v2 ([d87fd60](https://github.com/grafana/wait-for-github/commit/d87fd603c62061afabf12c12083062b3b07a98db))
* **deps:** bump github.com/bradleyfalzon/ghinstallation/v2 ([8fd2897](https://github.com/grafana/wait-for-github/commit/8fd2897bc5d190a39a18a747e95376346943f597))
* **deps:** bump github.com/bradleyfalzon/ghinstallation/v2 ([811f52a](https://github.com/grafana/wait-for-github/commit/811f52a04cc5f7d4de7b0e92c6cdce71fbf8b977))
* **deps:** bump github.com/bradleyfalzon/ghinstallation/v2 ([2d2cf83](https://github.com/grafana/wait-for-github/commit/2d2cf8326e4b1addaedddb189e1b4817ecbc6b11))
* **deps:** bump github.com/bradleyfalzon/ghinstallation/v2 ([13ca927](https://github.com/grafana/wait-for-github/commit/13ca9278f445a73d1d96bdb1322c6a6c9049b2d1))
* **deps:** bump github.com/bradleyfalzon/ghinstallation/v2 ([#140](https://github.com/grafana/wait-for-github/issues/140)) ([b29115f](https://github.com/grafana/wait-for-github/commit/b29115ff3ff9108e03d737f552609845e7d83c75))
* **deps:** bump github.com/bradleyfalzon/ghinstallation/v2 from 2.3.0 to 2.4.0 ([#37](https://github.com/grafana/wait-for-github/issues/37)) ([f982403](https://github.com/grafana/wait-for-github/commit/f9824036b10f470bdf85d2f99c35472965c43875))
* **deps:** bump github.com/bradleyfalzon/ghinstallation/v2 from 2.8.0 to 2.9.0 ([#106](https://github.com/grafana/wait-for-github/issues/106)) ([c22ac53](https://github.com/grafana/wait-for-github/commit/c22ac53e892927e904f0dcaf8a541020f3c3e5d2))
* **deps:** bump github.com/bradleyfalzon/ghinstallation/v2 from 2.9.0 to 2.10.0 ([#120](https://github.com/grafana/wait-for-github/issues/120)) ([a07a5f7](https://github.com/grafana/wait-for-github/commit/a07a5f70f67a76e5f85a7677c1b29be362ee8dc4))
* **deps:** bump github.com/fatih/color from 1.16.0 to 1.18.0 ([06b71ee](https://github.com/grafana/wait-for-github/commit/06b71ee2b4bece2be7d224c67001e1c989758ff2))
* **deps:** bump github.com/golang-jwt/jwt/v4 from 4.5.0 to 4.5.1 ([e853537](https://github.com/grafana/wait-for-github/commit/e8535370f5cd902578861aa57f16115f3ea136fc))
* **deps:** bump github.com/hashicorp/go-retryablehttp ([4035a1b](https://github.com/grafana/wait-for-github/commit/4035a1b36a01882581cbaa68c7ff0eac54196a3f))
* **deps:** bump github.com/hashicorp/go-retryablehttp ([f73a46e](https://github.com/grafana/wait-for-github/commit/f73a46e0845d0662558ee86ac5456d3ada490e82))
* **deps:** bump github.com/hashicorp/go-retryablehttp ([3a20e64](https://github.com/grafana/wait-for-github/commit/3a20e6400811e32ac7baf197285ac5946bfa25bc))
* **deps:** bump github.com/hashicorp/go-retryablehttp ([410b791](https://github.com/grafana/wait-for-github/commit/410b791d4d6e3e24710dad75cf45336b67bf32b3))
* **deps:** bump github.com/migueleliasweb/go-github-mock ([20a067d](https://github.com/grafana/wait-for-github/commit/20a067d75c9ab6d9659b52ec69b68e27f013fe0e))
* **deps:** bump github.com/migueleliasweb/go-github-mock ([f2243cb](https://github.com/grafana/wait-for-github/commit/f2243cbaa222a92c439327211d6fd6f77fde2165))
* **deps:** bump github.com/migueleliasweb/go-github-mock ([edc02d9](https://github.com/grafana/wait-for-github/commit/edc02d930587b0704e9771d855851147c1585ed8))
* **deps:** bump github.com/migueleliasweb/go-github-mock ([8740ac8](https://github.com/grafana/wait-for-github/commit/8740ac8ad5cfd5a08bb99d12d845a9b71720cfc6))
* **deps:** bump github.com/migueleliasweb/go-github-mock ([4f32379](https://github.com/grafana/wait-for-github/commit/4f3237945ad17914c1dd8e48609e9be62046c711))
* **deps:** bump github.com/migueleliasweb/go-github-mock ([8768636](https://github.com/grafana/wait-for-github/commit/8768636773729dc5543f491a8b8266d1f51c3c50))
* **deps:** bump github.com/migueleliasweb/go-github-mock ([#150](https://github.com/grafana/wait-for-github/issues/150)) ([2f94898](https://github.com/grafana/wait-for-github/commit/2f94898f91618c5cdd3e4aaa87e4823834a12d36))
* **deps:** bump github.com/migueleliasweb/go-github-mock ([#160](https://github.com/grafana/wait-for-github/issues/160)) ([6cc8850](https://github.com/grafana/wait-for-github/commit/6cc88504a81af5b8684faca1040760259b2f3cef))
* **deps:** bump github.com/migueleliasweb/go-github-mock ([#45](https://github.com/grafana/wait-for-github/issues/45)) ([9c81b86](https://github.com/grafana/wait-for-github/commit/9c81b86bc296db1765a89fae687063f9aaf700a5))
* **deps:** bump github.com/migueleliasweb/go-github-mock from 0.0.22 to 0.0.23 ([#116](https://github.com/grafana/wait-for-github/issues/116)) ([de539ea](https://github.com/grafana/wait-for-github/commit/de539eab4d93937ff0b9f36f8c3c9c7dbfcd6959))
* **deps:** bump github.com/sirupsen/logrus from 1.9.0 to 1.9.1 ([2459eb4](https://github.com/grafana/wait-for-github/commit/2459eb4b5a31a35e1479a24b2b1d130b9150019d))
* **deps:** bump github.com/sirupsen/logrus from 1.9.1 to 1.9.2 ([ffa0b7b](https://github.com/grafana/wait-for-github/commit/ffa0b7b742efafbdcb18e51fa116d009e18db81d))
* **deps:** bump github.com/sirupsen/logrus from 1.9.2 to 1.9.3 ([1cf3b62](https://github.com/grafana/wait-for-github/commit/1cf3b62cfe918aa6b85554d3386a0f58e939a620))
* **deps:** bump github.com/stretchr/testify from 1.8.2 to 1.8.3 ([#44](https://github.com/grafana/wait-for-github/issues/44)) ([2c50906](https://github.com/grafana/wait-for-github/commit/2c50906cf3dc859cac5e5de84d9f8d565e9b8d76))
* **deps:** bump github.com/stretchr/testify from 1.8.3 to 1.8.4 ([545387b](https://github.com/grafana/wait-for-github/commit/545387b75ddfb8870acb70f48cfaa896feee9da3))
* **deps:** bump github.com/stretchr/testify from 1.8.4 to 1.9.0 ([#117](https://github.com/grafana/wait-for-github/issues/117)) ([4b1f11b](https://github.com/grafana/wait-for-github/commit/4b1f11b439b402889e13e8720e4d86977e164b38))
* **deps:** bump github.com/stretchr/testify from 1.9.0 to 1.10.0 ([d7a987d](https://github.com/grafana/wait-for-github/commit/d7a987d2ada3bd56b22c9cea4194b9f53ffc4556))
* **deps:** bump github.com/urfave/cli/v2 from 2.25.1 to 2.25.2 ([#38](https://github.com/grafana/wait-for-github/issues/38)) ([3b1b2a3](https://github.com/grafana/wait-for-github/commit/3b1b2a3e04eec0f0f5070f971e558774d1a36f8c))
* **deps:** bump github.com/urfave/cli/v2 from 2.25.2 to 2.25.3 ([ccbfd0c](https://github.com/grafana/wait-for-github/commit/ccbfd0c586fb19d423d87f9f49c456b05ae2aef9))
* **deps:** bump github.com/urfave/cli/v2 from 2.25.3 to 2.25.4 ([#46](https://github.com/grafana/wait-for-github/issues/46)) ([7934adc](https://github.com/grafana/wait-for-github/commit/7934adcc1c3259bebf29776ef6e344fa39d0a020))
* **deps:** bump github.com/urfave/cli/v2 from 2.25.4 to 2.25.5 ([4e27fe7](https://github.com/grafana/wait-for-github/commit/4e27fe7f8fcbf88e9d71f905f761b1637b08c6eb))
* **deps:** bump github.com/urfave/cli/v2 from 2.25.5 to 2.25.6 ([33a093f](https://github.com/grafana/wait-for-github/commit/33a093f752f198db005beabe81cc9c498c9ede22))
* **deps:** bump github.com/urfave/cli/v2 from 2.25.6 to 2.25.7 ([bfd350f](https://github.com/grafana/wait-for-github/commit/bfd350f11c6c8f04d2b1301c2749e780f7030786))
* **deps:** bump github.com/urfave/cli/v2 from 2.25.7 to 2.26.0 ([#102](https://github.com/grafana/wait-for-github/issues/102)) ([d150367](https://github.com/grafana/wait-for-github/commit/d15036718d2bc40a02e5f8ae89c9756d955340ac))
* **deps:** bump github.com/urfave/cli/v2 from 2.26.0 to 2.27.1 ([#105](https://github.com/grafana/wait-for-github/issues/105)) ([48248d8](https://github.com/grafana/wait-for-github/commit/48248d8543d36edd841b2a8e82d2d75a992278f4))
* **deps:** bump github.com/urfave/cli/v2 from 2.27.1 to 2.27.2 ([#128](https://github.com/grafana/wait-for-github/issues/128)) ([876558d](https://github.com/grafana/wait-for-github/commit/876558d4fa98cf8502b237bdb95c30aa83e3718f))
* **deps:** bump github.com/urfave/cli/v2 from 2.27.2 to 2.27.3 ([#151](https://github.com/grafana/wait-for-github/issues/151)) ([9369d25](https://github.com/grafana/wait-for-github/commit/9369d257c6d2c5beed6b8b0792f391e95edf5d45))
* **deps:** bump github.com/urfave/cli/v2 from 2.27.3 to 2.27.4 ([5bd3943](https://github.com/grafana/wait-for-github/commit/5bd3943b315b48d34db11273f1d3d006a4ac7aa4))
* **deps:** bump github.com/urfave/cli/v2 from 2.27.4 to 2.27.5 ([d50b348](https://github.com/grafana/wait-for-github/commit/d50b3489a6b738e03417e2547275b082b69ffd29))
* **deps:** bump github.com/urfave/cli/v2 from 2.27.5 to 2.27.6 ([a9d8cae](https://github.com/grafana/wait-for-github/commit/a9d8cae373f8951a1ad1972b1bafb2b1ac562531))
* **deps:** bump github/codeql-action from 3.28.10 to 3.28.11 ([46257bd](https://github.com/grafana/wait-for-github/commit/46257bd66ed2f39ce58c1b7ee43f37308a973380))
* **deps:** bump github/codeql-action from 3.28.9 to 3.28.10 ([49c983c](https://github.com/grafana/wait-for-github/commit/49c983ca1daa1cb7ce4abbd26bbed2defa33785b))
* **deps:** bump golang from 1.20.2-alpine3.17 to 1.20.3-alpine3.17 ([609ca3e](https://github.com/grafana/wait-for-github/commit/609ca3e4bb381194cce3ac7eafcb6abff99e0fc1))
* **deps:** bump golang from 1.20.3-alpine3.17 to 1.20.4-alpine3.17 ([aa36d79](https://github.com/grafana/wait-for-github/commit/aa36d7928176a6411856f7f013b54bb90b57218f))
* **deps:** bump golang from 1.20.4-alpine3.17 to 1.20.5-alpine3.17 ([4edeb6e](https://github.com/grafana/wait-for-github/commit/4edeb6e6b268ebbb08a7b7bfc98a48ef4423cf51))
* **deps:** bump golang from 1.20.5-alpine3.17 to 1.20.6-alpine3.17 ([462cbfb](https://github.com/grafana/wait-for-github/commit/462cbfb8e21fcd1e92af6ff7e06993ff35fd5dd9))
* **deps:** bump golang from 1.20.6-alpine3.17 to 1.20.7-alpine3.17 ([#68](https://github.com/grafana/wait-for-github/issues/68)) ([2b679f8](https://github.com/grafana/wait-for-github/commit/2b679f86fe57a4f5a147dc1cc0f22889a93f213d))
* **deps:** bump golang from 1.20.7-alpine3.17 to 1.21.0-alpine3.17 ([4317845](https://github.com/grafana/wait-for-github/commit/4317845795cfe8e38212b59866e6ef8b454452f9))
* **deps:** bump golang from 1.21.0-alpine3.17 to 1.21.1-alpine3.17 ([4f6460b](https://github.com/grafana/wait-for-github/commit/4f6460be0ad0f7938c80ba044564113c9ff8a008))
* **deps:** bump golang from 1.21.1-alpine3.17 to 1.21.2-alpine3.17 ([29c31fd](https://github.com/grafana/wait-for-github/commit/29c31fdc879eacd0b430585e2071012b0cb7ada5))
* **deps:** bump golang from 1.21.2-alpine3.17 to 1.21.3-alpine3.17 ([e96e6ac](https://github.com/grafana/wait-for-github/commit/e96e6aca385e4f24be2233a16b2a571e9b352012))
* **deps:** bump golang from 1.21.3-alpine3.17 to 1.21.4-alpine3.17 ([#96](https://github.com/grafana/wait-for-github/issues/96)) ([8653ac9](https://github.com/grafana/wait-for-github/commit/8653ac95b29d7eb1ac631709b328b7fcaf241601))
* **deps:** bump golang from 1.21.4-alpine3.17 to 1.21.5-alpine3.17 ([#103](https://github.com/grafana/wait-for-github/issues/103)) ([1d4d7cc](https://github.com/grafana/wait-for-github/commit/1d4d7cc0773aa44d0711fd98b89ff7416a7b6b5d))
* **deps:** bump golang from 1.21.5-alpine to 1.21.6-alpine ([#111](https://github.com/grafana/wait-for-github/issues/111)) ([56450af](https://github.com/grafana/wait-for-github/commit/56450af2468227039e44cdd51ba9f0ad17fe7fe8))
* **deps:** bump golang from 1.21.6-alpine to 1.21.7-alpine ([#112](https://github.com/grafana/wait-for-github/issues/112)) ([2a4bfa5](https://github.com/grafana/wait-for-github/commit/2a4bfa596a5dc2ca2d43f29ed93d57aaaa8f6126))
* **deps:** bump golang from 1.21.7-alpine to 1.22.0-alpine ([#113](https://github.com/grafana/wait-for-github/issues/113)) ([3c557af](https://github.com/grafana/wait-for-github/commit/3c557af525b394e6cf205134632b69a86e1059b1))
* **deps:** bump golang from 1.22.0-alpine to 1.22.1-alpine ([#119](https://github.com/grafana/wait-for-github/issues/119)) ([3981ab6](https://github.com/grafana/wait-for-github/commit/3981ab6d4e31b5280dd58018ad103148293b2d1d))
* **deps:** bump golang from 1.22.1-alpine to 1.22.2-alpine ([#121](https://github.com/grafana/wait-for-github/issues/121)) ([1582e8e](https://github.com/grafana/wait-for-github/commit/1582e8ee440cd776c8fe260054d7a95fb8f25124))
* **deps:** bump golang from 1.22.2-alpine to 1.22.3-alpine ([#134](https://github.com/grafana/wait-for-github/issues/134)) ([350fd54](https://github.com/grafana/wait-for-github/commit/350fd54216c8b24af3beb7d294a4d80244550167))
* **deps:** bump golang from 1.22.3-alpine to 1.22.4-alpine ([#141](https://github.com/grafana/wait-for-github/issues/141)) ([28472bf](https://github.com/grafana/wait-for-github/commit/28472bf188645b56202de4391d8a47cf470a7fe7))
* **deps:** bump golang from 1.22.4-alpine to 1.22.5-alpine ([#146](https://github.com/grafana/wait-for-github/issues/146)) ([42a3993](https://github.com/grafana/wait-for-github/commit/42a3993e8c4e33cad11884291a4587ad3a745354))
* **deps:** bump golang from 1.22.5-alpine to 1.22.6-alpine ([495e5ec](https://github.com/grafana/wait-for-github/commit/495e5ec6788c4ed9e2bc5953439067514a4b577f))
* **deps:** bump golang from 1.22.6-alpine to 1.23.0-alpine ([a627778](https://github.com/grafana/wait-for-github/commit/a627778756cb26e01b313a650c8c9e60403d7f22))
* **deps:** bump golang from 1.23.0-alpine to 1.23.1-alpine ([#163](https://github.com/grafana/wait-for-github/issues/163)) ([ea7ee72](https://github.com/grafana/wait-for-github/commit/ea7ee72db3c4faf3ba29136a04c9db9d4b5b9206))
* **deps:** bump golang from 1.23.1-alpine to 1.23.2-alpine ([b5499cc](https://github.com/grafana/wait-for-github/commit/b5499ccc18457ac2232e9ccfeaca535a4bcf6c5a))
* **deps:** bump golang from 1.23.2-alpine to 1.23.3-alpine ([0ed85bc](https://github.com/grafana/wait-for-github/commit/0ed85bc1715bdcaa77417a37f32b25c05082f5a6))
* **deps:** bump golang from 1.23.3-alpine to 1.23.4-alpine ([e9866d5](https://github.com/grafana/wait-for-github/commit/e9866d5b33ea6ec6141798bad13e7eb612219b1b))
* **deps:** bump golang from 1.23.4-alpine to 1.23.5-alpine ([e3ce73d](https://github.com/grafana/wait-for-github/commit/e3ce73dddf7b4138d07f06eedc45ba4f9b0b23de))
* **deps:** bump golang from 1.23.5-alpine to 1.23.6-alpine ([36e85a0](https://github.com/grafana/wait-for-github/commit/36e85a06f9c1b3671870df18b08653213c0ab804))
* **deps:** bump golang from 1.23.6-alpine to 1.24.0-alpine ([794b48d](https://github.com/grafana/wait-for-github/commit/794b48d02404fe92350d6cd231555faab495ca4d))
* **deps:** bump golang from 1.24.0-alpine3.21 to 1.24.1-alpine3.21 ([1bb8bff](https://github.com/grafana/wait-for-github/commit/1bb8bff46809c598537e37782752dfb398893d9f))
* **deps:** bump golang.org/x/crypto from 0.18.0 to 0.31.0 ([08a8564](https://github.com/grafana/wait-for-github/commit/08a85649982aa96289cff51fa408d048d7e74b9c))
* **deps:** bump golang.org/x/oauth2 from 0.10.0 to 0.11.0 ([35e93b2](https://github.com/grafana/wait-for-github/commit/35e93b230a2daaba33bed03bfa181c18ccd5017a))
* **deps:** bump golang.org/x/oauth2 from 0.11.0 to 0.12.0 ([5b8c54b](https://github.com/grafana/wait-for-github/commit/5b8c54bda1592d0ee34aff9546b496eb997e376f))
* **deps:** bump golang.org/x/oauth2 from 0.12.0 to 0.13.0 ([7002c25](https://github.com/grafana/wait-for-github/commit/7002c25480c5526bcbfc9aaf37e71bf47012ca20))
* **deps:** bump golang.org/x/oauth2 from 0.13.0 to 0.14.0 ([6cdda82](https://github.com/grafana/wait-for-github/commit/6cdda82b3f0ab77b0530a9d13df6bfab2d87581f))
* **deps:** bump golang.org/x/oauth2 from 0.14.0 to 0.15.0 ([#101](https://github.com/grafana/wait-for-github/issues/101)) ([a10ad9f](https://github.com/grafana/wait-for-github/commit/a10ad9f00f1ba6423641446567c3702117d003c1))
* **deps:** bump golang.org/x/oauth2 from 0.15.0 to 0.16.0 ([#107](https://github.com/grafana/wait-for-github/issues/107)) ([c5ccf65](https://github.com/grafana/wait-for-github/commit/c5ccf658cfdddb815f1291e56dce66803b010ca3))
* **deps:** bump golang.org/x/oauth2 from 0.16.0 to 0.17.0 ([#114](https://github.com/grafana/wait-for-github/issues/114)) ([6fed677](https://github.com/grafana/wait-for-github/commit/6fed6776bd25768ae9f4364e84b9fc3cdc21299d))
* **deps:** bump golang.org/x/oauth2 from 0.17.0 to 0.18.0 ([#118](https://github.com/grafana/wait-for-github/issues/118)) ([f947226](https://github.com/grafana/wait-for-github/commit/f9472267cca8e7e0ba0d1bfe08a61b049a7eff6e))
* **deps:** bump golang.org/x/oauth2 from 0.18.0 to 0.19.0 ([#122](https://github.com/grafana/wait-for-github/issues/122)) ([cebd0eb](https://github.com/grafana/wait-for-github/commit/cebd0eb80c81179838ae6416a25b09dad2d54f39))
* **deps:** bump golang.org/x/oauth2 from 0.19.0 to 0.20.0 ([#131](https://github.com/grafana/wait-for-github/issues/131)) ([0d7fd18](https://github.com/grafana/wait-for-github/commit/0d7fd1870e756de48c5ccf3ac000e9618d093d54))
* **deps:** bump golang.org/x/oauth2 from 0.20.0 to 0.21.0 ([#142](https://github.com/grafana/wait-for-github/issues/142)) ([64581aa](https://github.com/grafana/wait-for-github/commit/64581aa4fabf8a11daa6447f7eb2d656cf23cac6))
* **deps:** bump golang.org/x/oauth2 from 0.21.0 to 0.22.0 ([#154](https://github.com/grafana/wait-for-github/issues/154)) ([7fcb456](https://github.com/grafana/wait-for-github/commit/7fcb456bfe682c15258e97cfd318e718bc298c05))
* **deps:** bump golang.org/x/oauth2 from 0.22.0 to 0.23.0 ([e3796eb](https://github.com/grafana/wait-for-github/commit/e3796ebb8e84a93de59bdc75873c38ece6b26b62))
* **deps:** bump golang.org/x/oauth2 from 0.23.0 to 0.24.0 ([e9e1f53](https://github.com/grafana/wait-for-github/commit/e9e1f530a8cfa8d497ee8c912bff3b65a572047e))
* **deps:** bump golang.org/x/oauth2 from 0.24.0 to 0.25.0 ([6c35992](https://github.com/grafana/wait-for-github/commit/6c35992c82e9d1e51c982d9a1831b414c9a09da2))
* **deps:** bump golang.org/x/oauth2 from 0.25.0 to 0.26.0 ([dcb56fb](https://github.com/grafana/wait-for-github/commit/dcb56fbaf547043f20326ae18664e5c88333888e))
* **deps:** bump golang.org/x/oauth2 from 0.26.0 to 0.27.0 ([1477ddb](https://github.com/grafana/wait-for-github/commit/1477ddb355e38417164ee4f8e3a5e03ce2541329))
* **deps:** bump golang.org/x/oauth2 from 0.27.0 to 0.28.0 ([cf41969](https://github.com/grafana/wait-for-github/commit/cf41969124abb94d3f1ef661fb964ed0677684ca))
* **deps:** bump golang.org/x/oauth2 from 0.6.0 to 0.7.0 ([881e2bc](https://github.com/grafana/wait-for-github/commit/881e2bc64a58ca9b4aff0bdb54b5d9df9d1c35f2))
* **deps:** bump golang.org/x/oauth2 from 0.7.0 to 0.8.0 ([2418436](https://github.com/grafana/wait-for-github/commit/241843620527a62c225614808985dfd089c0676d))
* **deps:** bump golang.org/x/oauth2 from 0.8.0 to 0.9.0 ([23a0e98](https://github.com/grafana/wait-for-github/commit/23a0e98a78b8213440d608632aa41e3a507345fb))
* **deps:** bump golang.org/x/oauth2 from 0.9.0 to 0.10.0 ([a6429a3](https://github.com/grafana/wait-for-github/commit/a6429a3bcc69078e6736edadbd0621a97b4ed468))
* **deps:** bump golang.org/x/term from 0.29.0 to 0.30.0 ([37b16b2](https://github.com/grafana/wait-for-github/commit/37b16b22d5b960fe05cea83665d1367a253f8d88))
* **deps:** bump golang.org/x/text from 0.21.0 to 0.22.0 ([4f0f4ec](https://github.com/grafana/wait-for-github/commit/4f0f4eccffd33bf3ee5165d1643533e38f3e7736))
* **deps:** bump golang.org/x/text from 0.22.0 to 0.23.0 ([c9a5048](https://github.com/grafana/wait-for-github/commit/c9a5048c1a1be8a8b959a1a47847740181208661))
* **deps:** bump golangci/golangci-lint-action from 3 to 4 ([#115](https://github.com/grafana/wait-for-github/issues/115)) ([f2ba653](https://github.com/grafana/wait-for-github/commit/f2ba653c4887b758cc9f4a4d8fbdd693aff12040))
* **deps:** bump golangci/golangci-lint-action from 4.0.0 to 5.0.0 ([3b75029](https://github.com/grafana/wait-for-github/commit/3b7502981b2b6008c29312a443132d5b18c6e6a6))
* **deps:** bump golangci/golangci-lint-action from 5.0.0 to 5.3.0 ([#132](https://github.com/grafana/wait-for-github/issues/132)) ([7a03094](https://github.com/grafana/wait-for-github/commit/7a03094eccef539ab6ddb81a8e198a286221d204))
* **deps:** bump golangci/golangci-lint-action from 5.3.0 to 6.0.1 ([#136](https://github.com/grafana/wait-for-github/issues/136)) ([1275ebe](https://github.com/grafana/wait-for-github/commit/1275ebe506e1f13c80bbdbedc11712a0a2cda219))
* **deps:** bump golangci/golangci-lint-action from 6.0.1 to 6.1.0 ([#156](https://github.com/grafana/wait-for-github/issues/156)) ([989ff1b](https://github.com/grafana/wait-for-github/commit/989ff1b53f3f4319c1c47dfdd65b0ccc196447ec))
* **deps:** bump golangci/golangci-lint-action from 6.1.0 to 6.1.1 ([a758d3f](https://github.com/grafana/wait-for-github/commit/a758d3f12f8d9b92ddf75788cf088087008c451e))
* **deps:** bump golangci/golangci-lint-action from 6.1.1 to 6.2.0 ([a629460](https://github.com/grafana/wait-for-github/commit/a629460da9cd324e9c46c2a0968fe775e7f08066))
* **deps:** bump golangci/golangci-lint-action from 6.2.0 to 6.3.1 ([c2c2600](https://github.com/grafana/wait-for-github/commit/c2c26001a48c85c18ba4950c8edb7a8fcb4865c2))
* **deps:** bump golangci/golangci-lint-action from 6.3.1 to 6.5.0 ([006456a](https://github.com/grafana/wait-for-github/commit/006456a40b9fde65cfcf65637ae662a47c7bdee9))
* **deps:** bump googleapis/release-please-action from 4.1.3 to 4.1.4 ([9d25ea0](https://github.com/grafana/wait-for-github/commit/9d25ea0142775e093b076cae8fe8d6ee23ab59d4))
* **deps:** bump googleapis/release-please-action from 4.1.4 to 4.2.0 ([11a152d](https://github.com/grafana/wait-for-github/commit/11a152d13e62c5448fc6dc7d61864d9e3f9025c7))
* **deps:** update grafana/shared-workflows requirement to 402975d84dd3fac9ba690f994f412d0ee2f51cf4 ([4fcdc08](https://github.com/grafana/wait-for-github/commit/4fcdc082e16bfd0feca67aec8713638e0ecc1757))
* Use go 1.22 ([0070b8b](https://github.com/grafana/wait-for-github/commit/0070b8b6d072b2ed239e5ec7ee6ed0ce25d77456))


### 🤖 Continuous Integration

* Add ability to wait for specific checks ([bc471e8](https://github.com/grafana/wait-for-github/commit/bc471e84aaa4b2a3f86d73f3ed57b6a0d71a4028))
* don't persist github credentials ([3be3e8a](https://github.com/grafana/wait-for-github/commit/3be3e8a53384622dafab3a66af975fb4c37f1d45))
* Don't want forever when there are no statuses ([95af53a](https://github.com/grafana/wait-for-github/commit/95af53a4f1878b2a4f2522dae8aa4fa6f6012257))
* fix lints picked up by zizmor ([c0a9cbf](https://github.com/grafana/wait-for-github/commit/c0a9cbf033448dd2067d6aedf70d30f2acdc38a1))
* Reference third party actions by SHA ([eef2f44](https://github.com/grafana/wait-for-github/commit/eef2f44d0358ee03ed70a902b0d38569461745f4))
* trigger codeql workflow by ready_for_review event ([34c0ffa](https://github.com/grafana/wait-for-github/commit/34c0ffa38cfda8dcb3f13857439784b2b2b49b19))


### 🔧 Miscellaneous Chores

* **action:** switch to a composite action ([0644eba](https://github.com/grafana/wait-for-github/commit/0644eba3bf54b2d9b5f672b0953a38bd2ef00a9c))
* fix go version in go.mod ([98f3f6f](https://github.com/grafana/wait-for-github/commit/98f3f6fe4dba9ca67ac7d4cdfd802e2738c86479))
* **main:** release wait-for-github 1.0.0 ([41b10b4](https://github.com/grafana/wait-for-github/commit/41b10b4bc1b83ada3e0af38b1e64abef3f314cfb))
* Replace drone pipelines with GHA workflows ([#110](https://github.com/grafana/wait-for-github/issues/110)) ([071efdb](https://github.com/grafana/wait-for-github/commit/071efdb13d2729724a2c72bb9bf6d07810383a00))

## 1.0.0 (2025-03-05)


### 🎉 Features

* add advanced codeql workflow ([e0854ff](https://github.com/grafana/wait-for-github/commit/e0854ffdac35c33a82c3401cd898bdd962d562c2))
* add option to ignore specific checks ([a4812a5](https://github.com/grafana/wait-for-github/commit/a4812a530c146753b2cd19db98ab020cbfc3b26d))
* **ci:** add `ci list` subcommand to list CI checks ([0239f23](https://github.com/grafana/wait-for-github/commit/0239f23b0729b1ebf2d76786e39a206df2618684))
* **ci:** add release-please and prepare project for versioning ([425a4f9](https://github.com/grafana/wait-for-github/commit/425a4f9b3462906c5acc588b0866b3e161ede170))
* **ci:** updated GetCIStatus to use GraphQL API for CI status checks ([7151b52](https://github.com/grafana/wait-for-github/commit/7151b52a53becb98caf329b3c4e9d6af38abb521))
* **logs:** migrate logging to slog for consistent and structured logging ([74b442c](https://github.com/grafana/wait-for-github/commit/74b442c6a7fbaaeb529ccf6176a3e54f4b61ed92))


### 🐛 Bug Fixes

* **ci:** remove recheckInterval from Check interface and downstream logs ([90885c0](https://github.com/grafana/wait-for-github/commit/90885c0b95bf3b87d7c85ae47b5e93fa99c4f50c)), closes [#67](https://github.com/grafana/wait-for-github/issues/67)
* **ci:** wait for checks too when waiting for all CI ([792e911](https://github.com/grafana/wait-for-github/commit/792e911567a8dba152d4e9fe8e67923fc3a73547))
* use the correct version ([1ecdc2a](https://github.com/grafana/wait-for-github/commit/1ecdc2a7737f509002fc632f96522d92cb727b9d))


### 📝 Documentation

* document permissions required for token ([2969055](https://github.com/grafana/wait-for-github/commit/29690556b747e8f373cb7d267c5bb573db022712)), closes [#71](https://github.com/grafana/wait-for-github/issues/71)
* **permissions:** document `actions:read` permission required for counts ([4ea234a](https://github.com/grafana/wait-for-github/commit/4ea234a652eb509aec811e07516ffcf644377974))


### 🏗️ Build System

* **deps:** bump actions/checkout from 4.1.2 to 4.1.3 ([9e80517](https://github.com/grafana/wait-for-github/commit/9e805174e59f56d4b62dfd617217c60f85923ca0))
* **deps:** bump actions/checkout from 4.1.3 to 4.1.4 ([42ab75c](https://github.com/grafana/wait-for-github/commit/42ab75c3c37dae87125e8588252ac4d5f35d6016))
* **deps:** bump actions/checkout from 4.1.4 to 4.1.5 ([#137](https://github.com/grafana/wait-for-github/issues/137)) ([632f504](https://github.com/grafana/wait-for-github/commit/632f504857f55fe7b6899c494d2d3c3fdd8e11db))
* **deps:** bump actions/checkout from 4.1.5 to 4.1.6 ([13d652d](https://github.com/grafana/wait-for-github/commit/13d652d529b4a3a85afb9fe99657c74983fc9ae4))
* **deps:** bump actions/checkout from 4.1.6 to 4.1.7 ([e00a8f8](https://github.com/grafana/wait-for-github/commit/e00a8f80f8495fbbb8d6afd51130d65321a7fa4a))
* **deps:** bump actions/checkout from 4.1.7 to 4.2.0 ([#166](https://github.com/grafana/wait-for-github/issues/166)) ([be3d4fd](https://github.com/grafana/wait-for-github/commit/be3d4fd6ae6105d28e332630c5c81de036a4ab31))
* **deps:** bump actions/checkout from 4.2.0 to 4.2.1 ([e804e2c](https://github.com/grafana/wait-for-github/commit/e804e2ca32774bc6a42962e03fe4f9c9b7d8d67b))
* **deps:** bump actions/checkout from 4.2.1 to 4.2.2 ([956b8ba](https://github.com/grafana/wait-for-github/commit/956b8ba1178e74b1f82067b6437381c6964729d5))
* **deps:** bump actions/setup-go from 5.0.0 to 5.0.1 ([#133](https://github.com/grafana/wait-for-github/issues/133)) ([d63b1d8](https://github.com/grafana/wait-for-github/commit/d63b1d8ce7e1a4ee595108ee15c8a263b4e8e496))
* **deps:** bump actions/setup-go from 5.0.1 to 5.0.2 ([#149](https://github.com/grafana/wait-for-github/issues/149)) ([d5feb42](https://github.com/grafana/wait-for-github/commit/d5feb4252245c6265f1b63be4bbca9a2a2ebe63a))
* **deps:** bump actions/setup-go from 5.0.2 to 5.1.0 ([f417a75](https://github.com/grafana/wait-for-github/commit/f417a75f12149eba9ed0a6e505df81064c4196d3))
* **deps:** bump actions/setup-go from 5.1.0 to 5.2.0 ([26e624d](https://github.com/grafana/wait-for-github/commit/26e624d7f924c0e10591f2f075efcaac62294eb5))
* **deps:** bump actions/setup-go from 5.2.0 to 5.3.0 ([28ef579](https://github.com/grafana/wait-for-github/commit/28ef5794264b0121bd0cec1aa8c69e1956c1fe27))
* **deps:** bump docker/setup-buildx-action from 3.3.0 to 3.4.0 ([#148](https://github.com/grafana/wait-for-github/issues/148)) ([366878a](https://github.com/grafana/wait-for-github/commit/366878a4d29ecca798a499ca01ba48dbe6f1b7ca))
* **deps:** bump docker/setup-buildx-action from 3.4.0 to 3.5.0 ([#152](https://github.com/grafana/wait-for-github/issues/152)) ([e481c3d](https://github.com/grafana/wait-for-github/commit/e481c3d62cfe0ed6cae46c1e693ee1049fc5c386))
* **deps:** bump docker/setup-buildx-action from 3.5.0 to 3.6.1 ([#155](https://github.com/grafana/wait-for-github/issues/155)) ([7483bf8](https://github.com/grafana/wait-for-github/commit/7483bf84a8b3d6dff6a34e2e860692bd9e0e08fe))
* **deps:** bump docker/setup-buildx-action from 3.6.1 to 3.7.1 ([551d745](https://github.com/grafana/wait-for-github/commit/551d745365d5de13d04e8c5e1b989b7712161a36))
* **deps:** bump docker/setup-buildx-action from 3.7.1 to 3.8.0 ([0d74e4d](https://github.com/grafana/wait-for-github/commit/0d74e4df321aa688fc28b27fe210fcf6a583581f))
* **deps:** bump docker/setup-buildx-action from 3.8.0 to 3.9.0 ([421d4cc](https://github.com/grafana/wait-for-github/commit/421d4ccf7f5fa30527c8a671977cc44d5ce0539a))
* **deps:** bump docker/setup-buildx-action from 3.9.0 to 3.10.0 ([b6ca17b](https://github.com/grafana/wait-for-github/commit/b6ca17b55624f12d5bd3c2012d3362bb97d93446))
* **deps:** bump github.com/bradleyfalzon/ghinstallation/v2 ([d09698a](https://github.com/grafana/wait-for-github/commit/d09698a3c62345e4d3a160afdf75ef29fbbb604e))
* **deps:** bump github.com/bradleyfalzon/ghinstallation/v2 ([6d9f32d](https://github.com/grafana/wait-for-github/commit/6d9f32df6f5af0da83950cf90955aedb881ecab5))
* **deps:** bump github.com/bradleyfalzon/ghinstallation/v2 ([d87fd60](https://github.com/grafana/wait-for-github/commit/d87fd603c62061afabf12c12083062b3b07a98db))
* **deps:** bump github.com/bradleyfalzon/ghinstallation/v2 ([8fd2897](https://github.com/grafana/wait-for-github/commit/8fd2897bc5d190a39a18a747e95376346943f597))
* **deps:** bump github.com/bradleyfalzon/ghinstallation/v2 ([811f52a](https://github.com/grafana/wait-for-github/commit/811f52a04cc5f7d4de7b0e92c6cdce71fbf8b977))
* **deps:** bump github.com/bradleyfalzon/ghinstallation/v2 ([2d2cf83](https://github.com/grafana/wait-for-github/commit/2d2cf8326e4b1addaedddb189e1b4817ecbc6b11))
* **deps:** bump github.com/bradleyfalzon/ghinstallation/v2 ([13ca927](https://github.com/grafana/wait-for-github/commit/13ca9278f445a73d1d96bdb1322c6a6c9049b2d1))
* **deps:** bump github.com/bradleyfalzon/ghinstallation/v2 ([#140](https://github.com/grafana/wait-for-github/issues/140)) ([b29115f](https://github.com/grafana/wait-for-github/commit/b29115ff3ff9108e03d737f552609845e7d83c75))
* **deps:** bump github.com/bradleyfalzon/ghinstallation/v2 from 2.3.0 to 2.4.0 ([#37](https://github.com/grafana/wait-for-github/issues/37)) ([f982403](https://github.com/grafana/wait-for-github/commit/f9824036b10f470bdf85d2f99c35472965c43875))
* **deps:** bump github.com/bradleyfalzon/ghinstallation/v2 from 2.8.0 to 2.9.0 ([#106](https://github.com/grafana/wait-for-github/issues/106)) ([c22ac53](https://github.com/grafana/wait-for-github/commit/c22ac53e892927e904f0dcaf8a541020f3c3e5d2))
* **deps:** bump github.com/bradleyfalzon/ghinstallation/v2 from 2.9.0 to 2.10.0 ([#120](https://github.com/grafana/wait-for-github/issues/120)) ([a07a5f7](https://github.com/grafana/wait-for-github/commit/a07a5f70f67a76e5f85a7677c1b29be362ee8dc4))
* **deps:** bump github.com/fatih/color from 1.16.0 to 1.18.0 ([06b71ee](https://github.com/grafana/wait-for-github/commit/06b71ee2b4bece2be7d224c67001e1c989758ff2))
* **deps:** bump github.com/golang-jwt/jwt/v4 from 4.5.0 to 4.5.1 ([e853537](https://github.com/grafana/wait-for-github/commit/e8535370f5cd902578861aa57f16115f3ea136fc))
* **deps:** bump github.com/hashicorp/go-retryablehttp ([4035a1b](https://github.com/grafana/wait-for-github/commit/4035a1b36a01882581cbaa68c7ff0eac54196a3f))
* **deps:** bump github.com/hashicorp/go-retryablehttp ([f73a46e](https://github.com/grafana/wait-for-github/commit/f73a46e0845d0662558ee86ac5456d3ada490e82))
* **deps:** bump github.com/hashicorp/go-retryablehttp ([3a20e64](https://github.com/grafana/wait-for-github/commit/3a20e6400811e32ac7baf197285ac5946bfa25bc))
* **deps:** bump github.com/hashicorp/go-retryablehttp ([410b791](https://github.com/grafana/wait-for-github/commit/410b791d4d6e3e24710dad75cf45336b67bf32b3))
* **deps:** bump github.com/migueleliasweb/go-github-mock ([20a067d](https://github.com/grafana/wait-for-github/commit/20a067d75c9ab6d9659b52ec69b68e27f013fe0e))
* **deps:** bump github.com/migueleliasweb/go-github-mock ([f2243cb](https://github.com/grafana/wait-for-github/commit/f2243cbaa222a92c439327211d6fd6f77fde2165))
* **deps:** bump github.com/migueleliasweb/go-github-mock ([edc02d9](https://github.com/grafana/wait-for-github/commit/edc02d930587b0704e9771d855851147c1585ed8))
* **deps:** bump github.com/migueleliasweb/go-github-mock ([8740ac8](https://github.com/grafana/wait-for-github/commit/8740ac8ad5cfd5a08bb99d12d845a9b71720cfc6))
* **deps:** bump github.com/migueleliasweb/go-github-mock ([4f32379](https://github.com/grafana/wait-for-github/commit/4f3237945ad17914c1dd8e48609e9be62046c711))
* **deps:** bump github.com/migueleliasweb/go-github-mock ([8768636](https://github.com/grafana/wait-for-github/commit/8768636773729dc5543f491a8b8266d1f51c3c50))
* **deps:** bump github.com/migueleliasweb/go-github-mock ([#150](https://github.com/grafana/wait-for-github/issues/150)) ([2f94898](https://github.com/grafana/wait-for-github/commit/2f94898f91618c5cdd3e4aaa87e4823834a12d36))
* **deps:** bump github.com/migueleliasweb/go-github-mock ([#160](https://github.com/grafana/wait-for-github/issues/160)) ([6cc8850](https://github.com/grafana/wait-for-github/commit/6cc88504a81af5b8684faca1040760259b2f3cef))
* **deps:** bump github.com/migueleliasweb/go-github-mock ([#45](https://github.com/grafana/wait-for-github/issues/45)) ([9c81b86](https://github.com/grafana/wait-for-github/commit/9c81b86bc296db1765a89fae687063f9aaf700a5))
* **deps:** bump github.com/migueleliasweb/go-github-mock from 0.0.22 to 0.0.23 ([#116](https://github.com/grafana/wait-for-github/issues/116)) ([de539ea](https://github.com/grafana/wait-for-github/commit/de539eab4d93937ff0b9f36f8c3c9c7dbfcd6959))
* **deps:** bump github.com/sirupsen/logrus from 1.9.0 to 1.9.1 ([2459eb4](https://github.com/grafana/wait-for-github/commit/2459eb4b5a31a35e1479a24b2b1d130b9150019d))
* **deps:** bump github.com/sirupsen/logrus from 1.9.1 to 1.9.2 ([ffa0b7b](https://github.com/grafana/wait-for-github/commit/ffa0b7b742efafbdcb18e51fa116d009e18db81d))
* **deps:** bump github.com/sirupsen/logrus from 1.9.2 to 1.9.3 ([1cf3b62](https://github.com/grafana/wait-for-github/commit/1cf3b62cfe918aa6b85554d3386a0f58e939a620))
* **deps:** bump github.com/stretchr/testify from 1.8.2 to 1.8.3 ([#44](https://github.com/grafana/wait-for-github/issues/44)) ([2c50906](https://github.com/grafana/wait-for-github/commit/2c50906cf3dc859cac5e5de84d9f8d565e9b8d76))
* **deps:** bump github.com/stretchr/testify from 1.8.3 to 1.8.4 ([545387b](https://github.com/grafana/wait-for-github/commit/545387b75ddfb8870acb70f48cfaa896feee9da3))
* **deps:** bump github.com/stretchr/testify from 1.8.4 to 1.9.0 ([#117](https://github.com/grafana/wait-for-github/issues/117)) ([4b1f11b](https://github.com/grafana/wait-for-github/commit/4b1f11b439b402889e13e8720e4d86977e164b38))
* **deps:** bump github.com/stretchr/testify from 1.9.0 to 1.10.0 ([d7a987d](https://github.com/grafana/wait-for-github/commit/d7a987d2ada3bd56b22c9cea4194b9f53ffc4556))
* **deps:** bump github.com/urfave/cli/v2 from 2.25.1 to 2.25.2 ([#38](https://github.com/grafana/wait-for-github/issues/38)) ([3b1b2a3](https://github.com/grafana/wait-for-github/commit/3b1b2a3e04eec0f0f5070f971e558774d1a36f8c))
* **deps:** bump github.com/urfave/cli/v2 from 2.25.2 to 2.25.3 ([ccbfd0c](https://github.com/grafana/wait-for-github/commit/ccbfd0c586fb19d423d87f9f49c456b05ae2aef9))
* **deps:** bump github.com/urfave/cli/v2 from 2.25.3 to 2.25.4 ([#46](https://github.com/grafana/wait-for-github/issues/46)) ([7934adc](https://github.com/grafana/wait-for-github/commit/7934adcc1c3259bebf29776ef6e344fa39d0a020))
* **deps:** bump github.com/urfave/cli/v2 from 2.25.4 to 2.25.5 ([4e27fe7](https://github.com/grafana/wait-for-github/commit/4e27fe7f8fcbf88e9d71f905f761b1637b08c6eb))
* **deps:** bump github.com/urfave/cli/v2 from 2.25.5 to 2.25.6 ([33a093f](https://github.com/grafana/wait-for-github/commit/33a093f752f198db005beabe81cc9c498c9ede22))
* **deps:** bump github.com/urfave/cli/v2 from 2.25.6 to 2.25.7 ([bfd350f](https://github.com/grafana/wait-for-github/commit/bfd350f11c6c8f04d2b1301c2749e780f7030786))
* **deps:** bump github.com/urfave/cli/v2 from 2.25.7 to 2.26.0 ([#102](https://github.com/grafana/wait-for-github/issues/102)) ([d150367](https://github.com/grafana/wait-for-github/commit/d15036718d2bc40a02e5f8ae89c9756d955340ac))
* **deps:** bump github.com/urfave/cli/v2 from 2.26.0 to 2.27.1 ([#105](https://github.com/grafana/wait-for-github/issues/105)) ([48248d8](https://github.com/grafana/wait-for-github/commit/48248d8543d36edd841b2a8e82d2d75a992278f4))
* **deps:** bump github.com/urfave/cli/v2 from 2.27.1 to 2.27.2 ([#128](https://github.com/grafana/wait-for-github/issues/128)) ([876558d](https://github.com/grafana/wait-for-github/commit/876558d4fa98cf8502b237bdb95c30aa83e3718f))
* **deps:** bump github.com/urfave/cli/v2 from 2.27.2 to 2.27.3 ([#151](https://github.com/grafana/wait-for-github/issues/151)) ([9369d25](https://github.com/grafana/wait-for-github/commit/9369d257c6d2c5beed6b8b0792f391e95edf5d45))
* **deps:** bump github.com/urfave/cli/v2 from 2.27.3 to 2.27.4 ([5bd3943](https://github.com/grafana/wait-for-github/commit/5bd3943b315b48d34db11273f1d3d006a4ac7aa4))
* **deps:** bump github.com/urfave/cli/v2 from 2.27.4 to 2.27.5 ([d50b348](https://github.com/grafana/wait-for-github/commit/d50b3489a6b738e03417e2547275b082b69ffd29))
* **deps:** bump github/codeql-action from 3.28.9 to 3.28.10 ([49c983c](https://github.com/grafana/wait-for-github/commit/49c983ca1daa1cb7ce4abbd26bbed2defa33785b))
* **deps:** bump golang from 1.20.2-alpine3.17 to 1.20.3-alpine3.17 ([609ca3e](https://github.com/grafana/wait-for-github/commit/609ca3e4bb381194cce3ac7eafcb6abff99e0fc1))
* **deps:** bump golang from 1.20.3-alpine3.17 to 1.20.4-alpine3.17 ([aa36d79](https://github.com/grafana/wait-for-github/commit/aa36d7928176a6411856f7f013b54bb90b57218f))
* **deps:** bump golang from 1.20.4-alpine3.17 to 1.20.5-alpine3.17 ([4edeb6e](https://github.com/grafana/wait-for-github/commit/4edeb6e6b268ebbb08a7b7bfc98a48ef4423cf51))
* **deps:** bump golang from 1.20.5-alpine3.17 to 1.20.6-alpine3.17 ([462cbfb](https://github.com/grafana/wait-for-github/commit/462cbfb8e21fcd1e92af6ff7e06993ff35fd5dd9))
* **deps:** bump golang from 1.20.6-alpine3.17 to 1.20.7-alpine3.17 ([#68](https://github.com/grafana/wait-for-github/issues/68)) ([2b679f8](https://github.com/grafana/wait-for-github/commit/2b679f86fe57a4f5a147dc1cc0f22889a93f213d))
* **deps:** bump golang from 1.20.7-alpine3.17 to 1.21.0-alpine3.17 ([4317845](https://github.com/grafana/wait-for-github/commit/4317845795cfe8e38212b59866e6ef8b454452f9))
* **deps:** bump golang from 1.21.0-alpine3.17 to 1.21.1-alpine3.17 ([4f6460b](https://github.com/grafana/wait-for-github/commit/4f6460be0ad0f7938c80ba044564113c9ff8a008))
* **deps:** bump golang from 1.21.1-alpine3.17 to 1.21.2-alpine3.17 ([29c31fd](https://github.com/grafana/wait-for-github/commit/29c31fdc879eacd0b430585e2071012b0cb7ada5))
* **deps:** bump golang from 1.21.2-alpine3.17 to 1.21.3-alpine3.17 ([e96e6ac](https://github.com/grafana/wait-for-github/commit/e96e6aca385e4f24be2233a16b2a571e9b352012))
* **deps:** bump golang from 1.21.3-alpine3.17 to 1.21.4-alpine3.17 ([#96](https://github.com/grafana/wait-for-github/issues/96)) ([8653ac9](https://github.com/grafana/wait-for-github/commit/8653ac95b29d7eb1ac631709b328b7fcaf241601))
* **deps:** bump golang from 1.21.4-alpine3.17 to 1.21.5-alpine3.17 ([#103](https://github.com/grafana/wait-for-github/issues/103)) ([1d4d7cc](https://github.com/grafana/wait-for-github/commit/1d4d7cc0773aa44d0711fd98b89ff7416a7b6b5d))
* **deps:** bump golang from 1.21.5-alpine to 1.21.6-alpine ([#111](https://github.com/grafana/wait-for-github/issues/111)) ([56450af](https://github.com/grafana/wait-for-github/commit/56450af2468227039e44cdd51ba9f0ad17fe7fe8))
* **deps:** bump golang from 1.21.6-alpine to 1.21.7-alpine ([#112](https://github.com/grafana/wait-for-github/issues/112)) ([2a4bfa5](https://github.com/grafana/wait-for-github/commit/2a4bfa596a5dc2ca2d43f29ed93d57aaaa8f6126))
* **deps:** bump golang from 1.21.7-alpine to 1.22.0-alpine ([#113](https://github.com/grafana/wait-for-github/issues/113)) ([3c557af](https://github.com/grafana/wait-for-github/commit/3c557af525b394e6cf205134632b69a86e1059b1))
* **deps:** bump golang from 1.22.0-alpine to 1.22.1-alpine ([#119](https://github.com/grafana/wait-for-github/issues/119)) ([3981ab6](https://github.com/grafana/wait-for-github/commit/3981ab6d4e31b5280dd58018ad103148293b2d1d))
* **deps:** bump golang from 1.22.1-alpine to 1.22.2-alpine ([#121](https://github.com/grafana/wait-for-github/issues/121)) ([1582e8e](https://github.com/grafana/wait-for-github/commit/1582e8ee440cd776c8fe260054d7a95fb8f25124))
* **deps:** bump golang from 1.22.2-alpine to 1.22.3-alpine ([#134](https://github.com/grafana/wait-for-github/issues/134)) ([350fd54](https://github.com/grafana/wait-for-github/commit/350fd54216c8b24af3beb7d294a4d80244550167))
* **deps:** bump golang from 1.22.3-alpine to 1.22.4-alpine ([#141](https://github.com/grafana/wait-for-github/issues/141)) ([28472bf](https://github.com/grafana/wait-for-github/commit/28472bf188645b56202de4391d8a47cf470a7fe7))
* **deps:** bump golang from 1.22.4-alpine to 1.22.5-alpine ([#146](https://github.com/grafana/wait-for-github/issues/146)) ([42a3993](https://github.com/grafana/wait-for-github/commit/42a3993e8c4e33cad11884291a4587ad3a745354))
* **deps:** bump golang from 1.22.5-alpine to 1.22.6-alpine ([495e5ec](https://github.com/grafana/wait-for-github/commit/495e5ec6788c4ed9e2bc5953439067514a4b577f))
* **deps:** bump golang from 1.22.6-alpine to 1.23.0-alpine ([a627778](https://github.com/grafana/wait-for-github/commit/a627778756cb26e01b313a650c8c9e60403d7f22))
* **deps:** bump golang from 1.23.0-alpine to 1.23.1-alpine ([#163](https://github.com/grafana/wait-for-github/issues/163)) ([ea7ee72](https://github.com/grafana/wait-for-github/commit/ea7ee72db3c4faf3ba29136a04c9db9d4b5b9206))
* **deps:** bump golang from 1.23.1-alpine to 1.23.2-alpine ([b5499cc](https://github.com/grafana/wait-for-github/commit/b5499ccc18457ac2232e9ccfeaca535a4bcf6c5a))
* **deps:** bump golang from 1.23.2-alpine to 1.23.3-alpine ([0ed85bc](https://github.com/grafana/wait-for-github/commit/0ed85bc1715bdcaa77417a37f32b25c05082f5a6))
* **deps:** bump golang from 1.23.3-alpine to 1.23.4-alpine ([e9866d5](https://github.com/grafana/wait-for-github/commit/e9866d5b33ea6ec6141798bad13e7eb612219b1b))
* **deps:** bump golang from 1.23.4-alpine to 1.23.5-alpine ([e3ce73d](https://github.com/grafana/wait-for-github/commit/e3ce73dddf7b4138d07f06eedc45ba4f9b0b23de))
* **deps:** bump golang from 1.23.5-alpine to 1.23.6-alpine ([36e85a0](https://github.com/grafana/wait-for-github/commit/36e85a06f9c1b3671870df18b08653213c0ab804))
* **deps:** bump golang from 1.23.6-alpine to 1.24.0-alpine ([794b48d](https://github.com/grafana/wait-for-github/commit/794b48d02404fe92350d6cd231555faab495ca4d))
* **deps:** bump golang from 1.24.0-alpine3.21 to 1.24.1-alpine3.21 ([1bb8bff](https://github.com/grafana/wait-for-github/commit/1bb8bff46809c598537e37782752dfb398893d9f))
* **deps:** bump golang.org/x/crypto from 0.18.0 to 0.31.0 ([08a8564](https://github.com/grafana/wait-for-github/commit/08a85649982aa96289cff51fa408d048d7e74b9c))
* **deps:** bump golang.org/x/oauth2 from 0.10.0 to 0.11.0 ([35e93b2](https://github.com/grafana/wait-for-github/commit/35e93b230a2daaba33bed03bfa181c18ccd5017a))
* **deps:** bump golang.org/x/oauth2 from 0.11.0 to 0.12.0 ([5b8c54b](https://github.com/grafana/wait-for-github/commit/5b8c54bda1592d0ee34aff9546b496eb997e376f))
* **deps:** bump golang.org/x/oauth2 from 0.12.0 to 0.13.0 ([7002c25](https://github.com/grafana/wait-for-github/commit/7002c25480c5526bcbfc9aaf37e71bf47012ca20))
* **deps:** bump golang.org/x/oauth2 from 0.13.0 to 0.14.0 ([6cdda82](https://github.com/grafana/wait-for-github/commit/6cdda82b3f0ab77b0530a9d13df6bfab2d87581f))
* **deps:** bump golang.org/x/oauth2 from 0.14.0 to 0.15.0 ([#101](https://github.com/grafana/wait-for-github/issues/101)) ([a10ad9f](https://github.com/grafana/wait-for-github/commit/a10ad9f00f1ba6423641446567c3702117d003c1))
* **deps:** bump golang.org/x/oauth2 from 0.15.0 to 0.16.0 ([#107](https://github.com/grafana/wait-for-github/issues/107)) ([c5ccf65](https://github.com/grafana/wait-for-github/commit/c5ccf658cfdddb815f1291e56dce66803b010ca3))
* **deps:** bump golang.org/x/oauth2 from 0.16.0 to 0.17.0 ([#114](https://github.com/grafana/wait-for-github/issues/114)) ([6fed677](https://github.com/grafana/wait-for-github/commit/6fed6776bd25768ae9f4364e84b9fc3cdc21299d))
* **deps:** bump golang.org/x/oauth2 from 0.17.0 to 0.18.0 ([#118](https://github.com/grafana/wait-for-github/issues/118)) ([f947226](https://github.com/grafana/wait-for-github/commit/f9472267cca8e7e0ba0d1bfe08a61b049a7eff6e))
* **deps:** bump golang.org/x/oauth2 from 0.18.0 to 0.19.0 ([#122](https://github.com/grafana/wait-for-github/issues/122)) ([cebd0eb](https://github.com/grafana/wait-for-github/commit/cebd0eb80c81179838ae6416a25b09dad2d54f39))
* **deps:** bump golang.org/x/oauth2 from 0.19.0 to 0.20.0 ([#131](https://github.com/grafana/wait-for-github/issues/131)) ([0d7fd18](https://github.com/grafana/wait-for-github/commit/0d7fd1870e756de48c5ccf3ac000e9618d093d54))
* **deps:** bump golang.org/x/oauth2 from 0.20.0 to 0.21.0 ([#142](https://github.com/grafana/wait-for-github/issues/142)) ([64581aa](https://github.com/grafana/wait-for-github/commit/64581aa4fabf8a11daa6447f7eb2d656cf23cac6))
* **deps:** bump golang.org/x/oauth2 from 0.21.0 to 0.22.0 ([#154](https://github.com/grafana/wait-for-github/issues/154)) ([7fcb456](https://github.com/grafana/wait-for-github/commit/7fcb456bfe682c15258e97cfd318e718bc298c05))
* **deps:** bump golang.org/x/oauth2 from 0.22.0 to 0.23.0 ([e3796eb](https://github.com/grafana/wait-for-github/commit/e3796ebb8e84a93de59bdc75873c38ece6b26b62))
* **deps:** bump golang.org/x/oauth2 from 0.23.0 to 0.24.0 ([e9e1f53](https://github.com/grafana/wait-for-github/commit/e9e1f530a8cfa8d497ee8c912bff3b65a572047e))
* **deps:** bump golang.org/x/oauth2 from 0.24.0 to 0.25.0 ([6c35992](https://github.com/grafana/wait-for-github/commit/6c35992c82e9d1e51c982d9a1831b414c9a09da2))
* **deps:** bump golang.org/x/oauth2 from 0.25.0 to 0.26.0 ([dcb56fb](https://github.com/grafana/wait-for-github/commit/dcb56fbaf547043f20326ae18664e5c88333888e))
* **deps:** bump golang.org/x/oauth2 from 0.26.0 to 0.27.0 ([1477ddb](https://github.com/grafana/wait-for-github/commit/1477ddb355e38417164ee4f8e3a5e03ce2541329))
* **deps:** bump golang.org/x/oauth2 from 0.6.0 to 0.7.0 ([881e2bc](https://github.com/grafana/wait-for-github/commit/881e2bc64a58ca9b4aff0bdb54b5d9df9d1c35f2))
* **deps:** bump golang.org/x/oauth2 from 0.7.0 to 0.8.0 ([2418436](https://github.com/grafana/wait-for-github/commit/241843620527a62c225614808985dfd089c0676d))
* **deps:** bump golang.org/x/oauth2 from 0.8.0 to 0.9.0 ([23a0e98](https://github.com/grafana/wait-for-github/commit/23a0e98a78b8213440d608632aa41e3a507345fb))
* **deps:** bump golang.org/x/oauth2 from 0.9.0 to 0.10.0 ([a6429a3](https://github.com/grafana/wait-for-github/commit/a6429a3bcc69078e6736edadbd0621a97b4ed468))
* **deps:** bump golang.org/x/text from 0.21.0 to 0.22.0 ([4f0f4ec](https://github.com/grafana/wait-for-github/commit/4f0f4eccffd33bf3ee5165d1643533e38f3e7736))
* **deps:** bump golangci/golangci-lint-action from 3 to 4 ([#115](https://github.com/grafana/wait-for-github/issues/115)) ([f2ba653](https://github.com/grafana/wait-for-github/commit/f2ba653c4887b758cc9f4a4d8fbdd693aff12040))
* **deps:** bump golangci/golangci-lint-action from 4.0.0 to 5.0.0 ([3b75029](https://github.com/grafana/wait-for-github/commit/3b7502981b2b6008c29312a443132d5b18c6e6a6))
* **deps:** bump golangci/golangci-lint-action from 5.0.0 to 5.3.0 ([#132](https://github.com/grafana/wait-for-github/issues/132)) ([7a03094](https://github.com/grafana/wait-for-github/commit/7a03094eccef539ab6ddb81a8e198a286221d204))
* **deps:** bump golangci/golangci-lint-action from 5.3.0 to 6.0.1 ([#136](https://github.com/grafana/wait-for-github/issues/136)) ([1275ebe](https://github.com/grafana/wait-for-github/commit/1275ebe506e1f13c80bbdbedc11712a0a2cda219))
* **deps:** bump golangci/golangci-lint-action from 6.0.1 to 6.1.0 ([#156](https://github.com/grafana/wait-for-github/issues/156)) ([989ff1b](https://github.com/grafana/wait-for-github/commit/989ff1b53f3f4319c1c47dfdd65b0ccc196447ec))
* **deps:** bump golangci/golangci-lint-action from 6.1.0 to 6.1.1 ([a758d3f](https://github.com/grafana/wait-for-github/commit/a758d3f12f8d9b92ddf75788cf088087008c451e))
* **deps:** bump golangci/golangci-lint-action from 6.1.1 to 6.2.0 ([a629460](https://github.com/grafana/wait-for-github/commit/a629460da9cd324e9c46c2a0968fe775e7f08066))
* **deps:** bump golangci/golangci-lint-action from 6.2.0 to 6.3.1 ([c2c2600](https://github.com/grafana/wait-for-github/commit/c2c26001a48c85c18ba4950c8edb7a8fcb4865c2))
* **deps:** bump golangci/golangci-lint-action from 6.3.1 to 6.5.0 ([006456a](https://github.com/grafana/wait-for-github/commit/006456a40b9fde65cfcf65637ae662a47c7bdee9))
* **deps:** bump googleapis/release-please-action from 4.1.3 to 4.1.4 ([9d25ea0](https://github.com/grafana/wait-for-github/commit/9d25ea0142775e093b076cae8fe8d6ee23ab59d4))
* **deps:** update grafana/shared-workflows requirement to 402975d84dd3fac9ba690f994f412d0ee2f51cf4 ([4fcdc08](https://github.com/grafana/wait-for-github/commit/4fcdc082e16bfd0feca67aec8713638e0ecc1757))
* Use go 1.22 ([0070b8b](https://github.com/grafana/wait-for-github/commit/0070b8b6d072b2ed239e5ec7ee6ed0ce25d77456))


### 🤖 Continuous Integration

* Add ability to wait for specific checks ([bc471e8](https://github.com/grafana/wait-for-github/commit/bc471e84aaa4b2a3f86d73f3ed57b6a0d71a4028))
* don't persist github credentials ([3be3e8a](https://github.com/grafana/wait-for-github/commit/3be3e8a53384622dafab3a66af975fb4c37f1d45))
* Don't want forever when there are no statuses ([95af53a](https://github.com/grafana/wait-for-github/commit/95af53a4f1878b2a4f2522dae8aa4fa6f6012257))
* fix lints picked up by zizmor ([c0a9cbf](https://github.com/grafana/wait-for-github/commit/c0a9cbf033448dd2067d6aedf70d30f2acdc38a1))
* Reference third party actions by SHA ([eef2f44](https://github.com/grafana/wait-for-github/commit/eef2f44d0358ee03ed70a902b0d38569461745f4))
* trigger codeql workflow by ready_for_review event ([34c0ffa](https://github.com/grafana/wait-for-github/commit/34c0ffa38cfda8dcb3f13857439784b2b2b49b19))


### 🔧 Miscellaneous Chores

* **action:** switch to a composite action ([0644eba](https://github.com/grafana/wait-for-github/commit/0644eba3bf54b2d9b5f672b0953a38bd2ef00a9c))
* fix go version in go.mod ([98f3f6f](https://github.com/grafana/wait-for-github/commit/98f3f6fe4dba9ca67ac7d4cdfd802e2738c86479))
* Replace drone pipelines with GHA workflows ([#110](https://github.com/grafana/wait-for-github/issues/110)) ([071efdb](https://github.com/grafana/wait-for-github/commit/071efdb13d2729724a2c72bb9bf6d07810383a00))
