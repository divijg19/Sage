#!/usr/bin/env bash
set -euo pipefail

REPO="${SAGE_INSTALL_REPO:-divijg19/sage}"
BASE_URL="${SAGE_INSTALL_BASE_URL:-https://github.com/${REPO}/releases/download}"
LATEST_API_URL="${SAGE_INSTALL_LATEST_API_URL:-https://api.github.com/repos/${REPO}/releases/latest}"
BIN_DIR=""
VERSION=""
ENABLE_ALIAS=0
UNINSTALL=0
TARGET_SHELL=""
CURL_OPTS=(-fsSL --retry 3 --retry-delay 1)

usage() {
  cat <<'EOF'
Install Sage from a GitHub release.

Usage:
  ./install.sh [options]
  ./install.sh --uninstall [--bin-dir DIR] [--shell bash|zsh]

Options:
  --version TAG       Install a specific release tag (vX.Y.Z). Defaults to the latest release.
  --bin-dir DIR       Install the sage binary into DIR. Defaults to ~/.local/bin.
  --alias             Add an opt-in `chronicle` shell function (runs `sage tui`).
  --shell SHELL       Shell rc file to update: bash or zsh. Defaults to $SHELL.
  --uninstall         Remove the sage binary and the chronicle alias block.
  -h, --help          Show this help text.

Supported platforms: Linux and macOS on amd64/arm64.
Windows users can use the release zip instead.

Environment overrides:
  SAGE_INSTALL_REPO, SAGE_INSTALL_BASE_URL, SAGE_INSTALL_LATEST_API_URL,
  SAGE_INSTALL_LATEST_TAG, SAGE_INSTALL_RC_FILE, GITHUB_TOKEN
EOF
}

require() {
  local cmd="$1"
  if ! command -v "${cmd}" >/dev/null 2>&1; then
    echo "missing required command: ${cmd}" >&2
    exit 1
  fi
}

require_value() {
  local flag="$1"
  if [[ $# -lt 2 || -z "${2:-}" ]]; then
    echo "missing value for ${flag}" >&2
    usage >&2
    exit 1
  fi
}

detect_os() {
  case "$(uname -s)" in
    Linux) echo "linux" ;;
    Darwin) echo "darwin" ;;
    *)
      echo "unsupported operating system: $(uname -s)" >&2
      exit 1
      ;;
  esac
}

detect_arch() {
  case "$(uname -m)" in
    x86_64|amd64) echo "amd64" ;;
    arm64|aarch64) echo "arm64" ;;
    *)
      echo "unsupported architecture: $(uname -m)" >&2
      exit 1
      ;;
  esac
}

detect_shell() {
  local shell_name="${SHELL:-bash}"
  shell_name="${shell_name##*/}"
  case "${shell_name}" in
    zsh) echo "zsh" ;;
    *) echo "bash" ;;
  esac
}

validate_shell() {
  if [[ -z "${TARGET_SHELL}" ]]; then
    return 0
  fi
  case "${TARGET_SHELL}" in
    bash | zsh) ;;
    *)
      echo "unsupported shell: ${TARGET_SHELL} (use bash or zsh)" >&2
      exit 1
      ;;
  esac
}

normalize_version() {
  local version="$1"
  if [[ -n "${version}" && "${version}" != v* && "${version}" =~ ^[0-9] ]]; then
    printf 'v%s\n' "${version}"
  else
    printf '%s\n' "${version}"
  fi
}

api_curl() {
  if [[ -n "${GITHUB_TOKEN:-}" ]]; then
    curl "${CURL_OPTS[@]}" -H "Authorization: Bearer ${GITHUB_TOKEN}" -H "Accept: application/vnd.github+json" "$@"
  else
    curl "${CURL_OPTS[@]}" -H "Accept: application/vnd.github+json" "$@"
  fi
}

resolve_version() {
  if [[ -n "${VERSION}" ]]; then
    normalize_version "${VERSION}"
    return
  fi

  if [[ -n "${SAGE_INSTALL_LATEST_TAG:-}" ]]; then
    normalize_version "${SAGE_INSTALL_LATEST_TAG}"
    return
  fi

  local tag=""
  tag="$(api_curl "${LATEST_API_URL}" 2>/dev/null | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -n1 || true)"
  if [[ -z "${tag}" ]]; then
    echo "failed to resolve the latest Sage release tag; pass --version or check your network" >&2
    exit 1
  fi
  normalize_version "${tag}"
}

