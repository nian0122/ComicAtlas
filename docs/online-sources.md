# 在线书源

ComicAtlas 3.x 支持在线书源与动漫来源：在阅读端浏览、搜索和阅读来源作品，在管理端添加扩展仓库、安装扩展、管理来源、导入登录 Cookie、收藏追更，并把在线章节下载到本地库；动漫来源通过独立的 CloudStream 宿主提供在线发现、播放与追番。

## 内置与扩展来源

- 内置 E-Hentai 公开图库来源。
- Mihon 扩展宿主：扩展仓库由用户自行添加，默认不预置。管理端「来源」→「扩展仓库」支持 `repo.json` 或 `index.min.json`，只接受 HTTPS，添加时需确认仓库签名指纹；目录会合并多个仓库。
- 安装扩展时按所属仓库下载并校验签名；扩展是第三方代码，只从可信仓库安装。
- 移除扩展仓库不会卸载已安装扩展；已安装扩展仍可继续使用。
- 扩展目录与书源支持内容分级（安全/混合/成人）；未声明或未知分级不计入筛选。
- 在线来源依赖网络和来源站点可用性。来源改版、限流、地区限制或登录失效时可能失败，可等待扩展更新或更换来源。

## 动漫来源（CloudStream）

- 动漫宿主是独立的 GPL-3.0 隔离组件，只使用数据目录下的 `cloudstream/`；Docker 镜像与桌面安装包随附 `cloudstream-host.jar` 和 Java 21 运行时。源码运行时需要配置 `COMICATLAS_CLOUDSTREAM_HOST_JAR`、`COMICATLAS_CLOUDSTREAM_JAVA` 与 `COMICATLAS_CLOUDSTREAM_DATA_DIR`，未配置时动漫面板保持未配置，不影响漫画与本地库。
- 管理端「动漫管理」（`/manage/anime`）用于管理 CloudStream 插件仓库、安装/启用插件（`.cs3`）和来源设置。插件属于第三方代码，只从可信仓库安装；安装前会校验包内容，安装任务在后台执行，可在任务中心查看结果。
- 阅读端「动漫馆」（`/online?medium=anime`）提供分区首页、搜索、作品详情、线路选择与站内播放；支持收藏追番、追更定时器、观看进度与统一观看历史。播放与图片请求由 Go 代理并做来源访问限制，代理配置复用 `COMICATLAS_SOURCE_PROXY`。
- 动漫宿主、CloudStream 上游源码与许可证随发布仓库同一标签提供；分发安装包或镜像时需保留 `licenses/cloudstream-host/` 下的许可、声明与来源说明。

## 入口

- 阅读端在线书源：`/online`，阅读端底部入口也可进入。
- 阅读端动漫来源：`/online?medium=anime`，阅读端「动漫馆」入口。
- 阅读端在线收藏与更新：`/favorites`。
- 管理端来源管理：`/manage/sources`，用于扩展仓库添加/移除、扩展安装、来源启停、分组、筛选、偏好和登录 Cookie。
- 管理端动漫管理：`/manage/anime`，用于 CloudStream 插件仓库、插件安装与启停、动漫来源设置。
- 管理端在线工作台：`/manage/online`，用于作品详情、章节预览、收藏、下载与追更。

## Cloudflare 挑战求解器（可选）

部分来源使用 Cloudflare 托管挑战。ComicAtlas 不内置浏览器求解器，需要在本机常驻 FlareSolverr 或 Byparr，并配置求解器地址。

### Docker Compose

在 `.env` 中设置：

```dotenv
COMICATLAS_MIHON_CHALLENGE_SOLVER=http://host.docker.internal:8191
COMICATLAS_MIHON_CHALLENGE_TIMEOUT=60s
COMICATLAS_MIHON_CHALLENGE_FALLBACK=true
```

- Compose 已为后端增加 `host.docker.internal:host-gateway` 映射；Linux 上也可改填 Docker 主机可达的局域网地址。
- `COMICATLAS_MIHON_CHALLENGE_SOLVER` 留空表示禁用；只接受不含凭据、路径或查询的 HTTP(S) 地址。
- 超时取 `5s`..`180s`，默认 `60s`。
- `COMICATLAS_MIHON_CHALLENGE_FALLBACK=true` 表示求解器已取到正文时直接作为响应返回；默认开启。

### 桌面版

编辑 `<安装目录>/config.json`：

```json
{
  "challengeSolver": "http://127.0.0.1:8191",
  "challengeTimeout": "60s",
  "challengeFallback": true
}
```

保存后通过托盘菜单「重启」生效。求解器进程不随安装包分发，需要手动常驻；托盘只读取 `config.json`，不继承 `COMICATLAS_*` 环境变量。

### FlareSolverr 提示

FlareSolverr 需要英文 `Accept-Language`，否则中文挑战页可能误报 `not detected`：

```powershell
$env:LANG = 'en-US'
Start-Process -FilePath '<解压目录>\flaresolverr.exe' -WorkingDirectory '<解压目录>' -WindowStyle Hidden
```

## 登录 Cookie

必须登录才能取图的来源，在管理端「来源」页打开该来源的「登录 Cookie」：

1. 在自己的浏览器打开来源站点并完成登录（含人机校验）。
2. 在开发者工具的网络请求头中找到 `Cookie`，复制它的值（不含 `Cookie:` 前缀）。
3. 粘贴保存。值只写入本机扩展宿主的 Cookie 存储，不回显、不写日志；过期后重新导入。

## 在线收藏、追更与下载

- 在线收藏与章节已读状态保存在本地 SQLite。
- 追更会检测收藏来源的作品更新，可配合管理端「定时器」调整检测间隔。
- 在线下载把章节页图写入本地媒体库，支持进度、失败继续和作品内队列；完成后可在本地库阅读。
- 在线阅读进度按来源作品保存，续读会回到上次位置。

## 限制与使用边界

- 来源内容由第三方站点提供，ComicAtlas 不托管内容；请遵守来源站点条款和当地法律。
- Mihon 扩展与 CloudStream 插件分别在独立宿主进程中运行，属于第三方代码；不要安装来源不明的扩展或插件。
- 反爬、限流、地区限制、登录失效会导致失败；可在管理端任务/诊断或后端日志查看具体错误。
- 管理端没有登录认证；不要将管理端暴露到公网。桌面版默认只监听回环地址，改为局域网绑定时应配合防火墙限制来源。
