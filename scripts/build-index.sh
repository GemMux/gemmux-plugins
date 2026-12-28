#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
VERSION="${RELEASE_VERSION:-v1.0.0}"
BASE_URL="${RELEASE_BASE_URL:-https://github.com/GemMux/gemmux-plugins/releases/download/${VERSION}}"

mkdir -p "${ROOT}/dist"
cd "${ROOT}"

for dir in plugins/*; do
  [ -d "${dir}" ] || continue
  id="$(basename "${dir}")"
  echo "Building ${id}.wasm ..."
  GOOS=wasip1 GOARCH=wasm go build -trimpath -ldflags="-s -w" -o "dist/${id}.wasm" "./${dir}"
done

python3 - "${ROOT}" "${BASE_URL}" <<'PY'
import datetime, hashlib, json, pathlib, sys

root = pathlib.Path(sys.argv[1])
base_url = sys.argv[2].rstrip('/')
entries = []

for manifest_path in sorted((root / 'plugins').glob('*/manifest.json')):
    meta = json.loads(manifest_path.read_text('utf-8'))
    pid = meta['id']
    wasm_path = root / 'dist' / f'{pid}.wasm'
    data = wasm_path.read_bytes()
    meta['sha256'] = hashlib.sha256(data).hexdigest()
    meta['size_bytes'] = len(data)
    meta['wasm_url'] = f'{base_url}/{pid}.wasm'
    meta['repository'] = f'https://github.com/GemMux/gemmux-plugins/tree/main/plugins/{pid}'
    entries.append(meta)

index = {
    'schema_version': 1,
    'generated_at': datetime.datetime.now(datetime.timezone.utc).strftime('%Y-%m-%dT%H:%M:%SZ'),
    'plugins': entries,
}
(root / 'index.json').write_text(json.dumps(index, indent=2) + '\n', 'utf-8')
print(f'Wrote index.json with {len(entries)} plugins')
PY

(cd "${ROOT}/dist" && shasum -a 256 *.wasm > SHA256SUMS.txt)
cat "${ROOT}/dist/SHA256SUMS.txt"
