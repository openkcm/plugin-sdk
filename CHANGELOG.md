# Changelog

## 0.19.4 (2026-12-18)

## What's Changed
* fix: pin actions to SHA by @cb80 in https://github.com/openkcm/plugin-sdk/pull/203
* fix(deps): bump golang.org/x/sys from 0.50.0 to 0.51.0 in the gomod-group group by @dependabot[bot] in https://github.com/openkcm/plugin-sdk/pull/208
* fix(deps): bump buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go from 1.36.12-20260825204119-511051f7f437.2 to 1.36.12-20261204210525-474a40234d2e.2 by @dependabot[bot] in https://github.com/openkcm/plugin-sdk/pull/209
* fix: explicitly handle required secrets instead of inheriting all by @cb80 in https://github.com/openkcm/plugin-sdk/pull/206
* feat: add interface to reconcile keystore plugin IAM permissions by @minh-nghia in https://github.com/openkcm/plugin-sdk/pull/207
* fix(deps): bump googleapis/release-please-action from 5.0.0 to 5.0.2 in the actions-group group by @dependabot[bot] in https://github.com/openkcm/plugin-sdk/pull/210
* fix(deps): bump the gomod-group group with 3 updates by @dependabot[bot] in https://github.com/openkcm/plugin-sdk/pull/211


**Full Changelog**: https://github.com/openkcm/plugin-sdk/compare/v0.19.3...v0.19.4

## 0.19.3 (2026-12-02)

## What's Changed
* chore: add CODEOWNERS file by @cb80 in https://github.com/openkcm/plugin-sdk/pull/200
* fix(deps): bump actions/create-github-app-token from 3.3.0 to 3.4.0 in the actions-group group by @dependabot[bot] in https://github.com/openkcm/plugin-sdk/pull/199
* feat: add replica regions into create key request/response by @minh-nghia in https://github.com/openkcm/plugin-sdk/pull/202


**Full Changelog**: https://github.com/openkcm/plugin-sdk/compare/v0.19.2...v0.19.3

## 0.19.2 (2026-11-25)

## What's Changed
* feat: add security attributes to RenewKeystoreRequest by @niazkhansap in https://github.com/openkcm/plugin-sdk/pull/197


**Full Changelog**: https://github.com/openkcm/plugin-sdk/compare/v0.19.1...v0.19.2

## 0.19.1 (2026-11-20)

## What's Changed
* fix(deps): bump google.golang.org/grpc from 1.84.0 to 1.85.0 in the gomod-group group by @dependabot[bot] in https://github.com/openkcm/plugin-sdk/pull/193
* fix(deps): bump golang.org/x/sys from 0.49.0 to 0.50.0 in the gomod-group group by @dependabot[bot] in https://github.com/openkcm/plugin-sdk/pull/194
* fix(deps): bump buf.build/go/protovalidate from 1.4.0 to 1.4.1 in the gomod-group group by @dependabot[bot] in https://github.com/openkcm/plugin-sdk/pull/195
* feat: add RenewLease RPC to keystore management service by @niazkhansap in https://github.com/openkcm/plugin-sdk/pull/192

## New Contributors
* @niazkhansap made their first contribution in https://github.com/openkcm/plugin-sdk/pull/192

**Full Changelog**: https://github.com/openkcm/plugin-sdk/compare/v0.19.0...v0.19.1

## [0.19.0](https://github.com/openkcm/plugin-sdk/compare/v0.18.0...v0.19.0) (2026-10-29)


### Features

