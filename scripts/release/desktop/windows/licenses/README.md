# Windows 安装包第三方许可

`build.ps1` 会把本目录内容、仓库根 `LICENSE` 与 `go/services/mihon-host/licenses/` 一起组装到暂存目录的 `licenses/`。

暂存后的结构：

```text
ComicAtlas/
  licenses/
    LICENSE            # 仓库根 MIT 许可证
    README.md          # 本说明
    mihon-host/        # go/services/mihon-host/licenses/ 的内容
    tools/             # Task 12 补齐：FFmpeg、libwebp、libjpeg-turbo 等许可证
    jre/               # Task 12 补齐：Temurin JRE 许可证
```

规则：

- 不手工编写、改写或猜测第三方许可文本，只复制对应发行版或源码中提供的原始文件。
- 工具许可文本与 `go/Dockerfile` 使用的 FFmpeg/libwebp/libjpeg-turbo 版本保持一致。
- JRE 许可文本取自实际打包的 Temurin 17 JRE 发行包。
- Mihon 宿主许可由 `go/services/mihon-host/licenses/` 提供，构建时自动复制。
- Task 12 只向 `tools/` 和 `jre/` 放入原始许可文件，不修改本目录的组装逻辑。
