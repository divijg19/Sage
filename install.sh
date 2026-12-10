#!/bin/sh
# Bash, dash and other common /bin/sh implementations provide local variables.
# shellcheck disable=SC3043
set -eu

REPO="${SAGE_INSTALL_REPO:-divijg19/sage}"
BASE_URL="${SAGE_INSTALL_BASE_URL:-https://github.com/${REPO}/releases/download}"
LATEST_API_URL="${SAGE_INSTALL_LATEST_API_URL:-https://api.github.com/repos/${REPO}/releases/latest}"
BIN_DIR=""
VERSION=""
ALIAS_MODE=auto
UNINSTALL=0
TARGET_SHELL=""

usage() {
  cat <<'EOF'
Install Sage from a GitHub release.

Usage:
  ./install.sh [options]
  ./install.sh --uninstall [--bin-dir DIR] [--shell bash|zsh|fish]
  sh -s -- [options] < install.sh

Options:
  --version TAG       Install a specific release tag (vX.Y.Z). Defaults to the latest release.
  --bin-dir DIR       Install the sage binary into DIR. Defaults to ~/.local/bin.
  --alias             Configure the chronicle shell function without prompting.
  --no-alias          Leave shell configuration untouched, including any existing function.
  --shell SHELL       Target bash, zsh, or fish. Defaults to $SHELL, or bash if
                      $SHELL is unset.
  --uninstall         Remove the sage binary and the managed chronicle function.
  -h, --help          Show this help text.

On Linux and macOS (amd64/arm64), the installer downloads a release archive
and checks its SHA-256 when the release checksum and a hashing tool are available.
Windows amd64 users can use the release zip instead.

The installer asks whether to add chronicle (a shortcut for sage tui) to the
selected shell config, defaulting to yes. Without a terminal it configures the
function automatically. Use --alias or --no-alias to skip the prompt.

Shell config: ~/.bashrc, ${ZDOTDIR:-$HOME}/.zshrc, or
${XDG_CONFIG_HOME:-$HOME/.config}/fish/config.fish. The installer does not change PATH.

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
  if [ "$#" -lt 2 ] || [ -z "${2:-}" ]; then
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
    bash | zsh | fish) printf '%s\n' "${shell_name}" ;;
  esac
}

confirm_chronicle_alias() {
  local rc_file="$1" answer
  while :; do
    printf 'Configure chronicle (runs sage tui) in %s? [Y/n] ' "${rc_file}" >&3
    read -r answer <&3 || return 1
    case "${answer}" in
      '' | [Yy] | [Yy][Ee][Ss]) return 0 ;;
      [Nn] | [Nn][Oo]) return 1 ;;
    esac
    printf 'Please enter yes or no.\n' >&3
  done
}

validate_shell() {
  case "${TARGET_SHELL}" in
    '' | bash | zsh | fish) ;;
    *)
      echo "unsupported shell: ${TARGET_SHELL} (use bash, zsh, or fish)" >&2
      exit 1
      ;;
  esac
}

normalize_version() {
  local version="$1"
  case "${version}" in
    [0-9]*) printf 'v%s\n' "${version}" ;;
    *) printf '%s\n' "${version}" ;;
  esac
}

release_curl() {
  curl -fsSL --retry 3 --retry-delay 1 "$@"
}

api_curl() {
  if [ -n "${GITHUB_TOKEN:-}" ]; then
    set -- -H "Authorization: Bearer ${GITHUB_TOKEN}" "$@"
  fi
  release_curl -H "Accept: application/vnd.github+json" "$@"
}

