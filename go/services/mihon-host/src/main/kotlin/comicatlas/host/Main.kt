package comicatlas.host

import comicatlas.host.compat.AndroidRuntime
import comicatlas.host.loader.ApkMetadata
import comicatlas.host.loader.DexConverter
import comicatlas.host.loader.ExtensionLoader
import comicatlas.host.loader.SignatureVerifier
import comicatlas.host.server.HostServer
import comicatlas.host.server.Protocol
import comicatlas.host.server.Registry
import eu.kanade.tachiyomi.network.HostCookies
import java.io.File

fun main(args: Array<String>) {
    val dataDirectory = File(System.getenv("COMICATLAS_MIHON_DATA_DIR") ?: "build/mihon-cache")
    AndroidRuntime.install(dataDirectory)
    HostCookies.attach(File(dataDirectory, "cookies.tsv"))
    if (args.firstOrNull() == "--verify") {
        val path = args.getOrNull(1) ?: error("用法: --verify <apk>")
        verify(File(path), dataDirectory)
        return
    }
    val token = System.getenv("COMICATLAS_MIHON_TOKEN") ?: error("缺少宿主令牌")
    val hostServer = HostServer(Registry(), token, dataDirectory)
    Runtime.getRuntime().addShutdownHook(Thread { hostServer.stop() })
    println(hostServer.start())
    System.out.flush()
    Thread.currentThread().join()
}

/**
 * 诊断模式：验证签名、转换 dex、枚举来源后打印一行 JSON。
 */
private fun verify(apk: File, dataDirectory: File) {
    val meta = ApkMetadata.read(apk)
    val signerSha256 = SignatureVerifier.verify(apk)
    val jar = DexConverter.convert(apk, File(dataDirectory, "extensions"))
    val sources = ExtensionLoader.load(jar, meta.entryClass, meta.packageName)
    println(
        Protocol.objectOf(
            "packageName" to Protocol.string(meta.packageName),
            "versionCode" to meta.versionCode.toString(),
            "versionName" to Protocol.string(meta.versionName),
            "signerSha256" to Protocol.string(signerSha256),
            "entry" to Protocol.string(meta.entryClass ?: "META-INF/extensions"),
            "sources" to Protocol.arrayOf(
                sources.map {
                    Protocol.objectOf(
                        "id" to Protocol.string(it.id.toString()),
                        "name" to Protocol.string(it.name),
                        "language" to Protocol.string(it.language),
                    )
                },
            ),
        ),
    )
}
