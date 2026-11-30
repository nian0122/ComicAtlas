plugins {
    // 构建固定使用 JVM 17 工具链；JDK 21 镜像没有 JDK 17，需由官方解析器按需下载。
    id("org.gradle.toolchains.foojay-resolver-convention") version "1.0.0"
}

rootProject.name = "mihon-host"