resolve_version() {
  if [ -n "${VERSION}" ]; then
    normalize_version "${VERSION}"
    return
  fi

  if [ -n "${SAGE_INSTALL_LATEST_TAG:-}" ]; then
    normalize_version "${SAGE_INSTALL_LATEST_TAG}"
    return
  fi

  local response tag
  response="$(api_curl "${LATEST_API_URL}" 2>/dev/null)" || response=""
  tag="$(printf '%s\n' "${response}" | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -n1)"
  if [ -z "${tag}" ]; then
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
  local output
  if command -v sha256sum >/dev/null 2>&1; then
    output="$(sha256sum < "${file}")" || return 1
  elif command -v shasum >/dev/null 2>&1; then
    output="$(shasum -a 256 < "${file}")" || return 1
  elif command -v openssl >/dev/null 2>&1; then
    output="$(openssl dgst -sha256 < "${file}")" || return 1
    printf '%s\n' "${output##* }"
    return
  else
    return 1
  fi
  printf '%s\n' "${output%% *}"
}

verify_checksum() {
  local archive="$1"
  local version="$2"
  local name expected actual checksums

  if ! checksums="$(release_curl "${BASE_URL}/${version}/checksums.txt" 2>/dev/null)"; then
    echo "warning: checksums.txt unavailable; skipping verification" >&2
    return 0
  fi

  name="$(basename "${archive}")"
  expected="$(printf '%s\n' "${checksums}" | awk -v n="${name}" '$2 == n {print $1; exit}')"
  if [ -z "${expected}" ]; then
    echo "warning: no checksum listed for ${name}; skipping verification" >&2
    return 0
  fi

  if ! actual="$(sha256_of "${archive}")"; then
    echo "warning: could not compute SHA-256; skipping verification" >&2
    return 0
  fi

  if [ "${actual}" != "${expected}" ]; then
    echo "checksum mismatch for ${name}" >&2
    printf '  Expected: %s\n  Actual:   %s\n' "${expected}" "${actual}" >&2
    exit 1
  fi
  echo "Verified SHA-256: ${name}"
}

resolve_rc_file() {
  local shell_name="$1"
  if [ -n "${SAGE_INSTALL_RC_FILE:-}" ]; then
    echo "${SAGE_INSTALL_RC_FILE}"
    return
  fi

  case "${shell_name}" in
    zsh) [ -z "${ZDOTDIR:-${HOME:-}}" ] || printf '%s/.zshrc\n' "${ZDOTDIR:-${HOME:-}}" ;;
    bash) [ -z "${HOME:-}" ] || printf '%s/.bashrc\n' "${HOME}" ;;
    fish)
      if [ -n "${XDG_CONFIG_HOME:-}" ] || [ -n "${HOME:-}" ]; then
        printf '%s/fish/config.fish\n' "${XDG_CONFIG_HOME:-${HOME}/.config}"
      fi
      ;;
  esac
}

shell_quote() {
  if [ "${TARGET_SHELL}" = fish ]; then
    printf '%s\n' "$1" | sed -e 's/\\/\\\\/g' -e "s/'/\\\\'/g" -e "1s/^/'/; \$s/\$/'/"
  else
    printf '%s\n' "$1" | sed "s/'/'\\\\''/g; 1s/^/'/; \$s/\$/'/"
  fi
}

chronicle_alias_block() {
  if [ "${TARGET_SHELL}" = fish ]; then
    cat <<EOF
# >>> sage chronicle alias >>>
function chronicle
  command $(shell_quote "$1") tui \$argv
end
# <<< sage chronicle alias <<<
EOF
  else
    cat <<EOF
# >>> sage chronicle alias >>>
function chronicle {
  command $(shell_quote "$1") tui "\$@"
}
# <<< sage chronicle alias <<<
EOF
  fi
}

