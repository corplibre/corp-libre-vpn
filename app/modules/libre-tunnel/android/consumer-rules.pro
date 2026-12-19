# ML Kit finds its components by instantiating each registrar through its no-argument
# constructor. firebase-components' own rule keeps the classes but not that constructor, so
# R8 removes it and discovery logs "NoSuchMethodException: <init>" for the registrars.
-keepclassmembers class * implements com.google.firebase.components.ComponentRegistrar {
    public <init>();
}
