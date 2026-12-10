# AND Go çekirdeği (gomobile) ve JNI köprü sınıflarını koru
-keep class mobile.** { *; }
-keep class go.** { *; }
-keepclassmembers class * {
    @android.webkit.JavascriptInterface <methods>;
}
-keep class org.andcommunity.and.** { *; }
-dontwarn go.**
-dontwarn mobile.**