update_chronicle_alias_block() {
  local rc_file="$1"
  local block="$2"
  local tmp input="${rc_file}"
  if [ ! -e "${rc_file}" ]; then
    input=/dev/null
  elif [ ! -f "${rc_file}" ]; then
    echo "not a regular shell config file: ${rc_file}" >&2
    return 1
  fi
  tmp="$(mktemp "${rc_file}.sage.XXXXXX")" || return 1

  if ! CHRONICLE_BLOCK="${block}" awk '
    BEGIN { block = ENVIRON["CHRONICLE_BLOCK"] }
    /^# >>> sage chronicle alias >>>$/ {
      if (in_block) exit 1
      in_block = 1
      next
    }
    /^# <<< sage chronicle alias <<<$/ && in_block {
      in_block = 0
      if (!found && block != "") print block
      found = 1
      next
    }
    !in_block { print }
    END {
      if (in_block) exit 1
      if (!found && block != "") {
        if (NR) print ""
        print block
      }
    }
  ' "${input}" > "${tmp}"; then
    rm -f "${tmp}"
    echo "could not update the managed Chronicle block in ${rc_file}" >&2
    return 1
  fi

  # Rewrite in place so the rc file keeps its inode and permissions.
  if ! cmp -s "${tmp}" "${rc_file}" && ! cat "${tmp}" > "${rc_file}"; then
    rm -f "${tmp}"
    return 1
  fi
  rm -f "${tmp}"
}

install_binary() {
  local source_bin="$1" target="${BIN_DIR}/sage" staged
  mkdir -p "${BIN_DIR}"
  if [ -d "${target}" ]; then
    echo "cannot install Sage: ${target} is a directory" >&2
    return 1
  fi

  staged="$(mktemp "${BIN_DIR}/.sage.XXXXXX")"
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

  if ! mv -f "${staged}" "${target}"; then
    rm -f "${staged}"
    return 1
  fi
}

path_hint() {
  case ":${PATH:-}:" in
    *":${BIN_DIR}:"*) return 0 ;;
  esac

  if [ "${TARGET_SHELL}" = fish ]; then
    echo "${BIN_DIR} is not on PATH. To run sage by name in Fish:"
    printf "  set -gx PATH %s \$PATH\n" "$(shell_quote "${BIN_DIR}")"
  else
    echo "${BIN_DIR} is not on PATH. To run sage by name in Bash or Zsh:"
    printf "  export PATH=%s:\"\$PATH\"\n" "$(shell_quote "${BIN_DIR}")"
  fi
}

run_uninstall() {
  local removed=0

  if [ -e "${BIN_DIR}/sage" ]; then
    rm -f "${BIN_DIR}/sage"
    echo "Removed ${BIN_DIR}/sage"
    removed=1
  fi

  local rc_file
  rc_file="$(resolve_rc_file "${TARGET_SHELL:-bash}")"
  if [ -f "${rc_file}" ] && grep -Fxq '# >>> sage chronicle alias >>>' "${rc_file}"; then
    update_chronicle_alias_block "${rc_file}" ''
    echo "Removed the managed chronicle function from ${rc_file}"
    removed=1
  fi

  if [ "${removed}" -eq 0 ]; then
    echo "Nothing to uninstall."
  fi
  echo "Sage data (if any) was left untouched."
}

