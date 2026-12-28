#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")"

VERSION="2.6.0"
export VERSION

node scripts/verify_frontend.mjs
go test -v ./cmd/chronoglow/...

if [[ -f assets/icon.png ]]; then
  cp assets/icon.png cmd/chronoglow/icon.png
fi

python3 - <<'PY'
import os, zipfile

version = os.environ.get("VERSION", "2.6.0")

tw_path = "assets/vendor/tailwindcss.min.js"
if not os.path.isfile(tw_path):
    tw_path = "/tmp/tailwindcss.min.js"
assert os.path.isfile(tw_path), "tailwindcss.min.js not found in assets/vendor/ or /tmp/"

with open(tw_path, "r", encoding="utf-8") as f:
    tw = f.read()
tw_safe = tw.replace("</script>", "<\\/script>").replace("</SCRIPT>", "<\\/SCRIPT>")

with open("src/index.html", "r", encoding="utf-8") as f:
    html = f.read()

target = '<script src="https://www.gstatic.com/antigravity/web/dev/tailwindcss.min.js"></script>'
assert target in html, "Tailwind script tag not found in src/index.html"
out_html = html.replace(target, f"<script>\n{tw_safe}\n</script>", 1)

outputs = ["cmd/chronoglow/ChronoGlow.html", "dist/ChronoGlow.html"]
if os.path.isdir("/home/antigravity"):
    outputs.append("/home/antigravity/ChronoGlow.html")
for p in outputs:
    with open(p, "w", encoding="utf-8") as f:
        f.write(out_html)

if os.path.isdir("/tmp/macos-build/ChronoGlow.app"):
    with open("/tmp/macos-build/ChronoGlow.app/Contents/Resources/index.html", "w", encoding="utf-8") as f:
        f.write(out_html)
    root = "/tmp/macos-build"
    mac_outputs = [f"dist/ChronoGlow-v{version}-macOS.zip"]
    if os.path.isdir("/home/antigravity"):
        mac_outputs.append(f"/home/antigravity/ChronoGlow-v{version}-macOS.zip")
    for out in mac_outputs:
        with zipfile.ZipFile(out, "w", zipfile.ZIP_DEFLATED) as zf:
            for dirpath, _, filenames in os.walk(root):
                for fn in sorted(filenames):
                    full = os.path.join(dirpath, fn)
                    rel = os.path.relpath(full, root)
                    info = zipfile.ZipInfo.from_file(full, rel)
                    if os.access(full, os.X_OK):
                        info.external_attr = (0o755 & 0xFFFF) << 16
                    with open(full, "rb") as f:
                        zf.writestr(info, f.read())
else:
    print("Skipping macOS zip repackage (/tmp/macos-build/ChronoGlow.app not found).")

if os.path.isdir("/tmp/apk-build/unpacked"):
    apk_html = html.replace(target, '<script src="./tailwindcss.min.js"></script>', 1)
    with open("/tmp/apk-build/unpacked/assets/index.html", "w", encoding="utf-8") as f:
        f.write(apk_html)
    root = "/tmp/apk-build/unpacked"
    with zipfile.ZipFile("/tmp/apk-build/unaligned.apk", "w") as zf:
        for dirpath, _, filenames in os.walk(root):
            for fn in sorted(filenames):
                full = os.path.join(dirpath, fn)
                rel = os.path.relpath(full, root).replace(os.sep, "/")
                comp = zipfile.ZIP_STORED if rel == "resources.arsc" else zipfile.ZIP_DEFLATED
                zf.write(full, rel, compress_type=comp)
else:
    print("Skipping Android APK repackage (/tmp/apk-build/unpacked not found).")
PY

if [[ -f /tmp/apk-build/unaligned.apk && -f /tmp/apk-build/chronoglow.jks && -x /opt/android-sdk/build-tools/35.0.0/zipalign ]]; then
  /opt/android-sdk/build-tools/35.0.0/zipalign -f -p 4 /tmp/apk-build/unaligned.apk /tmp/apk-build/aligned.apk
  /opt/android-sdk/build-tools/35.0.0/apksigner sign \
    --ks /tmp/apk-build/chronoglow.jks \
    --ks-key-alias chronoglow \
    --ks-pass pass:chronoglow123 \
    --key-pass pass:chronoglow123 \
    --out "dist/ChronoGlow-v${VERSION}.apk" \
    /tmp/apk-build/aligned.apk
  /opt/android-sdk/build-tools/35.0.0/apksigner verify "dist/ChronoGlow-v${VERSION}.apk"
  if [[ -d /home/antigravity ]]; then
    cp "dist/ChronoGlow-v${VERSION}.apk" "/home/antigravity/ChronoGlow-v${VERSION}.apk"
  fi
fi

CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="-s -w -H=windowsgui" -o dist/chronoglow-windows-amd64.exe ./cmd/chronoglow
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o dist/chronoglow-linux-amd64 ./cmd/chronoglow
if [[ -d /home/antigravity ]]; then
  cp dist/chronoglow-linux-amd64 /home/antigravity/chronoglow
fi
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -ldflags="-s -w" -o dist/chronoglow-linux-arm64 ./cmd/chronoglow

echo "Build & tests completed successfully (v${VERSION})."

