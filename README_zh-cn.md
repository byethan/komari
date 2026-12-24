# Komari

[English](README.md) · [前端](https://github.com/byethan/komari-web) · [探针](https://github.com/byethan/komari-agent)

本仓库独立维护 Komari 监控面板，沿用原作者的 MIT 许可和第三方声明。版本号以本仓库发布记录为准。

## 部署

在[发布页](https://github.com/byethan/komari/releases/latest)下载 Linux amd64 或 arm64 对应的文件，对照 `SHA256SUMS` 核验。使用独立工作目录，给二进制添加执行权限，用 `server` 参数启动。妥善保管初始凭据，为管理入口配置 TLS 和访问控制。

容器部署使用 `image.txt` 中带摘要的镜像引用。`/app/data` 须持久化，并让用户和组 `65532:65532` 可写。只读根文件系统还需为 `/app/cache` 和 `/tmp` 提供可写挂载。升级前备份完整数据目录、配置和旧镜像。若数据库已迁移，回退时同时恢复这三项。

## 从源码构建

准备 Git、Node.js 22.18 以上的 22.x 版本、npm、go.mod 指定的 Go 和 C 编译器。

```sh
bash scripts/prepare-web.sh
go test -tags "nomsgpack sqlite_omit_load_extension" ./...
go build -trimpath -tags "nomsgpack sqlite_omit_load_extension" -o komari .
```

`frontend.lock` 固定前端提交。脚本也接受本地前端仓库路径，路径相对服务端仓库根目录。构建只使用指定提交中的文件。发布需从 main 手动触发，发布记录包含前端提交和镜像摘要。

## 通知与自部署

从旧库升级且已有周报和 CPU 告警规则时，可用 `KOMARI_LEGACY_NOTIFY=1` 延续原规则。新版后台没有旧规则的编辑入口。改用对应插件前先关闭此选项，避免重复发送。新部署默认不设置市场源，已有数据库请另行核对保存的来源。新探针安装命令默认关闭远程控制。

请把凭据、备份、日志和部署配置保存在仓库之外。许可及声明见 [LICENSE](LICENSE) 和 [NOTICE](NOTICE)。
