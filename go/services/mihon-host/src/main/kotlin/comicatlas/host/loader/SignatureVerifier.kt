package comicatlas.host.loader

import com.android.apksig.ApkVerifier
import java.io.File
import java.security.MessageDigest

/**
 * 校验扩展 APK 的签名，并返回第一个签名证书的 SHA-256（小写十六进制）。
 *
 * 签名校验失败、APK 不可读或没有证书时一律抛出 [IllegalArgumentException]，
 * 调用方不需要区分 apksig 的内部异常类型。
 */
object SignatureVerifier {

    fun verify(apk: File): String {
        require(apk.isFile && apk.length() > 0) { "APK 不存在或为空" }
        val result = try {
            ApkVerifier.Builder(apk).build().verify()
        } catch (error: Exception) {
            throw IllegalArgumentException("APK 签名校验失败：${error.message}", error)
        }
        require(result.isVerified) { "APK 签名未通过" }
        val certificate = result.signerCertificates.firstOrNull()
            ?: throw IllegalArgumentException("APK 没有签名证书")
        return MessageDigest.getInstance("SHA-256")
            .digest(certificate.encoded)
            .joinToString("") { "%02x".format(it) }
    }
}
