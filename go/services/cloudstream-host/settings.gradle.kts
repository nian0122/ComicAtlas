pluginManagement {
    repositories {
        gradlePluginPortal()
        mavenCentral()
        google()
    }
}

dependencyResolutionManagement {
    repositories {
        mavenCentral()
        maven("https://jitpack.io")
        google()
    }
}

rootProject.name = "cloudstream-host"
include(":cs-library", ":android-shim", ":host")
