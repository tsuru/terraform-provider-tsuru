# Changelog

## [2.21.0](https://github.com/tsuru/terraform-provider-tsuru/compare/v2.20.2...v2.21.0) (2026-12-01)


### Features

* add tsuru_pool data source ([#102](https://github.com/tsuru/terraform-provider-tsuru/issues/102)) ([3d91ca3](https://github.com/tsuru/terraform-provider-tsuru/commit/3d91ca3c56f99c2368f947670ded717abfbd1913))


### Bug Fixes

* drop tsuru_app_cname and tsuru_app_router from state when removed outside terraform ([#98](https://github.com/tsuru/terraform-provider-tsuru/issues/98)) ([3668185](https://github.com/tsuru/terraform-provider-tsuru/commit/3668185d43c3f6c1d5b651ba6df485bdabddfa88))
* report non-API errors from all retried tsuru calls ([#105](https://github.com/tsuru/terraform-provider-tsuru/issues/105)) ([98c2c1e](https://github.com/tsuru/terraform-provider-tsuru/commit/98c2c1ee29d9bce1b93cd76a636fcd9afdcdf11d))

## [2.20.2](https://github.com/tsuru/terraform-provider-tsuru/compare/v2.20.1...v2.20.2) (2026-11-11)


### Bug Fixes

* improve process management in resourceTsuruApplicationRead ([#107](https://github.com/tsuru/terraform-provider-tsuru/issues/107)) ([a6e9e33](https://github.com/tsuru/terraform-provider-tsuru/commit/a6e9e330b1855a7ef200ea6671c09e2181c08ad2))

## [2.20.1](https://github.com/tsuru/terraform-provider-tsuru/compare/v2.20.0...v2.20.1) (2026-10-29)


### Bug Fixes

* retry tsuru_cluster and tsuru_cluster_pool on event lock ([#94](https://github.com/tsuru/terraform-provider-tsuru/issues/94)) ([a976533](https://github.com/tsuru/terraform-provider-tsuru/commit/a976533b27a58d49034c5fc96a674bb4ae4e19f0))
