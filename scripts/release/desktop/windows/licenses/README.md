# Windows 安装包第三方许可

`build.ps1` 会把本目录内容、仓库根 `LICENSE`、`go/services/mihon-host/licenses/` 与 `go/services/cloudstream-host/` 的许可、第三方声明和来源说明一起组装到暂存目录的 `licenses/`。

暂存后的结构：

```text
ComicAtlas/
  licenses/
    LICENSE            # 仓库根 MIT 许可证
    README.md          # 本说明
    mihon-host/        # go/services/mihon-host/licenses/ 的内容
    cloudstream-host/  # CloudStream 宿主许可、第三方声明与上游来源说明
    tools/             # Task 12 补齐：FFmpeg、libwebp、libjpeg-turbo 等许可证
    jre/               # Task 12 补齐：Temurin JRE 许可证
```

规则：

- 不手工编写、改写或猜测第三方许可文本，只复制对应发行版或源码中提供的原始文件。
- 工具许可文本与 `go/Dockerfile` 使用的 FFmpeg/libwebp/libjpeg-turbo 版本保持一致。
- JRE 许可文本取自实际打包的 Temurin 21 JRE 发行包。
- Mihon 宿主许可由 `go/services/mihon-host/licenses/` 提供，构建时自动复制。
- CloudStream 宿主是独立的 GPL-3.0 隔离组件；许可与声明来自 `go/services/cloudstream-host/`，对应源码随发布仓库同一标签提供。
- Task 12 只向 `tools/` 和 `jre/` 放入原始许可文件，不修改本目录的组装逻辑。
