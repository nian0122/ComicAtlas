// CloudStream 宿主的根构建脚本：版本与 Stream Goat 的固定参考提交保持一致。
plugins {
    kotlin("multiplatform") version "2.4.0" apply false
    kotlin("jvm") version "2.4.0" apply false
    kotlin("plugin.serialization") version "2.4.0" apply false
}
