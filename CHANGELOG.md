# Changelog

## [0.27.1](https://github.com/kryptamine/herdr-auto-title/compare/v0.27.0...v0.27.1) (2026-12-30)


### Bug Fixes

* **resolver:** decline path-qualified and renamed launch commands ([f7ab0e3](https://github.com/kryptamine/herdr-auto-title/commit/f7ab0e385c4c5f9fd2339be4016519c65fde357f))
* **resolver:** keep bare relative paths in unframed titles ([bd46997](https://github.com/kryptamine/herdr-auto-title/commit/bd46997c5ce4c6898d1e902916fe2560555f5ad7))
* **resolver:** skip path arguments in echoed launch commands ([a9a1015](https://github.com/kryptamine/herdr-auto-title/commit/a9a1015a2e3b2c4da02c7600e322e9735e188afe))

## [0.27.0](https://github.com/kryptamine/herdr-auto-title/compare/v0.26.1...v0.27.0) (2026-12-27)


### Features

* **app:** give a tab's hand-picked name to its agent session ([ea78492](https://github.com/kryptamine/herdr-auto-title/commit/ea78492c2f13480953a741be1017cec8dfef239c))


### Bug Fixes

* **app:** stop following a renamed tab once stale reads expire ([8f719ec](https://github.com/kryptamine/herdr-auto-title/commit/8f719ec75120259e7cab544650da5f919249a926))

## [0.26.1](https://github.com/kryptamine/herdr-auto-title/compare/v0.26.0...v0.26.1) (2026-12-09)


### Bug Fixes

* **resolver:** decline an agent's launch command as a title ([d210c76](https://github.com/kryptamine/herdr-auto-title/commit/d210c7678e74a8db3ae41cb81c835cd85b00a3fa))
* **resolver:** refuse the title git bash sets from its directory ([4b717db](https://github.com/kryptamine/herdr-auto-title/commit/4b717dbf6466bcc921503048f02bd8bc88134903))


### Refactoring

* use errors.AsType and WaitGroup.Go ([71badff](https://github.com/kryptamine/herdr-auto-title/commit/71badfffc39446e897931de5899db8ae6cd4c755))

## [0.26.0](https://github.com/kryptamine/herdr-auto-title/compare/v0.25.1...v0.26.0) (2026-11-28)


### Features

* **app:** tell apart tabs whose titles would read the same ([540e14b](https://github.com/kryptamine/herdr-auto-title/commit/540e14b377f68e95759e0133cbf607653b7321e6))


### Bug Fixes

* **app:** judge twins by the test that decides a rename ([cfd2390](https://github.com/kryptamine/herdr-auto-title/commit/cfd2390424575aeef1e44e9194e42cebd63b0969))

## [0.25.1](https://github.com/kryptamine/herdr-auto-title/compare/v0.25.0...v0.25.1) (2026-11-27)


### Bug Fixes

* **labels:** keep own labels while a connected machine is out of view ([8ac5da7](https://github.com/kryptamine/herdr-auto-title/commit/8ac5da74cc48f52a70df7a6bba166f64145386ac))

## [0.25.0](https://github.com/kryptamine/herdr-auto-title/compare/v0.24.0...v0.25.0) (2026-11-25)


### Features

* **desktop:** reach herdr-core under the session hc would use ([62c3666](https://github.com/kryptamine/herdr-auto-title/commit/62c366610f2de77f1de7a84be705e707ea8571ff)), closes [#246](https://github.com/kryptamine/herdr-auto-title/issues/246)

## [0.24.0](https://github.com/kryptamine/herdr-auto-title/compare/v0.23.1...v0.24.0) (2026-11-22)


### Features

* **desktop:** name unplaced core tabs ([2841729](https://github.com/kryptamine/herdr-auto-title/commit/2841729af976e479644c6570c4ca858f9ae660b3))
* **desktop:** read and rename tabs in the core's layout document ([6b1d6bc](https://github.com/kryptamine/herdr-auto-title/commit/6b1d6bc8fa722ef49c62d215c77b081c6664e7f3))


### Bug Fixes

* **resolver:** compare pi's directory frame without case ([1f698ac](https://github.com/kryptamine/herdr-auto-title/commit/1f698ac40a1e82cd7905593de261bd97617b341b))
* **resolver:** fold case in omp's directory frame too ([c36023f](https://github.com/kryptamine/herdr-auto-title/commit/c36023fbecdb9bde57f2fef05b3d6065bb303aa9))


### Refactoring

* **app:** read the label options in a function of their own ([9c12cc2](https://github.com/kryptamine/herdr-auto-title/commit/9c12cc2dba95b052f89883d0e83271c2b7fe2a46))

## [0.23.1](https://github.com/kryptamine/herdr-auto-title/compare/v0.23.0...v0.23.1) (2026-11-20)


### Bug Fixes

* **desktop:** address review of the antigravity presence lock ([2566055](https://github.com/kryptamine/herdr-auto-title/commit/256605524868314d6cea977e79eb1761529b1fbe))
* **desktop:** read Antigravity session ID from presence lock and conversation db ([b118d24](https://github.com/kryptamine/herdr-auto-title/commit/b118d24299b4dbad393c5ba0b37798d438e6e391))
* **resolver:** hide the directory from pane labels as well ([210dd4d](https://github.com/kryptamine/herdr-auto-title/commit/210dd4d1b0d66d02442e3d8c4047f2750e6e81eb))


### Refactoring

* **resolver:** pass the directory bound instead of a tab flag ([c180205](https://github.com/kryptamine/herdr-auto-title/commit/c180205953312e0d38cc86a8044d3f820028ad4d))

## [0.23.0](https://github.com/kryptamine/herdr-auto-title/compare/v0.22.3...v0.23.0) (2026-11-18)


### Features

* **desktop:** name connected remote tabs ([1af236e](https://github.com/kryptamine/herdr-auto-title/commit/1af236e95eb67adc77b3161937ff946c616b709c))
* **desktop:** read branches and codex sessions on connected machines ([3dd0cf0](https://github.com/kryptamine/herdr-auto-title/commit/3dd0cf0fe66c8a32788146caceae481e3c67e1e8))


### Bug Fixes

* **app:** judge a label whose tab could not be read yet ([3937828](https://github.com/kryptamine/herdr-auto-title/commit/393782808346beffb412d135cf45997df4b050f0))
* **app:** leave a tab with no panes unnamed ([c2c2325](https://github.com/kryptamine/herdr-auto-title/commit/c2c2325ec154358f1f59768ec789609fe9728816))
* **state:** read a directory in its own path syntax ([c714192](https://github.com/kryptamine/herdr-auto-title/commit/c714192090f9dc068451a5cacf78dd56d32a1c96))


### Refactoring

* read session and repository files through files.FS ([49725c3](https://github.com/kryptamine/herdr-auto-title/commit/49725c3681538a6fe5857a2d18ab8da2b550a6c7))

## [0.22.3](https://github.com/kryptamine/herdr-auto-title/compare/v0.22.2...v0.22.3) (2026-11-13)


### Bug Fixes

* **mod:** open the install tab on this computer ([3638212](https://github.com/kryptamine/herdr-auto-title/commit/36382125353207e109df32f326f6b17731bf06df))
* **resolver:** read dsh-tui's title without its state frame ([02fac57](https://github.com/kryptamine/herdr-auto-title/commit/02fac5756814075de92d0afe8bf564810e955c4f))


### Refactoring

* **resolver:** take only dsh-tui's own state off its title ([f8c8218](https://github.com/kryptamine/herdr-auto-title/commit/f8c82188d8950361c04e3693e0e52bfb7d353f66))

## [0.22.2](https://github.com/kryptamine/herdr-auto-title/compare/v0.22.1...v0.22.2) (2026-11-11)


### Bug Fixes

* **codex:** name a session from its UserMessage item ([35769ee](https://github.com/kryptamine/herdr-auto-title/commit/35769ee6a70ffca989bd9c40e1ed4723cd71f700)), closes [#221](https://github.com/kryptamine/herdr-auto-title/issues/221)

## [0.22.1](https://github.com/kryptamine/herdr-auto-title/compare/v0.22.0...v0.22.1) (2026-11-10)


### Bug Fixes

* **desktop:** keep the install status when the tab closes itself ([a2a8df9](https://github.com/kryptamine/herdr-auto-title/commit/a2a8df9ef5804241bfe00c8df326de33eb0360b0))

## [0.22.0](https://github.com/kryptamine/herdr-auto-title/compare/v0.21.0...v0.22.0) (2026-11-10)


### Features

* **desktop:** add a gallery mod that installs the desktop mode ([211d8ad](https://github.com/kryptamine/herdr-auto-title/commit/211d8ad976ed1a90fe2bf36f6b7dba842fbb35ef))
* **desktop:** offer newer releases in the mod's popup ([45e38de](https://github.com/kryptamine/herdr-auto-title/commit/45e38de016093bc7cadf2da886e47151b47e59b2))
* **desktop:** support the gallery mod on Windows ([69c6c31](https://github.com/kryptamine/herdr-auto-title/commit/69c6c31f95b5d1f99734e7f52c4d68953fe7f930))


### Bug Fixes

* **desktop:** prefer git bash with a powershell fallback ([1f04bae](https://github.com/kryptamine/herdr-auto-title/commit/1f04baea4ff3ed3fd7e104d7bef0fdb1a615edd5))


### Refactoring

* **desktop:** find the copy and order versions one way on every os ([ede628c](https://github.com/kryptamine/herdr-auto-title/commit/ede628c920bf2eafc973c00ce425d93900100fb8))
* **desktop:** report the install status from one place ([5b49b0d](https://github.com/kryptamine/herdr-auto-title/commit/5b49b0da5dadb9e15a7c79e2bfb688383e249bd0))

## [0.21.0](https://github.com/kryptamine/herdr-auto-title/compare/v0.20.0...v0.21.0) (2026-11-09)


### Features

* **desktop:** add Windows login startup ([4ada979](https://github.com/kryptamine/herdr-auto-title/commit/4ada979313c01e8faf2f34c7ea78aaf24803ea9f))
* **desktop:** discover Windows agent sessions from open files ([44bceb4](https://github.com/kryptamine/herdr-auto-title/commit/44bceb44f43e94ef9d71beeb59e80d49a890ed7e))
* **desktop:** find the session each agent holds ([a4615ae](https://github.com/kryptamine/herdr-auto-title/commit/a4615aedf32afc533c1c784990994a68a7584340))
* **desktop:** name the desktop app's tabs ([442f09b](https://github.com/kryptamine/herdr-auto-title/commit/442f09bc29feb80651c7221e3719316482986c9d))
* **desktop:** report the service's state with desktop status ([c56400d](https://github.com/kryptamine/herdr-auto-title/commit/c56400d6facca1d16c88fce113eb29765d426e0c))
* **desktop:** start the desktop mode at login ([1c97387](https://github.com/kryptamine/herdr-auto-title/commit/1c973877c1fd2d599c833a21d32f90e0f6f6f68f))
* **desktop:** support Windows sockets and process discovery ([068302e](https://github.com/kryptamine/herdr-auto-title/commit/068302e5e58e9aa8d1781bb0a1a6e9881d0d0224))
* **titles:** optionally mirror only ready session names ([189efd2](https://github.com/kryptamine/herdr-auto-title/commit/189efd2901a69570beb2ef5348d444a0839152a1))


### Bug Fixes

* **autostart:** make Windows checks portable ([819c378](https://github.com/kryptamine/herdr-auto-title/commit/819c3787f4496a1c0e146a2771c0ff3b4ded511b))
* **autostart:** retry removing the retired image ([e8182bd](https://github.com/kryptamine/herdr-auto-title/commit/e8182bde99e0289a70956cfee0034ec8cca14ce4))
* **desktop:** count a launcher's tab as unnamed before its agent reports ([0626b44](https://github.com/kryptamine/herdr-auto-title/commit/0626b449f4c1e9177025ad3b2d03fd0fba22cb55))
* **desktop:** count PiG and DeepSeek Harness tabs as unnamed ([4cccfdc](https://github.com/kryptamine/herdr-auto-title/commit/4cccfdc57f5641eb21b599b946ed87c080c9cd9f))
* **desktop:** fail a poll on an error reply to ls or status ([8c23f5a](https://github.com/kryptamine/herdr-auto-title/commit/8c23f5a2c2b078aaa7f3c5b0e779b258365e5467))
* **desktop:** keep a background tab's focused pane ([2deeee1](https://github.com/kryptamine/herdr-auto-title/commit/2deeee12c8ff4e36c744f9c640bff1083ec27973))
* **desktop:** preserve manual launcher names across restarts ([e586132](https://github.com/kryptamine/herdr-auto-title/commit/e586132aba9253bac5c6ac141fe3f89c08803098))
* **resolver:** read omp's title without its state frame ([fc18980](https://github.com/kryptamine/herdr-auto-title/commit/fc18980d812cad596ca5c3ad2d135a57f2f0d9a8))


### Refactoring

* **herdr:** make pane renames and topic reports optional ([ad59cfd](https://github.com/kryptamine/herdr-auto-title/commit/ad59cfdd294a6bc71820ff1373f63b9df84dc515))
* **resolver:** stop shadowing the state package in omp ([113ab71](https://github.com/kryptamine/herdr-auto-title/commit/113ab71b2d16c872c86eada51f386f294b60a611))

## [0.20.0](https://github.com/kryptamine/herdr-auto-title/compare/v0.19.1...v0.20.0) (2026-11-05)


### Features

* **hermes:** read native session titles for tabs and panes ([70232d7](https://github.com/kryptamine/herdr-auto-title/commit/70232d74479c88b0e5a307bb1451a363fa52cec6))


### Bug Fixes

* **hermes:** harden title reads and fit upstream integration ([1636367](https://github.com/kryptamine/herdr-auto-title/commit/16363670e672f6e551002aa8f375697b5e87228e))
* **install:** clarify failed Windows source builds ([efed991](https://github.com/kryptamine/herdr-auto-title/commit/efed9918691c6089cf0e1826a7ac78dd85ce45d6))
* **install:** detect ARM64 beneath emulated Git Bash ([fed88d4](https://github.com/kryptamine/herdr-auto-title/commit/fed88d48cd5d6f30b994e78f94c31007ed2a1fe1))
* **install:** find Git Bash behind Windows shims ([7294884](https://github.com/kryptamine/herdr-auto-title/commit/72948842ec71655d39cf2fd83bbd0906de5bfe41))
* **install:** use Git Bash or Go on Windows ([5704f32](https://github.com/kryptamine/herdr-auto-title/commit/5704f32dbbd6f4fe743ef3e5e89790d9af97ab3a))


### Refactoring

* **app:** name the hermes variables as env constants ([32a4b10](https://github.com/kryptamine/herdr-auto-title/commit/32a4b10728d435bb05e307bc9e4bc193db19d085))
* **app:** resolve the default hermes home in config ([e0b100f](https://github.com/kryptamine/herdr-auto-title/commit/e0b100f0845242c3225ba9b91204be40461b9707))

## [0.19.1](https://github.com/kryptamine/herdr-auto-title/compare/v0.19.0...v0.19.1) (2026-11-04)


### Bug Fixes

* **app:** name a tab after the pane focused within it ([5f66baf](https://github.com/kryptamine/herdr-auto-title/commit/5f66baf1a94bcdf4fa2362c8541e9a43288bb277))
* **resolver:** drop opencode's OC prefix from its title ([b8214c6](https://github.com/kryptamine/herdr-auto-title/commit/b8214c6566331a64bcc759c23c6e6a40491d3692))


### Refactoring

* **app:** move the wiring out of main ([ed2b097](https://github.com/kryptamine/herdr-auto-title/commit/ed2b0971205c41dca256da25596b4507e2f70beb))
* **herdr:** make the client an interface of what is asked ([d1d0a30](https://github.com/kryptamine/herdr-auto-title/commit/d1d0a30351109a6920fd343000a684000b5254ec))
* **resolver:** drop a check opencode's frame never fails ([39d1af9](https://github.com/kryptamine/herdr-auto-title/commit/39d1af9021c396e10a2700d96c7f4aa2209d4d1e))

## [0.19.0](https://github.com/kryptamine/herdr-auto-title/compare/v0.18.0...v0.19.0) (2026-11-02)


### Features

* install the release binary when the checkout is a release ([87c5eca](https://github.com/kryptamine/herdr-auto-title/commit/87c5eca7d72a6086ce20ce31d29aeb85ecf74db7)), closes [#141](https://github.com/kryptamine/herdr-auto-title/issues/141)


### Refactoring

* **scripts:** annotate the scripts and fix what strict checks find ([8242004](https://github.com/kryptamine/herdr-auto-title/commit/82420041a304395c91e1a04c526025d035da2b66))

## [0.18.0](https://github.com/kryptamine/herdr-auto-title/compare/v0.17.0...v0.18.0) (2026-10-30)


### Features

* report the release a binary belongs to with --version ([fb6e9dd](https://github.com/kryptamine/herdr-auto-title/commit/fb6e9dde3371bcb79eb326b58c7c097f18ca3470))

## [0.17.0](https://github.com/kryptamine/herdr-auto-title/compare/v0.16.0...v0.17.0) (2026-10-27)


### Features

* **grok:** name a pane from its session summary ([2cf4475](https://github.com/kryptamine/herdr-auto-title/commit/2cf4475d27629afe5906b902e8d20939312ea3e7))


### Bug Fixes

* **grok:** match percent-encoded session directories ([4edf213](https://github.com/kryptamine/herdr-auto-title/commit/4edf2133370c6cb37da88bd68cf750c23e5bf148))
* **resolver:** read grok's session name out of its status line ([cbe41d7](https://github.com/kryptamine/herdr-auto-title/commit/cbe41d754f9a701fab25a74a799af6a3a48b3feb))

## [0.16.0](https://github.com/kryptamine/herdr-auto-title/compare/v0.15.0...v0.16.0) (2026-10-26)


### Features

* **codex:** name a codex pane from its session ([4ed5a9f](https://github.com/kryptamine/herdr-auto-title/commit/4ed5a9f4318c93c5dea52a5fdf69f8b787cd1d58))
* **resolver,app:** mark a tab title with its agent status ([b43a241](https://github.com/kryptamine/herdr-auto-title/commit/b43a241989c0f1e5279c0a256b96136097a7dde7)), closes [#173](https://github.com/kryptamine/herdr-auto-title/issues/173)


### Bug Fixes

* **codex:** skip a session the terminal title has left behind ([74bc6c1](https://github.com/kryptamine/herdr-auto-title/commit/74bc6c166cb05720b080f9373eb827791aebd3e5))
* **resolver:** read a codex pane's title as codex frames it ([6798128](https://github.com/kryptamine/herdr-auto-title/commit/6798128fc71cd09aebbf864cca14e0129c9a1ccb))


### Refactoring

* **transcript:** find a session's file by id in one place ([a620a75](https://github.com/kryptamine/herdr-auto-title/commit/a620a756600edbd61a96b64d1a9f37ebcfa51f9a))
* **transcript:** name how a follower catches up ([9de4501](https://github.com/kryptamine/herdr-auto-title/commit/9de45017a5ecadf9fe35cb5cc81f02c502351651))
* **transcript:** share a session topic between pi and codex ([54649bd](https://github.com/kryptamine/herdr-auto-title/commit/54649bdb4fb1210336044137fa212e036952c370))

## [0.15.0](https://github.com/kryptamine/herdr-auto-title/compare/v0.14.0...v0.15.0) (2026-10-25)


### Features

* **pi:** name a pi pane from the session its pane holds ([3033c44](https://github.com/kryptamine/herdr-auto-title/commit/3033c44d689d43f92dd4d003039011aff4853ae8))
* **reads:** name antigravity cli tabs from their session title ([89f44df](https://github.com/kryptamine/herdr-auto-title/commit/89f44df70af63fddb6746664b8e96418fe16cfc1))
* **resolver,app:** add a setting to bound or hide the directory ([9de7c21](https://github.com/kryptamine/herdr-auto-title/commit/9de7c21b177320c9060f54357519d049467ff3a0)), closes [#161](https://github.com/kryptamine/herdr-auto-title/issues/161)
* **resolver:** put an icon for what a pane runs in front of its labels ([a8fae09](https://github.com/kryptamine/herdr-auto-title/commit/a8fae09a9d5ae6b0e6b4e1b6b404551dddc1c91f))


### Bug Fixes

* **app,reads:** keep off a tab mirror owns, even through a failed read ([98d3b18](https://github.com/kryptamine/herdr-auto-title/commit/98d3b18d51e0d2b87a793f84fddcfa9aa0a20b6f))
* **app,resolver,config:** skip processes that own their tab labels ([513b42a](https://github.com/kryptamine/herdr-auto-title/commit/513b42a4ff0f27a8e373e04892cccb550d93dbd4))
* **herdr:** refuse a session path that is not absolute and clean ([e319b7a](https://github.com/kryptamine/herdr-auto-title/commit/e319b7a692f729b9a731f923822cdefed284725a))
* **labels:** name over a label left by a program that owns it ([e8ae330](https://github.com/kryptamine/herdr-auto-title/commit/e8ae330c5d65bea2facf3b6625e3c727145444e9))
* **resolver:** decline a pi title when the pane's directory is unknown ([47e009c](https://github.com/kryptamine/herdr-auto-title/commit/47e009c7c8eedea2e46152e8d446f2e44a0440f0))
* **resolver:** read a pi pane's title as pi frames it ([5074b08](https://github.com/kryptamine/herdr-auto-title/commit/5074b08d4efb94c736cf27523fbf6e14ce5a73ca))
* **resolver:** refuse an interpreter as a pane's kind ([13ec8dd](https://github.com/kryptamine/herdr-auto-title/commit/13ec8dd06c7c2a878ff4678d3fe20e74f6a8440a))
* **state:** rank panes carrying tokens below unannotated ones ([e7e29cd](https://github.com/kryptamine/herdr-auto-title/commit/e7e29cd66151032822521cdbbe188df183a7fe28)), closes [#131](https://github.com/kryptamine/herdr-auto-title/issues/131)
* **transcript:** read on past a head that holds no whole line ([aba66dd](https://github.com/kryptamine/herdr-auto-title/commit/aba66dd1994e67f98829376f7a3e66d0beadd54b))


### Refactoring

* **app:** name the session switch after every agent it covers ([9764d9e](https://github.com/kryptamine/herdr-auto-title/commit/9764d9e98e89be9151d8759b224a38714c0c922c))
* **labels:** move the label owners table out of resolver ([f44369a](https://github.com/kryptamine/herdr-auto-title/commit/f44369a81f62fddd721afc40738b9ff2129a9f94))
* **reads:** name each session reader after its agent ([0228eea](https://github.com/kryptamine/herdr-auto-title/commit/0228eea7d1315b3c986f8d976f0692ac81f33d47))
* **reads:** switch on the agent that holds a session ([84544bc](https://github.com/kryptamine/herdr-auto-title/commit/84544bc023fdf8e660a26ee345fdcc0806a85abd))
* **resolver:** read pi's label from the pi package ([25d0bd9](https://github.com/kryptamine/herdr-auto-title/commit/25d0bd907ad2a5adf80930812617c10fe5b5ee8f))
* **transcript:** follow an agent's session file in one place ([624bb73](https://github.com/kryptamine/herdr-auto-title/commit/624bb73cd4945461e8f9472acf414ef009517d2e))

## [0.14.0](https://github.com/kryptamine/herdr-auto-title/compare/v0.13.2...v0.14.0) (2026-10-19)


### Features

* **resolver:** put the agent's handle in front of its pane label ([e7af9c8](https://github.com/kryptamine/herdr-auto-title/commit/e7af9c82c97c47a96ee4c4f0e790d528e69ba60d))


### Bug Fixes

* **claude:** prefer a session's given name over its generated title ([5b1145e](https://github.com/kryptamine/herdr-auto-title/commit/5b1145e5974e308d7c94f97a375c77b449da7720))

## [0.13.2](https://github.com/kryptamine/herdr-auto-title/compare/v0.13.1...v0.13.2) (2026-10-12)


### Bug Fixes

* **app:** settle a pass only once every pane was seen ([bb5f2f9](https://github.com/kryptamine/herdr-auto-title/commit/bb5f2f9a3d6bfe02e791790541070fcf44549470))


### Refactoring

* **labels:** keep a label's whole life in a package of its own ([67fa3e2](https://github.com/kryptamine/herdr-auto-title/commit/67fa3e24f319e8c88d9a55b46563d341fb055e55))

## [0.13.1](https://github.com/kryptamine/herdr-auto-title/compare/v0.13.0...v0.13.1) (2026-10-09)


### Bug Fixes

* **resolver:** keep the dash in a synced windows folder name ([9ee75e3](https://github.com/kryptamine/herdr-auto-title/commit/9ee75e3abadf2623a6c18ab8e43ca7daeee84654))
* **resolver:** read a windows path with spaces as one location ([45ed372](https://github.com/kryptamine/herdr-auto-title/commit/45ed3724fe7dfe5866264c57cc1de43ad1a7cac6))
* **resolver:** read an escaped space as part of a posix path ([6e7a00d](https://github.com/kryptamine/herdr-auto-title/commit/6e7a00d56e7f5a704325f2cf25f7767d9d02ea2d))

## [0.13.0](https://github.com/kryptamine/herdr-auto-title/compare/v0.12.0...v0.13.0) (2026-10-03)


### ⚠ BREAKING CHANGES

* **app:** HERDR_AUTO_TITLE_AGENT_NAME now defaults to false. Set it to true in config.env to keep the agent's name in titles.

### Features

* **app:** leave the agent name out of titles by default ([a6ad2fc](https://github.com/kryptamine/herdr-auto-title/commit/a6ad2fccec4d003f2f105eda52e128e5d6807fd7))

## [0.12.0](https://github.com/kryptamine/herdr-auto-title/compare/v0.11.0...v0.12.0) (2026-10-03)


### Features

* **resolver:** name a mosh pane after its host ([1ffa829](https://github.com/kryptamine/herdr-auto-title/commit/1ffa8292c424cf679ed632275750819c234e610b))


### Refactoring

* **resolver:** model ssh as a remote session ([bf4e084](https://github.com/kryptamine/herdr-auto-title/commit/bf4e084b13c4602c037c448ced7c0c2cf39ae1bc))

## [0.11.0](https://github.com/kryptamine/herdr-auto-title/compare/v0.10.0...v0.11.0) (2026-09-30)


### ⚠ BREAKING CHANGES

* **app:** workspaces are no longer renamed. HERDR_AUTO_TITLE_WORKSPACES now reports a `topic` token, on by default, which Herdr shows only in a `$topic` row of ui.sidebar.spaces.rows, and HERDR_AUTO_TITLE_WORKSPACE_MAX_LENGTH is unset by default. A label an earlier version wrote stays until that workspace is renamed or closed. A manual-names file saved by this version drops its workspace locks, so a rollback starts without them.

### Features

* **app:** report each workspace's topic instead of renaming it ([2a41338](https://github.com/kryptamine/herdr-auto-title/commit/2a41338fc4a7b6be77829e68b2df63913da96fb9))


### Refactoring

* **app:** log each topic report outcome where it is decided ([5e4c426](https://github.com/kryptamine/herdr-auto-title/commit/5e4c426ff387e797fcd7784ccea8a62350549f40))
* **resolver:** give workspace topics a type of their own ([f70a11c](https://github.com/kryptamine/herdr-auto-title/commit/f70a11c3beee1ac2aa76d0a53129f1dcea8579db))

## [0.10.0](https://github.com/kryptamine/herdr-auto-title/compare/v0.9.1...v0.10.0) (2026-09-29)


### Features

* **app:** put each pane's Herdr ID in front of its label ([16381ed](https://github.com/kryptamine/herdr-auto-title/commit/16381ed2465ddaf1df0c3666be73cbd371d5d800))


### Bug Fixes

* **reads:** retry a process read that failed within the poll ([d3ba3c6](https://github.com/kryptamine/herdr-auto-title/commit/d3ba3c61147d8683cb298d04d858856c83390ec7))
* **resolver:** compare a worktree's whole branch with its directory ([5df48bf](https://github.com/kryptamine/herdr-auto-title/commit/5df48bfde92571027544722d32d95cf585184c95)), closes [#113](https://github.com/kryptamine/herdr-auto-title/issues/113)
* **resolver:** take a branch's lone first word for its namespace ([ff65628](https://github.com/kryptamine/herdr-auto-title/commit/ff656286dc7cbb81037e6923ed551c35553b6ce8)), closes [#113](https://github.com/kryptamine/herdr-auto-title/issues/113)
* **state:** leave a zombie out of a pane's processes ([10df052](https://github.com/kryptamine/herdr-auto-title/commit/10df0521fd7eb5eb5879718cfe18f269de08b108))
* **state:** take a moved pane's carried label as the plugin's own ([5dc04d9](https://github.com/kryptamine/herdr-auto-title/commit/5dc04d92047d08f0de4af9a47f0defd41bf1ca07))


### Refactoring

* **reads:** read panes in a package of their own ([bc876fa](https://github.com/kryptamine/herdr-auto-title/commit/bc876fa192905e1ae610b386794c7259489c04d4))
* **resolver:** fit a prefix and a name in one place ([63fe937](https://github.com/kryptamine/herdr-auto-title/commit/63fe937fa49127be7848e370e024cce863bdb16f))

## [0.9.1](https://github.com/kryptamine/herdr-auto-title/compare/v0.9.0...v0.9.1) (2026-09-25)


### Bug Fixes

* **herdr:** find a pane's foreground process by its pid ([7308d8f](https://github.com/kryptamine/herdr-auto-title/commit/7308d8f508377719ced04e950522c5f07c721709))


### Refactoring

* **claude:** take the configuration homes as a value ([a6e2e09](https://github.com/kryptamine/herdr-auto-title/commit/a6e2e09f89e523d6cbd064d6a98d8cdd4022abae))
* **resolver:** take the home directory as a value ([a05ca15](https://github.com/kryptamine/herdr-auto-title/commit/a05ca15c5800bd49683b4fda93a866e696224a13))

## [0.9.0](https://github.com/kryptamine/herdr-auto-title/compare/v0.8.0...v0.9.0) (2026-09-22)


### Features

* **app:** name the workspace row when asked ([c3c08bc](https://github.com/kryptamine/herdr-auto-title/commit/c3c08bc662a89bc345668c836a599aefe429c066))
* **claude:** search every configured Claude config home ([f306002](https://github.com/kryptamine/herdr-auto-title/commit/f306002aa72c879533840ca13689be840e212d04))
* **herdr:** add workspace.rename to the client ([3669825](https://github.com/kryptamine/herdr-auto-title/commit/36698258e86df25694829107828b5d31948b6fff))
* **resolver:** name a workspace after the tab it holds ([c24c8c8](https://github.com/kryptamine/herdr-auto-title/commit/c24c8c842e044f47ee3d8f2abd1416a02286830c))
* **state:** claim a workspace the user named, on sight ([2a27dea](https://github.com/kryptamine/herdr-auto-title/commit/2a27dea62c100138f14fa6e76d26161e5200bee8))


### Bug Fixes

* **resolver:** treat "Windows PowerShell" as a generic title ([666f7bc](https://github.com/kryptamine/herdr-auto-title/commit/666f7bc4bd2a9dfb0704c361369f421148bd05a3))
* **state:** read a drive's root as no directory at all ([7d07b90](https://github.com/kryptamine/herdr-auto-title/commit/7d07b90fa27062cc4a5ebbff16906400be572368))

## [0.8.0](https://github.com/kryptamine/herdr-auto-title/compare/v0.7.0...v0.8.0) (2026-09-20)


### Features

* restart the plugin without a server stop ([50c74d4](https://github.com/kryptamine/herdr-auto-title/commit/50c74d412f0482b7e04ec57909887a077a32d9a7))


### Bug Fixes

* **instance:** accept an instance a newer restart displaced ([c731966](https://github.com/kryptamine/herdr-auto-title/commit/c73196613f7452d22993769fe46193f7d6bb276b))
* **instance:** pass a restart that finished as its deadline fired ([5d5aaac](https://github.com/kryptamine/herdr-auto-title/commit/5d5aaac259709bfa663ff79d83c7a46f9081735c))

## [0.7.0](https://github.com/kryptamine/herdr-auto-title/compare/v0.6.2...v0.7.0) (2026-09-18)


### Features

* **app:** honour XDG_CONFIG_HOME and ~/.config ([f7b27fb](https://github.com/kryptamine/herdr-auto-title/commit/f7b27fbb50556c43486c7c334ba232c9c8c47c3b))
* **app:** look in ~/.config on Windows too ([4fc422a](https://github.com/kryptamine/herdr-auto-title/commit/4fc422a0f6ba37e737cc3048927fb16783221fdc))


### Bug Fixes

* **app:** create a new file in the platform directory ([0533572](https://github.com/kryptamine/herdr-auto-title/commit/05335722dbb53c2ea79cff7e8234149961db33d7))
* **resolver:** follow the agent from a pane holding no repository ([5d8205d](https://github.com/kryptamine/herdr-auto-title/commit/5d8205d740880cec056a08b54d1592dc67d0b902))
* **resolver:** restore the unrecorded-trunk suppression ([7bb7141](https://github.com/kryptamine/herdr-auto-title/commit/7bb7141da629d70413ce3b55b46189a3983bc95d))
* **resolver:** suppress an unrecorded trunk ([960b64a](https://github.com/kryptamine/herdr-auto-title/commit/960b64ae2fdfe79dd43d3e63e16a34ffd25f70c5))

## [0.6.2](https://github.com/kryptamine/herdr-auto-title/compare/v0.6.1...v0.6.2) (2026-09-16)


### Bug Fixes

* **app:** read the branch from the agent's own directory ([c26bd9c](https://github.com/kryptamine/herdr-auto-title/commit/c26bd9c14d34a2578628362c5290ef7db3a7e678))
* **app:** refuse an agent directory that is no longer there ([f4bf2eb](https://github.com/kryptamine/herdr-auto-title/commit/f4bf2ebc6f7aba0dd2e579f3478bf696d2b25ddf))
* **resolver:** pick the branch after labelling both checkouts ([cb04b32](https://github.com/kryptamine/herdr-auto-title/commit/cb04b32a2be750835bda6d9831b6340cc2ad53a1))
* **review:** assert what two tests were named for ([e7b5356](https://github.com/kryptamine/herdr-auto-title/commit/e7b5356f780a2ee065a62896a6694cfc3f3578ef))


### Refactoring

* **claude:** report the cwd as the transcript spelled it ([a04e001](https://github.com/kryptamine/herdr-auto-title/commit/a04e00113d5b0d4a48b265d43f281c06df3dbb05))
* **git:** refuse a directory that is gone where it is read ([0be2799](https://github.com/kryptamine/herdr-auto-title/commit/0be2799f5a889e1131d67ef7e4a36c391ba2fbaa))

## [0.6.1](https://github.com/kryptamine/herdr-auto-title/compare/v0.6.0...v0.6.1) (2026-09-15)


### Bug Fixes

* **app:** keep only a rename that got no answer as possibly landed ([eb59f5d](https://github.com/kryptamine/herdr-auto-title/commit/eb59f5dfbd2fa25c0574e8af370f45057551c7c8))
* **herdr:** keep only a rename that was sent as possibly landed ([cf62093](https://github.com/kryptamine/herdr-auto-title/commit/cf620931869a46a22288aa9b1c7cfafedcab556b))
* **resolver:** drop the local ssh command title while connecting ([95a8de5](https://github.com/kryptamine/herdr-auto-title/commit/95a8de5e86b126491c440864c1743261fc3bd687))
* **resolver:** mark a pane remote only when ssh is in the foreground ([219400c](https://github.com/kryptamine/herdr-auto-title/commit/219400c206ad920ded9fa4f54f16d6c026c91ba8))
* stop a rename that lands after its call failed locking the tab ([8dd8fc2](https://github.com/kryptamine/herdr-auto-title/commit/8dd8fc226d50dc1a6a822b71e7ca478ae6cc05fa))


### Refactoring

* **state:** keep a failed rename's labels with the seen one ([33a88c6](https://github.com/kryptamine/herdr-auto-title/commit/33a88c6348ce975a503ada83db1e5a5e12910d41))

## [0.6.0](https://github.com/kryptamine/herdr-auto-title/compare/v0.5.0...v0.6.0) (2026-09-13)


### ⚠ BREAKING CHANGES

* **app:** Auto Title now names every pane as well as every tab, changing how panes are listed in Herdr's goto panel. The first start renames panes you labelled by hand before, since nothing marks a label as yours until Auto Title has watched it; a pane renamed after that is left alone. Set HERDR_AUTO_TITLE_PANES=false to keep the previous behaviour.

### Features

* **app:** name panes as well as tabs ([7e1f18c](https://github.com/kryptamine/herdr-auto-title/commit/7e1f18c8928442953a20b4375b49ad3b64318d34))
* **app:** name panes by default ([901c0d6](https://github.com/kryptamine/herdr-auto-title/commit/901c0d6d5f4ba3a6fbc18db8ba3e26a08fa182e9))
* HERDR_AUTO_TITLE_PREFER_AGENT names a split tab after its agent pane ([82ed493](https://github.com/kryptamine/herdr-auto-title/commit/82ed493c314a48d135be52ad2029944725cb28b7))


### Bug Fixes

* **resolver:** do not repeat a branch its worktree is named after ([7fcec81](https://github.com/kryptamine/herdr-auto-title/commit/7fcec810280696b8b38b5bd884be2b340c73e02b))


### Refactoring

* name tabs and panes through one path ([a491b66](https://github.com/kryptamine/herdr-auto-title/commit/a491b661812033aa3f4002ed460d05d7b3655245))
* **state:** name the context pane rule and drop its nil case ([7dbcccd](https://github.com/kryptamine/herdr-auto-title/commit/7dbcccd91337325a5701f8489df73513e4b69f40))
* **state:** pick a tab's context pane once, when it is built ([3946461](https://github.com/kryptamine/herdr-auto-title/commit/394646179c21e5c02229c9c0471484c2130bd3fd))

## [0.5.0](https://github.com/kryptamine/herdr-auto-title/compare/v0.4.0...v0.5.0) (2026-09-08)


### Features

* claim windows in the plugin manifest ([4a32a59](https://github.com/kryptamine/herdr-auto-title/commit/4a32a59a4406ef23d8acdf1a4eec04335ccbde39))
* **herdr:** reach the socket through a named pipe on Windows ([4addde4](https://github.com/kryptamine/herdr-auto-title/commit/4addde4c2c9e9c242033991d91016a1445dd307f))
* **resolver:** read what Herdr reports for a Windows pane ([f5bcb5d](https://github.com/kryptamine/herdr-auto-title/commit/f5bcb5d83b074cd3c9bfc56efbbb5c72aaf9b1dd))


### Bug Fixes

* leave when another server takes the socket ([e84aff9](https://github.com/kryptamine/herdr-auto-title/commit/e84aff945e0e196a168383ef47cff1fe4cc03878))


### Refactoring

* **app:** give a pane's reads a module of their own ([2a9516a](https://github.com/kryptamine/herdr-auto-title/commit/2a9516aa2eb7c29c785c0564a60cdf96dbea5660))
* **app:** keep only the interval the loop reads ([73d59da](https://github.com/kryptamine/herdr-auto-title/commit/73d59da533bd1ef30b696326be5d7a86fe06274a))
* **state:** clean a pane's directory where it enters ([2811dda](https://github.com/kryptamine/herdr-auto-title/commit/2811ddaa3d20326dd5c3867b32bfc4e8d6663546))

## [0.4.0](https://github.com/kryptamine/herdr-auto-title/compare/v0.3.3...v0.4.0) (2026-09-05)


### Features

* **app:** let the agent name be turned off ([f72b03f](https://github.com/kryptamine/herdr-auto-title/commit/f72b03f106e28173f6e15c10e2d91cfd034ad994))


### Bug Fixes

* **resolver:** leave a tunnel-only ssh out of the tab's context ([f326333](https://github.com/kryptamine/herdr-auto-title/commit/f3263339cf68a03693dcf321b0fbc430ffe01545))
* **resolver:** stop an agent tab repeating its own directory ([d7eec20](https://github.com/kryptamine/herdr-auto-title/commit/d7eec20ad3241eca03d0c2031c799b2beb40cbf5))


### Refactoring

* **resolver:** build a resolver in one step ([5d29cb3](https://github.com/kryptamine/herdr-auto-title/commit/5d29cb360e666af390f6812480c2a66eedc56739))
* **resolver:** format the agent's name as the part it is ([2d0bc76](https://github.com/kryptamine/herdr-auto-title/commit/2d0bc76e2e526351ac39af44d06abeb1d7ca73ef))
* **resolver:** place a pane's kind in one function ([d84bacb](https://github.com/kryptamine/herdr-auto-title/commit/d84bacbbd18a42829882a99e7b70dc575427e36f))
* **resolver:** trim the tunnel comments ([2906e44](https://github.com/kryptamine/herdr-auto-title/commit/2906e44089775c73dadde9671d24766926c097ad))

## [0.3.3](https://github.com/kryptamine/herdr-auto-title/compare/v0.3.2...v0.3.3) (2026-09-02)


### Bug Fixes

* **herdr:** name a pane after the directory in front of it ([743bb2f](https://github.com/kryptamine/herdr-auto-title/commit/743bb2f9c8b7e70cdeb0cbb998ed343acb77690a))
* **state:** keep the manual lock file to the user who owns it ([5c12576](https://github.com/kryptamine/herdr-auto-title/commit/5c12576dcf47e1baf986b029bbbf74a81ecf6fd9))
* **state:** name a pane after its foreground process's directory ([b5fd498](https://github.com/kryptamine/herdr-auto-title/commit/b5fd49879615ee5599650a1ee9067074d80fb289))


### Refactoring

* **state:** fold the process read back into Read ([8e5ca75](https://github.com/kryptamine/herdr-auto-title/commit/8e5ca75deaaa7352a3cf97b7ec00033c53a013b2))

## [0.3.2](https://github.com/kryptamine/herdr-auto-title/compare/v0.3.1...v0.3.2) (2026-08-28)


### Bug Fixes

* **resolver:** decline an echoed agent name whatever reports it ([f7629b3](https://github.com/kryptamine/herdr-auto-title/commit/f7629b31480ef745e9ff98f0e52ee0e6bdb94aa3))


### Performance

* **app:** read a checkout once per directory per poll ([ce55d9b](https://github.com/kryptamine/herdr-auto-title/commit/ce55d9b8d69683c3b4aba704ab18a3ddb5990813))
* **resolver:** fit a numbered title instead of sanitizing it again ([1fd0d8e](https://github.com/kryptamine/herdr-auto-title/commit/1fd0d8e3e26c40872b7fefbee6e23f9d9a6b185d))
* **resolver:** guard the regexp passes in Sanitize ([9652edc](https://github.com/kryptamine/herdr-auto-title/commit/9652edc667d65270802cea83bde8db30af60f68a))


### Refactoring

* **app:** read both counts through one bound ([f3d73d0](https://github.com/kryptamine/herdr-auto-title/commit/f3d73d0ba13c98f097aa478aea2b35805b375aa1))
* **git:** drop the result nobody outside the tests read ([565d6c9](https://github.com/kryptamine/herdr-auto-title/commit/565d6c9a543d39cc1348c8abdf44aa05f3c356a0))
* **herdr:** drop the agent statuses nothing reads ([c931b58](https://github.com/kryptamine/herdr-auto-title/commit/c931b58914ae0a68c1725d2914da62e34e163966))
* **herdr:** move the test client out of the shipped package ([84da050](https://github.com/kryptamine/herdr-auto-title/commit/84da05074082401ffac68d5d348fb43fdb7b2f2e))
* **resolver:** decline a tab with no panes once, not in every source ([e70c24c](https://github.com/kryptamine/herdr-auto-title/commit/e70c24c0523936df43f0cb66c513be00c7a03c54))
* **resolver:** fold the shared activity shape into one helper ([1bc06b2](https://github.com/kryptamine/herdr-auto-title/commit/1bc06b27f2383514cddc9f94944347db9d8f62ab))

## [0.3.1](https://github.com/kryptamine/herdr-auto-title/compare/v0.3.0...v0.3.1) (2026-08-26)


### Bug Fixes

* **state:** hand a tab back when its name is cleared ([e1aec6f](https://github.com/kryptamine/herdr-auto-title/commit/e1aec6fbf34dbd17da59162dc60df66a034528cf))


### Performance

* **app:** read only the pane that names a tab ([3b9319e](https://github.com/kryptamine/herdr-auto-title/commit/3b9319ed1386a7dec334a1c6dd8741c3c79adfa9))


### Refactoring

* **app:** split the poll loop from its reads ([bd339be](https://github.com/kryptamine/herdr-auto-title/commit/bd339be928b2d9ae953c001e692ae48553b01b75))

## [0.3.0](https://github.com/kryptamine/herdr-auto-title/compare/v0.2.0...v0.3.0) (2026-08-26)


### Features

* **app:** read settings from a configuration file ([#19](https://github.com/kryptamine/herdr-auto-title/issues/19)) ([53e2d17](https://github.com/kryptamine/herdr-auto-title/commit/53e2d17ddcdf15887322bc2a53624f3e28768411))
* cap a generated title at 50 columns ([#17](https://github.com/kryptamine/herdr-auto-title/issues/17)) ([1bf9ede](https://github.com/kryptamine/herdr-auto-title/commit/1bf9ede014c5884af280cc5978dc8663bce7d3e2))

## [0.2.0](https://github.com/kryptamine/herdr-auto-title/compare/v0.1.1...v0.2.0) (2026-08-26)


### Features

* **app:** make the branch width configurable ([76914d1](https://github.com/kryptamine/herdr-auto-title/commit/76914d1374e120a99e2e92420a74c8951d56bedb))
* **git:** read what a repository has checked out ([4d8e0ce](https://github.com/kryptamine/herdr-auto-title/commit/4d8e0ce7069a1c333b7d17d15f2ae7fd99f232d4))
* name a tab after the branch it is on ([96a2c83](https://github.com/kryptamine/herdr-auto-title/commit/96a2c836daa219f28669bd5f902a2965abcb2c63))
* name an agent tab from the session its agent holds ([#16](https://github.com/kryptamine/herdr-auto-title/issues/16)) ([4246532](https://github.com/kryptamine/herdr-auto-title/commit/42465329bf44fef2af5f1f2bd06c9dec6e74a4ba))
* **resolver:** put each tab's position in front of its title ([81112ce](https://github.com/kryptamine/herdr-auto-title/commit/81112ce1efc6583e348bc0da8791b49e8a324b07))


### Bug Fixes

* **app:** stop reading .git when branches are switched off ([7d0c80e](https://github.com/kryptamine/herdr-auto-title/commit/7d0c80eed0286bc30a3746743bfa4e4e21e409b1))
* **resolver:** let a branch that fits keep its whole name ([cc712b8](https://github.com/kryptamine/herdr-auto-title/commit/cc712b8f5616122777cc7050e5ee73786394f7b9))
* **resolver:** match the trunk as git stores it ([d5a4ba2](https://github.com/kryptamine/herdr-auto-title/commit/d5a4ba2d484c1da14318b2baeed83c034e5ff05e))


### Refactoring

* choose a pane's directory in one place ([a78e47c](https://github.com/kryptamine/herdr-auto-title/commit/a78e47ce1ce884e5ff795894f1d6e6669008dc7a))
* cut the comments that outgrew the three-line cap ([97c1746](https://github.com/kryptamine/herdr-auto-title/commit/97c1746794ace658f11a4c528b7f470a8fa2b33b))
* **resolver:** let the branch source own how it labels a checkout ([74e7af3](https://github.com/kryptamine/herdr-auto-title/commit/74e7af3492a8f2a6c7fd25582c733d2438b0c3c2))
* **state:** keep a tab's position as the number it is ([b0f23ae](https://github.com/kryptamine/herdr-auto-title/commit/b0f23ae7c3cbb95b1eca6d4705f774f56c159061))

## [0.1.1](https://github.com/kryptamine/herdr-auto-title/compare/v0.1.0...v0.1.1) (2026-08-25)


### Bug Fixes

* **resolver:** cut a kind by the length that actually matched ([99361ab](https://github.com/kryptamine/herdr-auto-title/commit/99361ab712149c6e7a308591d90092e8746eaae7))
* **resolver:** strip the invisible characters that forge a label ([9e96e14](https://github.com/kryptamine/herdr-auto-title/commit/9e96e14d85ba462b3a8e6262e19636d5e0b323a1))


### Performance

* **app:** reuse a process read instead of making one per pane per poll ([d2595a7](https://github.com/kryptamine/herdr-auto-title/commit/d2595a786ed6df10029ecf3b8243ba2d1ae87032))


### Refactoring

* **herdr:** drop the snapshot fields nothing reads ([a3de7d5](https://github.com/kryptamine/herdr-auto-title/commit/a3de7d51918b7c73be61797c3ed1ac5c608cfcfb))
* **resolver:** make every source decline a nil pane alike ([2f2a036](https://github.com/kryptamine/herdr-auto-title/commit/2f2a03686be02f91579f73bf4158b462446011e2))
* sort through slices rather than sort ([edda7fa](https://github.com/kryptamine/herdr-auto-title/commit/edda7fa675efacc05f1448a81b1318aa929f5691))
* **state:** let encoding/json sort the manual-name file ([75cbf5c](https://github.com/kryptamine/herdr-auto-title/commit/75cbf5c62e51ceb2a92e50593486743fd5b4b6ce))
