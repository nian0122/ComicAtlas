package eu.kanade.tachiyomi.network

import java.io.File
import java.net.CookieStore
import java.net.HttpCookie
import java.net.URI
import java.net.URISyntaxException
import java.net.URLDecoder
import java.net.URLEncoder
import java.nio.charset.StandardCharsets
import java.nio.file.AtomicMoveNotSupportedException
import java.nio.file.FileSystems
import java.nio.file.Files
import java.nio.file.StandardCopyOption
import java.nio.file.attribute.PosixFilePermissions

/**
 * Cookie 文本持久化：重启宿主后仍能复用 cf_clearance 与登录态。
 * 字段用 URL 编码，文件只保存 HTTP Cookie 可重建的信息，不写日志。
 * 支持 POSIX 权限的平台把文件限制为仅所有者可读写；Windows 等平台依赖数据目录 ACL。
 */
internal class CookiePersistence(private val file: File) {

    @Synchronized
    fun load(store: CookieStore) {
        if (!file.isFile) return
        val lines = runCatching { file.readLines(StandardCharsets.UTF_8) }.getOrNull() ?: return
        lines.forEach { line ->
            try {
                restore(line, store)
            } catch (_: IllegalArgumentException) {
                // 非法转义、Cookie 名或字段：跳过该行，损坏文件不应阻止宿主启动。
            } catch (_: URISyntaxException) {
                // 非法 URI 字段：同样跳过，后续合法行仍会被恢复。
            }
        }
    }

    @Synchronized
    fun save(store: CookieStore) {
        // 磁盘异常不能穿透到来源请求；只记录固定类别，不输出 Cookie 值、主机或路径。
        runCatching {
            val lines = store.cookies.mapNotNull(::encode)
            writeOwnerOnlyAtomically(
                file,
                lines.joinToString("\n", postfix = if (lines.isEmpty()) "" else "\n"),
            )
        }.onFailure {
            System.err.println("cookie-persistence: 写入失败")
        }
    }

    private fun restore(line: String, store: CookieStore) {
        val fields = line.split('\t')
        if (fields.size != 8) return
        val cookie = decode(fields) ?: return
        // 存储 URI 必须取解码后的域名与路径：编码后的 `%2F` 会被 URI 当作相对路径。
        store.add(uriOf(cookie.domain.orEmpty(), cookie.path ?: "/", cookie.secure), cookie)
    }

    private fun encode(cookie: HttpCookie): String? {
        val domain = cookie.domain?.takeIf { it.isNotBlank() } ?: return null
        val expiresAt = if (cookie.maxAge > 0) System.currentTimeMillis() + cookie.maxAge * 1000 else -1L
        return listOf(
            domain,
            (!domain.startsWith(".")).toString(),
            cookie.path ?: "/",
            cookie.secure.toString(),
            cookie.isHttpOnly.toString(),
            expiresAt.toString(),
            cookie.name,
            cookie.value.orEmpty(),
        ).joinToString("\t") { URLEncoder.encode(it, StandardCharsets.UTF_8) }
    }

    private fun decode(fields: List<String>): HttpCookie? {
        val values = fields.map { URLDecoder.decode(it, StandardCharsets.UTF_8) }
        val name = values[6].takeIf { it.isNotBlank() } ?: return null
        val cookieDomain = values[0].takeIf { it.isNotBlank() } ?: return null
        val expiresAt = values[5].toLongOrNull() ?: -1L
        return HttpCookie(name, values[7]).apply {
            this.domain = cookieDomain
            path = values[2].takeIf { it.startsWith("/") } ?: "/"
            // Secure 解析失败不能降级为 false，否则 HTTPS-only Cookie 会出现在明文请求里；整行跳过。
            secure = values[3].toBooleanStrictOrNull() ?: return null
            isHttpOnly = values[4].toBooleanStrictOrNull() ?: false
            maxAge = if (expiresAt > 0) ((expiresAt - System.currentTimeMillis()) / 1000).coerceAtLeast(0) else -1
        }
    }

