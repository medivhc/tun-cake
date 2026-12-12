# gomobile's generated Java/JNI bridge is reflection-free but references the
# Tuncake class from the AAR by name. Keep its runtime surface if minification is
# enabled later.
-keep class com.medivhc.tuncake.** { *; }
-keep class go.** { *; }