asset_name_for() {
  local version="$1"
  local os_name="$2"
  local arch="$3"
  echo "sage_${version}_${os_name}_${arch}.tar.gz"
}

asset_url_for() {
  local version="$1"
  local os_name="$2"
  local arch="$3"
  local asset_name
  asset_name="$(asset_name_for "${version}" "${os_name}" "${arch}")"
  echo "${BASE_URL}/${version}/${asset_name}"
}

sha256_of() {
  local file="$1"
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "${file}" | awk '{print $1}'
  elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "${file}" | awk '{print $1}'
  elif command -v openssl >/dev/null 2>&1; then
    openssl dgst -sha256 "${file}" | awk '{print $NF}'
  else
    return 1
  fi
}

verify_checksum() {
  local archive="$1"
  local version="$2"
  local name expected actual checksums

  if ! checksums="$(curl "${CURL_OPTS[@]}" "${BASE_URL}/${version}/checksums.txt" 2>/dev/null)"; then
    echo "warning: checksums.txt unavailable; skipping verification" >&2
    return 0
  fi

  name="$(basename "${archive}")"
  expected="$(printf '%s\n' "${checksums}" | awk -v n="${name}" '$2 == n {print $1; exit}')"
  if [[ -z "${expected}" ]]; then
    echo "warning: no checksum listed for ${name}; skipping verification" >&2
    return 0
  fi

  if ! actual="$(sha256_of "${archive}")"; then
    echo "warning: no SHA-256 tool found; skipping verification" >&2
    return 0
  fi

  if [[ "${actual}" != "${expected}" ]]; then
    echo "checksum mismatch for ${name}" >&2
    exit 1
  fi
}

resolve_rc_file() {
  local shell_name="$1"
  if [[ -n "${SAGE_INSTALL_RC_FILE:-}" ]]; then
    echo "${SAGE_INSTALL_RC_FILE}"
    return
  fi

  case "${shell_name}" in
    zsh) echo "${HOME}/.zshrc" ;;
    *) echo "${HOME}/.bashrc" ;;
  esac
}

chronicle_alias_block() {
  cat <<'EOF'
# >>> sage chronicle alias >>>
chronicle() {
  sage tui "$@"
}
# <<< sage chronicle alias <<<
EOF
}

append_chronicle_alias_block() {
  local rc_file="$1"
  mkdir -p "$(dirname "${rc_file}")"
  touch "${rc_file}"

  if grep -Fq '# >>> sage chronicle alias >>>' "${rc_file}"; then
    return
  fi

  {
    printf '\n'
    chronicle_alias_block
    printf '\n'
  } >> "${rc_file}"
}

remove_chronicle_alias_block() {
  local rc_file="$1"
  local tmp
  tmp="$(mktemp "${rc_file}.sage.XXXXXX")"

  if ! awk '
    /^# >>> sage chronicle alias >>>$/ { in_block = 1; next }
    /^# <<< sage chronicle alias <<<$/ { in_block = 0; next }
    !in_block { print }
  ' "${rc_file}" > "${tmp}"; then
    rm -f "${tmp}"
    return 1
  fi

  # Rewrite in place so the rc file keeps its inode and permissions.
  cat "${tmp}" > "${rc_file}"
  rm -f "${tmp}"
}

install_binary() {
  local source_bin="$1"
  mkdir -p "${BIN_DIR}"

  local staged="${BIN_DIR}/.sage.tmp.$$"
  if command -v install >/dev/null 2>&1; then
    if ! install -m 0755 "${source_bin}" "${staged}"; then
      rm -f "${staged}"
      return 1
    fi
  else
    if ! cp "${source_bin}" "${staged}" || ! chmod 0755 "${staged}"; then
      rm -f "${staged}"
      return 1
    fi
  fi

  mv -f "${staged}" "${BIN_DIR}/sage"
}

path_hint() {
  case ":${PATH}:" in
    *":${BIN_DIR}:"*) return 0 ;;
  esac

  echo "Add ${BIN_DIR} to your PATH:"
  echo "  export PATH=\"${BIN_DIR}:\$PATH\""
}

