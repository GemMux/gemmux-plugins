#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
OUTPUT_INDEX="${ROOT}/index.json"

while [[ $# -gt 0 ]]; do
  case "$1" in
    --output)
      OUTPUT_INDEX="$2"
      shift 2
      ;;
    *)
      echo "Unknown argument: $1" >&2
      exit 1
      ;;
  esac
done

DEFAULT_VERSION="v1.0.0"
if [[ -f "${ROOT}/VERSION" ]]; then
  DEFAULT_VERSION="v$(tr -d '[:space:]' < "${ROOT}/VERSION")"
fi
VERSION="${RELEASE_VERSION:-${DEFAULT_VERSION}}"
BASE_URL="${RELEASE_BASE_URL:-https://github.com/GemMux/gemmux-plugins/releases/download/${VERSION}}"

# Enforce reproducible Go toolchain matching go.mod when running locally unless explicitly overridden.
if [[ -z "${GOTOOLCHAIN:-}" ]]; then
  PINNED_GO="$(awk '/^go[[:space:]]+[0-9]+\.[0-9]+\.[0-9]+$/ { print $2; exit }' "${ROOT}/go.mod" || true)"
  if [[ -n "${PINNED_GO}" ]]; then
    export GOTOOLCHAIN="go${PINNED_GO}"
  fi
fi

mkdir -p "${ROOT}/dist"
cd "${ROOT}"

for dir in plugins/*; do
  [ -d "${dir}" ] || continue
  id="$(basename "${dir}")"
  echo "Building ${id}.wasm ..."
  GOOS=wasip1 GOARCH=wasm go build -trimpath -buildvcs=false -ldflags="-s -w" -o "dist/${id}.wasm" "./${dir}"
done

python3 - "${ROOT}" "${BASE_URL}" "${OUTPUT_INDEX}" <<'PY'
import datetime, hashlib, json, pathlib, sys

root = pathlib.Path(sys.argv[1])
base_url = sys.argv[2].rstrip('/')
out_path = pathlib.Path(sys.argv[3])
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

generated_at = datetime.datetime.now(datetime.timezone.utc).strftime('%Y-%m-%dT%H:%M:%SZ')
existing_index = root / 'index.json'
if existing_index.exists():
    try:
        prev = json.loads(existing_index.read_text('utf-8'))
        if prev.get('plugins') == entries and isinstance(prev.get('generated_at'), str):
            generated_at = prev['generated_at']
    except Exception:
        pass

index = {
    'schema_version': 1,
    'generated_at': generated_at,
    'plugins': entries,
}
out_path.parent.mkdir(parents=True, exist_ok=True)
out_path.write_text(json.dumps(index, indent=2) + '\n', 'utf-8')
print(f'Wrote {out_path} with {len(entries)} plugins')
PY

(cd "${ROOT}/dist" && sha256sum *.wasm > SHA256SUMS.txt 2>/dev/null || shasum -a 256 *.wasm > SHA256SUMS.txt)
cat "${ROOT}/dist/SHA256SUMS.txt"
