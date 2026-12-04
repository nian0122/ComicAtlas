plugins {
    // Keiyoushi 扩展由 Kotlin 2.4 编译；宿主运行时标准库必须同代，否则缺少内部符号。
    kotlin("jvm") version "2.4.21"
    application
    id("com.gradleup.shadow") version "9.0.0"
}

repositories {
    mavenCentral()
    maven("https://jitpack.io")
    // apksig 只发布在 Google Maven；部分网络对 dl.google.com 的 TLS 不稳定，优先走镜像。
    maven("https://maven.aliyun.com/repository/google")
    google()
}

dependencies {
    implementation("de.femtopedia.dex2jar:dex-translator:2.4.39")
    implementation("com.android.tools.build:apksig:9.5.2")
    implementation("org.ow2.asm:asm:9.11.1")
    implementation("org.ow2.asm:asm-tree:9.11.1")
    implementation("net.dongliu:apk-parser:2.6.10")
    implementation("com.squareup.okhttp3:okhttp:5.5.1")
    implementation("io.reactivex:rxjava:1.3.8")
    implementation("org.jsoup:jsoup:1.24.1")
    // 与固定 Suwayomi 参考版本一致，以 JVM JavaScript 引擎承接扩展的 QuickJS API。
    implementation("org.graalvm.polyglot:polyglot:25.5.5.0.3")
    // 直接列出运行时 JAR，避免 Shadow 把 js-community 的聚合 POM 当作 ZIP。
    runtimeOnly("org.graalvm.js:js-language:25.5.5.0.3")
    runtimeOnly("org.graalvm.truffle:truffle-runtime:25.5.5.0.3")

    // 扩展 APK 的 compileOnly 依赖由宿主提供，版本跟随 Keiyoushi extensions-lib 1.6 的公共依赖集。
    // 与 Suwayomi 参考运行时对齐：扩展按 1.11 的 JVM 声明（如 runBlockingK）编译。
    implementation("org.jetbrains.kotlinx:kotlinx-coroutines-core:1.11.0")
    // 与 Suwayomi 的运行时对齐：序列化 1.13.0 才能同时满足扩展与 XML 解析依赖。
    implementation("org.jetbrains.kotlinx:kotlinx-serialization-json:1.13.0")
    implementation("org.jetbrains.kotlinx:kotlinx-serialization-json-okio:1.13.0")
    implementation("org.jetbrains.kotlinx:kotlinx-serialization-protobuf:1.13.0")
    // 扩展通过 Injekt 取依赖；injekt-koin 把 Injekt 调用桥接到 Koin，注册表集中在一处。
    implementation("io.insert-koin:koin-core:4.2.2")
    implementation("com.github.null2264:injekt-koin:ee267b2e27")
    implementation("io.github.pdvrieze.xmlutil:core:1.0.2")
    implementation("io.github.pdvrieze.xmlutil:serialization-jvm:1.0.2")
    implementation("com.squareup.okhttp3:okhttp-brotli:5.5.1")
    implementation("com.squareup.okhttp3:okhttp-zstd:5.5.1")
    implementation("com.squareup.zstd:zstd-kmp-okio:0.4.0")
    // OpenJDK 的 ImageIO 不带 WebP 解码器；取图拦截器按 Android 语义解码上游 WebP。
    // 与 Suwayomi 参考实现相同，使用 TwelveMonkeys 的 ImageIO WebP 插件。
    implementation("com.twelvemonkeys.imageio:imageio-webp:3.15.3")

    testImplementation(kotlin("test"))
}

kotlin {
    jvmToolchain(17)
    compilerOptions {
        // 扩展由 Kotlin 2.4 编译，接口默认实现以 JVM default method 形式生成。
        freeCompilerArgs.add("-Xjvm-default=all")
    }
}

application { mainClass.set("comicatlas.host.MainKt") }

tasks.shadowJar {
    mergeServiceFiles()
    filesMatching("META-INF/services/**") { duplicatesStrategy = DuplicatesStrategy.INCLUDE }
}

// 本工程只交付 shadow 包，镜像构建与桌面安装都直接使用 build/libs/mihon-host-all.jar。
// application 插件默认还会压出 dist/shadowDist 的 tar/zip，没有消费者；禁用后 build 不再在
// Windows 绑定挂载上重复压缩上百 MB。
tasks.named("distTar") { enabled = false }
tasks.named("distZip") { enabled = false }
tasks.named("shadowDistTar") { enabled = false }
tasks.named("shadowDistZip") { enabled = false }