    private fun uriOf(domain: String, path: String, secure: Boolean): URI =
        URI(if (secure) "https" else "http", null, domain.removePrefix("."), -1, path.ifBlank { "/" }, null, null)
}

/**
 * 求解后的 host → User-Agent 持久化。
 *
 * 只恢复 Cookie 而 UA 仍是移动端基线时，cf_clearance 会因 UA 与求解时不一致而失效；
 * 因此 UA 与 Cookie 同目录保存。每行 `host\tuserAgent`，字段 URL 编码，损坏行跳过。
 */
internal class ChallengeUaPersistence(private val file: File) {

    @Synchronized
    fun load(): Map<String, String> {
        if (!file.isFile) return emptyMap()
        val lines = runCatching { file.readLines(StandardCharsets.UTF_8) }.getOrNull() ?: return emptyMap()
        val userAgents = LinkedHashMap<String, String>()
        lines.forEach { line ->
            try {
                val fields = line.split('\t')
                if (fields.size != 2) return@forEach
                val host = URLDecoder.decode(fields[0], StandardCharsets.UTF_8).takeIf { it.isNotBlank() }
                    ?: return@forEach
                val userAgent = URLDecoder.decode(fields[1], StandardCharsets.UTF_8).takeIf { it.isNotBlank() }
                    ?: return@forEach
                userAgents[host] = userAgent
            } catch (_: IllegalArgumentException) {
                // 非法转义：跳过该行，损坏文件不应阻止宿主启动。
            }
        }
        return userAgents
    }

    @Synchronized
    fun save(userAgents: Map<String, String>) {
        // 与 Cookie 落盘一致：失败只记录固定类别，不影响来源请求。
        runCatching {
            val lines = userAgents.mapNotNull { (host, userAgent) ->
                val name = host.takeIf { it.isNotBlank() } ?: return@mapNotNull null
                val value = userAgent.takeIf { it.isNotBlank() } ?: return@mapNotNull null
                listOf(name, value).joinToString("\t") { URLEncoder.encode(it, StandardCharsets.UTF_8) }
            }
            writeOwnerOnlyAtomically(
                file,
                lines.joinToString("\n", postfix = if (lines.isEmpty()) "" else "\n"),
            )
        }.onFailure {
            System.err.println("challenge-ua-persistence: 写入失败")
        }
    }
}

/** 用临时文件原子替换目标文件；不支持原子移动的文件系统退回普通替换。 */
private fun writeOwnerOnlyAtomically(file: File, text: String) {
    file.parentFile?.mkdirs()
    val temporary = File(file.parentFile, file.name + ".tmp")
    createOwnerOnlyFile(temporary)
    temporary.writeText(text)
    val target = file.toPath()
    try {
        Files.move(
            temporary.toPath(),
            target,
            StandardCopyOption.REPLACE_EXISTING,
            StandardCopyOption.ATOMIC_MOVE,
        )
    } catch (_: AtomicMoveNotSupportedException) {
        Files.move(temporary.toPath(), target, StandardCopyOption.REPLACE_EXISTING)
    }
    // 已存在的目标文件也统一收紧权限，避免沿用旧文件的宽权限。
    setOwnerOnlyPermissions(file)
}

private fun createOwnerOnlyFile(file: File) {
    val path = file.toPath()
    Files.deleteIfExists(path)
    if (supportsPosixPermissions()) {
        Files.createFile(path, PosixFilePermissions.asFileAttribute(OWNER_ONLY))
    } else {
        // Windows 等无 POSIX 权限视图的平台不设置权限位，依赖数据目录 ACL 限制访问。
        Files.createFile(path)
    }
}

private fun setOwnerOnlyPermissions(file: File) {
    if (!supportsPosixPermissions()) return
    Files.setPosixFilePermissions(file.toPath(), OWNER_ONLY)
}

private fun supportsPosixPermissions(): Boolean =
    FileSystems.getDefault().supportedFileAttributeViews().contains("posix")

private val OWNER_ONLY = PosixFilePermissions.fromString("rw-------")
