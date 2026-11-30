package comicatlas.host.loader

import net.dongliu.apk.parser.ApkFile
import org.w3c.dom.Element
import java.io.ByteArrayInputStream
import java.io.File
import javax.xml.parsers.DocumentBuilderFactory

private const val ANDROID_NAMESPACE = "http://schemas.android.com/apk/res/android"

/** APK 清单里的扩展身份信息；entryClass 为新版 APK 的入口类元数据。 */
internal class ApkMeta(
    val packageName: String,
    val versionCode: Long,
    val versionName: String,
    val entryClass: String?,
)

internal object ApkMetadata {

    fun read(apk: File): ApkMeta {
        require(apk.isFile && apk.length() > 0) { "APK 不存在或为空" }
        ApkFile(apk).use { file ->
            val meta = file.apkMeta
            return ApkMeta(
                packageName = meta.packageName,
                versionCode = meta.versionCode ?: 0L,
                versionName = meta.versionName ?: "",
                entryClass = entryClass(file.manifestXml),
            )
        }
    }

    /** 优先读取新版 APK 的 `tachiyomi.extension.class` 元数据，旧 APK 返回 null。 */
    private fun entryClass(manifestXml: String): String? {
        val document = DocumentBuilderFactory.newInstance()
            .apply { isNamespaceAware = true }
            .newDocumentBuilder()
            .parse(ByteArrayInputStream(manifestXml.toByteArray(Charsets.UTF_8)))
        val nodes = document.getElementsByTagName("meta-data")
        for (index in 0 until nodes.length) {
            val element = nodes.item(index) as? Element ?: continue
            val name = element.getAttributeNS(ANDROID_NAMESPACE, "name")
                .ifEmpty { element.getAttribute("android:name") }
            if (name != "tachiyomi.extension.class") continue
            val value = element.getAttributeNS(ANDROID_NAMESPACE, "value")
                .ifEmpty { element.getAttribute("android:value") }
            if (value.isNotEmpty()) return value
        }
        return null
    }
}
