# 独立 AI 服务

可选 Python 服务，仅接收 Go 准备的少量图片，调用配置的视觉模型，返回待人工确认的候选。Go 主镜像不安装 Python，AI 不挂载漫画、SQLite 或共享模型目录。默认关闭，不要求主后端启动时连接模型。

## 工程与检查

`src/comicatlas_ai/domain` 保存不可变模型和纯规则，`application` 编排并声明端口，`infrastructure` 实现流式接收、图片解码与模型 HTTP，`transport` 提供 ASGI 入口。配置由唯一进程入口读取，业务规则和外部调用不放在入口。

从 Go 仓库根执行 `go run ./cmd/dev ai-check`，构建独立测试镜像并执行标准库 unittest。检查只使用合成图片、本地模型协议替身和随机回环端口，不需要模型或密钥；不启动正式服务。CI 使用同一命令。

构建两个运行镜像后，`go run ./cmd/dev ai-smoke` 验证 [Go → Python → 模型替身的完整容器链路](../../docs/ai-smoke.md)。模型替身的模式控制只存在于测试镜像 `tests/fixture_server.py`，运行镜像不包含 tests；CI 先运行 ai-check 准备测试镜像，再构建运行镜像和执行整体场景。

依赖直接版本写入 `pyproject.toml`，传递依赖和所有支持平台的分发哈希写入 `requirements.lock`。Docker 使用固定 Python 3.14 基础镜像摘要、`pip --require-hashes` 安装，不在启动时下载依赖。修改依赖时使用 `uv pip compile services/ai/pyproject.toml --universal --generate-hashes --index-url https://pypi.org/simple --output-file services/ai/requirements.lock`，再验证测试镜像；本机 Python 最低 3.12。

## 配置与按需启动

| 环境变量 | 含义 | 默认 |
| --- | --- | --- |
| COMICATLAS_AI_PROVIDER_URL | 模型 API 基础地址，服务追加 `/chat/completions` | 空 |
| COMICATLAS_AI_MODEL | 提供图片输入和 JSON 输出的模型名称 | 空 |
| COMICATLAS_AI_PROVIDER_KEY | 可选 Bearer 凭据；仅在此服务使用 | 空 |
| COMICATLAS_AI_TIMEOUT_SECONDS | 接收、图片校验与模型请求总超时，最大 1800 秒 | 300 |

模型接口需要支持 Chat Completions 的 `image_url` 数据 URL 和 `response_format: {"type":"json_object"}`。不推断模型名称、不静默改用文本模型、不修复无效 JSON、不自动重试或跟随重定向。缺少地址或模型时就绪检查失败，分析返回 503；健康检查不访问模型，配置齐全也不代表模型实际可用。

配置准备后可手动运行 `docker compose --profile ai up --build -d ai`。这是部署说明，本轮检查不会执行这条命令。Go 侧 `COMICATLAS_AI_ENDPOINT=http://ai:8080` 单独配置，模型凭据不传给 Go。超时应给 Go 留出上传与收尾余量。停止独立服务使用 `docker compose --profile ai stop ai`；主后端继续运行。

Compose 默认不映射 AI 端口；服务使用 UID/GID 10001、只读根、64 MiB 临时目录、512 MiB 内存和单 CPU 配额，不持久化输入。临时目录使用 tmpfs 会计入容器内存；这组配额不是整体资源验收结论。仅 Go 所在受信容器网络应可访问 AI，不应直接发布公网。

## 协议与故障处理

`POST /v1/analyses` 使用 [Go 协议](../../docs/ai-protocol.md)：先发送 UTF-8 manifest，随后按顺序发送图片。接收端重复校验 JSON 重复键、字段集合、样本数量、尺寸、摘要和真实图片格式。最多 24 张、每张 512 KiB、总图片 12 MiB、单边 1600 像素，完整接收预算约 12.4 MiB。上传文件名不用于路径；图片与模型请求体写入每次请求独占的临时文件，逐张解码及编码。

名称去重遵循 Go Unicode 17.0 的逐码点简单小写映射。Python 不使用完整字符串小写的上下文/多字符展开，补齐 Python 3.12 表中缺少的新增映射；测试核对全部 1488 个变化码点的 Go 表指纹。升级 Go Unicode 版本时须同步复核该协议规则。

每个进程仅受理一个分析；其他请求立即 429，不在 Python 内部排队。总超时 504，上游故障 503，候选不符合协议 422，输入错误 400/413。公开错误不包含模型原始响应、地址、凭据或文件路径。模型返回内容必须符合分类、标签和证据页码约束，再由 Go 独立校验及保存。

请求取消或客户端断开时关闭模型连接，等待已开始的图片/文件线程结束，关闭临时文件后释放分析许可。关闭连接可终止本服务等待和传输，不能保证远端供应商已经执行的推理或计费被撤销。测试使用真实 Uvicorn/HTTPX/TCP 验证连接断开与后续可用，不把 ASGI 内存传输当作网络取消证据。

`GET /health/live` 为进程存活，`GET /health/ready` 为配置就绪。服务不修改漫画资料、数据库或文件；人工确认通过 Go 资料编辑接口另行完成。

## 协议依据

2026-10-27 验证：Windows Python 3.12 和 Linux Python 3.14 容器各通过 14 项测试。独立运行镜像在无网络、无挂载、无宿主端口的新建临时容器中确认 UID 10001、只读根、存活 200、未配置时就绪/分析 503，且无临时文件遗留；随后清理容器。Go → Python → 模型替身整体功能链路通过，九次调用、两次实际断开，涵盖重试、取消、超时与候选持久化；未调用真实模型，资源验收继续实施。

- [Chat Completions 官方参数](https://developers.openai.com/api/reference/resources/chat/subresources/completions/methods/create)：图片数据 URL、消息与 JSON 输出。
- [Structured Outputs](https://developers.openai.com/api/docs/guides/structured-outputs?api-mode=chat)：JSON 模式只保证 JSON 形态，应用仍须校验候选规则。
- [python-multipart](https://multipart.fastapiexpert.com/)：公开增量解析回调。
- [HTTPX 异步接口](https://www.python-httpx.org/async/) 与 [Uvicorn 服务行为](https://uvicorn.dev/server-behavior/)：流式连接关闭和客户端断开。
