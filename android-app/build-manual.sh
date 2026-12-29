#!/bin/bash
# Build APK QuangDev Ôn Thi 10 thu cong (aapt2 + kotlinc + d8 + apksigner),
# dung toolchain san co cua quangdev-kids-apk-build. Khong can Gradle/mang.
set -e
cd "$(dirname "$0")"
APP_DIR="$PWD"
TOOLCHAIN="${TOOLCHAIN:-$HOME/workspace/quangdev-kids-apk-build/toolchain}"
export JAVA_HOME="$TOOLCHAIN/jdk"
export PATH="$JAVA_HOME/bin:$PATH"
SDK="$TOOLCHAIN/android-sdk"
BT="$SDK/build-tools/34.0.0"
ANDROID_JAR="$SDK/platforms/android-34/android.jar"
OUT="$APP_DIR/manual-build"
DIST="$HOME/workspace/your_files"
mkdir -p "$DIST"

# 1. Nhung du lieu that tu ../data (cung schema ban Windows)
for f in topics.json questions.json study.json guide.json specialist.json; do
  if [ ! -s "../data/$f" ]; then echo "THIEU ../data/$f - chua build duoc"; exit 1; fi
  cp "../data/$f" "app/src/main/assets/$f"
done
python3 - <<'PY'
import json
t=json.load(open('app/src/main/assets/topics.json'))
q=json.load(open('app/src/main/assets/questions.json'))
st=json.load(open('app/src/main/assets/study.json'))
from collections import Counter
g=json.load(open('app/src/main/assets/guide.json'))
print(f"guide_sections={len(g['sections'])}")
print(f"topics={len(t)} questions={len(q)} theo mon={dict(Counter(x['subject'] for x in q))} vocab={len(st['vocab'])} literature={len(st['literature'])} listening={len(st['listening'])}")
PY

[ -f "$OUT/debug.keystore" ] && cp "$OUT/debug.keystore" /tmp/onthi10-debug.keystore
rm -rf "$OUT"; mkdir -p "$OUT/gen" "$OUT/classes" "$OUT/dex"
[ -f /tmp/onthi10-debug.keystore ] && cp /tmp/onthi10-debug.keystore "$OUT/debug.keystore"

# 2. Tai nguyen + lien ket, sinh R.java (manifest da co package)
"$BT/aapt2" compile --dir app/src/main/res -o "$OUT/res.zip"
"$BT/aapt2" link -o "$OUT/app-unsigned.apk" \
  -I "$ANDROID_JAR" \
  --manifest app/src/main/AndroidManifest.xml \
  --java "$OUT/gen" \
  -A app/src/main/assets \
  --min-sdk-version 26 --target-sdk-version 34 \
  --version-code 10 --version-name 0.8.0 \
  "$OUT/res.zip"

# 3. R.java -> class (neu co)
if find "$OUT/gen" -name '*.java' | grep -q .; then
  javac -cp "$ANDROID_JAR" -d "$OUT/classes" $(find "$OUT/gen" -name '*.java')
fi

# 4. Kotlin -> classes
"$TOOLCHAIN/kotlinc/bin/kotlinc" -jvm-target 17 -cp "$ANDROID_JAR:$OUT/classes" \
  -d "$OUT/app-classes.jar" \
  $(find app/src/main/java -name '*.kt')

# 5. Dex hoa
"$BT/d8" --lib "$ANDROID_JAR" --min-api 26 --output "$OUT/dex" \
  "$OUT/app-classes.jar" \
  $(find "$OUT/classes" -name '*.class') \
  "$TOOLCHAIN/kotlinc/lib/kotlin-stdlib.jar"

# 6. Dong goi, can chinh, ky debug
cd "$OUT/dex" && zip -q ../app-unsigned.apk classes*.dex && cd "$APP_DIR"
"$BT/zipalign" -f -p 4 "$OUT/app-unsigned.apk" "$OUT/app-aligned.apk"
if [ ! -f "$OUT/debug.keystore" ]; then
  keytool -genkeypair -keystore "$OUT/debug.keystore" -storepass android \
    -keypass android -alias androiddebugkey -keyalg RSA -keysize 2048 \
    -validity 10000 -dname "CN=Android Debug,O=QuangDev,C=VN" >/dev/null 2>&1
fi
APK="$DIST/QuangDevOnThi10-v0.8.0.apk"
"$BT/apksigner" sign --ks "$OUT/debug.keystore" --ks-pass pass:android \
  --key-pass pass:android --out "$APK" "$OUT/app-aligned.apk"
"$BT/apksigner" verify --print-certs "$APK" | head -3
"$BT/aapt" dump badging "$APK" | head -5
ls -la "$APK"
