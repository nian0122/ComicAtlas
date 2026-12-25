// CloudStream 宿主：一个 JVM 进程只加载一个扩展包，只暴露回环健康检查接口。
plugins {
    kotlin("jvm")
    application
    id("com.gradleup.shadow") version "9.0.0"
}

// 产物固定为 host/build/libs/cloudstream-host-all.jar，供 Go 以子进程方式启动。
base { archivesName.set("cloudstream-host") }

kotlin {
    jvmToolchain(21)
    compilerOptions {
        // 与官方 Android 应用同为宿主侧，插件编译会用到的内部/预发布标注在宿主编译时放行。
        optIn.addAll("com.lagradost.cloudstream3.InternalAPI", "com.lagradost.cloudstream3.Prerelease")
    }
}

dependencies {
    implementation(project(":android-shim"))
    // 将 .cs3 内的 classes*.dex 翻译为 JVM 字节码；版本与 Stream Goat 的固定参考一致。
    implementation("de.femtopedia.dex2jar:dex-translator:2.4.38")
    implementation("org.ow2.asm:asm:9.10.1")
    implementation("org.ow2.asm:asm-tree:9.10.1")
    implementation("com.google.code.gson:gson:2.11.0")
    implementation("org.jetbrains.kotlinx:kotlinx-coroutines-core:1.11.0")
    testImplementation(kotlin("test"))
}

application {
    mainClass.set("comicatlas.cloudstream.MainKt")
}

tasks.test {
    // 合成的测试插件由测试在临时目录里用 ASM 生成并装入临时插件目录，不读取真实数据。
    systemProperty("cloudstream.test.tmp", layout.buildDirectory.dir("test-tmp").get().asFile.absolutePath)
    jvmArgs("-XX:+UnlockDiagnosticVMOptions", "-XX:-BytecodeVerificationRemote")
}

tasks.shadowJar {
    mergeServiceFiles()
    filesMatching("META-INF/services/**") { duplicatesStrategy = DuplicatesStrategy.INCLUDE }
}

// 只交付 shadow JAR；禁用没有消费者的 tar/zip 分发包，避免 Windows 绑定挂载上重复压缩。
tasks.named("distTar") { enabled = false }
tasks.named("distZip") { enabled = false }
tasks.named("shadowDistTar") { enabled = false }
tasks.named("shadowDistZip") { enabled = false }
