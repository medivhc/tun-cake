plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
}

android {
    namespace = "com.medivhc.tuncake.demo"
    compileSdk = 34

    defaultConfig {
        applicationId = "com.medivhc.tuncake.demo"
        minSdk = 26
        targetSdk = 34
        versionCode = 1
        versionName = "0.1.0-w31"
    }

    buildTypes {
        release {
            isMinifyEnabled = false
            proguardFiles(
                getDefaultProguardFile("proguard-android-optimize.txt"),
                "proguard-rules.pro",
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
    // Built by scripts/build-android-aar.sh. The AAR is intentionally not
    // checked in; run the script before opening/building the Android project.
    implementation(files("libs/tuncake.aar"))
}
