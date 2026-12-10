import java.io.File

plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
}

android {
    namespace = "org.andcommunity.and"
    compileSdk = 35

    val andVersionCode = (findProperty("andVersionCode") as String?)?.toIntOrNull() ?: 1
    val andVersionName = (findProperty("andVersionName") as String?)?.takeIf { it.isNotBlank() } ?: "1.0.0"

    defaultConfig {
        applicationId = "org.andcommunity.and"
        minSdk = 26
        targetSdk = 35
        versionCode = andVersionCode
        versionName = andVersionName
    }

    val releaseStorePath = System.getenv("AND_RELEASE_STORE_FILE")
        ?: (findProperty("andReleaseStoreFile") as String?)
    val releaseStoreFile = releaseStorePath?.takeIf { it.isNotBlank() }?.let { File(it) }
    val hasReleaseSigning = releaseStoreFile?.isFile == true

    signingConfigs {
        if (hasReleaseSigning) {
            create("release") {
                storeFile = releaseStoreFile
                storePassword = System.getenv("AND_RELEASE_STORE_PASSWORD")
                    ?: (findProperty("andReleaseStorePassword") as String?) ?: ""
                keyAlias = System.getenv("AND_RELEASE_KEY_ALIAS")
                    ?: (findProperty("andReleaseKeyAlias") as String?) ?: ""
                keyPassword = System.getenv("AND_RELEASE_KEY_PASSWORD")
                    ?: (findProperty("andReleaseKeyPassword") as String?) ?: ""
            }
        }
    }

    buildTypes {
        release {
            isMinifyEnabled = true
            isShrinkResources = true
            signingConfig = if (hasReleaseSigning) {
                signingConfigs.getByName("release")
            } else {
                signingConfigs.getByName("debug")
            }
            proguardFiles(
                getDefaultProguardFile("proguard-android-optimize.txt"),
                "proguard-rules.pro"
            )
        }
    }

    packaging {
        jniLibs {
            useLegacyPackaging = true
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    kotlinOptions {
        jvmTarget = "17"
    }
}

dependencies {
    // gomobile bind ile üretilen AND Go çekirdeği (mobile/build_android.*)
    implementation(files("libs/andmobile.aar"))

    implementation("androidx.core:core-ktx:1.15.0")
    implementation("androidx.appcompat:appcompat:1.7.0")
    implementation("androidx.activity:activity-ktx:1.9.3")
    implementation("androidx.webkit:webkit:1.12.1")
}
