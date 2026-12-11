plugins {
    id("com.android.application")
}

android {
    namespace = "dev.agov.host"
    compileSdk = 35

    defaultConfig {
        applicationId = "dev.agov.host"
        minSdk = 24
        targetSdk = 35
        versionCode = 1
        versionName = "4.0.0"
        ndk {
            abiFilters += listOf("arm64-v8a", "x86_64", "x86")
        }
    }

    buildTypes {
        release {
            isMinifyEnabled = false
            isShrinkResources = false
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    packaging {
        jniLibs {
            useLegacyPackaging = true
        }
    }
}

dependencies {
    implementation("com.github.topjohnwu.libsu:core:6.0.0")
    implementation("dev.rikka.shizuku:api:13.1.5")
    implementation("dev.rikka.shizuku:provider:13.1.5")
    implementation("org.mozilla:rhino:1.7.15")
}
