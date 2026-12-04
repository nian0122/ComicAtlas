package comicatlas.host.server

import java.net.Inet6Address
import java.net.InetAddress

private val ipv4Literal = Regex("""\d{1,3}(\.\d{1,3}){3}""")

/**
 * 图片代理的地址边界：字面 IP 由 Go 阅读入口校验，这里解析域名并拒绝本机与内网结果，
 * 避免公开接口被用来访问宿主所在网络。解析失败按不可用处理。
 * 配置 JVM 代理时目标域名由代理解析，本机 DNS 可能被污染成环回地址，不能据此判定不可用。
 */
internal fun publicImageHost(host: String): Boolean {
    val normalized = host.lowercase()
    if (normalized == "localhost" || normalized.endsWith(".localhost")) return false
    if (normalized.contains(':') || ipv4Literal.matches(normalized)) return true
    if (sourceProxyConfigured()) return true
    val addresses = try {
        InetAddress.getAllByName(normalized)
    } catch (_: Exception) {
        return false
    }
    return addresses.isNotEmpty() && addresses.all(::publicAddress)
}

/** 全局代理由 Go 启动参数注入，只服务来源请求；与求解器读取的 JVM 属性一致。 */
private fun sourceProxyConfigured(): Boolean =
    !System.getProperty("http.proxyHost").isNullOrBlank() || !System.getProperty("https.proxyHost").isNullOrBlank()

private fun publicAddress(address: InetAddress): Boolean {
    if (address.isAnyLocalAddress || address.isLoopbackAddress || address.isLinkLocalAddress ||
        address.isSiteLocalAddress || address.isMulticastAddress
    ) {
        return false
    }
    // isSiteLocalAddress 不覆盖 IPv6 ULA（fc00::/7）。
    val bytes = address.address
    return !(address is Inet6Address && bytes.size == 16 && (bytes[0].toInt() and 0xfe) == 0xfc)
}
