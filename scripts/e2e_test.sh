#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8080}"
EMAIL="${EMAIL:-smoke_$(date +%s)@example.com}"
PASSWORD="${PASSWORD:-secret123}"
TEST_IMAGE="${TEST_IMAGE:-/tmp/service-monitoring-smoke.jpg}"

need_cmd() {
command -v "$1" >/dev/null 2>&1 || {
echo "Missing required command: $1" >&2
exit 1
}
}

need_cmd curl
need_cmd python3
need_cmd file

if [ ! -f "$TEST_IMAGE" ]; then
python3 - <<'PY' "$TEST_IMAGE"
from PIL import Image
import sys
path = sys.argv[1]
img = Image.new("RGB", (640, 360), (40, 110, 180))
img.save(path, quality=92)
print(path)
PY
fi

echo "Using BASE_URL=$BASE_URL"
echo "Using EMAIL=$EMAIL"

echo
echo "1) Health"
curl -fsS "$BASE_URL/health"
echo

echo
echo "2) Register"
REGISTER_RESPONSE=$(curl -fsS -X POST "$BASE_URL/auth/register" \
-H "Content-Type: application/json" \
-d "{\"email\":\"$EMAIL\",\"password\":\"$PASSWORD\"}")
echo "$REGISTER_RESPONSE"

echo
echo "3) Login"
LOGIN_RESPONSE=$(curl -fsS -X POST "$BASE_URL/auth/login" \
-H "Content-Type: application/json" \
-d "{\"email\":\"$EMAIL\",\"password\":\"$PASSWORD\"}")
echo "$LOGIN_RESPONSE"

TOKEN=$(python3 - <<'PY' "$LOGIN_RESPONSE"
import json, sys
print(json.loads(sys.argv[1])["token"])
PY
)

echo
echo "4) Upload"
UPLOAD_RESPONSE=$(curl -fsS -X POST "$BASE_URL/files" \
-H "Authorization: Bearer $TOKEN" \
-F "file=@$TEST_IMAGE")
echo "$UPLOAD_RESPONSE"

FILE_ID=$(python3 - <<'PY' "$UPLOAD_RESPONSE"
import json, sys
print(json.loads(sys.argv[1])["id"])
PY
)

echo
echo "Waiting for async workers..."
sleep 6

echo
echo "5) List files"
curl -fsS "$BASE_URL/files" \
-H "Authorization: Bearer $TOKEN"
echo

echo
echo "6) Get file"
FILE_RESPONSE=$(curl -fsS "$BASE_URL/files/$FILE_ID" \
-H "Authorization: Bearer $TOKEN")
echo "$FILE_RESPONSE"

echo
echo "7) List thumbnails"
curl -fsS "$BASE_URL/files/$FILE_ID/thumbnails" \
-H "Authorization: Bearer $TOKEN"
echo

echo
echo "8) Download thumbnails"
for size in small medium large; do
OUT="/tmp/${FILE_ID}-${size}.jpg"
curl -fsS "$BASE_URL/files/$FILE_ID/thumbnails/$size" \
-H "Authorization: Bearer $TOKEN" \
-o "$OUT"
echo "$size -> $(file "$OUT")"
done

echo
echo "Smoke test passed"
echo "FILE_ID=$FILE_ID"
echo "TOKEN=$TOKEN"