run_uninstall() {
  local removed=0

  if [[ -e "${BIN_DIR}/sage" ]]; then
    rm -f "${BIN_DIR}/sage"
    echo "Removed ${BIN_DIR}/sage"
    removed=1
  fi

  if [[ -z "${HOME:-}" && -z "${SAGE_INSTALL_RC_FILE:-}" ]]; then
    echo "warning: HOME is not set; skipping shell alias cleanup" >&2
  else
    local rc_file
    rc_file="$(resolve_rc_file "${TARGET_SHELL}")"
    if [[ -f "${rc_file}" ]] && grep -Fq '# >>> sage chronicle alias >>>' "${rc_file}"; then
      remove_chronicle_alias_block "${rc_file}"
      echo "Removed Chronicle alias from ${rc_file}"
      removed=1
    fi
  fi

  if [[ "${removed}" -eq 0 ]]; then
    echo "Nothing to uninstall."
  fi
  echo "Sage data (if any) was left untouched."
}

main() {
  while [[ $# -gt 0 ]]; do
    case "$1" in
      --version)
        require_value "$@"
        VERSION="$2"
        shift 2
        ;;
      --bin-dir)
        require_value "$@"
        BIN_DIR="$2"
        shift 2
        ;;
      --alias)
        ENABLE_ALIAS=1
        shift
        ;;
      --shell)
        require_value "$@"
        TARGET_SHELL="$2"
        shift 2
        ;;
      --uninstall)
        UNINSTALL=1
        shift
        ;;
      -h|--help)
        usage
        exit 0
        ;;
      *)
        echo "unknown argument: $1" >&2
        usage >&2
        exit 1
        ;;
    esac
  done

  if [[ -z "${BIN_DIR}" ]]; then
    if [[ -z "${HOME:-}" ]]; then
      echo "HOME is not set; pass --bin-dir" >&2
      exit 1
    fi
    BIN_DIR="${HOME}/.local/bin"
  fi

  validate_shell

  if [[ "${UNINSTALL}" -eq 1 ]]; then
    if [[ "${ENABLE_ALIAS}" -eq 1 ]]; then
      echo "cannot combine --uninstall with --alias" >&2
      exit 1
    fi
    if [[ -z "${TARGET_SHELL}" ]]; then
      TARGET_SHELL="$(detect_shell)"
    fi
    require mktemp
    require awk
    run_uninstall
    return 0
  fi

  require curl
  require tar
  require mktemp
  require awk
  require uname

  local os_name arch version asset_url asset_name tmp_dir archive_path extract_dir rc_file
  os_name="$(detect_os)"
  arch="$(detect_arch)"
  version="$(resolve_version)"
  asset_name="$(asset_name_for "${version}" "${os_name}" "${arch}")"
  asset_url="$(asset_url_for "${version}" "${os_name}" "${arch}")"
  tmp_dir="$(mktemp -d)"
  archive_path="${tmp_dir}/${asset_name}"
  extract_dir="${tmp_dir}/extract"
  trap 'rm -rf "${tmp_dir:-}"' EXIT

  echo "Installing Sage ${version} for ${os_name}/${arch}..."
  if ! curl "${CURL_OPTS[@]}" "${asset_url}" -o "${archive_path}"; then
    echo "failed to download ${asset_url}" >&2
    echo "check --version (expected a tag like v0.8.5) and your network" >&2
    exit 1
  fi
  verify_checksum "${archive_path}" "${version}"

  mkdir -p "${extract_dir}"
  if ! tar -xzf "${archive_path}" -C "${extract_dir}"; then
    echo "failed to extract ${archive_path}" >&2
    exit 1
  fi

  if [[ ! -f "${extract_dir}/sage" || ! -x "${extract_dir}/sage" ]]; then
    echo "release archive did not contain an executable sage binary" >&2
    exit 1
  fi
  if ! "${extract_dir}/sage" version >/dev/null 2>&1; then
    echo "warning: the downloaded sage binary did not run on this system" >&2
  fi

  install_binary "${extract_dir}/sage"
  echo "Installed: ${BIN_DIR}/sage"

  if [[ "${ENABLE_ALIAS}" -eq 1 ]]; then
    if [[ -z "${HOME:-}" && -z "${SAGE_INSTALL_RC_FILE:-}" ]]; then
      echo "HOME is not set; cannot locate a shell rc file" >&2
      exit 1
    fi
    if [[ -z "${TARGET_SHELL}" ]]; then
      TARGET_SHELL="$(detect_shell)"
    fi
    rc_file="$(resolve_rc_file "${TARGET_SHELL}")"
    append_chronicle_alias_block "${rc_file}"
    echo "Added Chronicle alias to ${rc_file}"
  fi

  path_hint || true
}

if [[ "${BASH_SOURCE[0]}" == "$0" ]]; then
  main "$@"
fi
