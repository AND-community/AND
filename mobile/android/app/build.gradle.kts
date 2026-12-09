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

    buildTypes {
        release {
            isMinifyEnabled = false
            proguardFiles(
                getDefaultProguardFile("proguard-android-optimize.txt"),
                "proguard-rules.pro"
            )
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
