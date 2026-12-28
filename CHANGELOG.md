# Changelog

All notable changes to this project will be documented in this file.

## [0.36.0](https://github.com/inference-gateway/adk/compare/v0.35.3...v0.36.0) (2026-12-28)

### ✨ Features

* sync generated types with schemas v1.19.0 ([#468](https://github.com/inference-gateway/adk/issues/468)) ([f0ef4b7](https://github.com/inference-gateway/adk/commit/f0ef4b74a222c1d0af3abb46c0ee3248cfbef5d0))

### 🐛 Bug Fixes

* **server:** guard task retention cleanup against concurrent use ([#471](https://github.com/inference-gateway/adk/issues/471)) ([b262050](https://github.com/inference-gateway/adk/commit/b2620507de1a6357c2b62158d00281fbd9dca143))

### 👷 CI

* **deps:** bump github.com/inference-gateway/sdk ([#465](https://github.com/inference-gateway/adk/issues/465)) ([738200e](https://github.com/inference-gateway/adk/commit/738200e29316a24d7558102b6343bad04db3298e))
* **deps:** bump github.com/klauspost/compress ([#464](https://github.com/inference-gateway/adk/issues/464)) ([271e84e](https://github.com/inference-gateway/adk/commit/271e84e476b59617b2ad0578f285356e5be43bd8))
* **deps:** bump github.com/klauspost/compress from 1.20.1 to 1.20.2 ([#463](https://github.com/inference-gateway/adk/issues/463)) ([2f68ba5](https://github.com/inference-gateway/adk/commit/2f68ba584d881c17bf22ee852d8ff517062abdaf))
* **deps:** bump github.com/maxbrunsfeld/counterfeiter/v6 ([#466](https://github.com/inference-gateway/adk/issues/466)) ([5ecb698](https://github.com/inference-gateway/adk/commit/5ecb698249217c2d1b01c952e27d6493695fe082))
* **deps:** bump the github-actions group with 2 updates ([#470](https://github.com/inference-gateway/adk/issues/470)) ([3d5f0ba](https://github.com/inference-gateway/adk/commit/3d5f0ba28f66e7dbae31257571119b038a3a37a2))
* set up orchestrators from repos.yaml ([#467](https://github.com/inference-gateway/adk/issues/467)) ([d243c76](https://github.com/inference-gateway/adk/commit/d243c76693867d49e41ecca779d8bf06175bcc49))

## [0.35.3](https://github.com/inference-gateway/adk/compare/v0.35.2...v0.35.3) (2026-12-07)

### 👷 CI

* **release:** bump semantic-release to 26.0.1 on node 26 ([#462](https://github.com/inference-gateway/adk/issues/462)) ([336edf3](https://github.com/inference-gateway/adk/commit/336edf39e36d98de55df9779ea6b41fddb9cd5a9))

## [0.35.2](https://github.com/inference-gateway/adk/compare/v0.35.1...v0.35.2) (2026-12-07)

### ♻️ Improvements

* **server:** extract decodeEventData helper and log swallowed CloudEvent decode errors ([#460](https://github.com/inference-gateway/adk/issues/460)) ([86efca3](https://github.com/inference-gateway/adk/commit/86efca3f58a65ec406e225594149d5753fe7c821))
* **server:** reuse writeStatusUpdate for SSE status updates ([#458](https://github.com/inference-gateway/adk/issues/458)) ([f9be63a](https://github.com/inference-gateway/adk/commit/f9be63a5dc6914b73b497a4d61a1a1ba84ccce2e))
* **types:** deprecate NewTextPart and NewDataPart as aliases of CreateTextPart and CreateDataPart ([#459](https://github.com/inference-gateway/adk/issues/459)) ([8ac2796](https://github.com/inference-gateway/adk/commit/8ac27969422694989d8fece5d49dd553a90d80a9))

### 🐛 Bug Fixes

* **server:** poll tasks until terminal or interrupted state, reusing the shared predicate ([#457](https://github.com/inference-gateway/adk/issues/457)) ([a968a5d](https://github.com/inference-gateway/adk/commit/a968a5da39c2429ca3d35bb98ee5fabfac14c0a1))

### 👷 CI

* **deps:** bump the github-actions group with 2 updates ([#455](https://github.com/inference-gateway/adk/issues/455)) ([fbe8eaa](https://github.com/inference-gateway/adk/commit/fbe8eaa919a125b33c24ca6dac69e7c51619d3ce))
* **deps:** bump the gomod group across 1 directory with 12 updates ([#456](https://github.com/inference-gateway/adk/issues/456)) ([407fcc5](https://github.com/inference-gateway/adk/commit/407fcc56f2cbd252ed50c5b835326b96f1519fe0))

### 🔧 Miscellaneous

* **deps:** bump flox dependencies to latest ([#448](https://github.com/inference-gateway/adk/issues/448)) ([573efdd](https://github.com/inference-gateway/adk/commit/573efddf6347ff377dbd6e5438ce3b13fbf86d52))
* **deps:** bump oapi-codegen to v2.9.0 ([#461](https://github.com/inference-gateway/adk/issues/461)) ([874be6d](https://github.com/inference-gateway/adk/commit/874be6d3a8df5d62194dbabbea6cddad8d1bb61c))
* sync generated types with schemas v1.17.1 ([#449](https://github.com/inference-gateway/adk/issues/449)) ([2f03788](https://github.com/inference-gateway/adk/commit/2f0378805da34497abf61b174b46fa4466294919))

## [0.35.1](https://github.com/inference-gateway/adk/compare/v0.35.0...v0.35.1) (2026-12-05)

### 👷 CI

* **deps:** bump github.com/redis/go-redis/v9 from 9.23.0 to 9.24.0 in the gomod group across 1 directory ([#446](https://github.com/inference-gateway/adk/issues/446)) ([9d995ea](https://github.com/inference-gateway/adk/commit/9d995eadeb67a856fd364aa692b9d883d62defe6))
* **deps:** bump the github-actions group with 3 updates ([#445](https://github.com/inference-gateway/adk/issues/445)) ([e80aa8b](https://github.com/inference-gateway/adk/commit/e80aa8b728a0e6c9d93d73d90add12a2ccbdf902))

### 📚 Documentation

* sync generated types with schemas v1.15.1 ([#447](https://github.com/inference-gateway/adk/issues/447)) ([0bfded9](https://github.com/inference-gateway/adk/commit/0bfded990f2926e656c4128edd0e2ff2740b6a92))

## [0.35.0](https://github.com/inference-gateway/adk/compare/v0.34.2...v0.35.0) (2026-11-21)

### ✨ Features

* sync generated types with schemas v1.14.0 ([#436](https://github.com/inference-gateway/adk/issues/436)) ([0a53742](https://github.com/inference-gateway/adk/commit/0a53742d7245e83dd7e1265e5660636bbc39b661))
* sync generated types with schemas v1.14.1 ([#441](https://github.com/inference-gateway/adk/issues/441)) ([c38d8c0](https://github.com/inference-gateway/adk/commit/c38d8c018dc1b7800787aa65bec4d63d0acf72a3))

### 🐛 Bug Fixes

* **server:** handle nullable stream delta fields from sdk v1.48.0 ([#444](https://github.com/inference-gateway/adk/issues/444)) ([0009ec0](https://github.com/inference-gateway/adk/commit/0009ec09043c0f7abc3c3fded1f39036a9c7d6f4))

### 👷 CI

* align Dependabot schedule and grouping ([#439](https://github.com/inference-gateway/adk/issues/439)) ([b30b9b9](https://github.com/inference-gateway/adk/commit/b30b9b96c93e5868cc6b8794ec28846216dd761b))
* **deps:** bump the gomod group across 1 directory with 2 updates ([#434](https://github.com/inference-gateway/adk/issues/434)) ([d9f88d4](https://github.com/inference-gateway/adk/commit/d9f88d41ccd97a6770564097d779a9271c9690a6))
* set up orchestrators from repos.yaml ([#440](https://github.com/inference-gateway/adk/issues/440)) ([f3b9e07](https://github.com/inference-gateway/adk/commit/f3b9e077c047f995056659297369c84c6273533d))

### 📚 Documentation

* refresh AGENTS.md with facts verified against the current code ([#443](https://github.com/inference-gateway/adk/issues/443)) ([df80004](https://github.com/inference-gateway/adk/commit/df8000465dac891abc8d4f15ba2f49b07287a685))

### 🔧 Miscellaneous

* **deps:** bump claude-code 2.1.308 -> 2.1.318 ([#433](https://github.com/inference-gateway/adk/issues/433)) ([3d80e19](https://github.com/inference-gateway/adk/commit/3d80e1972af96b49763ee355a5ded3fa865e3c1a))
* **deps:** bump flox dependencies to latest ([#437](https://github.com/inference-gateway/adk/issues/437)) ([313f663](https://github.com/inference-gateway/adk/commit/313f6634ebbdb72efcfe4d470c992a1695b0232b))
* **deps:** bump flox dependencies to latest ([#438](https://github.com/inference-gateway/adk/issues/438)) ([ef5df8f](https://github.com/inference-gateway/adk/commit/ef5df8f90502014cea7846968e2d9e0e77e67951))
* **deps:** bump inference-gateway/sdk v1.45.0 -> v1.45.1 ([#435](https://github.com/inference-gateway/adk/issues/435)) ([59d2fdc](https://github.com/inference-gateway/adk/commit/59d2fdc6d563aac9756577801711b256787735bd))

## [0.34.2](https://github.com/inference-gateway/adk/compare/v0.34.1...v0.34.2) (2026-11-09)

### ⚠ BREAKING CHANGES

* **server:** server.RedisStorage, server.RedisStorageFactory, server.RedisClient, server.RedisPipeliner and the redis fakes in server/mocks moved to the storage/redis subpackage; QUEUE_PROVIDER=redis requires importing the subpackage with a blank import.

  * refactor(server)!: move the MCP HTTP client into an opt-in subpackage

  The metoro-io/mcp-golang backed client moves from server/mcp.go to github.com/inference-gateway/adk/server/mcp/http as http.NewHTTPMCPClient and is wired through the new server.WithMCPClientFactory option. MCPClientManager, the mcp_list_tools and mcp_call_tool selector tools and the seam stay in adk/server: mcpToolCaller and mcpToolEntry become the exported MCPToolCaller and MCPToolEntry so external transports can implement them.

  MCP_ENABLED=true with MCP_SERVERS configured now requires importing http github.com/inference-gateway/adk/server/mcp/http and passing server.WithMCPClientFactory(http.NewHTTPMCPClient) to NewMCPClientManager, which fails construction naming that import when no client is wired - the unconditional httpMCPClient default is gone.

  * docs: document the opt-in redis and mcp subpackage imports

  * chore: tidy example module dependencies after the opt-in subpackage moves

### ♻️ Improvements

* **artifacts:** make artifact storage backends opt-in subpackages to trim linked binary size ([#431](https://github.com/inference-gateway/adk/issues/431)) ([fa96f5a](https://github.com/inference-gateway/adk/commit/fa96f5a04569bd8c287ed9e8709cdb248fe0fc25))
* **examples:** align tls-server module paths with the renamed directory ([#430](https://github.com/inference-gateway/adk/issues/430)) ([8e971ea](https://github.com/inference-gateway/adk/commit/8e971ea2be926768a20415889871a28127f53023)), closes [#428](https://github.com/inference-gateway/adk/issues/428)
* **server:** make Redis storage and the MCP client opt-in subpackages ([#432](https://github.com/inference-gateway/adk/issues/432)) ([6516c05](https://github.com/inference-gateway/adk/commit/6516c0521ec016b46e43ff4181a327e28071f76c))

## [0.34.1](https://github.com/inference-gateway/adk/compare/v0.34.0...v0.34.1) (2026-11-09)

### ♻️ Improvements

* **artifacts:** replace the MinIO provider with a generic S3 provider running RustFS ([#419](https://github.com/inference-gateway/adk/issues/419)) ([b9d1ead](https://github.com/inference-gateway/adk/commit/b9d1eadd23a0893d8cc2c0d3cae21086c257bb14))
* bump go toolchain to 1.27.3 ([#429](https://github.com/inference-gateway/adk/issues/429)) ([00b5f1d](https://github.com/inference-gateway/adk/commit/00b5f1d5366aff05656a1ebe7bd324a550203b5c))

### 🐛 Bug Fixes

* **deps:** let dependabot update the example modules with the root go.mod ([#416](https://github.com/inference-gateway/adk/issues/416)) ([fc875ce](https://github.com/inference-gateway/adk/commit/fc875ce6416bfe78e9057e16472b9a7515cb3622))

### 👷 CI

* **deps:** bump actions/create-github-app-token ([#410](https://github.com/inference-gateway/adk/issues/410)) ([f023c10](https://github.com/inference-gateway/adk/commit/f023c10929c95943dfe8386067cae89b234dfcc4))
* **deps:** bump astral-sh/setup-uv ([#414](https://github.com/inference-gateway/adk/issues/414)) ([1cb9534](https://github.com/inference-gateway/adk/commit/1cb953423b9944ff0bf3426a4b51beeff6c18a41))
* **deps:** bump astral-sh/setup-uv ([#425](https://github.com/inference-gateway/adk/issues/425)) ([75d9a3a](https://github.com/inference-gateway/adk/commit/75d9a3ab06704a18168e8fb7269cc27de2b78a97))
* **deps:** bump github.com/inference-gateway/sdk from 1.42.0 to 1.43.0 in the gomod group ([#413](https://github.com/inference-gateway/adk/issues/413)) ([26c5406](https://github.com/inference-gateway/adk/commit/26c54062e4e30cc2d50b52f0ab59b0af94ce23cf))
* **deps:** bump the github-actions group with 2 updates ([#405](https://github.com/inference-gateway/adk/issues/405)) ([6c73984](https://github.com/inference-gateway/adk/commit/6c73984d1beba15c22e04d142365bb00f7d144e2))
* **deps:** bump the gomod group across 1 directory with 2 updates ([#426](https://github.com/inference-gateway/adk/issues/426)) ([ae89394](https://github.com/inference-gateway/adk/commit/ae893946f381edbf4c10d1b78ae50c09b2f7a509))
* **deps:** bump the gomod group with 10 updates ([#402](https://github.com/inference-gateway/adk/issues/402)) ([e03fe04](https://github.com/inference-gateway/adk/commit/e03fe04f9a6c5be98824f366dd5dd377625113e2))
* **deps:** bump the gomod group with 2 updates ([#409](https://github.com/inference-gateway/adk/issues/409)) ([5c41e68](https://github.com/inference-gateway/adk/commit/5c41e68c55d54c37da319bf2502a5fc13e0b58e5))
* **deps:** bump the gomod group with 3 updates ([#404](https://github.com/inference-gateway/adk/issues/404)) ([f79f1ca](https://github.com/inference-gateway/adk/commit/f79f1caf9b6359a3b73933feeff78a0af87e942c))
* **release:** label issues and PRs shipped in an rc with rc ([#418](https://github.com/inference-gateway/adk/issues/418)) ([65eb93a](https://github.com/inference-gateway/adk/commit/65eb93adfe053558faa6a168624cfd2d992af944))

### 📚 Documentation

* replace stale MinIO references and refresh examples index ([#427](https://github.com/inference-gateway/adk/issues/427)) ([9e9f63e](https://github.com/inference-gateway/adk/commit/9e9f63e374669441651c949a55a5f056c54b78b9))

### 🔧 Miscellaneous

* add deprecated include filter to model listing (sync schemas v1.4.1) ([#406](https://github.com/inference-gateway/adk/issues/406)) ([750d909](https://github.com/inference-gateway/adk/commit/750d90941e17a786cce4e0e2c8ab867f72ca9b56))
* **deps:** bump claude-code 2.1.289 -> 2.1.296 ([#407](https://github.com/inference-gateway/adk/issues/407)) ([a0d4849](https://github.com/inference-gateway/adk/commit/a0d4849ce0352c085008c03161fbb2d811c58e83))
* **deps:** bump claude-code 2.1.296 -> 2.1.308 ([#412](https://github.com/inference-gateway/adk/issues/412)) ([b87a684](https://github.com/inference-gateway/adk/commit/b87a684f9b16703455d12f8938b75ee390760ae9))
* **deps:** bump infer CLI v0.221.1 -> v0.226.0 ([#401](https://github.com/inference-gateway/adk/issues/401)) ([039213f](https://github.com/inference-gateway/adk/commit/039213f884d2160946b06ab0e859506b7d789727))
* **deps:** bump infer CLI v0.226.0 -> v0.231.1 ([#408](https://github.com/inference-gateway/adk/issues/408)) ([cab3920](https://github.com/inference-gateway/adk/commit/cab3920ed66426987535eea05d98d0b464947926))
* sync generated types with schemas v1.10.0 ([#424](https://github.com/inference-gateway/adk/issues/424)) ([8bb369d](https://github.com/inference-gateway/adk/commit/8bb369d18c218cb7f80af2faf9d2dfcc884f9005))
* sync generated types with schemas v1.2.2 ([#403](https://github.com/inference-gateway/adk/issues/403)) ([df7d56a](https://github.com/inference-gateway/adk/commit/df7d56af3f106552546a2faefc990330f9737904))
* sync generated types with schemas v1.5.0 ([#411](https://github.com/inference-gateway/adk/issues/411)) ([b752d48](https://github.com/inference-gateway/adk/commit/b752d48fe1da173f11afcef9614ad651afc7ba94))
* sync generated types with schemas v1.6.0 ([#421](https://github.com/inference-gateway/adk/issues/421)) ([aa1aebe](https://github.com/inference-gateway/adk/commit/aa1aebe8ca379774849e96412cd22aec6561148d))
* sync generated types with schemas v1.7.0 ([#423](https://github.com/inference-gateway/adk/issues/423)) ([28d56f2](https://github.com/inference-gateway/adk/commit/28d56f2305bcb4a1829044995ca050c74f55d627))

## [0.34.0](https://github.com/inference-gateway/adk/compare/v0.33.0...v0.34.0) (2026-10-06)

### ✨ Features

* **client:** return typed JSON-RPC and HTTP errors ([#400](https://github.com/inference-gateway/adk/issues/400)) ([6eba77e](https://github.com/inference-gateway/adk/commit/6eba77e981c037bdeb583bfb5a17346a8c80f0a3))

### 🔧 Miscellaneous

* **deps:** bump claude-code 2.1.285 -> 2.1.289 ([#399](https://github.com/inference-gateway/adk/issues/399)) ([aeed1c0](https://github.com/inference-gateway/adk/commit/aeed1c02b0ef2713e3bce230fbf24caf1b90c120))

## [0.33.0](https://github.com/inference-gateway/adk/compare/v0.32.2...v0.33.0) (2026-10-04)

### ✨ Features

* **server:** count streamed usage and publish it as an A2A extension ([#397](https://github.com/inference-gateway/adk/issues/397)) ([7d0af1f](https://github.com/inference-gateway/adk/commit/7d0af1ff28de40de7aeff45dedfae49d034e787c)), references [inference-gateway/cli#1526](https://github.com/inference-gateway/cli/issues/1526)

### 🐛 Bug Fixes

* **server:** wire default handlers at build time ([#396](https://github.com/inference-gateway/adk/issues/396)) ([21a1af6](https://github.com/inference-gateway/adk/commit/21a1af6dc5387e1dcb16bc0d1c8124b000da9cb6))

### 📚 Documentation

* **agents:** add code readability guidelines ([#392](https://github.com/inference-gateway/adk/issues/392)) ([c19cdd5](https://github.com/inference-gateway/adk/commit/c19cdd540d755cbbfaa7f1c2c9e068e2e6ca3026))
* correct artifacts server-side setup snippets ([#394](https://github.com/inference-gateway/adk/issues/394)) ([b92cf05](https://github.com/inference-gateway/adk/commit/b92cf056e9bbf6748b1734a4ff3efc4ecc435f20))
* use v1.0 security field names in authentication ([#395](https://github.com/inference-gateway/adk/issues/395)) ([df5d809](https://github.com/inference-gateway/adk/commit/df5d809d40222366b9327b95a7e02e8af183c4c4))

### 🔧 Miscellaneous

* sync generated types with schemas v1.2.0 ([#393](https://github.com/inference-gateway/adk/issues/393)) ([35c774b](https://github.com/inference-gateway/adk/commit/35c774b24493ab9e5f61476af57d8ad543f15060))

## [0.32.2](https://github.com/inference-gateway/adk/compare/v0.32.1...v0.32.2) (2026-10-03)

### ♻️ Improvements

* **agent:** retry stream connection with max-retries ([#386](https://github.com/inference-gateway/adk/issues/386)) ([fa0f953](https://github.com/inference-gateway/adk/commit/fa0f95363d23cdf1a2d6cf3395aac7dda957a166))

### 🐛 Bug Fixes

* **artifacts:** make max-artifacts cap per context ([#384](https://github.com/inference-gateway/adk/issues/384)) ([f4e35b3](https://github.com/inference-gateway/adk/commit/f4e35b338cb8c95ae4ac780e07c6fb6b2e086b60))
* **client:** unwrap v1.0 task and artifact stream results ([#382](https://github.com/inference-gateway/adk/issues/382)) ([669c537](https://github.com/inference-gateway/adk/commit/669c53766ee0ffa03e70b87668fd091cd2a894ab))
* keep url credentials out of agent cards and logs ([#388](https://github.com/inference-gateway/adk/issues/388)) ([aee3867](https://github.com/inference-gateway/adk/commit/aee38673adb933c8456b2e4bbc68f139945c7cce))

### 📚 Documentation

* align readme api reference with v1.0 code ([#381](https://github.com/inference-gateway/adk/issues/381)) ([abc9a0b](https://github.com/inference-gateway/adk/commit/abc9a0bafde8503c4aee1957a5c28238d58e73ce))
* correct llm and artifact config descriptions ([#380](https://github.com/inference-gateway/adk/issues/380)) ([80604fd](https://github.com/inference-gateway/adk/commit/80604fd071975c0c140dafae949a3dcc0129da5e))
* fix artifacts streaming sections ([#379](https://github.com/inference-gateway/adk/issues/379)) ([29e129f](https://github.com/inference-gateway/adk/commit/29e129f160d35196a0b74810cf6f0e6c19f65bba))

### 🔧 Miscellaneous

* **deps:** bump go to 1.26.8 ([#374](https://github.com/inference-gateway/adk/issues/374)) ([b905270](https://github.com/inference-gateway/adk/commit/b9052707557b752917da212ce5ab856c1fd42d4d))

## [0.32.1](https://github.com/inference-gateway/adk/compare/v0.32.0...v0.32.1) (2026-10-03)

### ♻️ Improvements

* check GetTask found in HandleTaskCancel ([#371](https://github.com/inference-gateway/adk/issues/371)) ([42ce65c](https://github.com/inference-gateway/adk/commit/42ce65c7c10cb7fe7773e0532976942f1d52667c))
* **client:** share sse streaming helper ([#373](https://github.com/inference-gateway/adk/issues/373)) ([b2be4a2](https://github.com/inference-gateway/adk/commit/b2be4a24a83accda332b98077ec6c5a0fb163442))
* drop unused mockgen from ci and flox ([#365](https://github.com/inference-gateway/adk/issues/365)) ([9a65c38](https://github.com/inference-gateway/adk/commit/9a65c3896fe6cb27b64a88b32e39f607d9446c3c))
* **server:** decode jsonrpc params via generic helper ([#361](https://github.com/inference-gateway/adk/issues/361)) ([9c7d33a](https://github.com/inference-gateway/adk/commit/9c7d33a5cca54ba547f5863fe5996c8e8987fe48))
* **server:** dedupe default task handler wiring ([#362](https://github.com/inference-gateway/adk/issues/362)) ([16447d1](https://github.com/inference-gateway/adk/commit/16447d1c52b535ea1ebeae293b57fb9fab048775))
* **server:** extract taskInputMessage helper ([#364](https://github.com/inference-gateway/adk/issues/364)) ([708e8ed](https://github.com/inference-gateway/adk/commit/708e8edc5e1f8ebf8ade9b8e5bbff383460d5b49))
* **server:** merge duplicated sse writers and headers ([#370](https://github.com/inference-gateway/adk/issues/370)) ([22d2e16](https://github.com/inference-gateway/adk/commit/22d2e169d342d700f58c6e949317c1e641d28832))
* **server:** use TaskState.IsTerminal for terminal checks ([#363](https://github.com/inference-gateway/adk/issues/363)) ([7b2876f](https://github.com/inference-gateway/adk/commit/7b2876fa8745cb605c34178422a3aab7fd55f9d3))
* **types:** share one cloudevent helper, use EventXxx ([#372](https://github.com/inference-gateway/adk/issues/372)) ([c9fbbf3](https://github.com/inference-gateway/adk/commit/c9fbbf38e49590f02efdc6c720c72006788afd3e))

## [0.32.0](https://github.com/inference-gateway/adk/compare/v0.31.2...v0.32.0) (2026-10-03)

### ✨ Features

* **server:** pass the a2a v1.0.1 json-rpc tck ([#354](https://github.com/inference-gateway/adk/issues/354)) ([e4ba557](https://github.com/inference-gateway/adk/commit/e4ba5573c677b0e043b4e07ad92c0c5698b64b89))

### 🐛 Bug Fixes

* **server:** accept proto field names in json-rpc params ([#352](https://github.com/inference-gateway/adk/issues/352)) ([9d50ee0](https://github.com/inference-gateway/adk/commit/9d50ee0c2c3b63e6b2786290a9dab95f0031416e))

### 📚 Documentation

* **examples:** explain the tck compatibility ceiling ([#355](https://github.com/inference-gateway/adk/issues/355)) ([0d2ffd1](https://github.com/inference-gateway/adk/commit/0d2ffd1f4ccbf0b0b25c81829a57fabb91503676))

### ✅ Miscellaneous

* run the a2a tck in ci against a go system under test ([#353](https://github.com/inference-gateway/adk/issues/353)) ([5546e81](https://github.com/inference-gateway/adk/commit/5546e81edd258ac171011c36c687f49a602b2834)), closes [#346](https://github.com/inference-gateway/adk/issues/346)

## [0.31.2](https://github.com/inference-gateway/adk/compare/v0.31.1...v0.31.2) (2026-10-03)

### 🐛 Bug Fixes

* **server:** reject push config methods when disabled ([#350](https://github.com/inference-gateway/adk/issues/350)) ([d5d4411](https://github.com/inference-gateway/adk/commit/d5d4411e2e9bec81ff0a5a31730e18ce2eb61fef))

## [0.31.1](https://github.com/inference-gateway/adk/compare/v0.31.0...v0.31.1) (2026-10-03)

### 🐛 Bug Fixes

* **client:** send a json-rpc request id with every call ([#348](https://github.com/inference-gateway/adk/issues/348)) ([3017bd4](https://github.com/inference-gateway/adk/commit/3017bd4c1fe9cbc52a50583a10d4dc16e467bb12))

## [0.31.0](https://github.com/inference-gateway/adk/compare/v0.30.2...v0.31.0) (2026-10-03)

### ✨ Features

* rename a2a json-rpc methods to the v1.0.1 names ([#342](https://github.com/inference-gateway/adk/issues/342)) ([4d352e4](https://github.com/inference-gateway/adk/commit/4d352e4d75d0c13a83cc66dae8fc2fcb3e49719a)), closes [#341](https://github.com/inference-gateway/adk/issues/341)

### 🐛 Bug Fixes

* close the a2a v1.0.1 json-rpc protocol gaps found by the tck ([#347](https://github.com/inference-gateway/adk/issues/347)) ([675e993](https://github.com/inference-gateway/adk/commit/675e993bfcb1448b9237aac92e62fb18b8091131)), references [#344](https://github.com/inference-gateway/adk/issues/344)
* **server:** send push notifications as a2a+json StreamResponse ([#345](https://github.com/inference-gateway/adk/issues/345)) ([9285f07](https://github.com/inference-gateway/adk/commit/9285f07c8175c60b281611a0e644905aa9bd0f16)), closes [#343](https://github.com/inference-gateway/adk/issues/343)

## [0.30.2](https://github.com/inference-gateway/adk/compare/v0.30.1...v0.30.2) (2026-10-02)

### 🔧 Miscellaneous

* **deps:** bump inference-gateway/sdk to v1.41.0 ([#340](https://github.com/inference-gateway/adk/issues/340)) ([511c441](https://github.com/inference-gateway/adk/commit/511c441431a3c9254371c976ab5b029cff8aa410))

## [0.30.1](https://github.com/inference-gateway/adk/compare/v0.30.0...v0.30.1) (2026-10-02)

### 🔧 Miscellaneous

* **deps:** bump claude-code 2.1.283 -> 2.1.285 ([#339](https://github.com/inference-gateway/adk/issues/339)) ([81d041a](https://github.com/inference-gateway/adk/commit/81d041aa49f97dba1ba19c3ed51e0a197bd17caa))

## [0.30.0](https://github.com/inference-gateway/adk/compare/v0.29.0...v0.30.0) (2026-10-01)

### ✨ Features

* add schemas-sync task and workflow caller ([#335](https://github.com/inference-gateway/adk/issues/335)) ([2c7d40a](https://github.com/inference-gateway/adk/commit/2c7d40acda64709c4accddf051527621a02cdb49))
* **server:** bind address and static bearer-token auth ([#338](https://github.com/inference-gateway/adk/issues/338)) ([7acc1d2](https://github.com/inference-gateway/adk/commit/7acc1d211e109bf4e4b1d78a98582a6d43c1c673)), closes [#330](https://github.com/inference-gateway/adk/issues/330)

### ♻️ Improvements

* migrate client, server and examples to a2a v1.0.1 types ([#337](https://github.com/inference-gateway/adk/issues/337)) ([02f354b](https://github.com/inference-gateway/adk/commit/02f354badd88a10c3b44b109e1cb7f99028d699d)), closes [#329](https://github.com/inference-gateway/adk/issues/329)
* regenerate a2a types after required-array fix ([#327](https://github.com/inference-gateway/adk/issues/327)) ([23ed137](https://github.com/inference-gateway/adk/commit/23ed137bcfb72891afc728500a897dca7ea76459))

### 👷 CI

* **deps:** bump github.com/inference-gateway/sdk from 1.37.2 to 1.40.2 in the gomod group ([#333](https://github.com/inference-gateway/adk/issues/333)) ([91dd6f9](https://github.com/inference-gateway/adk/commit/91dd6f9aba5437a74231f833877125369aab9f58))

### 📚 Documentation

* **agents:** add code readability guidelines ([#328](https://github.com/inference-gateway/adk/issues/328)) ([2a61535](https://github.com/inference-gateway/adk/commit/2a61535c0e7ee46081395fb1d2dc741ce922b909))

### 🔧 Miscellaneous

* **deps:** bump claude-code 2.1.280 -> 2.1.283 ([#331](https://github.com/inference-gateway/adk/issues/331)) ([febe243](https://github.com/inference-gateway/adk/commit/febe243bbc457bd21afa129d0456a7115a135378))
* **deps:** bump infer CLI v0.208.0 -> v0.218.0 ([#332](https://github.com/inference-gateway/adk/issues/332)) ([0ca392b](https://github.com/inference-gateway/adk/commit/0ca392b568a50381ec810ac18a1fc8ed37599a10))
* **deps:** bump infer CLI v0.218.0 -> v0.221.1 ([#334](https://github.com/inference-gateway/adk/issues/334)) ([9f4e3b7](https://github.com/inference-gateway/adk/commit/9f4e3b795c63ea97ead11ff47ac0aacba70f9d78))

## [0.29.0](https://github.com/inference-gateway/adk/compare/v0.28.0...v0.29.0) (2026-09-26)

### ✨ Features

* forward image file parts to vision models ([#325](https://github.com/inference-gateway/adk/issues/325)) ([05a3d38](https://github.com/inference-gateway/adk/commit/05a3d38e7e2651317ebe5cd336c4a1f5a6d2b69a))

### 🐛 Bug Fixes

* apply TASK_RETENTION_* instead of purging finished tasks ([#323](https://github.com/inference-gateway/adk/issues/323)) ([aa580a2](https://github.com/inference-gateway/adk/commit/aa580a20ccc9d7f23503d28b4c7db699cc50cc75))

### 👷 CI

* **claude:** centralize claude.yml via reusable workflow ([#314](https://github.com/inference-gateway/adk/issues/314)) ([2a6d7b8](https://github.com/inference-gateway/adk/commit/2a6d7b81ab910513d2cb0601ec9530392c8a9534))
* **deps:** bump github.com/go-jose/go-jose/v4 from 4.1.4 to 4.1.5 in the gomod group ([#311](https://github.com/inference-gateway/adk/issues/311)) ([62f2de0](https://github.com/inference-gateway/adk/commit/62f2de0919294c73750803f024e6360bf0348357))

### 📚 Documentation

* align artifacts guide with ArtifactService API ([#322](https://github.com/inference-gateway/adk/issues/322)) ([d672e48](https://github.com/inference-gateway/adk/commit/d672e4824539c5778390a5b1a4d183408d892278))
* clarify OTEL_* prefixing in telemetry docs ([#321](https://github.com/inference-gateway/adk/issues/321)) ([d9fcb43](https://github.com/inference-gateway/adk/commit/d9fcb43074264e5683f190871e3cc0664a5ea5fb))
* correct README config tables and examples ([#324](https://github.com/inference-gateway/adk/issues/324)) ([d5d6c97](https://github.com/inference-gateway/adk/commit/d5d6c9708510095b7f69d606085c38f069ac6821))
* refresh AGENTS.md with verified commands and conventions ([#310](https://github.com/inference-gateway/adk/issues/310)) ([29b0030](https://github.com/inference-gateway/adk/commit/29b0030922d05c33282c6bc6f2f270093bbc868f))

### 🔧 Miscellaneous

* **deps:** bump claude-code 2.1.266 -> 2.1.278 ([#312](https://github.com/inference-gateway/adk/issues/312)) ([09985f0](https://github.com/inference-gateway/adk/commit/09985f0fdd50cf84b7b756d57253a6a9bed27998))
* **deps:** bump claude-code 2.1.278 -> 2.1.280 ([#315](https://github.com/inference-gateway/adk/issues/315)) ([a1de251](https://github.com/inference-gateway/adk/commit/a1de2518449c910cfcbfd408b1c172ae83e3c0ea))
* **deps:** bump infer CLI v0.192.0 -> v0.205.3 ([#313](https://github.com/inference-gateway/adk/issues/313)) ([bc8997f](https://github.com/inference-gateway/adk/commit/bc8997fac3ade99c0cb712a093ac3337ec8f8df1))
* **deps:** bump infer CLI v0.205.3 -> v0.208.0 ([#316](https://github.com/inference-gateway/adk/issues/316)) ([977fb69](https://github.com/inference-gateway/adk/commit/977fb69470a8f406f314c3000097807cce0cf385))
* **examples:** Bump Keycloak to 26.7.4 ([#309](https://github.com/inference-gateway/adk/issues/309)) ([845dce5](https://github.com/inference-gateway/adk/commit/845dce540fe099638d7881a7d93a7242696149cb))

## [0.28.0](https://github.com/inference-gateway/adk/compare/v0.27.0...v0.28.0) (2026-09-16)

### ✨ Features

* **auth:** Verify bearer tokens by issuer and audience ([#308](https://github.com/inference-gateway/adk/issues/308)) ([82d3506](https://github.com/inference-gateway/adk/commit/82d3506db23f91ace1283c82ce0fe862f8d9fea6))

### 🔧 Miscellaneous

* **lint:** enforce Go import grouping and named imports ([#307](https://github.com/inference-gateway/adk/issues/307)) ([b83541a](https://github.com/inference-gateway/adk/commit/b83541a2fac4a598593f6ad1e5e651db273e205e))

## [0.27.0](https://github.com/inference-gateway/adk/compare/v0.26.6...v0.27.0) (2026-09-15)

### ✨ Features

* **server:** wrap every tool execution in a tool.<name> span ([#305](https://github.com/inference-gateway/adk/issues/305)) ([8523c8a](https://github.com/inference-gateway/adk/commit/8523c8a35cb9959e3f2980f448a8ce7fe0691307))

## [0.26.6](https://github.com/inference-gateway/adk/compare/v0.26.5...v0.26.6) (2026-09-15)

### 🐛 Bug Fixes

* **server:** propagate trace context on LLM client requests ([#304](https://github.com/inference-gateway/adk/issues/304)) ([8e884ec](https://github.com/inference-gateway/adk/commit/8e884ec2c605bda7ed8798034cc290b15077e1e3))

### 🔧 Miscellaneous

* **deps:** bump claude-code 2.1.245 -> 2.1.266 ([#302](https://github.com/inference-gateway/adk/issues/302)) ([3695e2f](https://github.com/inference-gateway/adk/commit/3695e2f754aeefd8c80452b14286003f4ed7c03d))
* **deps:** bump go-task, markdownlint-cli and golangci-lint flox pins ([#301](https://github.com/inference-gateway/adk/issues/301)) ([0366587](https://github.com/inference-gateway/adk/commit/0366587c2ff90636ce8bc1a62def7653057bf611))
* **deps:** bump infer CLI v0.183.0 -> v0.192.0 ([#303](https://github.com/inference-gateway/adk/issues/303)) ([1ebcac1](https://github.com/inference-gateway/adk/commit/1ebcac144b46116049281b55ed9d91052a267ef7))

## [0.26.5](https://github.com/inference-gateway/adk/compare/v0.26.4...v0.26.5) (2026-09-11)

### 🐛 Bug Fixes

* **deps:** bump go toolchain to 1.26.6 and x/crypto to v0.56.0 for cves ([#294](https://github.com/inference-gateway/adk/issues/294)) ([00fc738](https://github.com/inference-gateway/adk/commit/00fc7380c0f482884ab93274f3eac7752ec9fb12))

### 👷 CI

* **claude:** centralize claude.yml via reusable workflow ([#286](https://github.com/inference-gateway/adk/issues/286)) ([53d142b](https://github.com/inference-gateway/adk/commit/53d142b5e01223010fb77701eae3e4af9b85627c))
* **deps:** bump github.com/stretchr/testify from 1.12.0 to 1.12.1 in the gomod group ([#284](https://github.com/inference-gateway/adk/issues/284)) ([0819341](https://github.com/inference-gateway/adk/commit/0819341be8a45e1e43de1885608e9b71d7e27ff2))
* **deps:** bump golang.org/x/oauth2 from 0.36.0 to 0.37.0 in the gomod group ([#299](https://github.com/inference-gateway/adk/issues/299)) ([b653f04](https://github.com/inference-gateway/adk/commit/b653f042b9cea0a1552f5d0752c036d3ce250407))
* **deps:** bump google.golang.org/grpc ([#291](https://github.com/inference-gateway/adk/issues/291)) ([00ac13c](https://github.com/inference-gateway/adk/commit/00ac13c52affd83e3d9326c63f943a8229596570))
* **deps:** bump the gomod group with 10 updates ([#290](https://github.com/inference-gateway/adk/issues/290)) ([108a8c4](https://github.com/inference-gateway/adk/commit/108a8c481640fa1d71a7e7c93281a88f34527591))

### 📚 Documentation

* add AGENTS.md following the agents.md standard ([#289](https://github.com/inference-gateway/adk/issues/289)) ([cecbada](https://github.com/inference-gateway/adk/commit/cecbadaaefc2758c7eba1a5d68156a5cc25d1725))
* rewrite AGENTS.md to the agents.md standard ([#288](https://github.com/inference-gateway/adk/issues/288)) ([a85498f](https://github.com/inference-gateway/adk/commit/a85498fb7b09ecd22c8d06607d877d3f37ef8638))

### 🔧 Miscellaneous

* **deps:** bump all module dependencies to latest ([#298](https://github.com/inference-gateway/adk/issues/298)) ([f5d9cfd](https://github.com/inference-gateway/adk/commit/f5d9cfd50ebd41a1507a69fb5217cf10d9101e34))
* **deps:** bump claude-code 2.1.201 -> 2.1.238 ([#285](https://github.com/inference-gateway/adk/issues/285)) ([21dbd0f](https://github.com/inference-gateway/adk/commit/21dbd0fa6259fb564de34a263353f4a55a198444))
* **deps:** bump claude-code 2.1.238 -> 2.1.245 ([#293](https://github.com/inference-gateway/adk/issues/293)) ([47c4649](https://github.com/inference-gateway/adk/commit/47c46499e0b1352f0823e6f3cc66d1f4c0ab8774))
* **deps:** bump go toolchain to 1.26.7 and pin explicitly ([#297](https://github.com/inference-gateway/adk/issues/297)) ([d7e08cc](https://github.com/inference-gateway/adk/commit/d7e08cc108249f03e316493000cfa8c6dc537f69))
* **deps:** bump infer CLI v0.181.0 -> v0.183.0 ([#287](https://github.com/inference-gateway/adk/issues/287)) ([68c53a4](https://github.com/inference-gateway/adk/commit/68c53a498d9a9d09e3c5650b9915ee11210c62ed))
* **deps:** bump inference-gateway/sdk to v1.37.2 ([#300](https://github.com/inference-gateway/adk/issues/300)) ([e2c97ab](https://github.com/inference-gateway/adk/commit/e2c97ab44f5bed54a2ca6e4f3363aea9f797fd07))

## [0.26.4](https://github.com/inference-gateway/adk/compare/v0.26.3...v0.26.4) (2026-08-25)

### 🐛 Bug Fixes

* **auth:** fail closed when enabled with missing OIDC config ([#282](https://github.com/inference-gateway/adk/issues/282)) ([d821387](https://github.com/inference-gateway/adk/commit/d821387dfcea0dff041c15a628998e852ac059d4))

### 👷 CI

* **deps:** bump the gomod group with 2 updates ([#280](https://github.com/inference-gateway/adk/issues/280)) ([56b280f](https://github.com/inference-gateway/adk/commit/56b280f94622f795dab842b52d90979a1cffc92e))

### 🔧 Miscellaneous

* **deps:** bump infer CLI v0.164.0 -> v0.181.0 ([#283](https://github.com/inference-gateway/adk/issues/283)) ([68348ea](https://github.com/inference-gateway/adk/commit/68348ea9d535f45c5835b3f5b944ea9948a2f0ed))

## [0.26.3](https://github.com/inference-gateway/adk/compare/v0.26.2...v0.26.3) (2026-08-13)

### 🐛 Bug Fixes

* **otel:** append signal path to path-less OTLP HTTP endpoint URLs ([#279](https://github.com/inference-gateway/adk/issues/279)) ([177c659](https://github.com/inference-gateway/adk/commit/177c65985eb5adc4a2c1379106252dda65a0c816)), references [#278](https://github.com/inference-gateway/adk/issues/278)

### 👷 CI

* **deps:** bump the gomod group with 12 updates ([#278](https://github.com/inference-gateway/adk/issues/278)) ([3e977ce](https://github.com/inference-gateway/adk/commit/3e977cefad337309337d5d11d751d8b79c845ae3))

## [0.26.2](https://github.com/inference-gateway/adk/compare/v0.26.1...v0.26.2) (2026-08-07)

### 🐛 Bug Fixes

* **auth:** propagate verified OIDC claims through background task processor to callbacks ([#277](https://github.com/inference-gateway/adk/issues/277)) ([3ed43e8](https://github.com/inference-gateway/adk/commit/3ed43e80f66034cd496f35ae8d5fd91bda2590da)), references [#276](https://github.com/inference-gateway/adk/issues/276)

### 🔧 Miscellaneous

* **deps:** bump infer CLI v0.155.0 -> v0.164.0 ([#275](https://github.com/inference-gateway/adk/issues/275)) ([667db59](https://github.com/inference-gateway/adk/commit/667db59f6259e226d7b506a9875742e5215784bb))

## [0.26.1](https://github.com/inference-gateway/adk/compare/v0.26.0...v0.26.1) (2026-08-01)

### 👷 CI

* **claude:** centralize claude.yml via reusable workflow ([#272](https://github.com/inference-gateway/adk/issues/272)) ([ea1ec0e](https://github.com/inference-gateway/adk/commit/ea1ec0e015c9f77b5c6a45b527921cac844bed6e))
* **claude:** centralize claude.yml via reusable workflow ([#273](https://github.com/inference-gateway/adk/issues/273)) ([f5e2246](https://github.com/inference-gateway/adk/commit/f5e2246c0c3c787d3e316f749f175757ba9ce3b1))

### 🔧 Miscellaneous

* **deps:** bump infer CLI v0.153.1 -> v0.155.0 ([#271](https://github.com/inference-gateway/adk/issues/271)) ([3f4fb88](https://github.com/inference-gateway/adk/commit/3f4fb88eb4f986f340c9852ad80c73c6e77b31ce))
* **deps:** bump sdk version v1.30.0 -> v1.33.0 ([#274](https://github.com/inference-gateway/adk/issues/274)) ([cca59d0](https://github.com/inference-gateway/adk/commit/cca59d09f9c469a2f654c02badd7dff177486b09))

## [0.26.0](https://github.com/inference-gateway/adk/compare/v0.25.4...v0.26.0) (2026-07-30)

### ✨ Features

* implement A2A card-driven authentication flow ([#267](https://github.com/inference-gateway/adk/issues/267)) ([c36bcdc](https://github.com/inference-gateway/adk/commit/c36bcdcc55bb665e5f1d801ad37af734ab35b103)), closes [#40](https://github.com/inference-gateway/adk/issues/40)

### 👷 CI

* **claude:** centralize claude.yml via reusable workflow ([#270](https://github.com/inference-gateway/adk/issues/270)) ([6162bac](https://github.com/inference-gateway/adk/commit/6162bac89dbe1a177213d05af9c8e99fe5df2cc1))

## [0.25.4](https://github.com/inference-gateway/adk/compare/v0.25.3...v0.25.4) (2026-07-29)

### ♻️ Improvements

* **config:** rename *_ENABLE env vars to *_ENABLED for consistency ([#269](https://github.com/inference-gateway/adk/issues/269)) ([fef1d14](https://github.com/inference-gateway/adk/commit/fef1d14da86cba425070f9e9c21618331faaa161))

## [0.25.3](https://github.com/inference-gateway/adk/compare/v0.25.2...v0.25.3) (2026-07-29)

### 👷 CI

* **claude:** centralize claude.yml via reusable workflow ([#266](https://github.com/inference-gateway/adk/issues/266)) ([73a0fda](https://github.com/inference-gateway/adk/commit/73a0fda96e4a02fdb97d48071619f975a6801612))
* **deps:** bump github.com/prometheus/client_golang from 1.24.0 to 1.24.1 in the gomod group ([#265](https://github.com/inference-gateway/adk/issues/265)) ([730a5a4](https://github.com/inference-gateway/adk/commit/730a5a4489d7a1954db3685d1f98a0d2c4ce5496))

## [0.25.2](https://github.com/inference-gateway/adk/compare/v0.25.1...v0.25.2) (2026-07-28)

### 🔧 Miscellaneous

* **deps:** bump inference-gateway/sdk from v1.26.0 to v1.30.0 ([#264](https://github.com/inference-gateway/adk/issues/264)) ([c006d0b](https://github.com/inference-gateway/adk/commit/c006d0b8d08cc8aa736d6b4d76df2e44f5624bfa))

## [0.25.1](https://github.com/inference-gateway/adk/compare/v0.25.0...v0.25.1) (2026-07-28)

### 🐛 Bug Fixes

* **ci:** update maintainer app ID to client ID in workflows and documentation ([e992029](https://github.com/inference-gateway/adk/commit/e99202918d8c83051c8c8ef7b8aa3fd8b21618c4))

### 👷 CI

* **claude:** centralize claude.yml via reusable workflow ([#263](https://github.com/inference-gateway/adk/issues/263)) ([1806cae](https://github.com/inference-gateway/adk/commit/1806cae2d0121cf8e48e110816c57e941cd604bb))

### 🔧 Miscellaneous

* **deps:** bump infer CLI v0.147.1 -> v0.153.1 ([#262](https://github.com/inference-gateway/adk/issues/262)) ([adb76e9](https://github.com/inference-gateway/adk/commit/adb76e9ad3b3a60a27bc27582eeb542a992353e4))

## [0.25.0](https://github.com/inference-gateway/adk/compare/v0.24.0...v0.25.0) (2026-07-24)

### ✨ Features

* add go skills adapted for adk conventions ([#259](https://github.com/inference-gateway/adk/issues/259)) ([a294b86](https://github.com/inference-gateway/adk/commit/a294b86a5342b9f41355f38cd485a72ccd91cedc))

### ♻️ Improvements

* generate A2A types with oapi-codegen ([#258](https://github.com/inference-gateway/adk/issues/258)) ([50925ac](https://github.com/inference-gateway/adk/commit/50925acedbc5dce9a3f82dfeda863b09c7ee62fb)), closes [#257](https://github.com/inference-gateway/adk/issues/257)

### 👷 CI

* **claude:** centralize claude.yml via reusable workflow ([#255](https://github.com/inference-gateway/adk/issues/255)) ([e558338](https://github.com/inference-gateway/adk/commit/e558338cbcb0b7431c93be16913c7a3de515e50b))
* **claude:** centralize claude.yml via reusable workflow ([#256](https://github.com/inference-gateway/adk/issues/256)) ([5c05352](https://github.com/inference-gateway/adk/commit/5c053528cd63573d73878c9a5e7af537b6f65d12))

### 🔧 Miscellaneous

* add symlink .claude/skills -> .agents/skills ([#260](https://github.com/inference-gateway/adk/issues/260)) ([b518e13](https://github.com/inference-gateway/adk/commit/b518e13cd7dc9a8e64341010175cec9123f3b59b))
* move pre-commit hook from scripts/ to .githooks/ ([#261](https://github.com/inference-gateway/adk/issues/261)) ([2f5b989](https://github.com/inference-gateway/adk/commit/2f5b98943db28a9e3a9120666d56f6777a37131a))

## [0.24.0](https://github.com/inference-gateway/adk/compare/v0.23.4...v0.24.0) (2026-07-22)

### ✨ Features

* add llamacpp provider support ([#240](https://github.com/inference-gateway/adk/issues/240)) ([5c5a3a1](https://github.com/inference-gateway/adk/commit/5c5a3a1e9946efee60a2c76654f06e5eaa1558b5))
* connect A2A servers to MCP servers via a tool selector ([#251](https://github.com/inference-gateway/adk/issues/251)) ([6661fd7](https://github.com/inference-gateway/adk/commit/6661fd72971613f2d4439dc2d8fd064e4683ec4a))
* group artifact storage paths by context (session) id ([#249](https://github.com/inference-gateway/adk/issues/249)) ([8568314](https://github.com/inference-gateway/adk/commit/8568314272d01595cd1143ad29c166ffb9fe39b0))

### 👷 CI

* **deps:** bump github.com/buger/jsonparser from 1.1.1 to 1.1.2 ([#254](https://github.com/inference-gateway/adk/issues/254)) ([c1f3ba1](https://github.com/inference-gateway/adk/commit/c1f3ba1c2e3a1d7734d8e32f737eb0eec29c0861))
* **deps:** bump github.com/buger/jsonparser in /examples/streaming/server ([#253](https://github.com/inference-gateway/adk/issues/253)) ([9d7e381](https://github.com/inference-gateway/adk/commit/9d7e381e9405ec08ce94ee11a51e4b5c268a2452))
* **deps:** bump google.golang.org/grpc ([#245](https://github.com/inference-gateway/adk/issues/245)) ([0ab9cea](https://github.com/inference-gateway/adk/commit/0ab9ceaebd44bbaf9d1f64d07bd700625a48dd1e))
* **deps:** bump google.golang.org/grpc ([#247](https://github.com/inference-gateway/adk/issues/247)) ([9eea011](https://github.com/inference-gateway/adk/commit/9eea011d759ce10a4164806d7d5972a43a233466))
* **deps:** bump google.golang.org/grpc ([#248](https://github.com/inference-gateway/adk/issues/248)) ([9dd74e4](https://github.com/inference-gateway/adk/commit/9dd74e4b0ac25c5741eeec1d065602284662ad94))
* **deps:** bump google.golang.org/grpc from 1.81.1 to 1.82.1 ([#246](https://github.com/inference-gateway/adk/issues/246)) ([b2d2d99](https://github.com/inference-gateway/adk/commit/b2d2d99f4df52163af6355329140b5bb254fe5cf))
* **deps:** bump the github-actions group with 2 updates ([#243](https://github.com/inference-gateway/adk/issues/243)) ([edb2bdd](https://github.com/inference-gateway/adk/commit/edb2bddc476de2737823c413ccecd5cf1269ae7c))
* **deps:** bump the gomod group with 3 updates ([#244](https://github.com/inference-gateway/adk/issues/244)) ([5dff39e](https://github.com/inference-gateway/adk/commit/5dff39e56adc2a086a13ad1dc6fe284dc3b58802))

### 🔧 Miscellaneous

* **deps:** sync go.sum and examples to sdk v1.22.0 ([#242](https://github.com/inference-gateway/adk/issues/242)) ([600a505](https://github.com/inference-gateway/adk/commit/600a5057ec9a7052b2d123bbfa937d284a92eba9))
* **deps:** update inference-gateway/sdk to version 1.22.0 ([afd652c](https://github.com/inference-gateway/adk/commit/afd652c85a84724d14717f45ab56309ae4f23951))

## [0.23.4](https://github.com/inference-gateway/adk/compare/v0.23.3...v0.23.4) (2026-07-17)

### 🔧 Miscellaneous

* **deps:** bump infer CLI v0.146.0 -> v0.147.1 ([#237](https://github.com/inference-gateway/adk/issues/237)) ([227a68b](https://github.com/inference-gateway/adk/commit/227a68b06b9efeaef147c8a87c048e2e36ff4afb))
* **deps:** update inference-gateway/sdk and oapi-codegen/runtime dependencies to v1.21.1 and v1.5.0 respectively across multiple examples and the main module. ([23a97f2](https://github.com/inference-gateway/adk/commit/23a97f24f917245528e23f92fa990c04f07bd904))

## [0.23.3](https://github.com/inference-gateway/adk/compare/v0.23.2...v0.23.3) (2026-07-16)

### 🐛 Bug Fixes

* **otel:** propagate trace context into background task processing ([#236](https://github.com/inference-gateway/adk/issues/236)) ([6ca6c6d](https://github.com/inference-gateway/adk/commit/6ca6c6d29fc1e9835f9863fb408eaa725250ff5f)), closes [#235](https://github.com/inference-gateway/adk/issues/235)

### 🔧 Miscellaneous

* **release:** update GitHub App credentials to use RELEASER_APP_ID and RELEASER_APP_PRIVATE_KEY ([04ce237](https://github.com/inference-gateway/adk/commit/04ce237bec559e953cc662b626a0e07c33e0dd50))

## [0.23.2](https://github.com/inference-gateway/adk/compare/v0.23.1...v0.23.2) (2026-07-15)

### 🐛 Bug Fixes

* make telemetry enable the sole trace export gate ([#234](https://github.com/inference-gateway/adk/issues/234)) ([d9da8c5](https://github.com/inference-gateway/adk/commit/d9da8c5ab512516b7a619c5c27fe150dbe01094f)), closes [#233](https://github.com/inference-gateway/adk/issues/233)

### 🔧 Miscellaneous

* remove retired go report card badge from README ([be1e900](https://github.com/inference-gateway/adk/commit/be1e9002c9cdf66675246b34000254ed9d288129))
* update flox environment packages ([d82f73d](https://github.com/inference-gateway/adk/commit/d82f73ddb9d64ac1a0227cfed8f1fac8eb78f0d1))

## [0.23.1](https://github.com/inference-gateway/adk/compare/v0.23.0...v0.23.1) (2026-07-15)

### 👷 CI

* **deps:** bump actions/setup-node in the github-actions group ([#231](https://github.com/inference-gateway/adk/issues/231)) ([dc68165](https://github.com/inference-gateway/adk/commit/dc68165be4403d8ea8944a130a74012fb3b4c14f))
* **deps:** bump the gomod group with 3 updates ([#232](https://github.com/inference-gateway/adk/issues/232)) ([8899071](https://github.com/inference-gateway/adk/commit/88990718ae934ac76d6a53974dacbff8de456416))

### 🔧 Miscellaneous

* **deps:** bump inference-gateway/sdk from v1.19.0 to v1.21.0 ([#230](https://github.com/inference-gateway/adk/issues/230)) ([2afd2f8](https://github.com/inference-gateway/adk/commit/2afd2f80d45c28bc7a9ed9f971f8fca1e9cfe932))

## [0.23.0](https://github.com/inference-gateway/adk/compare/v0.22.0...v0.23.0) (2026-07-14)

### ✨ Features

* OTel-aligned telemetry config and OTLP metrics push ([#228](https://github.com/inference-gateway/adk/issues/228)) ([673ca4b](https://github.com/inference-gateway/adk/commit/673ca4baf9dc96e747fc3748db09325795232c9b))

### ♻️ Improvements

* **server:** remove redundant comment ([e98bde4](https://github.com/inference-gateway/adk/commit/e98bde40ab200ece3be610106528ae303bd06d3a))

## [0.22.0](https://github.com/inference-gateway/adk/compare/v0.21.0...v0.22.0) (2026-07-14)

### ✨ Features

* **telemetry:** add OTLP trace export, W3C trace propagation, and library reuse support ([#223](https://github.com/inference-gateway/adk/issues/223)) ([6752db7](https://github.com/inference-gateway/adk/commit/6752db70cd22fe8c6fa30649e2e149d8fae0dd7e))

## [0.21.0](https://github.com/inference-gateway/adk/compare/v0.20.0...v0.21.0) (2026-07-14)

### ✨ Features

* automate provider propagation from canonical openapi.yaml via task generate ([#212](https://github.com/inference-gateway/adk/issues/212)) ([c0abb44](https://github.com/inference-gateway/adk/commit/c0abb44dc50ae9e6e1a29fe427c76633e66c89d9))

### 🐛 Bug Fixes

* **client:** add Transport field to Config for custom HTTP transport ([#222](https://github.com/inference-gateway/adk/issues/222)) ([bcf0e71](https://github.com/inference-gateway/adk/commit/bcf0e71740abf96f1ae659f6bf46ff705a1892cd)), closes [#221](https://github.com/inference-gateway/adk/issues/221)

### 👷 CI

* **claude:** centralize claude.yml via reusable workflow ([#218](https://github.com/inference-gateway/adk/issues/218)) ([5a63886](https://github.com/inference-gateway/adk/commit/5a63886ae07b26965dcf52c940292ae96e8ae199))
* **deps:** bump golang.org/x/crypto from 0.51.0 to 0.52.0 ([#210](https://github.com/inference-gateway/adk/issues/210)) ([db5a58f](https://github.com/inference-gateway/adk/commit/db5a58f565eca42a82986b3d8f50d870019db4ff))
* **deps:** bump inference-gateway/.github/.github/workflows/claude.yml ([#211](https://github.com/inference-gateway/adk/issues/211)) ([5b27d9e](https://github.com/inference-gateway/adk/commit/5b27d9ef356ed083389e9948ef3785c0d4da72e4))
* **infer:** centralize infer.yml via reusable workflow ([#215](https://github.com/inference-gateway/adk/issues/215)) ([2459877](https://github.com/inference-gateway/adk/commit/245987722b6e55e77690ed03610162140632b754))
* **infer:** centralize infer.yml via reusable workflow ([#216](https://github.com/inference-gateway/adk/issues/216)) ([aad952c](https://github.com/inference-gateway/adk/commit/aad952ca4ef9ede01728eaff465b3f20f117175b))
* **release:** update semantic release and plugins to latest versions with local installation ([5da6379](https://github.com/inference-gateway/adk/commit/5da6379ec9d51fbab4394dc9a674b77e138469e2))
* restrict default workflow token permissions to contents: read ([#214](https://github.com/inference-gateway/adk/issues/214)) ([190c5a5](https://github.com/inference-gateway/adk/commit/190c5a5d8248d9addea7b98f57e812879e7285d9))

### 🔧 Miscellaneous

* **deps:** bump claude-code 2.1.197 -> 2.1.201 ([#206](https://github.com/inference-gateway/adk/issues/206)) ([1e3b67a](https://github.com/inference-gateway/adk/commit/1e3b67a4422466384c0298056742ac098d38fe0b))
* **deps:** bump claude-code-action v1.0.165 -> v1.0.169 ([#217](https://github.com/inference-gateway/adk/issues/217)) ([73e7b6c](https://github.com/inference-gateway/adk/commit/73e7b6c6ee32a8d5abc1ecc422ef2f4cffa06fae))
* **deps:** bump infer CLI v0.130.1 -> v0.133.0, infer-action v0.23.1 -> v0.26.0 ([#207](https://github.com/inference-gateway/adk/issues/207)) ([d14f2f1](https://github.com/inference-gateway/adk/commit/d14f2f137abbdc7fb3be29faa70640bce0787bbc))
* **deps:** bump infer CLI v0.133.0 -> v0.133.1, infer-action v0.26.0 -> v0.27.1 ([#208](https://github.com/inference-gateway/adk/issues/208)) ([483cf9b](https://github.com/inference-gateway/adk/commit/483cf9b8ee3b8bef8f7b53fdf14b2a2b69536e97))
* **deps:** bump infer CLI v0.133.1 -> v0.137.0, infer-action v0.27.1 -> v0.29.0 ([#209](https://github.com/inference-gateway/adk/issues/209)) ([90968f3](https://github.com/inference-gateway/adk/commit/90968f39c25a1576e0fcfbdd6600b45c0ba058c4))
* **deps:** bump infer CLI v0.137.0 -> v0.138.0, infer-action v0.29.0 -> v0.30.1 ([#213](https://github.com/inference-gateway/adk/issues/213)) ([6f89461](https://github.com/inference-gateway/adk/commit/6f8946175ba077a338ae89f6f0a160cdf619782e))
* **deps:** bump infer CLI v0.138.0 -> v0.141.0 ([#219](https://github.com/inference-gateway/adk/issues/219)) ([62a1a49](https://github.com/inference-gateway/adk/commit/62a1a49cdc78e73ce1ab281ba632cabab79df5e5))
* **release:** update Git author and committer names to use app slug ([57a9b4a](https://github.com/inference-gateway/adk/commit/57a9b4ac8dd6f0bec1363f22f58af26ae432ae1a))
* update flox environment packages ([ff06ac5](https://github.com/inference-gateway/adk/commit/ff06ac56cc9e21809e4eb6b32d25b5466f36078b))

## [0.20.0](https://github.com/inference-gateway/adk/compare/v0.19.0...v0.20.0) (2026-07-05)

## [0.19.0](https://github.com/inference-gateway/adk/compare/v0.18.4...v0.19.0) (2026-05-24)

### ✨ Features

* **server:** Wire EnableUsageMetadata config flag to default task handlers ([#155](https://github.com/inference-gateway/adk/issues/155)) ([95aa4bd](https://github.com/inference-gateway/adk/commit/95aa4bd0c1e2e949b40f0da0d409db0f5f2ea37a)), closes [#154](https://github.com/inference-gateway/adk/issues/154)

### 👷 CI

* **claude:** Add maintainer skill ([3d74741](https://github.com/inference-gateway/adk/commit/3d74741fb0efb7ae44ec4f08c458c78510143205))
* **claude:** Simplify conditions for triggering Claude Code actions ([dde3f25](https://github.com/inference-gateway/adk/commit/dde3f25fd5e03e9e9be20b81194ab1ae38d5113f))
* **deps:** Update Claude Code Action to version 1.0.131 ([76225da](https://github.com/inference-gateway/adk/commit/76225da054d1408dfa69f83a2d1b026d5df81afb))
* **deps:** Update claude-code-action to version 1.0.130 ([a79b599](https://github.com/inference-gateway/adk/commit/a79b5994fe4e7129ebba0f0856d4c2dff3822bf3))
* **lint:** Switch markdown linter from markdownlint-cli2 to markdownlint ([9df92b9](https://github.com/inference-gateway/adk/commit/9df92b9752834bfc2fcd8ad39628bb21610227d2))

### 📚 Documentation

* **examples:** Fix markdown lint errors across example READMEs ([98d1652](https://github.com/inference-gateway/adk/commit/98d16527e31513fe988bef670c989e3cfdda8c4f))

### 🔧 Miscellaneous

* **deps:** Update infer.flake to v0.109.11 ([7a29ff1](https://github.com/inference-gateway/adk/commit/7a29ff19058b33224ae9ddc8a55691b953df731e))
* **license:** Update license to Apache 2.0 ([29369d7](https://github.com/inference-gateway/adk/commit/29369d7a76c7e960af34bbf7ce15e4b65adb4c6f))

## [0.18.4](https://github.com/inference-gateway/adk/compare/v0.18.3...v0.18.4) (2026-05-21)

### 🐛 Bug Fixes

* Include error details in streaming failed events ([#153](https://github.com/inference-gateway/adk/issues/153)) ([4990939](https://github.com/inference-gateway/adk/commit/4990939aeadd4a771bdb719b0b1a0b937b799cea))

### 👷 CI

* **deps:** Bump anthropics/claude-code-action ([#151](https://github.com/inference-gateway/adk/issues/151)) ([77dea3a](https://github.com/inference-gateway/adk/commit/77dea3a8e41749fb7593e51028223f04be58594b))
* **deps:** Update golangci-lint and task installation methods in CI workflows ([6b1bf09](https://github.com/inference-gateway/adk/commit/6b1bf096f9de9a1921b44c2b452acb3a63605cee))

### 🔧 Miscellaneous

* **deps:** Bump infer CLI to version 0.109.10 ([e5c9808](https://github.com/inference-gateway/adk/commit/e5c98083eb273c0ad45693ec1f179324140523d0))

## [0.18.3](https://github.com/inference-gateway/adk/compare/v0.18.2...v0.18.3) (2026-05-19)

### 🐛 Bug Fixes

* Apply reasoning content also to streaming ([99ebbbe](https://github.com/inference-gateway/adk/commit/99ebbbe622ffec23a088f3e8f9a8ab65b370dba1))

### 👷 CI

* Remove noisy comments ([572f761](https://github.com/inference-gateway/adk/commit/572f76185429d55dae8e08d2f9697f09ea6b7301))

### 🔧 Miscellaneous

* **deps:** Bump dev dependecies to latest ([08b74c3](https://github.com/inference-gateway/adk/commit/08b74c300f142077c8ccb4a0c7517af596f6bbe6))
* **deps:** Bump SDK to latest ([0a03d94](https://github.com/inference-gateway/adk/commit/0a03d9467cf7d0d7a01857bb58441f1a60ba62d5))
* Init infer CLI ([fb335a1](https://github.com/inference-gateway/adk/commit/fb335a14f22585040f3719f8b2169c825679e3c5))
* Run task tidy ([4eff2b4](https://github.com/inference-gateway/adk/commit/4eff2b4dfd35fd181aa0d061c8dfe54cc676f795))

### ✅ Miscellaneous

* Redis backend storage ([dea6b0a](https://github.com/inference-gateway/adk/commit/dea6b0aa2b634dc9b4c95457165da25c9f928cd1))
* Reduce noise during testing ([122ed72](https://github.com/inference-gateway/adk/commit/122ed723a30ef0caf3b2bf51db838fa71f49dc4f))

## [0.18.2](https://github.com/inference-gateway/adk/compare/v0.18.1...v0.18.2) (2026-05-14)

### 🐛 Bug Fixes

* **ci:** Give tidy task after dependabot more permissions ([8f37229](https://github.com/inference-gateway/adk/commit/8f372291a19b95a753ce654aa74ffb482b857189))

### 👷 CI

* **dependabot:** Add dependabot to help with dependecies upgrades ([048d826](https://github.com/inference-gateway/adk/commit/048d826f6a776a1788964f8da0c1ba6a39365c14))

### 🔧 Miscellaneous

* **dev-deps:** Add infer to flox manifest ([7c81a69](https://github.com/inference-gateway/adk/commit/7c81a69a5540b12dba048349e01b2d528d978798))

### 🔨 Miscellaneous

* **deps:** Bump anthropics/claude-code-action ([#149](https://github.com/inference-gateway/adk/issues/149)) ([58b2815](https://github.com/inference-gateway/adk/commit/58b2815b9998e3a2a91049308bdae34554ebb416))
* **deps:** Bump the gomod group with 2 updates ([#150](https://github.com/inference-gateway/adk/issues/150)) ([00b24b2](https://github.com/inference-gateway/adk/commit/00b24b2d932a1c92551e76beec0b15601a154ecb))

## [0.18.1](https://github.com/inference-gateway/adk/compare/v0.18.0...v0.18.1) (2026-05-13)

### 👷 CI

* **deps:** Bump actions/create-github-app-token from 3.1.1 to 3.2.0 ([#139](https://github.com/inference-gateway/adk/issues/139)) ([c0380a0](https://github.com/inference-gateway/adk/commit/c0380a01c6ef9ab477abc815ed1b8ab35e5c6e56))
* **deps:** Bump actions/setup-node from 6.3.0 to 6.4.0 ([#140](https://github.com/inference-gateway/adk/issues/140)) ([92db606](https://github.com/inference-gateway/adk/commit/92db6064dfd36d23955059ea5dd343dec96a7466))
* **deps:** Bump anthropics/claude-code-action from 1.0.114 to 1.0.121 ([#138](https://github.com/inference-gateway/adk/issues/138)) ([051c0df](https://github.com/inference-gateway/adk/commit/051c0dfc1c2e1232062a1ad00ed81f7e2d546085))
* Fix deprecation warning ([bf6c03a](https://github.com/inference-gateway/adk/commit/bf6c03add7bb9482d1e0784b5e4d55c0fccc3dbc))

### 🔧 Miscellaneous

* Configure Dependabot for gomod and GitHub Actions ([51846a8](https://github.com/inference-gateway/adk/commit/51846a8d7fc509901fccd9e6d55feb1a612f213f))

### 🔨 Miscellaneous

* **deps:** Bump github.com/cloudevents/sdk-go/v2 from 2.15.2 to 2.16.2 ([#145](https://github.com/inference-gateway/adk/issues/145)) ([e633efa](https://github.com/inference-gateway/adk/commit/e633efa9a4b69ddb443c23da40e1151e4095a914))
* **deps:** Bump github.com/coreos/go-oidc/v3 from 3.14.1 to 3.18.0 ([#143](https://github.com/inference-gateway/adk/issues/143)) ([8f62fba](https://github.com/inference-gateway/adk/commit/8f62fba1dbc6e82ce551537668a126a9c4f60368))
* **deps:** Bump github.com/gin-gonic/gin from 1.10.1 to 1.12.0 ([#144](https://github.com/inference-gateway/adk/issues/144)) ([c8cc742](https://github.com/inference-gateway/adk/commit/c8cc742ab70e02823acd8a461fa2a1217136d62d))
* **deps:** Bump github.com/minio/minio-go/v7 from 7.0.78 to 7.1.0 ([#142](https://github.com/inference-gateway/adk/issues/142)) ([4944c11](https://github.com/inference-gateway/adk/commit/4944c118b183377b3fafcc00f27e9b73321500b2))
* **deps:** Bump go.opentelemetry.io/otel/metric from 1.36.0 to 1.43.0 ([#141](https://github.com/inference-gateway/adk/issues/141)) ([16d6ffb](https://github.com/inference-gateway/adk/commit/16d6ffb9656ebb15d2175ae7830cdbddfc81eb82))

## [0.18.0](https://github.com/inference-gateway/adk/compare/v0.17.3...v0.18.0) (2026-05-13)

### ✨ Features

* **a2a:** Implement missing A2A JSON-RPC methods ([#134](https://github.com/inference-gateway/adk/issues/134)) ([0c71b87](https://github.com/inference-gateway/adk/commit/0c71b8725070d86569d13a676f573ca5e72f84f4)), closes [#132](https://github.com/inference-gateway/adk/issues/132)

### ♻️ Improvements

* Delete .github/copilot-instructions.md ([f1c96f2](https://github.com/inference-gateway/adk/commit/f1c96f26b8b4ad97485b93cd9cb4c29c1551c921))

### 👷 CI

* Enable commit signing for Claude Code action ([4369a37](https://github.com/inference-gateway/adk/commit/4369a3760bcb46e2ce1c7dcb113e75f7ecef00e5))

### 📚 Documentation

* **examples:** Add protocol-methods example covering remaining A2A JSON-RPC methods ([#135](https://github.com/inference-gateway/adk/issues/135)) ([2af77ad](https://github.com/inference-gateway/adk/commit/2af77ad999e768b50cc37c34129aeef1af619b94)), closes [#133](https://github.com/inference-gateway/adk/issues/133)

### 🔧 Miscellaneous

* Add CODEOWNERS file for repository ownership ([45591f7](https://github.com/inference-gateway/adk/commit/45591f7a6ed5cd64e81bb9fa5c88fb7d7b46a377))
* **deps:** Bump inference-gateway/sdk to v1.16.3 and golang to 1.26.2 ([#137](https://github.com/inference-gateway/adk/issues/137)) ([7da8f01](https://github.com/inference-gateway/adk/commit/7da8f01459bff7453b304c6219d59fabf636aec9))
* Remove outdated issue templates for bug reports, feature requests, and refactor requests ([735917c](https://github.com/inference-gateway/adk/commit/735917cc50bc08235aa1d81d591f62943a8692a3))

## [0.17.3](https://github.com/inference-gateway/adk/compare/v0.17.2...v0.17.3) (2026-05-07)

### 👷 CI

* **deps:** Bump golangci-lint to latest ([3569be5](https://github.com/inference-gateway/adk/commit/3569be5b741830d7d2cdf9a28238526b51273e0b))
* Update golangci-lint installation script to use the new URL and bump version to v2.12.2 ([361783f](https://github.com/inference-gateway/adk/commit/361783fa25c9b06cfb6e111be669f9fa94beada4))

### 🔧 Miscellaneous

* **workflow:** Pin claude-code-action to v1.0.114 and update system prompt instructions ([ecbd8d4](https://github.com/inference-gateway/adk/commit/ecbd8d41ce30c2b4b7c19155a6caef4cd8c60c9c))

## [0.17.2](https://github.com/inference-gateway/adk/compare/v0.17.1...v0.17.2) (2026-05-06)

### ♻️ Improvements

* Rename deepseek-chat to deepseek-v4-flash in all examples ([2f269fe](https://github.com/inference-gateway/adk/commit/2f269fe9abc4b3c78585786d1b37a190caf44ffd))

## [0.17.1](https://github.com/inference-gateway/adk/compare/v0.17.0...v0.17.1) (2026-04-17)

### 🔧 Miscellaneous

* **deps:** Bump Go to 1.26 and update tooling dependencies ([#130](https://github.com/inference-gateway/adk/issues/130)) ([6383a3d](https://github.com/inference-gateway/adk/commit/6383a3d078f2a32bad0843b7b738f55137f3fd48))

## [0.17.0](https://github.com/inference-gateway/adk/compare/v0.16.2...v0.17.0) (2025-12-30)

### ✨ Features

* **metadata:** Add token usage and execution metrics to A2A task responses ([#127](https://github.com/inference-gateway/adk/issues/127)) ([1f49f97](https://github.com/inference-gateway/adk/commit/1f49f9706c4337098abced1892a5cae8a0220cbf)), closes [#126](https://github.com/inference-gateway/adk/issues/126)

### ♻️ Improvements

* Migrate to the latest A2A proto schema ([#129](https://github.com/inference-gateway/adk/issues/129)) ([02c2bc1](https://github.com/inference-gateway/adk/commit/02c2bc12ca4ab723d2ef364fb9752c9c9ef26438))

### 👷 CI

* Bump generator tool to 0.2.2 ([fc58ab9](https://github.com/inference-gateway/adk/commit/fc58ab9ff47f4b33a9c964f603337a24d9c57a97))

### 🔧 Miscellaneous

* **deps:** Bump claude-code 2.0.65 to 2.0.76 ([47f0a79](https://github.com/inference-gateway/adk/commit/47f0a79a0dce8b18b77560f075621442e5e3e8b1))
* **deps:** Bump generator tool ([659aec4](https://github.com/inference-gateway/adk/commit/659aec4eaae1d4a378f66ed94e9a5ae46c2edfe8))
* **deps:** Update dependencies and infer configuration ([#128](https://github.com/inference-gateway/adk/issues/128)) ([0fa9d33](https://github.com/inference-gateway/adk/commit/0fa9d335467c6422d7d5e4db5fdfdadcd14f8a40))
* **deps:** Update infer config ([76589af](https://github.com/inference-gateway/adk/commit/76589afa18e73867313d1b52c29a051a987faac4))

## [0.16.2](https://github.com/inference-gateway/adk/compare/v0.16.1...v0.16.2) (2025-12-13)

### ♻️ Improvements

* Increase Max Chat Completion Iterations default threshold from 10 to 50 ([#125](https://github.com/inference-gateway/adk/issues/125)) ([e871791](https://github.com/inference-gateway/adk/commit/e87179160f99ab1653048c3c744f5401b253e251)), closes [#123](https://github.com/inference-gateway/adk/issues/123)

## [0.16.1](https://github.com/inference-gateway/adk/compare/v0.16.0...v0.16.1) (2025-12-13)

### ♻️ Improvements

* **config:** Increase default queue cleanup interval to 120s ([#122](https://github.com/inference-gateway/adk/issues/122)) ([10e6e94](https://github.com/inference-gateway/adk/commit/10e6e94c41f584564a0ff87bac179e5e4033f852))

### 📚 Documentation

* Add missing examples to main readme ([e0687d9](https://github.com/inference-gateway/adk/commit/e0687d9db516a1f7f3acdcb8eb5c4f80ae91c5c4))

### 🔧 Miscellaneous

* **deps:** Bump common dependecies to their latest and add missing infer cli and mockgen ([81a7221](https://github.com/inference-gateway/adk/commit/81a7221590829477af8fc876e371a4c6442df630))

## [0.16.0](https://github.com/inference-gateway/adk/compare/v0.15.3...v0.16.0) (2025-12-03)

### ✨ Features

* **callbacks:** Integrate callback hooks into agent execution flow ([#118](https://github.com/inference-gateway/adk/issues/118)) ([b69b34b](https://github.com/inference-gateway/adk/commit/b69b34b21994277bb2c8401341664a017bac3237)), closes [#94](https://github.com/inference-gateway/adk/issues/94) [#71](https://github.com/inference-gateway/adk/issues/71)

### 🔧 Miscellaneous

* Add infer agent ([0963b3e](https://github.com/inference-gateway/adk/commit/0963b3eae2324f1e43b1c6d06351024dc049c05d))

## [0.15.3](https://github.com/inference-gateway/adk/compare/v0.15.2...v0.15.3) (2025-11-20)

### 🔧 Miscellaneous

* **deps:** Upgrade Inference Gateway SDK to v1.14.0 ([#116](https://github.com/inference-gateway/adk/issues/116)) ([26722e9](https://github.com/inference-gateway/adk/commit/26722e9ac1cdc5ffaebe10dea3fffae5f75c9f71))

## [0.15.2](https://github.com/inference-gateway/adk/compare/v0.15.1...v0.15.2) (2025-10-18)

### 🐛 Bug Fixes

* **artifacts:** Prevent double initialization of artifacts service ([#115](https://github.com/inference-gateway/adk/issues/115)) ([5f79ef4](https://github.com/inference-gateway/adk/commit/5f79ef4c1ac716f8c129099e7d66a0debe42a75e)), closes [#114](https://github.com/inference-gateway/adk/issues/114)

## [0.15.1](https://github.com/inference-gateway/adk/compare/v0.15.0...v0.15.1) (2025-10-17)

### 🐛 Bug Fixes

* **task:** CancelTask now actually stops running task execution ([#113](https://github.com/inference-gateway/adk/issues/113)) ([9aefbcf](https://github.com/inference-gateway/adk/commit/9aefbcf6b990f987950b8f18d4d161ebce01956b)), closes [#112](https://github.com/inference-gateway/adk/issues/112)

## [0.15.0](https://github.com/inference-gateway/adk/compare/v0.14.0...v0.15.0) (2025-10-14)

### ✨ Features

* **toolbox:** Implement CreateArtifact tool for autonomous artifact creation ([#111](https://github.com/inference-gateway/adk/issues/111)) ([5fe9bf3](https://github.com/inference-gateway/adk/commit/5fe9bf3898fae795f40f7c07a681656ee55245c9)), closes [#109](https://github.com/inference-gateway/adk/issues/109)

## [0.14.0](https://github.com/inference-gateway/adk/compare/v0.13.1...v0.14.0) (2025-10-11)

### ✨ Features

* Add the callbacks ready to be used by the agent ([#94](https://github.com/inference-gateway/adk/issues/94)) ([84632f3](https://github.com/inference-gateway/adk/commit/84632f3d49dad33e4e6271ae5ef2dfe076faad44))
* **types:** Refactor Part deserialization to use concrete types ([#104](https://github.com/inference-gateway/adk/issues/104)) ([22d192e](https://github.com/inference-gateway/adk/commit/22d192e0bc90d7193b2567f11839b2c6a734af7d)), closes [#102](https://github.com/inference-gateway/adk/issues/102)

### ♻️ Improvements

* Consolidate the logic of the agent and remove redundancy ([#93](https://github.com/inference-gateway/adk/issues/93)) ([54e5e71](https://github.com/inference-gateway/adk/commit/54e5e71690596239a673e64a509edd35d4a5f0ad))
* **docker-compose:** Remove port mappings for server service to avoid confusion ([3df7b08](https://github.com/inference-gateway/adk/commit/3df7b083091b4b826d41728015246fbfcf386e32))
* **server:** Remove handler duplication between A2AServerImpl and DefaultA2AProtocolHandler ([#101](https://github.com/inference-gateway/adk/issues/101)) ([75b9c20](https://github.com/inference-gateway/adk/commit/75b9c207ef2fccc76bc8a42ea38e676e41b22509))

### 🐛 Bug Fixes

* Improve validation logic for task handler configuration ([#98](https://github.com/inference-gateway/adk/issues/98)) ([34d6354](https://github.com/inference-gateway/adk/commit/34d6354839d87d1dd63d949f30631d4756cd2e98))

### 👷 CI

* Add Prettier setup and formatting steps for Go and markdown files ([#105](https://github.com/inference-gateway/adk/issues/105)) ([f2a1994](https://github.com/inference-gateway/adk/commit/f2a199403a91d62b0706c88cdc73cfc35ff202de))

### 📚 Documentation

* **examples:** Add input-required flow examples ([#96](https://github.com/inference-gateway/adk/issues/96)) ([17764f3](https://github.com/inference-gateway/adk/commit/17764f36bd2e4b758cf49fbfb9cde2d0985c78c4))

### 🔧 Miscellaneous

* **deps:** Update claude-code to 2.0.8 and install gh cli version 2.81.0 in flox environment ([4d6e41a](https://github.com/inference-gateway/adk/commit/4d6e41a64bf0249d4690d816db6c44ff6d41e981))

## [0.13.1](https://github.com/inference-gateway/adk/compare/v0.13.0...v0.13.1) (2025-10-05)

### ♻️ Improvements

* **artifact:** Improve artifact storage support usage for URI-based artifacts and provide utilities to a2a clients for consistent downloads ([#90](https://github.com/inference-gateway/adk/issues/90)) ([a72ce62](https://github.com/inference-gateway/adk/commit/a72ce6233fd5ea4115edd1042aa7e2279550cb48))

### 🔧 Miscellaneous

* **deps:** Update claude-code version to ^2.0.1 in manifest files ([453cfd9](https://github.com/inference-gateway/adk/commit/453cfd92566c3700ef04fa475d057d52ec1f459f))

## [0.13.0](https://github.com/inference-gateway/adk/compare/v0.12.1...v0.13.0) (2025-10-05)

### ✨ Features

* **server:** Add artifact extraction to default task handlers ([#89](https://github.com/inference-gateway/adk/issues/89)) ([49359ce](https://github.com/inference-gateway/adk/commit/49359ced013db84da303e2f5ed112c032987549e)), closes [#88](https://github.com/inference-gateway/adk/issues/88)

## [0.12.1](https://github.com/inference-gateway/adk/compare/v0.12.0...v0.12.1) (2025-09-30)

### ♻️ Improvements

* Remove confusing setter for artifacts server configuration from A2AServerBuilder and related mocks ([94fc304](https://github.com/inference-gateway/adk/commit/94fc30498826f0576cb826d929b3509e408dec47))
* Simplfy artifacts server and make it more configurable ([#87](https://github.com/inference-gateway/adk/issues/87)) ([9d7c300](https://github.com/inference-gateway/adk/commit/9d7c300ab63c3750d48131a30e20cad424150501))
* Update README examples to reflect enterprise-ready storage configurations and remove outdated comments from tests ([2eb5454](https://github.com/inference-gateway/adk/commit/2eb545455d08464e1c1d931dd2f9379264c86567))

### 📚 Documentation

* **examples:** Add queue storage examples for in-memory and Redis backends ([#85](https://github.com/inference-gateway/adk/issues/85)) ([5be49e0](https://github.com/inference-gateway/adk/commit/5be49e0966695c375f3143edfab27853ad5b70da)), closes [#80](https://github.com/inference-gateway/adk/issues/80)
* **examples:** Add TLS-enabled A2A server example with docker-compose ([#86](https://github.com/inference-gateway/adk/issues/86)) ([05d54ce](https://github.com/inference-gateway/adk/commit/05d54cedb55c5d2cb0377bee9d245b8fd2fb5048)), closes [#81](https://github.com/inference-gateway/adk/issues/81)

## [0.12.0](https://github.com/inference-gateway/adk/compare/v0.11.2...v0.12.0) (2025-09-29)

### ✨ Features

* Implement artifacts server builder with pluggable storage providers ([#73](https://github.com/inference-gateway/adk/issues/73)) ([5253219](https://github.com/inference-gateway/adk/commit/52532192a49b961a8c6eb021bca113307afc0763))

### ♻️ Improvements

* **examples:** Make the examples scenario / feature based ([#75](https://github.com/inference-gateway/adk/issues/75)) ([b52c8fd](https://github.com/inference-gateway/adk/commit/b52c8fd758e9695e13100779a36982bb0855ae42))

### 🐛 Bug Fixes

* **ci:** Bump mockgen version from v0.5.0 to v0.6.0  ([#79](https://github.com/inference-gateway/adk/issues/79)) ([432145a](https://github.com/inference-gateway/adk/commit/432145a5d89b7256e0b7a4dccb6aad10f4e2cc13))

### 📚 Documentation

* Refactor README.md to ensure it's reconciled with the actual recent code changes and reduce noise ([#83](https://github.com/inference-gateway/adk/issues/83)) ([bf9a22b](https://github.com/inference-gateway/adk/commit/bf9a22ba9a59941e1ebfc341e157ac076b32dcdf))
* Update CONTRIBUTING.md to improve clarity and organization of setup instructions and guidelines ([4ccd47d](https://github.com/inference-gateway/adk/commit/4ccd47d84c7b8274e25c056d6659825647f7668f))

### 🔧 Miscellaneous

* Revise CLAUDE.md to improve clarity and organization of development commands and architecture overview ([5ad6eac](https://github.com/inference-gateway/adk/commit/5ad6eaca023a03f8f530d8b139a48eeb49522fab))
* Update agent version from 1.0.0 to 0.1.0 across multiple files ([3c69c77](https://github.com/inference-gateway/adk/commit/3c69c77b46424ec9c5ba54db09f2ee94a26a4703))
* Use the same instructions used by Claude in Copilot ([9a80452](https://github.com/inference-gateway/adk/commit/9a80452bdaafad27d7d293b8636b80cbbc1e6977))

## [0.11.2](https://github.com/inference-gateway/adk/compare/v0.11.1...v0.11.2) (2025-09-26)

### 🐛 Bug Fixes

* **server:** Enrich user messages with Kind and MessageID fields when creating tasks ([#77](https://github.com/inference-gateway/adk/issues/77)) ([9ffb2d9](https://github.com/inference-gateway/adk/commit/9ffb2d9fc3ef80ed069278b9d6b1f67df7d065e8)), closes [#76](https://github.com/inference-gateway/adk/issues/76)

### 🎨 Miscellaneous

* Clean up whitespace in agent and task handler tests for better readability ([b42e020](https://github.com/inference-gateway/adk/commit/b42e020835633e3b043c9b9f793e7ff12887f909))

## [0.11.1](https://github.com/inference-gateway/adk/compare/v0.11.0...v0.11.1) (2025-09-26)

### ♻️ Improvements

* Change the agent card location to align with latest version (0.3.0) of a2a protocol spec ([#74](https://github.com/inference-gateway/adk/issues/74)) ([bf53fbc](https://github.com/inference-gateway/adk/commit/bf53fbcfad5e2440779a26c71b3ff514fdda3f58))

## [0.11.0](https://github.com/inference-gateway/adk/compare/v0.10.1...v0.11.0) (2025-09-17)

### ✨ Features

* **a2a:** Implement proper Context ID history handling ([#70](https://github.com/inference-gateway/adk/issues/70)) ([36490dc](https://github.com/inference-gateway/adk/commit/36490dc26403a183ee669115aebfc67333f9b18a)), closes [#69](https://github.com/inference-gateway/adk/issues/69)

### 🔧 Miscellaneous

* Delete claude Rreview workflow ([a4d38fb](https://github.com/inference-gateway/adk/commit/a4d38fb40a9bcaa650164c58cef5bef041d949a5))

## [0.10.1](https://github.com/inference-gateway/adk/compare/v0.10.0...v0.10.1) (2025-09-15)

### 🐛 Bug Fixes

* **agent:** Fix NewAgentBuilder.WithConfig to preserve user configuration values ([#64](https://github.com/inference-gateway/adk/issues/64)) ([5b0a077](https://github.com/inference-gateway/adk/commit/5b0a0775c1a1b22cfd4c986ef4ea38eb19b37165)), closes [#63](https://github.com/inference-gateway/adk/issues/63)

## [0.10.0](https://github.com/inference-gateway/adk/compare/v0.9.6...v0.10.0) (2025-09-11)

### ✨ Features

* **a2a:** Add artifact support for both server and client ([#60](https://github.com/inference-gateway/adk/issues/60)) ([efe7b2a](https://github.com/inference-gateway/adk/commit/efe7b2a545f882a88cbfb0c47aadd4f3fa81b440)), closes [#59](https://github.com/inference-gateway/adk/issues/59)

### ♻️ Improvements

* **client:** Refactor SendTaskStreaming to be non-blocking ([#62](https://github.com/inference-gateway/adk/issues/62)) ([1f65d2a](https://github.com/inference-gateway/adk/commit/1f65d2a7c5af583b20f97ee67d4875d5266f70c7)), closes [#61](https://github.com/inference-gateway/adk/issues/61)

## [0.9.6](https://github.com/inference-gateway/adk/compare/v0.9.5...v0.9.6) (2025-09-08)

### 🐛 Bug Fixes

* **toolbox:** Improve descriptions for input_required tool and message parameter ([8036645](https://github.com/inference-gateway/adk/commit/8036645e9143c44eca417bc4e1183c7966ecadc2))

## [0.9.5](https://github.com/inference-gateway/adk/compare/v0.9.4...v0.9.5) (2025-09-08)

### 🐛 Bug Fixes

* **streaming:** Handle streaming failure events and update task status ([#57](https://github.com/inference-gateway/adk/issues/57)) ([4b0aca8](https://github.com/inference-gateway/adk/commit/4b0aca893497bf2ca8e43ee0ea4177f948474be1)), closes [#58](https://github.com/inference-gateway/adk/issues/58)

## [0.9.5-rc.8](https://github.com/inference-gateway/adk/compare/v0.9.5-rc.7...v0.9.5-rc.8) (2025-09-08)

### ♻️ Improvements

* **test:** Add toolbox mock generation and implement tool call accumulator tests ([2b40564](https://github.com/inference-gateway/adk/commit/2b405648ea20e9ccab62cdd3b9787bd0a6ac3fab))

## [0.9.5-rc.7](https://github.com/inference-gateway/adk/compare/v0.9.5-rc.6...v0.9.5-rc.7) (2025-09-08)

### 🐛 Bug Fixes

* **agent:** Improve tool call ID generation and improve handling of duplicate function calls ([b286909](https://github.com/inference-gateway/adk/commit/b2869094f679f1c2f5baf156d2b29b9ce98d3c82))

## [0.9.5-rc.6](https://github.com/inference-gateway/adk/compare/v0.9.5-rc.5...v0.9.5-rc.6) (2025-09-08)

### 🐛 Bug Fixes

* **agent:** Improve tool call handling with unique key generation and order tracking ([38baf3f](https://github.com/inference-gateway/adk/commit/38baf3f6bb8f28c4ed4298d11440d7367f7c8ef8))

## [0.9.5-rc.5](https://github.com/inference-gateway/adk/compare/v0.9.5-rc.4...v0.9.5-rc.5) (2025-09-08)

### ♻️ Improvements

* **agent:** Add debug logging for tool call accumulator in RunWithStream ([01d08aa](https://github.com/inference-gateway/adk/commit/01d08aab46c822455a3288f0435752dbe067bcd8))

## [0.9.5-rc.4](https://github.com/inference-gateway/adk/compare/v0.9.5-rc.3...v0.9.5-rc.4) (2025-09-08)

### 🐛 Bug Fixes

* **agent:** Improve handling of tool call arguments and add JSON completeness check ([da66433](https://github.com/inference-gateway/adk/commit/da664334f9501407cedbe91d40700348c89e0ecd))

## [0.9.5-rc.3](https://github.com/inference-gateway/adk/compare/v0.9.5-rc.2...v0.9.5-rc.3) (2025-09-08)

### 🐛 Bug Fixes

* **agent:** Apply the fix also to non-streaming tasks and also update the function ([28c2b23](https://github.com/inference-gateway/adk/commit/28c2b2364c8c78f86d5cabf8ba17c669d0e533b4))

## [0.9.5-rc.2](https://github.com/inference-gateway/adk/compare/v0.9.5-rc.1...v0.9.5-rc.2) (2025-09-08)

### 🐛 Bug Fixes

* **streaming:** Ensure tool calls have unique IDs when missing ([14d55ac](https://github.com/inference-gateway/adk/commit/14d55ac2e7618cf9260a2d18ed5f82961b0e5677))

## [0.9.5-rc.1](https://github.com/inference-gateway/adk/compare/v0.9.4...v0.9.5-rc.1) (2025-09-08)

### 🐛 Bug Fixes

* **streaming:** Handle streaming failure events and update task status ([36c5ca2](https://github.com/inference-gateway/adk/commit/36c5ca2d045105f3c6f0ed5ce9d5923b09afb83c))

## [0.9.4](https://github.com/inference-gateway/adk/compare/v0.9.3...v0.9.4) (2025-09-08)

### 🐛 Bug Fixes

* **server:** Improve the logic of events ([#55](https://github.com/inference-gateway/adk/issues/55)) ([b68d034](https://github.com/inference-gateway/adk/commit/b68d0345892c505897f18522f503df0b25d87252)), closes [#56](https://github.com/inference-gateway/adk/issues/56)

## [0.9.4-rc.15](https://github.com/inference-gateway/adk/compare/v0.9.4-rc.14...v0.9.4-rc.15) (2025-09-08)

### 🐛 Bug Fixes

* **task:** Streamline iteration event handling and remove redundant message logging ([86d9594](https://github.com/inference-gateway/adk/commit/86d95943c7cb1dd4829f23f6df7c7a750500cc26))

## [0.9.4-rc.14](https://github.com/inference-gateway/adk/compare/v0.9.4-rc.13...v0.9.4-rc.14) (2025-09-08)

### 🐛 Bug Fixes

* **task:** Remove redundant handling of tool result messages and failed tool results during interruption ([e333f31](https://github.com/inference-gateway/adk/commit/e333f31af0663c3b430e6c0a49702eef2cde37f8))

## [0.9.4-rc.13](https://github.com/inference-gateway/adk/compare/v0.9.4-rc.12...v0.9.4-rc.13) (2025-09-08)

### 🐛 Bug Fixes

* **task:** Handle interrupted tool calls and log failed results during streaming ([43e495b](https://github.com/inference-gateway/adk/commit/43e495bd4de6aaa87d358fb577a2ce01e77d4275))

## [0.9.4-rc.12](https://github.com/inference-gateway/adk/compare/v0.9.4-rc.11...v0.9.4-rc.12) (2025-09-08)

### 🐛 Bug Fixes

* **task:** Save interrupted task with preserved history and log success or failure ([ef93aa3](https://github.com/inference-gateway/adk/commit/ef93aa34ab552de0bb9d8e47191a55e37fb495fa))

## [0.9.4-rc.11](https://github.com/inference-gateway/adk/compare/v0.9.4-rc.10...v0.9.4-rc.11) (2025-09-08)

### 🐛 Bug Fixes

* **task:** Need to pass the data to preserve during cancellation ([e5c5635](https://github.com/inference-gateway/adk/commit/e5c5635963a46b30ff905af79ef9df42d795caf1))

## [0.9.4-rc.10](https://github.com/inference-gateway/adk/compare/v0.9.4-rc.9...v0.9.4-rc.10) (2025-09-08)

### ♻️ Improvements

* **task:** Ensure messages are stored when the task gets interrupted due to connectivity so it can be resumed later ([84b6ea9](https://github.com/inference-gateway/adk/commit/84b6ea961068a443b3c417fff95c47746488279f))

## [0.9.4-rc.9](https://github.com/inference-gateway/adk/compare/v0.9.4-rc.8...v0.9.4-rc.9) (2025-09-08)

### ♻️ Improvements

* **task:** Add handling for interrupted tasks in streaming events ([1ecf8e7](https://github.com/inference-gateway/adk/commit/1ecf8e73db4e13c1d6ffed5f886aeeca9e65ca2d))

## [0.9.4-rc.8](https://github.com/inference-gateway/adk/compare/v0.9.4-rc.7...v0.9.4-rc.8) (2025-09-08)

### ♻️ Improvements

* **task:** Move task update logic to after successful response write ([551b8c9](https://github.com/inference-gateway/adk/commit/551b8c9f60bf72f0cc11e3f717d2788e0b50e32e))

## [0.9.4-rc.7](https://github.com/inference-gateway/adk/compare/v0.9.4-rc.6...v0.9.4-rc.7) (2025-09-07)

### ♻️ Improvements

* **agent:** Update condition for logging when no tool calls are executed ([29837dd](https://github.com/inference-gateway/adk/commit/29837dd747e9279e11d2555278d5ea43587adc8a))

## [0.9.4-rc.6](https://github.com/inference-gateway/adk/compare/v0.9.4-rc.5...v0.9.4-rc.6) (2025-09-07)

### ♻️ Improvements

* **task:** Add handling for tool result events in task history ([7fb6038](https://github.com/inference-gateway/adk/commit/7fb60389354711b09423f0e79a77e5815391396d))

## [0.9.4-rc.5](https://github.com/inference-gateway/adk/compare/v0.9.4-rc.4...v0.9.4-rc.5) (2025-09-07)

### ♻️ Improvements

* **server:** Improve delta message handling in A2A protocol ([25c9b38](https://github.com/inference-gateway/adk/commit/25c9b38d48b01900c94412bc75132d28eca50478))
* **task:** Remove deprecated HandleTask method and related processing logic ([429cfb0](https://github.com/inference-gateway/adk/commit/429cfb0ec0a6603b847bdb3c6cdde8eead5c1780))

## [0.9.4-rc.4](https://github.com/inference-gateway/adk/compare/v0.9.4-rc.3...v0.9.4-rc.4) (2025-09-07)

### ♻️ Improvements

* **schema:** Download the latest schema ([adbf5af](https://github.com/inference-gateway/adk/commit/adbf5af9c22e130b2291f9f4354870ab43a9c012))
* **tests:** Add 'Kind' field to task initialization in test cases ([eba3526](https://github.com/inference-gateway/adk/commit/eba35265d3ccf9fff13ccd589f9b47dbef574e43))

## [0.9.4-rc.3](https://github.com/inference-gateway/adk/compare/v0.9.4-rc.2...v0.9.4-rc.3) (2025-09-07)

### ♻️ Improvements

* Add A2A protocol handler and fake OpenAI compatible agent implementation ([6c02f09](https://github.com/inference-gateway/adk/commit/6c02f09e79b488008bfff03da3f4da569776cd1d))
* **server:** Update task handler interfaces to support streaming tasks ([1a5ba6b](https://github.com/inference-gateway/adk/commit/1a5ba6b6aad245984807167d47dd65e59bee6577))

## [0.9.4-rc.2](https://github.com/inference-gateway/adk/compare/v0.9.4-rc.1...v0.9.4-rc.2) (2025-09-07)

### ♻️ Improvements

* **server:** Integrate CloudEvents SDK for enhanced streaming message handling and event generation ([0d9e712](https://github.com/inference-gateway/adk/commit/0d9e712011681dbb4c37455ae6b01dec01a0f25a))

## [0.9.4-rc.1](https://github.com/inference-gateway/adk/compare/v0.9.3...v0.9.4-rc.1) (2025-09-07)

### ♻️ Improvements

* **server:** Consolidate the streaming messages and storage capabilities in the agent RunWithStream method ([8935f0a](https://github.com/inference-gateway/adk/commit/8935f0a2982928f6a497c4ec9990848dc1a2a164))
* **tests:** Remove redundant comments in streaming message accumulation tests ([a1f4c42](https://github.com/inference-gateway/adk/commit/a1f4c42afb6a748be17e8bcb5167792d75fff8e9))

### 🐛 Bug Fixes

* **server:** Rename streamMessage to streamDelta for clarity in streaming handler ([b29793a](https://github.com/inference-gateway/adk/commit/b29793a63f6d1a07cde71582e8ff5c9e5f9332d4))
* **server:** Use consolidated message in task status instead of last chunk ([86f5631](https://github.com/inference-gateway/adk/commit/86f56315e0f5f6eaf7baa3c511812ec6717d30d3))

### ✅ Miscellaneous

* **server:** Add comprehensive streaming message accumulation tests ([f3694c3](https://github.com/inference-gateway/adk/commit/f3694c34360ba166bd307ac1b8aada5c611814f3))

## [0.9.3](https://github.com/inference-gateway/adk/compare/v0.9.2...v0.9.3) (2025-09-07)

### 🐛 Bug Fixes

* **streaming:** Accumulate streaming deltas into single assistant message ([#53](https://github.com/inference-gateway/adk/issues/53)) ([541fe8b](https://github.com/inference-gateway/adk/commit/541fe8b78f0fbe22caa3874c9e07276ec5ef52c4)), closes [#52](https://github.com/inference-gateway/adk/issues/52)
* **task:** Allow resuming tasks in any non-completed state ([#51](https://github.com/inference-gateway/adk/issues/51)) ([cb6f2cf](https://github.com/inference-gateway/adk/commit/cb6f2cf815654196ddd0f2a21114460d21adcc8b)), closes [#50](https://github.com/inference-gateway/adk/issues/50)

### 🔨 Miscellaneous

* **env:** Add environment configuration files for flox setup ([567c386](https://github.com/inference-gateway/adk/commit/567c386db28c7f71e7bb72f7067673800dc594e4))

## [0.9.2](https://github.com/inference-gateway/adk/compare/v0.9.1...v0.9.2) (2025-09-02)

### ♻️ Improvements

* **task:** Add sources and generates fields for A2A type generation ([647018c](https://github.com/inference-gateway/adk/commit/647018cd057dd1ee757cfef65afc47d94f3439b4))

### 🐛 Bug Fixes

* **ci:** Update generator tool version to v0.1.2 ([802c809](https://github.com/inference-gateway/adk/commit/802c8096c6777e6d0ddab30eb418a37752532da8))
* **task:** Update generator version to v0.1.2 for A2A type generation ([318f885](https://github.com/inference-gateway/adk/commit/318f885af9037d2e7e72a2f907bc8618ea39c03a))

## [0.9.1](https://github.com/inference-gateway/adk/compare/v0.9.0...v0.9.1) (2025-09-02)

### ♻️ Improvements

* Refactor message part types to use 'any' instead of 'interface{}' ([d4eb538](https://github.com/inference-gateway/adk/commit/d4eb538a3b0d4345656ab3a26c448dfaeeda9bda))

### 🐛 Bug Fixes

* **metadata:** Clear build-time metadata variables and update server builder to use agent card details ([129a020](https://github.com/inference-gateway/adk/commit/129a0209198d95961d0fd5f3d32d852ac6b9c63e))

## [0.9.0](https://github.com/inference-gateway/adk/compare/v0.8.0...v0.9.0) (2025-08-08)

### ✨ Features

* Add default task handlers for polling and streaming scenarios ([#38](https://github.com/inference-gateway/adk/issues/38)) ([5764b22](https://github.com/inference-gateway/adk/commit/5764b22b41c06688a8983154735d11bee3b7852a)), closes [#37](https://github.com/inference-gateway/adk/issues/37)
* **storage:** Implement multi-broker message queue support with Redis ([#45](https://github.com/inference-gateway/adk/issues/45)) ([639daf5](https://github.com/inference-gateway/adk/commit/639daf5e6393ab88b4d6f0e5b3e92ba73e3ecded))

### 📚 Documentation

* Add environment variable configuration examples and Go code snippets to README ([84f59cd](https://github.com/inference-gateway/adk/commit/84f59cdc74d6034245ae1b9eab7e4302f23f4f73))
* Add health check example client for monitoring agent status ([34af129](https://github.com/inference-gateway/adk/commit/34af129c17f30c2c9943780cd2d69b0617685d94))
* Improve configuration section in README with detailed environment variables and examples ([e8af9a9](https://github.com/inference-gateway/adk/commit/e8af9a98948ee95e7f6512135b08194ae1f17bb1))
* Revise examples section in README for clarity and organization ([af152f9](https://github.com/inference-gateway/adk/commit/af152f91850e20940afeae039c38cdb33ae62203))
* Update early stage warning and streamline development setup instructions ([5af66f0](https://github.com/inference-gateway/adk/commit/5af66f0d9077973401b246c71096912dff03c43c))
* Update terminology from "Production Ready" to "Enterprise Ready" in README ([940c18c](https://github.com/inference-gateway/adk/commit/940c18ceb69dc0620a10e1de6c0508d8580d05de))

### 🔧 Miscellaneous

* Add missing task for generating mocks to pre-commit hook ([802987f](https://github.com/inference-gateway/adk/commit/802987fe6fb777aecfeea8875ba2ea006a3ccf47))

## [0.8.0](https://github.com/inference-gateway/adk/compare/v0.7.4...v0.8.0) (2025-08-05)

### ✨ Features

* Implement complete TaskState handling with input-required pausing ([#32](https://github.com/inference-gateway/adk/issues/32)) ([c47130f](https://github.com/inference-gateway/adk/commit/c47130f3bfaa72ba75e6e302ed7ac19741083450)), closes [#31](https://github.com/inference-gateway/adk/issues/31)

### ♻️ Improvements

* **examples:** Update import statements to use 'adk/types' for consistency ([c1f7510](https://github.com/inference-gateway/adk/commit/c1f7510097706d44832b5f4049c6a0ef8d56b755))

### 📚 Documentation

* Improve main documentation and clean up codebase ([#36](https://github.com/inference-gateway/adk/issues/36)) ([1d1ce8e](https://github.com/inference-gateway/adk/commit/1d1ce8eb43cf9f27821d491dbb8fb52f1bd842fd))

### 🔧 Miscellaneous

* Add issue templates for bug reports, feature requests, and refactor requests ([d7307a4](https://github.com/inference-gateway/adk/commit/d7307a402e7e9ac7b8d24390b8b35d894b2dd6dc))
* Download the latest schema from A2A and  generate the go types ([25be465](https://github.com/inference-gateway/adk/commit/25be4650b92219bc1c28cced22c60db5893fad62))

## [0.7.4](https://github.com/inference-gateway/adk/compare/v0.7.3...v0.7.4) (2025-07-29)

### ♻️ Improvements

* Move everything out of adk package - this repo is the adk ([e72cd1e](https://github.com/inference-gateway/adk/commit/e72cd1eb245097f3454667efb79a76d09a4c6b11))
* Update generated types path from 'adk' to 'types' for consistency ([d0617ca](https://github.com/inference-gateway/adk/commit/d0617ca48273c32741846a829255c60453c73a26))
* Update generator package from 'adk' to 'types' for consistency ([bb7619c](https://github.com/inference-gateway/adk/commit/bb7619cb47be58a84653fc97d1e130d0692cec3e))

### 👷 CI

* Update repository name in release workflow from 'a2a' to 'adk' ([4d7d5c9](https://github.com/inference-gateway/adk/commit/4d7d5c9b20b6f14887b6fb743ed06b38ca76fc8f))

### 📚 Documentation

* Add early stage warning to README.md for project clarity ([22a8dbe](https://github.com/inference-gateway/adk/commit/22a8dbed80944ca5441d90a05e0b4af0e1fedb25))
* Update clone instructions and project structure in CONTRIBUTING.md for 'adk' consistency ([51b2544](https://github.com/inference-gateway/adk/commit/51b2544bfd9e98cdb40dfde436a256dc76a2456f))
* Update import paths to remove 'a2a' prefix for consistency ([e81d9ec](https://github.com/inference-gateway/adk/commit/e81d9ec7316f1c8cdaf3b1090397a9e782a8fc3c))
* Update repository links in CONTRIBUTING.md and README.md to reflect new 'adk' naming ([6af543d](https://github.com/inference-gateway/adk/commit/6af543d962de41f5a7c36e1afdaadc46b6fcb317))

### 🔧 Miscellaneous

* Update clean:mocks task to remove 'adk' prefix from mock files path ([628b4f7](https://github.com/inference-gateway/adk/commit/628b4f70f4f02eb547b7de08c9f3aa793ab07b9c))

## [0.7.3](https://github.com/inference-gateway/a2a/compare/v0.7.2...v0.7.3) (2025-07-21)

### 🐛 Bug Fixes

* **config:** Remove default value for AgentURL to enforce explicit configuration ([1547c21](https://github.com/inference-gateway/a2a/commit/1547c21a797aa7b735ef2c821d2867f00b1e229d))

### ✅ Miscellaneous

* **config:** Update AgentURL assertion in LoadWithLookuper test to reflect explicit configuration ([b4c3f4b](https://github.com/inference-gateway/a2a/commit/b4c3f4bbfba61caa998e72e5c09de0c854f43951))

## [0.7.2](https://github.com/inference-gateway/a2a/compare/v0.7.1...v0.7.2) (2025-07-21)

### ♻️ Improvements

* Enhance LoadAgentCardFromFile to support dynamic JSON attribute overrides ([#28](https://github.com/inference-gateway/a2a/issues/28)) ([1873a12](https://github.com/inference-gateway/a2a/commit/1873a12c511a2ce9d7d613080596a23d2b27b9f1))

## [0.7.1](https://github.com/inference-gateway/a2a/compare/v0.7.0...v0.7.1) (2025-07-21)

### ♻️ Improvements

* **AgentCard:** Make it also possible to load Agent Card from raw JSON file - simple approach ([#27](https://github.com/inference-gateway/a2a/issues/27)) ([cadcd8a](https://github.com/inference-gateway/a2a/commit/cadcd8ac535f9aa5415c0eac0cf5ac426aff3800)), closes [#26](https://github.com/inference-gateway/a2a/issues/26)

## [0.7.0](https://github.com/inference-gateway/a2a/compare/v0.6.3...v0.7.0) (2025-07-20)

### ✨ Features

* **telemetry:** Make OTEL prometheus exporter server configurable ([#24](https://github.com/inference-gateway/a2a/issues/24)) ([c6c5c27](https://github.com/inference-gateway/a2a/commit/c6c5c272b41898c7d3e8e81ac8d0138db5afac74))

### ♻️ Improvements

* **config:** Correct placement of AgentURL field in Config struct ([0293591](https://github.com/inference-gateway/a2a/commit/02935919a43480d8f2b3c49a258e4dac8d70ef59))
* **config:** Move port config under SERVER_ prefix ([#20](https://github.com/inference-gateway/a2a/issues/20)) ([2062a5e](https://github.com/inference-gateway/a2a/commit/2062a5e8ef82b9a2134f20bb795790ed6946fe4e))
* **config:** Move TLS config under SERVER_* prefix ([#23](https://github.com/inference-gateway/a2a/issues/23)) ([fe5e3c2](https://github.com/inference-gateway/a2a/commit/fe5e3c221c816e4f191e703289991659e4b3c95a))

## [0.6.3](https://github.com/inference-gateway/a2a/compare/v0.6.2...v0.6.3) (2025-07-20)

### ♻️ Improvements

* **config:** Replace environment variable configurability for agent with LD flags as metadata ([#18](https://github.com/inference-gateway/a2a/issues/18)) ([70c8958](https://github.com/inference-gateway/a2a/commit/70c8958598edfc3367a7eec64f3d3a124f00d444)), closes [#16](https://github.com/inference-gateway/a2a/issues/16)

### 🐛 Bug Fixes

* **docs:** Ensure consistency in the convention ([c971fb3](https://github.com/inference-gateway/a2a/commit/c971fb3afe4bb0deef3786de3e5685fd4a768550))
* **docs:** Update Table of Contents in README to include new sections and improve navigation ([e8ea1c5](https://github.com/inference-gateway/a2a/commit/e8ea1c5b433cc6570744653f155674af4d1c5def))

## [0.6.2](https://github.com/inference-gateway/a2a/compare/v0.6.1...v0.6.2) (2025-07-19)

### 🐛 Bug Fixes

* Add middleware options to skip A2A and MCP in chat completion requests ([eb07011](https://github.com/inference-gateway/a2a/commit/eb070117fe80ea69e9e66d4e1af17605190f980a))

## [0.6.1](https://github.com/inference-gateway/a2a/compare/v0.6.0...v0.6.1) (2025-07-19)

### 🐛 Bug Fixes

* Update sdk dependency to v1.9.0 and add middleware options for chat completion methods ([#15](https://github.com/inference-gateway/a2a/issues/15)) ([ad7a835](https://github.com/inference-gateway/a2a/commit/ad7a835afe1250a565a3a384aabbe6dc104c29e2))

## [0.6.0](https://github.com/inference-gateway/a2a/compare/v0.5.0...v0.6.0) (2025-07-19)

### ✨ Features

* Add configuration to disable health check logs ([#14](https://github.com/inference-gateway/a2a/issues/14)) ([c86dac4](https://github.com/inference-gateway/a2a/commit/c86dac448d26d0d8749f80e90514b5ca4a52f3e7)), closes [#13](https://github.com/inference-gateway/a2a/issues/13)

### 📚 Documentation

* add GetHealth method documentation and examples to README ([#12](https://github.com/inference-gateway/a2a/issues/12)) ([1f5045d](https://github.com/inference-gateway/a2a/commit/1f5045dce3f5ea80c3cb71807f57faed49d2d60c))

## [0.5.0](https://github.com/inference-gateway/a2a/compare/v0.4.0...v0.5.0) (2025-07-18)

### ✨ Features

* Implement GetHealth method for A2A client ([#11](https://github.com/inference-gateway/a2a/issues/11)) ([3e4b8ce](https://github.com/inference-gateway/a2a/commit/3e4b8ce6487cbfd294ef684b846dbb32f931127f))

### 🐛 Bug Fixes

* Correct allowed tools syntax in Claude workflow ([489d1e4](https://github.com/inference-gateway/a2a/commit/489d1e47a227a8ced387d22a6347101002154871))

### 👷 CI

* Add claude GitHub actions 1752789926575 ([#10](https://github.com/inference-gateway/a2a/issues/10)) ([471e03f](https://github.com/inference-gateway/a2a/commit/471e03f2d044ffc6424f45c4228e30235112857c))
* Update branch prefix in Claude workflow configuration ([d67bef3](https://github.com/inference-gateway/a2a/commit/d67bef3eb58768b31c152fee4f50327d92f48ee3))
* Update Claude workflows to install golangci-lint and task ([583a72d](https://github.com/inference-gateway/a2a/commit/583a72db15f3148c2dbbacbef915152aebb31dfa))

### 📚 Documentation

* Add CLAUDE.md for project guidance and development commands ([29b3259](https://github.com/inference-gateway/a2a/commit/29b32590e6d3465461c8ff3b5fadca5bbb6725cf))
* Update contribution guidelines for pushing changes to branches ([bad5c4a](https://github.com/inference-gateway/a2a/commit/bad5c4a0e0729d90ff1e7596ab65a6a109b36bf7))

### 🔨 Miscellaneous

* Add git command to allowed tools in Claude workflows ([fcb145d](https://github.com/inference-gateway/a2a/commit/fcb145d4583fdbef82d099eec1ae5cae4cef6c2d))
* Install Claude code for enhanced functionality ([aca9f74](https://github.com/inference-gateway/a2a/commit/aca9f7457935ed51a5974e6f1dbe030b2c717f8d))

## [0.4.0](https://github.com/inference-gateway/a2a/compare/v0.3.0...v0.4.0) (2025-06-20)

### ✨ Features

* Add message handling and streaming capabilities ([#7](https://github.com/inference-gateway/a2a/issues/7)) ([88a7253](https://github.com/inference-gateway/a2a/commit/88a7253b0025f91d726f2a941bc232bff8440655)), closes [#8](https://github.com/inference-gateway/a2a/issues/8)

## [0.4.0-rc.10](https://github.com/inference-gateway/a2a/compare/v0.4.0-rc.9...v0.4.0-rc.10) (2025-06-20)

### 🐛 Bug Fixes

* Ensure tool_calls comes before tool results in the sequence order ([0067f08](https://github.com/inference-gateway/a2a/commit/0067f08113b0d319443e0deddc7beab65fb803bd))

## [0.4.0-rc.9](https://github.com/inference-gateway/a2a/compare/v0.4.0-rc.8...v0.4.0-rc.9) (2025-06-20)

### 🐛 Bug Fixes

* Improve tool execution handling and status updates in processStream ([1f8dcc2](https://github.com/inference-gateway/a2a/commit/1f8dcc27796b51afcb0ee27b76ac68339d788d25))

## [0.4.0-rc.8](https://github.com/inference-gateway/a2a/compare/v0.4.0-rc.7...v0.4.0-rc.8) (2025-06-20)

### 🐛 Bug Fixes

* Enhance tool execution status updates with tool call ID in response ([cbbc987](https://github.com/inference-gateway/a2a/commit/cbbc98739481a88a1c708dfffe9f5fd41f2b8ac9))

## [0.4.0-rc.7](https://github.com/inference-gateway/a2a/compare/v0.4.0-rc.6...v0.4.0-rc.7) (2025-06-20)

### ♻️ Improvements

* Rename handleLLMStreaming to handleIterativeStreaming and streamline tool execution process ([d065031](https://github.com/inference-gateway/a2a/commit/d0650314e0eaca651b698cf5eebc82c7bc4c38a9))

## [0.4.0-rc.6](https://github.com/inference-gateway/a2a/compare/v0.4.0-rc.5...v0.4.0-rc.6) (2025-06-19)

### 🐛 Bug Fixes

* Update processIterativeStreaming to include tools in CreateStreamingChatCompletion ([102c252](https://github.com/inference-gateway/a2a/commit/102c252d12e6d7daa2c4c37dfef14e7ee4abed15))

## [0.4.0-rc.5](https://github.com/inference-gateway/a2a/compare/v0.4.0-rc.4...v0.4.0-rc.5) (2025-06-19)

### ♻️ Improvements

* Remove unnecessary abstractions and add missing methods to an OpenAICompatibleAgent interface ([a97a073](https://github.com/inference-gateway/a2a/commit/a97a073b85622ac819a3d4e588deada77015b421))

## [0.4.0-rc.4](https://github.com/inference-gateway/a2a/compare/v0.4.0-rc.3...v0.4.0-rc.4) (2025-06-19)

### 🐛 Bug Fixes

* Initialize message handler with agent in NewA2AServer and SetAgent methods ([9ffb752](https://github.com/inference-gateway/a2a/commit/9ffb752163185eced68ca5318f0b7732cb70ab3e))

## [0.4.0-rc.3](https://github.com/inference-gateway/a2a/compare/v0.4.0-rc.2...v0.4.0-rc.3) (2025-06-19)

### 🐛 Bug Fixes

* Update message handling to use SendStreamingMessageResponse for streaming responses ([06b43cb](https://github.com/inference-gateway/a2a/commit/06b43cbcf4630cc7dc281ef5d735831327a09b43))

## [0.4.0-rc.2](https://github.com/inference-gateway/a2a/compare/v0.4.0-rc.1...v0.4.0-rc.2) (2025-06-19)

### 🐛 Bug Fixes

* Update SendTaskStreaming to use Server-Sent Events format for streaming responses ([47b7c28](https://github.com/inference-gateway/a2a/commit/47b7c280bdd6b29ac1a6ce43680151d503bd5bee))

## [0.4.0-rc.1](https://github.com/inference-gateway/a2a/compare/v0.3.0...v0.4.0-rc.1) (2025-06-19)

### ✨ Features

* Add message handling and streaming capabilities ([2e5a2c6](https://github.com/inference-gateway/a2a/commit/2e5a2c6be32e35cf5a59ceb1c59d19c8733a9f89))
* Enhance message handler with timezone support and current timestamp retrieval ([62ec9e9](https://github.com/inference-gateway/a2a/commit/62ec9e9b236d44926c323e6629f9c07fdeb3280e))

## [0.3.0](https://github.com/inference-gateway/a2a/compare/v0.2.0...v0.3.0) (2025-06-18)

### ✨ Features

* Add SetAgentCard and WithAgentCard methods for custom agent card management ([dde3560](https://github.com/inference-gateway/a2a/commit/dde356014bcef1f20761b616944ae27924f932ef))

## [0.2.0](https://github.com/inference-gateway/a2a/compare/v0.1.9...v0.2.0) (2025-06-16)

### ✨ Features

* Add ListTasks functionality to retrieve and paginate tasks ([#5](https://github.com/inference-gateway/a2a/issues/5)) ([1d3ee38](https://github.com/inference-gateway/a2a/commit/1d3ee380fd1c6f31ec73987640f43f460d935d0c))
* Add push notification configuration management for tasks ([#6](https://github.com/inference-gateway/a2a/issues/6)) ([4d3b998](https://github.com/inference-gateway/a2a/commit/4d3b998addb3c4dad1bf8c2196e9a7a33eb83075))

## [0.1.9](https://github.com/inference-gateway/a2a/compare/v0.1.8...v0.1.9) (2025-06-16)

### ♻️ Improvements

* Improve type-safety and overall code structure with fluent interfaces ([#4](https://github.com/inference-gateway/a2a/issues/4)) ([dc53a58](https://github.com/inference-gateway/a2a/commit/dc53a589c00722140aed9fa3f86aa7e8e0cf78ea))

## [0.2.0-rc.11](https://github.com/inference-gateway/a2a/compare/v0.2.0-rc.10...v0.2.0-rc.11) (2025-06-16)

### ♻️ Improvements

* Add MaxConversationHistory to AgentBuilder and corresponding tests ([4f6cce2](https://github.com/inference-gateway/a2a/commit/4f6cce27a7ed9e0837cd8e23036546cc7cb35748))
* Cleanup - removing comments ([d26b280](https://github.com/inference-gateway/a2a/commit/d26b2805cdb5945c3b8e5814e3788417c8476de8))

## [0.2.0-rc.10](https://github.com/inference-gateway/a2a/compare/v0.2.0-rc.9...v0.2.0-rc.10) (2025-06-16)

### ♻️ Improvements

* **example:** Simplify AI agent creation process and enhance configuration handling ([6ad219f](https://github.com/inference-gateway/a2a/commit/6ad219f1a61cd95508f5bbd0982107cc9e5d91cf))
* Handle default struct tags config, if the user passes in a config the other non-set configurations will be populated with default values ([0f2198b](https://github.com/inference-gateway/a2a/commit/0f2198b5fed36825f4310410204531145e4a263b))

## [0.2.0-rc.9](https://github.com/inference-gateway/a2a/compare/v0.2.0-rc.8...v0.2.0-rc.9) (2025-06-16)

### 🐛 Bug Fixes

* Add missing ToolCalls to the conversion from Google's ADK ([6494c50](https://github.com/inference-gateway/a2a/commit/6494c508353f3ccddd355b9d0681af7a4afe8a74))

### ✅ Miscellaneous

* Add tests for tool_calls handling in message conversion ([f5ba845](https://github.com/inference-gateway/a2a/commit/f5ba8458bba46fd46bc9609ff619183be270dfa5))

## [0.2.0-rc.8](https://github.com/inference-gateway/a2a/compare/v0.2.0-rc.7...v0.2.0-rc.8) (2025-06-16)

### ✨ Features

* Add tool_call_id support in message conversion and update tests ([dff354f](https://github.com/inference-gateway/a2a/commit/dff354f4e7484318bab86a3e239b1bef78450720))

## [0.2.0-rc.7](https://github.com/inference-gateway/a2a/compare/v0.2.0-rc.6...v0.2.0-rc.7) (2025-06-16)

### ✨ Features

* Introduce fluent builder interfaces for A2A server and agent configurations ([93b95b8](https://github.com/inference-gateway/a2a/commit/93b95b81d150e95224f1d034dab85a2587f93065))

### ♻️ Improvements

* Enhance TestAgentWithConfig to validate LLM client creation and add default configuration ([42c52fb](https://github.com/inference-gateway/a2a/commit/42c52fbb1c0d981be07cbfc5ab0a01eb65d0ab6e))
* Remove redundant comment in NewWithDefaults function ([b32dd9d](https://github.com/inference-gateway/a2a/commit/b32dd9d3aeacbfd7452c2ceae91618b423c492e9))

## [0.2.0-rc.6](https://github.com/inference-gateway/a2a/compare/v0.2.0-rc.5...v0.2.0-rc.6) (2025-06-16)

### ♻️ Improvements

* Simplify configuration handling and improve defaults application ([da67dee](https://github.com/inference-gateway/a2a/commit/da67deefe9006d52c82442a3f24f055c8054e2bf))

## [0.2.0-rc.5](https://github.com/inference-gateway/a2a/compare/v0.2.0-rc.4...v0.2.0-rc.5) (2025-06-16)

### ♻️ Improvements

* Enhance configuration handling by applying defaults and simplifying server builder initialization ([e255420](https://github.com/inference-gateway/a2a/commit/e25542087620acda55ada43cf0191f90ec770ce7))

## [0.2.0-rc.4](https://github.com/inference-gateway/a2a/compare/v0.2.0-rc.3...v0.2.0-rc.4) (2025-06-15)

### ♻️ Improvements

* Add validation for MaxChatCompletionIterations in Config to be at least 1 ([08bec29](https://github.com/inference-gateway/a2a/commit/08bec2960e0ef04369b919f19f5840eb6bbc44c1))

## [0.2.0-rc.3](https://github.com/inference-gateway/a2a/compare/v0.2.0-rc.2...v0.2.0-rc.3) (2025-06-15)

### ♻️ Improvements

* Enhance AI-Powered A2A Server example with improved configuration handling and error messages ([9a70637](https://github.com/inference-gateway/a2a/commit/9a706370c7a23a0530b735d1645b74d7bf1e732c))
* Extract the logic of message conversions into a dedicated util ([f461c7f](https://github.com/inference-gateway/a2a/commit/f461c7f5810ba0903b460c7c8be15e55f3b553f6))
* Remove Community section from README ([fd151fa](https://github.com/inference-gateway/a2a/commit/fd151fa5259a53d9a1b93a0b1386ecdf3744cdf1))
* Remove Examples Repository link from README ([6a42c64](https://github.com/inference-gateway/a2a/commit/6a42c6476fe567ac54a0ff90a80283f981bf31b2))
* Remove HealthCheck method and related stubs from LLMClient and FakeLLMClient ([d15538f](https://github.com/inference-gateway/a2a/commit/d15538f4e7f8d1c890b4240ee8a2287ebf685abb))
* Remove unused A2AConversationManager and related types - I moved all to a utils package ([654bff8](https://github.com/inference-gateway/a2a/commit/654bff8abf60479ed6c6c0448db673e15b5ed952))
* Simplify message part validation logic in ConvertFromSDK test ([928bd3c](https://github.com/inference-gateway/a2a/commit/928bd3cebe5ba0b26e622fdbef602a51d5a22a80))
* Update README for A2A Server examples with clearer descriptions and improved structure ([ac8490c](https://github.com/inference-gateway/a2a/commit/ac8490c154bf2aff201d61d49c2b1d62f5487b26))

### 🐛 Bug Fixes

* Implement SimpleTaskHandler for basic task processing without AI and add kind Task to the tasks/get object instead of empty string ([dbc413a](https://github.com/inference-gateway/a2a/commit/dbc413a35489fde602fc7413a5c8079c3f265f9c))

### 📚 Documentation

* Remove community section from README ([bf6fd0b](https://github.com/inference-gateway/a2a/commit/bf6fd0b2a89a774214ee160329eb0f0d7d7db2b2))
* Update date and add A2A official documentation link ([3991b6a](https://github.com/inference-gateway/a2a/commit/3991b6a666aacd823e4a7fb01f2cddbc38ed6e7a))

### 🔧 Miscellaneous

* Add MessagePartKind type and validation for A2A message parts ([fccf391](https://github.com/inference-gateway/a2a/commit/fccf3914e06dcded96158e03d3b07c0dfbb4ec31))

## [0.2.0-rc.2](https://github.com/inference-gateway/a2a/compare/v0.2.0-rc.1...v0.2.0-rc.2) (2025-06-15)

### ♻️ Improvements

* Enhance message conversion logging in convertToSDKMessages ([e6b0bd8](https://github.com/inference-gateway/a2a/commit/e6b0bd8c4456d5f6aa5af3e4761ec8ec9a8471e0))

## [0.2.0-rc.1](https://github.com/inference-gateway/a2a/compare/v0.1.9-rc.5...v0.2.0-rc.1) (2025-06-15)

### ✨ Features

* Implement conversation history management in TaskManager ([ce299e5](https://github.com/inference-gateway/a2a/commit/ce299e531a87bfcfdea1ef3cb459371a040e791c))

## [0.1.9-rc.5](https://github.com/inference-gateway/a2a/compare/v0.1.9-rc.4...v0.1.9-rc.5) (2025-06-15)

### ♻️ Improvements

* Add context_id to logging for better traceability in task processing ([fbe1e4e](https://github.com/inference-gateway/a2a/commit/fbe1e4e6bcb9f18504fd32aa473c90c19e241098))

## [0.1.9-rc.4](https://github.com/inference-gateway/a2a/compare/v0.1.9-rc.3...v0.1.9-rc.4) (2025-06-15)

### 🐛 Bug Fixes

* Update SendTask and SendTaskStreaming to use getA2AEndpointURL for constructing the endpoint URL ([fa58951](https://github.com/inference-gateway/a2a/commit/fa589512bf89f7b55c0fa6c2ce6322ecd17dd06c))

## [0.1.9-rc.3](https://github.com/inference-gateway/a2a/compare/v0.1.9-rc.2...v0.1.9-rc.3) (2025-06-15)

### 🐛 Bug Fixes

* Have to ensure the assistant message is first appended with the tool_calls before I can add a message of role tool with the results ([1b679f5](https://github.com/inference-gateway/a2a/commit/1b679f5309db415f530d71101fca27a49d50b005))

## [0.1.9-rc.2](https://github.com/inference-gateway/a2a/compare/v0.1.9-rc.1...v0.1.9-rc.2) (2025-06-15)

### 🐛 Bug Fixes

* Add toolCallId handling in convertToSDKMessages for messages with the role tool ([87b4d64](https://github.com/inference-gateway/a2a/commit/87b4d64840a21b5a973d6bfcba2cdea24d521307))

## [0.1.9-rc.1](https://github.com/inference-gateway/a2a/compare/v0.1.8...v0.1.9-rc.1) (2025-06-15)

### 🐛 Bug Fixes

* Update tool result message structure and enhance test coverage for tool processing ([2937e0f](https://github.com/inference-gateway/a2a/commit/2937e0fbdb114ba80eb6406b607525452befbb36))

## [0.1.8](https://github.com/inference-gateway/a2a/compare/v0.1.7...v0.1.8) (2025-06-15)

### 🐛 Bug Fixes

* Empty message for tool processing - when pulling a task from the Queue we need to check the task.Status.Message which is where the task handler is storing the original message ([703dfba](https://github.com/inference-gateway/a2a/commit/703dfba8cf033a33385da66692bc70e49b61d531))

## [0.1.7](https://github.com/inference-gateway/a2a/compare/v0.1.6...v0.1.7) (2025-06-15)

### 🐛 Bug Fixes

* Update API key validation to be optional in NewOpenAICompatibleLLMClient ([ea0b1bd](https://github.com/inference-gateway/a2a/commit/ea0b1bd73111266da8c241ad51d38c7b82a2d5bd))

### 📚 Documentation

* Update CONTRIBUTING.md for clarity on type generation and mocks ([438fb91](https://github.com/inference-gateway/a2a/commit/438fb91254e0db9e5e8d8198ec619c0e4fa4c2cd))

## [0.1.6](https://github.com/inference-gateway/a2a/compare/v0.1.5...v0.1.6) (2025-06-14)

### 📚 Documentation

* **fix:** Update README title and improve section organization ([03a086e](https://github.com/inference-gateway/a2a/commit/03a086ea0154c1c097c381c95eca34eb7156a7c5))
* Remove "Advanced Authentication" item from the roadmap ([322579e](https://github.com/inference-gateway/a2a/commit/322579e7247e377754e105efb17a2df948330a67))
* Remove redundant Table of Contents section from README.md ([4c9e33a](https://github.com/inference-gateway/a2a/commit/4c9e33a7ed29926f26b404b6b66635252ba619c7))
* Update README.md with enhanced table of contents and usage examples ([00d31eb](https://github.com/inference-gateway/a2a/commit/00d31eb78060d2b8cf4c0eddbc7a9a46bf4654a7))

### 🔧 Miscellaneous

* Update README.md ([e3a9480](https://github.com/inference-gateway/a2a/commit/e3a9480ad5cec677b1d494456c7cfb16a9efbe15))

## [0.1.5](https://github.com/inference-gateway/a2a/compare/v0.1.4...v0.1.5) (2025-06-14)

### ✅ Miscellaneous

* Test the configurations and ensure everything works as expected ([#3](https://github.com/inference-gateway/a2a/issues/3)) ([aa0629e](https://github.com/inference-gateway/a2a/commit/aa0629e74a890c516263b343c5e5c20acae13523))

## [0.1.4](https://github.com/inference-gateway/a2a/compare/v0.1.3...v0.1.4) (2025-06-14)

### ♻️ Improvements

* Cleanup - remove unintended usage of functions ([#2](https://github.com/inference-gateway/a2a/issues/2)) ([9275cb5](https://github.com/inference-gateway/a2a/commit/9275cb5208ccdf75503e2d8939e0bdd784cd7d25))

## [0.1.3](https://github.com/inference-gateway/a2a/compare/v0.1.2...v0.1.3) (2025-06-14)

### ♻️ Improvements

* Improve the structure of the library ([#1](https://github.com/inference-gateway/a2a/issues/1)) ([b41c040](https://github.com/inference-gateway/a2a/commit/b41c0400710eae83a55e07b41067d5b0966a0fe9))

## [0.1.2](https://github.com/inference-gateway/a2a/compare/v0.1.1...v0.1.2) (2025-06-12)

### ♻️ Improvements

* Replace a2a types with local types in agent.go and update go.mod/go.sum ([35274b6](https://github.com/inference-gateway/a2a/commit/35274b6bb31f1ae1b42fb122285a6d0ba45dcd09))

### 🐛 Bug Fixes

* Update documentation link for Core Inference Gateway ([0fd71ce](https://github.com/inference-gateway/a2a/commit/0fd71cef658ddafe45206072762f0b9d48e15ce5))

## [0.1.1](https://github.com/inference-gateway/a2a/compare/v0.1.0...v0.1.1) (2025-06-12)

### ♻️ Improvements

* Add clean task to remove build artifacts ([b2f0030](https://github.com/inference-gateway/a2a/commit/b2f00307dfc5c87f4cfc110b4d7b2df5318a84b2))
* Remove unused semantic release plugin from Dockerfile and release workflow ([66febcf](https://github.com/inference-gateway/a2a/commit/66febcfb6b77d7af412f45e241be1b96d9fb1283))

### 🐛 Bug Fixes

* Update repository URL in release configuration ([bc4606b](https://github.com/inference-gateway/a2a/commit/bc4606b74a3f93954070abb551b960d452c247b4))