* add error logging plugin middleware ([#190](https://github.com/openkcm/plugin-sdk/issues/190)) ([52294d3](https://github.com/openkcm/plugin-sdk/commit/52294d30cb98466b8887da4885f993ad6c30ad18))

## [0.18.0](https://github.com/openkcm/plugin-sdk/compare/v0.17.0...v0.18.0) (2026-10-27)


### Features

* async keystore creation ([#182](https://github.com/openkcm/plugin-sdk/issues/182)) ([0786322](https://github.com/openkcm/plugin-sdk/commit/078632235da61329e7fb7928e5acc05e7d6ecc2c))


### Bug Fixes

* **deps:** bump golang.org/x/sys from 0.48.0 to 0.49.0 in the gomod-group group ([#188](https://github.com/openkcm/plugin-sdk/issues/188)) ([4de915a](https://github.com/openkcm/plugin-sdk/commit/4de915abdfab1ee3951dc8fdc30612fa30b605e8))

## [0.17.0](https://github.com/openkcm/plugin-sdk/compare/v0.16.0...v0.17.0) (2026-10-08)


### Features

* add error handling for byok import job not ready ([#186](https://github.com/openkcm/plugin-sdk/issues/186)) ([a29b094](https://github.com/openkcm/plugin-sdk/commit/a29b094ac27fb06cc418f1b451436928e62369a0))

## [0.16.0](https://github.com/openkcm/plugin-sdk/compare/v0.15.1...v0.16.0) (2026-10-01)


### Features

* add common error for cryptographically failed key import ([#184](https://github.com/openkcm/plugin-sdk/issues/184)) ([6daf400](https://github.com/openkcm/plugin-sdk/commit/6daf40019b337609798b889f1cb49fd5ebe7b321))


### Bug Fixes

* **deps:** bump buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go from 1.36.12-20260825204119-511051f7f437.1 to 1.36.12-20260825204119-511051f7f437.2 ([#181](https://github.com/openkcm/plugin-sdk/issues/181)) ([43eefff](https://github.com/openkcm/plugin-sdk/commit/43eefff3aca6ecfad1854902b8811f9791e2377c))
* **deps:** bump google.golang.org/grpc from 1.83.2 to 1.84.0 in the gomod-group group ([#183](https://github.com/openkcm/plugin-sdk/issues/183)) ([652e08e](https://github.com/openkcm/plugin-sdk/commit/652e08e9136cd498a7842aff434f25dd146d5cae))
* **deps:** bump the gomod-group group across 1 directory with 3 updates ([#180](https://github.com/openkcm/plugin-sdk/issues/180)) ([f20ce88](https://github.com/openkcm/plugin-sdk/commit/f20ce887261bc0056f6a4d13be9458f0db49b6fb))

## [0.15.1](https://github.com/openkcm/plugin-sdk/compare/v0.15.0...v0.15.1) (2026-09-07)


### Bug Fixes

* **deps:** bump buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go from 1.36.12-20260709200747-435963d16310.1 to 1.36.12-20260825204119-511051f7f437.1 ([#178](https://github.com/openkcm/plugin-sdk/issues/178)) ([d1de1ca](https://github.com/openkcm/plugin-sdk/commit/d1de1ca0ce7965aaea18afb5a92d12d5b1ecdb42))
* **deps:** bump github.com/stretchr/testify from 1.11.1 to 1.12.1 in the gomod-group group ([#175](https://github.com/openkcm/plugin-sdk/issues/175)) ([cb12d28](https://github.com/openkcm/plugin-sdk/commit/cb12d284dcb4a388fa19596b74dcbf5359ccf592))
* **deps:** bump google.golang.org/grpc from 1.83.0 to 1.83.1 in the gomod-group group ([#176](https://github.com/openkcm/plugin-sdk/issues/176)) ([4255850](https://github.com/openkcm/plugin-sdk/commit/425585062a2f5164ab1046f81eca653769e832a3))
* **deps:** bump google.golang.org/grpc from 1.83.1 to 1.83.2 in the gomod-group group ([#177](https://github.com/openkcm/plugin-sdk/issues/177)) ([68e5797](https://github.com/openkcm/plugin-sdk/commit/68e5797803efaddcdb0f53e7016cc6aec9bd3e29))

## [0.15.0](https://github.com/openkcm/plugin-sdk/compare/v0.14.0...v0.15.0) (2026-08-18)


### Features

* add get key versions to keystore proto ([#172](https://github.com/openkcm/plugin-sdk/issues/172)) ([7f45e03](https://github.com/openkcm/plugin-sdk/commit/7f45e031d5a62bbfdb6ac89a3da504f015a9f6ef))


### Bug Fixes

* **deps:** bump buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go from 1.36.11-20260415201107-50325440f8f2.1 to 1.36.11-20260709200747-435963d16310.1 ([#169](https://github.com/openkcm/plugin-sdk/issues/169)) ([315b18c](https://github.com/openkcm/plugin-sdk/commit/315b18c71cc1b303d44e32561256dae6ca6e6f84))
* **deps:** bump github.com/google/cel-go from 0.28.0 to 0.29.0 ([#170](https://github.com/openkcm/plugin-sdk/issues/170)) ([9a6cdc2](https://github.com/openkcm/plugin-sdk/commit/9a6cdc2227b6dce6a85bf65fccd88517959514ca))
* **deps:** bump golang.org/x/net from 0.53.0 to 0.55.0 ([#166](https://github.com/openkcm/plugin-sdk/issues/166)) ([32bb58e](https://github.com/openkcm/plugin-sdk/commit/32bb58e9980cc7d8b130e50b4b27ba5fe54d6232))
* **deps:** bump google.golang.org/grpc from 1.82.0 to 1.82.1 in the gomod-group group ([#168](https://github.com/openkcm/plugin-sdk/issues/168)) ([78856d9](https://github.com/openkcm/plugin-sdk/commit/78856d9edf71b65d3cb54d0db53e0238e76d23c3))
* **deps:** bump the gomod-group group across 1 directory with 2 updates ([#167](https://github.com/openkcm/plugin-sdk/issues/167)) ([ea06ed6](https://github.com/openkcm/plugin-sdk/commit/ea06ed64c60d8f9e2a9a515d4240cb60ff34d46a))
* **deps:** bump the gomod-group group across 1 directory with 4 updates ([#173](https://github.com/openkcm/plugin-sdk/issues/173)) ([45e950e](https://github.com/openkcm/plugin-sdk/commit/45e950e0d93ee237733563d80bfb73c1b6c07f3e))

## [0.14.0](https://github.com/openkcm/plugin-sdk/compare/v0.13.0...v0.14.0) (2026-07-02)


### Features

* update keystore role ([#163](https://github.com/openkcm/plugin-sdk/issues/163)) ([48b567f](https://github.com/openkcm/plugin-sdk/commit/48b567f2056129749e4fba32432adea5b40d651b))


### Bug Fixes

* **deps:** bump actions/checkout from 6 to 7 ([#161](https://github.com/openkcm/plugin-sdk/issues/161)) ([8df5e9c](https://github.com/openkcm/plugin-sdk/commit/8df5e9c9fa635d0eb1982a6bd8295eb87a36add8))
* **deps:** bump golang.org/x/sys from 0.45.0 to 0.46.0 in the gomod-group group ([#160](https://github.com/openkcm/plugin-sdk/issues/160)) ([e182aa6](https://github.com/openkcm/plugin-sdk/commit/e182aa69a7e08d6e7570bd03595b798a5026014e))

## [0.13.0](https://github.com/openkcm/plugin-sdk/compare/v0.12.0...v0.13.0) (2026-06-09)


### Features

* add grant/remove trust for keystore management plugin ([#157](https://github.com/openkcm/plugin-sdk/issues/157)) ([24dc562](https://github.com/openkcm/plugin-sdk/commit/24dc562a8d7dbed36112992ad5d367a7a91e1ff2))


### Bug Fixes

* **deps:** bump the gomod-group group across 1 directory with 2 updates ([#156](https://github.com/openkcm/plugin-sdk/issues/156)) ([dc441bb](https://github.com/openkcm/plugin-sdk/commit/dc441bba13b1debdaf518c67c05cb32be6fffae1))

## [0.12.0](https://github.com/openkcm/plugin-sdk/compare/v0.11.1...v0.12.0) (2026-05-22)


### Features

* generic key error ([#154](https://github.com/openkcm/plugin-sdk/issues/154)) ([63acb38](https://github.com/openkcm/plugin-sdk/commit/63acb3819240ea0c132ade82f670fd32fb70c8cf))


### Bug Fixes

* **deps:** bump the gomod-group group across 1 directory with 3 updates ([#152](https://github.com/openkcm/plugin-sdk/issues/152)) ([acdcf18](https://github.com/openkcm/plugin-sdk/commit/acdcf189790ef2f895f05f27f312c6f035e6a6e0))

## [0.11.1](https://github.com/openkcm/plugin-sdk/compare/v0.11.0...v0.11.1) (2026-05-14)


### Bug Fixes

* **deps:** bump the gomod-group group across 1 directory with 2 updates ([#146](https://github.com/openkcm/plugin-sdk/issues/146)) ([db2696d](https://github.com/openkcm/plugin-sdk/commit/db2696db14dd763a999e3ef7c652ccbcebc88219))

## [0.11.0](https://github.com/openkcm/plugin-sdk/compare/v0.10.2...v0.11.0) (2026-04-15)


### Features

* get user details on identity manager ([#144](https://github.com/openkcm/plugin-sdk/issues/144)) ([60a8a80](https://github.com/openkcm/plugin-sdk/commit/60a8a8097cf61645c782b9c77ba520f0b5db77c3))

## [0.10.2](https://github.com/openkcm/plugin-sdk/compare/v0.10.1...v0.10.2) (2026-03-24)


### Bug Fixes

* revert managed keys ([#142](https://github.com/openkcm/plugin-sdk/issues/142)) ([5052979](https://github.com/openkcm/plugin-sdk/commit/5052979fa14ecfb4baaf2e499801ee9c98bb14ce))

## [0.10.1](https://github.com/openkcm/plugin-sdk/compare/v0.10.0...v0.10.1) (2026-03-18)


### Bug Fixes

* **deps:** bump the gomod-group group with 2 updates ([#134](https://github.com/openkcm/plugin-sdk/issues/134)) ([d2a4eb9](https://github.com/openkcm/plugin-sdk/commit/d2a4eb9329ecf59d73df6414596be6ecf3027f00))

## [0.10.0](https://github.com/openkcm/plugin-sdk/compare/v0.9.9...v0.10.0) (2026-03-12)


### Features

* include key version details in get key response ([#131](https://github.com/openkcm/plugin-sdk/issues/131)) ([041b15a](https://github.com/openkcm/plugin-sdk/commit/041b15aff6ca0ede19be39db6ac9f7c6239a4f99))


### Bug Fixes

* Update dependabot config ([#133](https://github.com/openkcm/plugin-sdk/issues/133)) ([d805531](https://github.com/openkcm/plugin-sdk/commit/d80553109abc6b59a40a7905f9cffa86f4dc1fc4))

## [0.9.9](https://github.com/openkcm/plugin-sdk/compare/v0.9.8...v0.9.9) (2026-03-05)


### Bug Fixes

* builtin override on name and type ([#123](https://github.com/openkcm/plugin-sdk/issues/123)) ([9776d9c](https://github.com/openkcm/plugin-sdk/commit/9776d9cd2bb37ecdb620bf8abd2a4f475e15c53d))
* change back the workflow pemissions to contents: write ([#126](https://github.com/openkcm/plugin-sdk/issues/126)) ([01b4aee](https://github.com/openkcm/plugin-sdk/commit/01b4aeeed06e28d62c9c706dc194b2c5be87df1c))
* change the workflow pemissions to contents: write ([#124](https://github.com/openkcm/plugin-sdk/issues/124)) ([617912b](https://github.com/openkcm/plugin-sdk/commit/617912b6d312ca558fd2831d6841073935851c92))

## [0.9.8](https://github.com/openkcm/plugin-sdk/compare/v0.9.7...v0.9.8) (2026-03-04)


### Bug Fixes

* include the tags from plugin configuration into the builtin pluginInfo ([#120](https://github.com/openkcm/plugin-sdk/issues/120)) ([14503ef](https://github.com/openkcm/plugin-sdk/commit/14503efe463a92ed4d4664d4f9a94446d34b2036))
* remove the service package folder as should be not on plugin-sdk ([#119](https://github.com/openkcm/plugin-sdk/issues/119)) ([a65531e](https://github.com/openkcm/plugin-sdk/commit/a65531ef1c216b337784d19d845e350d90491ca0))

## [0.9.7](https://github.com/openkcm/plugin-sdk/compare/v0.9.6...v0.9.7) (2026-02-24)


### Bug Fixes

* added back the reporting the plugin version ([#116](https://github.com/openkcm/plugin-sdk/issues/116)) ([bcb9a5c](https://github.com/openkcm/plugin-sdk/commit/bcb9a5cc0a277044756754418550030b2eed3f13))

## [0.9.6](https://github.com/openkcm/plugin-sdk/compare/v0.9.5...v0.9.6) (2026-02-23)


### Bug Fixes

* services constraints for existing plugins ([#114](https://github.com/openkcm/plugin-sdk/issues/114)) ([cd96be8](https://github.com/openkcm/plugin-sdk/commit/cd96be89079f794fb945246ad7c345e2d341e256))

## [0.9.5](https://github.com/openkcm/plugin-sdk/compare/v0.9.4...v0.9.5) (2026-02-23)


### Bug Fixes

* in case if plugin is not implementing the configure ignore the failure ([#112](https://github.com/openkcm/plugin-sdk/issues/112)) ([b1d6cde](https://github.com/openkcm/plugin-sdk/commit/b1d6cdeaa774f8f306336ffbf29bcf52abfe44a8))

## [0.9.4](https://github.com/openkcm/plugin-sdk/compare/v0.9.3...v0.9.4) (2026-02-23)


### Bug Fixes

* code formatting on the service wrappers ([#106](https://github.com/openkcm/plugin-sdk/issues/106)) ([f9b6a43](https://github.com/openkcm/plugin-sdk/commit/f9b6a4363be0b587dff5efedba3a50eae93a056a))
* **deps:** bump buf.build/go/protovalidate from 1.1.2 to 1.1.3 ([#109](https://github.com/openkcm/plugin-sdk/issues/109)) ([1126831](https://github.com/openkcm/plugin-sdk/commit/112683129502b390d109d48af9ac1739288a2c3f))
* on binding reset the impl on nil ([#107](https://github.com/openkcm/plugin-sdk/issues/107)) ([1f85daa](https://github.com/openkcm/plugin-sdk/commit/1f85daa628cb208fcded14ba529972ba8069ca30))
* use the yaml configuration if plugin configuration data source was not configured ([#110](https://github.com/openkcm/plugin-sdk/issues/110)) ([808af74](https://github.com/openkcm/plugin-sdk/commit/808af74f5da30db2a817b2af3585a2304f95ff55))

## [0.9.3](https://github.com/openkcm/plugin-sdk/compare/v0.9.2...v0.9.3) (2026-02-16)


### Bug Fixes

* change the registry functions ([#101](https://github.com/openkcm/plugin-sdk/issues/101)) ([ef280ea](https://github.com/openkcm/plugin-sdk/commit/ef280eaaf0007eaa17696c46dfcec75da9668499))
* code re-arrangements for service ([#103](https://github.com/openkcm/plugin-sdk/issues/103)) ([4333911](https://github.com/openkcm/plugin-sdk/commit/4333911f4684013becb2a0364c75018dfa27e85c))
* new way using grpc service apis ([#95](https://github.com/openkcm/plugin-sdk/issues/95)) ([8b7369f](https://github.com/openkcm/plugin-sdk/commit/8b7369fa9872aac94d5e5aa35b3a1cf86ff1bc3a))
* respond with error when getting back the success false ([#100](https://github.com/openkcm/plugin-sdk/issues/100)) ([6d01ffe](https://github.com/openkcm/plugin-sdk/commit/6d01ffef9059069e5822144fab43ed5adb68af19))

## [0.9.2](https://github.com/openkcm/plugin-sdk/compare/v0.9.1...v0.9.2) (2026-02-09)


### Bug Fixes

* add missing builtin plugins registry  ([#86](https://github.com/openkcm/plugin-sdk/issues/86)) ([a4b4e44](https://github.com/openkcm/plugin-sdk/commit/a4b4e4493739c6a3de3d5073df7f3b6e0bb7e32e))
* include the build information for the BuiltIn plugin ([#90](https://github.com/openkcm/plugin-sdk/issues/90)) ([3032ddd](https://github.com/openkcm/plugin-sdk/commit/3032ddd211f0df73b674157965e6ad596ae948b9))
* introduce interface for built in plugins ([#88](https://github.com/openkcm/plugin-sdk/issues/88)) ([fc81d63](https://github.com/openkcm/plugin-sdk/commit/fc81d6305b8dcc13b6c1e63c0465019d5b278050))
* transform the plugin struct to interface ([#91](https://github.com/openkcm/plugin-sdk/issues/91)) ([843d1ea](https://github.com/openkcm/plugin-sdk/commit/843d1eaa10615a8d31678af5f6e9acc3bc036acc))
* use string request type for systeminformation ([#85](https://github.com/openkcm/plugin-sdk/issues/85)) ([5843a3d](https://github.com/openkcm/plugin-sdk/commit/5843a3d33a3f8c9a006d2c314f354fa1fe850b33))

## [0.9.1](https://github.com/openkcm/plugin-sdk/compare/v0.9.0...v0.9.1) (2025-11-24)


### Bug Fixes

* **deps:** bump google.golang.org/grpc from 1.76.0 to 1.77.0 ([#77](https://github.com/openkcm/plugin-sdk/issues/77)) ([e40d55b](https://github.com/openkcm/plugin-sdk/commit/e40d55ba5a3207024fd31ae38abc009993458bb4))
* update the configure function to return build info of the plugin ([#79](https://github.com/openkcm/plugin-sdk/issues/79)) ([d25ba67](https://github.com/openkcm/plugin-sdk/commit/d25ba6773ea8cdeffba4e3d52c40e00a0e1790fd))

## [0.9.0](https://github.com/openkcm/plugin-sdk/compare/v0.8.1...v0.9.0) (2025-11-17)


### Features

* add auth context to IDM plugin ([#75](https://github.com/openkcm/plugin-sdk/issues/75)) ([149e7b3](https://github.com/openkcm/plugin-sdk/commit/149e7b3aabec34a6b575b7fd191ecce5cf238cb1))

## [0.8.1](https://github.com/openkcm/plugin-sdk/compare/v0.8.0...v0.8.1) (2025-10-29)


### Bug Fixes

* update keystore plugin errors ([d403a26](https://github.com/openkcm/plugin-sdk/commit/d403a26dbe069ca901e1207f4eacc5186a708792))

## [0.8.0](https://github.com/openkcm/plugin-sdk/compare/v0.7.1...v0.8.0) (2025-10-14)


### Features

* Add GetGroup function ([#67](https://github.com/openkcm/plugin-sdk/issues/67)) ([d0d04d5](https://github.com/openkcm/plugin-sdk/commit/d0d04d5b8be1abfe813ba185f35c54a2b916eea4))

## [0.7.1](https://github.com/openkcm/plugin-sdk/compare/v0.7.0...v0.7.1) (2025-10-05)


### Bug Fixes

* add hclog2slog module ([#63](https://github.com/openkcm/plugin-sdk/issues/63)) ([fc81751](https://github.com/openkcm/plugin-sdk/commit/fc817515b0c61ffbd8aedc4ba73503d7ff5b7c98))
* update the content of release-please-config.json ([#65](https://github.com/openkcm/plugin-sdk/issues/65)) ([3b833c4](https://github.com/openkcm/plugin-sdk/commit/3b833c456a89a2f928b2730a31b5936d6039ea78))

## [0.7.0](https://github.com/openkcm/plugin-sdk/compare/v0.6.0...v0.7.0) (2025-09-03)


### Features

* add common keystore plugin errors ([#56](https://github.com/openkcm/plugin-sdk/issues/56)) ([02fa126](https://github.com/openkcm/plugin-sdk/commit/02fa126e61b05360c3d46b6d7a71664d20c73668))

## [0.6.0](https://github.com/openkcm/plugin-sdk/compare/v0.5.0...v0.6.0) (2025-08-21)


### Features

* add GetAllGroups function to identity management ([#53](https://github.com/openkcm/plugin-sdk/issues/53)) ([8926887](https://github.com/openkcm/plugin-sdk/commit/8926887fa0604118f4524dc69e3cb3cd0f0ea982))

## [0.5.0](https://github.com/openkcm/plugin-sdk/compare/v0.4.0...v0.5.0) (2025-08-19)


### Features

* add interface for identity management ([#44](https://github.com/openkcm/plugin-sdk/issues/44)) ([d745d3d](https://github.com/openkcm/plugin-sdk/commit/d745d3dcc177a31443ebf1821af2036131dceefd))

## [0.4.0](https://github.com/openkcm/plugin-sdk/compare/v0.3.0...v0.4.0) (2025-08-06)


### Features

* add interface for transforming crypto access data ([#43](https://github.com/openkcm/plugin-sdk/issues/43)) ([adabf82](https://github.com/openkcm/plugin-sdk/commit/adabf824a9db12818f413589fb5d5c301738d25d))

## [0.3.0](https://github.com/openkcm/plugin-sdk/compare/v0.2.0...v0.3.0) (2025-07-24)


### Features

* add interface functions for key validation and access details ([#39](https://github.com/openkcm/plugin-sdk/issues/39)) ([603e173](https://github.com/openkcm/plugin-sdk/commit/603e1734e7577b2f0370ebe37dd696f8746ffdad))
* add notification protobuf ([#36](https://github.com/openkcm/plugin-sdk/issues/36)) ([fba81a0](https://github.com/openkcm/plugin-sdk/commit/fba81a0ee92d8bd854b6aae9713328e334170a89))
* add pki client ([#37](https://github.com/openkcm/plugin-sdk/issues/37)) ([b426d03](https://github.com/openkcm/plugin-sdk/commit/b426d03b1860935b60f7312c8d73bf0570fdb141))
* update the github actions ([#41](https://github.com/openkcm/plugin-sdk/issues/41)) ([af807a0](https://github.com/openkcm/plugin-sdk/commit/af807a073cc74f3c0846e25dc3ede1526c329b01))


### Bug Fixes

* typo on certificate issuer GetCertificateValidity ([#38](https://github.com/openkcm/plugin-sdk/issues/38)) ([b1841eb](https://github.com/openkcm/plugin-sdk/commit/b1841ebf9baa191702b4f05a8d588a78a6976383))
