# sing-box 内核维护说明

本分支（`feat/core-1.14`）使用 sing-box `v1.14.12`（基线提交 `68c269c0`），
在其之上维护 4 个本地补丁。补丁提交记录保留在内核仓库的 `neko/core-1.14` 分支，
`buildScript/lib/core/get_source_env.sh` 中的 `COMMIT_SING_BOX` 指向该分支最新提交。

## 本地补丁

| 提交 | 说明 |
| --- | --- |
| `nekoutils: add geo rule-set and selector callback hooks` | 为 `libcore` 提供 geo 规则集内存加载与 selector 回调钩子（`nekoutils/callback.go`、`nekoutils/srs.go`、`protocol/group/selector.go`、`route/rule/rule_set_local.go`）。 |
| `dialer: add DoNotSelectInterface switch` | 为 `dialer` 增加 `DoNotSelectInterface` 开关，配合 `libcore` 的接口监控逻辑。 |
| `outbound/vless: disable flow when mux is enabled` | VLESS 开启 mux 时忽略 `flow`，避免 mux 与 xtls vision 冲突。 |
| `box: do not force cache file when PlatformLogWriter is set` | Android 平台设置日志输出时不强制启用 cache file。 |

## 升级步骤

1. 在 sing-box 仓库拉取上游 tag 并创建新的维护分支：

   ```bash
   git fetch upstream --tags
   git checkout -b neko/core-<major.minor> <upstream-tag>
   git cherry-pick a08f56986 3d0cf8aed 72966baf0 d8e3be739
   ```

   若某个补丁与上游冲突，按上表目的重新适配，保持补丁数量少且职责单一。

2. 更新 `buildScript/lib/core/get_source_env.sh` 中的 `COMMIT_SING_BOX` 为新分支 HEAD。

3. 对照官方 `docs/migration.md` / `docs/migration.zh.md` 检查配置格式变更，
   调整 `app/src/main/java/io/nekohasekai/sagernet/fmt/`、`moe/matsuri/nb4a/SingBoxOptions*.java(kt)`
   与 `libcore/`。

4. 重新编译 libcore 与 APK：

   ```bash
   ./run lib core
   ./gradlew :app:assembleOssDebug
   ```

5. 升级 Go 版本依赖：`libcore/go.mod` 的 `go` 指令与 `.github/workflows/*.yml` 的
   `go-version` 需与 sing-box 的 `go.mod` 保持一致。

## 1.14 配置迁移要点

- 旧 DNS 服务器格式（`address` / `address_resolver` / `strategy`）已移除；
  使用 `{type, tag, server, ...}` 与 `domain_resolver`，fakeip 为独立服务器类型，
   阻断 DNS 使用 `{"action":"predefined","rcode":"NOERROR"}`。
- 入站 `sniff` / `domain_strategy` 等字段已移除，改为路由规则动作
  `{"action":"sniff"}` 与 `{"action":"resolve","strategy":...}`，且 sniff 排在 resolve 之前。
- WireGuard 仅支持 endpoint（顶层 `endpoints`），`route.final`、selector、`detour`
  均可引用 endpoint tag。
- DNS 服务器 `detour` 不可指向空的 direct 出站（`detour to an empty direct outbound makes no sense`），
  留空即使用内置 direct 拨号器。