main() {
  while [ "$#" -gt 0 ]; do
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
        ALIAS_MODE=on
        shift
        ;;
      --no-alias)
        ALIAS_MODE=off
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

  if [ -z "${BIN_DIR}" ]; then
    if [ -z "${HOME:-}" ]; then
      echo "HOME is not set; pass --bin-dir" >&2
      exit 1
    fi
    BIN_DIR="${HOME}/.local/bin"
  fi
  case "${BIN_DIR}" in
    /*) ;;
    *) BIN_DIR="${PWD}/${BIN_DIR}" ;;
  esac

  validate_shell
  TARGET_SHELL="${TARGET_SHELL:-$(detect_shell)}"

  if [ "${UNINSTALL}" -eq 1 ]; then
    if [ "${ALIAS_MODE}" != auto ]; then
      echo "cannot combine --uninstall with --alias or --no-alias" >&2
      exit 1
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

  local os_name arch version asset_url asset_name archive_path extract_dir rc_file alias_status reported
  rc_file=""
  if [ "${ALIAS_MODE}" = off ]; then
    alias_status="skipped (--no-alias; shell configuration unchanged)"
  else
    rc_file="$(resolve_rc_file "${TARGET_SHELL}")"
    if [ -z "${rc_file}" ]; then
      if [ "${ALIAS_MODE}" = on ]; then
        echo "cannot locate a shell config file; pass --shell bash|zsh|fish with HOME set, or set SAGE_INSTALL_RC_FILE" >&2
        exit 1
      fi
      alias_status="skipped (no supported shell config path; use --shell bash|zsh|fish to select one)"
    elif [ "${ALIAS_MODE}" = auto ] && ( : ) 2>/dev/null </dev/tty; then
      # Use the controlling terminal so a piped installer never reads answers from its script.
      if ! confirm_chronicle_alias "${rc_file}" 3<> /dev/tty; then
        rc_file=""
        alias_status="skipped (shell configuration unchanged)"
      fi
    fi
  fi

  os_name="$(detect_os)"
  arch="$(detect_arch)"
  version="$(resolve_version)"
  asset_name="$(asset_name_for "${version}" "${os_name}" "${arch}")"
  asset_url="$(asset_url_for "${version}" "${os_name}" "${arch}")"
  tmp_dir="$(mktemp -d)"
  archive_path="${tmp_dir}/${asset_name}"
  extract_dir="${tmp_dir}/extract"
  trap 'rm -rf "${tmp_dir}"' 0

  echo "Downloading Sage ${version} for ${os_name}/${arch}: ${asset_url}"
  if ! release_curl "${asset_url}" -o "${archive_path}"; then
    echo "failed to download ${asset_url}" >&2
    echo "check that release ${version} publishes ${asset_name} and that the download URL is reachable" >&2
    exit 1
  fi
  verify_checksum "${archive_path}" "${version}"

  mkdir -p "${extract_dir}"
  if ! tar -xzf "${archive_path}" -C "${extract_dir}"; then
    echo "failed to extract ${archive_path}" >&2
    exit 1
  fi

  if [ ! -f "${extract_dir}/sage" ] || [ ! -x "${extract_dir}/sage" ]; then
    echo "release archive did not contain an executable sage binary" >&2
    exit 1
  fi
  install_binary "${extract_dir}/sage"
  echo "Installed: ${BIN_DIR}/sage"
  if reported="$("${BIN_DIR}/sage" version 2>/dev/null)"; then
    if [ "${reported}" = "sage ${version}" ]; then
      echo "Version: ${reported}"
    else
      printf 'warning: expected sage %s; version command reported: %s\n' "${version}" "${reported}" >&2
    fi
  else
    echo "warning: could not confirm the installed version with ${BIN_DIR}/sage version" >&2
  fi

  if [ -n "${rc_file}" ]; then
    if ! mkdir -p "$(dirname "${rc_file}")" ||
       ! update_chronicle_alias_block "${rc_file}" "$(chronicle_alias_block "${BIN_DIR}/sage")"; then
      echo "Chronicle: could not configure the shell function in ${rc_file}" >&2
      exit 1
    fi
    echo "Chronicle: shell function configured in ${rc_file}"
    printf 'To use it in a %s session, run:\n  source %s\n  chronicle\n' "${TARGET_SHELL:-target shell}" "$(shell_quote "${rc_file}")"
  else
    echo "Chronicle: ${alias_status}"
  fi

  printf 'Launch Chronicle directly:\n  %s tui\n' "$(shell_quote "${BIN_DIR}/sage")"
  path_hint
}

# BASH_SOURCE is unset when Bash reads the script from stdin.
# shellcheck disable=SC3028
if [ -z "${BASH_VERSION:-}" ] || [ "${BASH_SOURCE:-$0}" = "$0" ]; then
  main "$@"
fi
