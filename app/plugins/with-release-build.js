// Release settings of the generated Android project (android/ itself is not in git).
const { withAppBuildGradle, withGradleProperties } = require('expo/config-plugins');

const MARKER = '// libre-vpn release build';
const BLOCK = `
${MARKER}
android {
    // The IKEv2 engine is built for arm64 only; other devices must not be offered the app.
    defaultConfig { ndk { abiFilters "arm64-v8a" } }
    // The key that signs what is uploaded to Play. Given by the environment, never stored here.
    if (System.getenv("LIBRE_UPLOAD_STORE_FILE")) {
        signingConfigs {
            upload {
                storeFile file(System.getenv("LIBRE_UPLOAD_STORE_FILE"))
                storePassword System.getenv("KEY_PASSWORD")
                keyAlias 'upload'
                keyPassword System.getenv("KEY_PASSWORD")
            }
        }
        buildTypes { release { signingConfig signingConfigs.upload } }
    }
}
`;

module.exports = (config) =>
  withGradleProperties(
    withAppBuildGradle(config, (c) => {
      if (!c.modResults.contents.includes(MARKER)) c.modResults.contents += BLOCK;
      return c;
    }),
    (c) => {
      c.modResults = c.modResults.filter((p) => p.key !== 'reactNativeArchitectures');
      c.modResults.push({ type: 'property', key: 'reactNativeArchitectures', value: 'arm64-v8a' });
      return c;
    }
  );
