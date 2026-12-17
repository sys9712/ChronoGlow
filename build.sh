#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")"

node scripts/verify_frontend.mjs
go test -v ./cmd/chronoglow/...

python3 - <<'PY'
import os, zipfile

with open("/tmp/tailwindcss.min.js", "r", encoding="utf-8") as f:
    tw = f.read()
tw_safe = tw.replace("</script>", "<\\/script>").replace("</SCRIPT>", "<\\/SCRIPT>")

with open("src/index.html", "r", encoding="utf-8") as f:
    html = f.read()

target = '<script src="https://www.gstatic.com/antigravity/web/dev/tailwindcss.min.js"></script>'
assert target in html, "Tailwind script tag not found in src/index.html"
out_html = html.replace(target, f"<script>\n{tw_safe}\n</script>", 1)

for p in ["cmd/chronoglow/ChronoGlow.html", "dist/ChronoGlow.html", "/home/antigravity/ChronoGlow.html"]:
    with open(p, "w", encoding="utf-8") as f:
        f.write(out_html)

if os.path.isdir("/tmp/macos-build/ChronoGlow.app"):
    with open("/tmp/macos-build/ChronoGlow.app/Contents/Resources/index.html", "w", encoding="utf-8") as f:
        f.write(out_html)
    root = "/tmp/macos-build"
    for out in ["dist/ChronoGlow-v2.5.0-macOS.zip", "/home/antigravity/ChronoGlow-v2.5.0-macOS.zip"]:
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
PY

/opt/android-sdk/build-tools/35.0.0/zipalign -f -p 4 /tmp/apk-build/unaligned.apk /tmp/apk-build/aligned.apk
/opt/android-sdk/build-tools/35.0.0/apksigner sign \
  --ks /tmp/apk-build/chronoglow.jks \
  --ks-key-alias chronoglow \
  --ks-pass pass:chronoglow123 \
  --key-pass pass:chronoglow123 \
  --out dist/ChronoGlow-v2.5.0.apk \
  /tmp/apk-build/aligned.apk
/opt/android-sdk/build-tools/35.0.0/apksigner verify dist/ChronoGlow-v2.5.0.apk
cp dist/ChronoGlow-v2.5.0.apk /home/antigravity/ChronoGlow-v2.5.0.apk

CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="-s -w -H=windowsgui" -o dist/chronoglow-windows-amd64.exe ./cmd/chronoglow
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o dist/chronoglow-linux-amd64 ./cmd/chronoglow
cp dist/chronoglow-linux-amd64 /home/antigravity/chronoglow
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -ldflags="-s -w" -o dist/chronoglow-linux-arm64 ./cmd/chronoglow

echo "Build & tests completed successfully."
