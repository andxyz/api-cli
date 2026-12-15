#!/usr/bin/env bash
set -euo pipefail

script_dir="$(dirname "$(realpath "${BASH_SOURCE[0]}")")"
db="$(sed -nE 's/^database *= *"(.*)"$/\1/p' "${script_dir}/fnox.toml" | head -n1)"
db="${db/#\~/${HOME}}"

die() {
  printf '%s\n' "$*" >&2
  exit 1
}

ask() {
  local answer
  IFS= read -rs -p "$1" answer </dev/tty
  printf '\n' >/dev/tty
  printf '%s' "${answer}"
}

case "${1:-}" in
  path)
    printf '%s\n' "${db}"
    ;;
  create)
    [[ ! -e "${db}" ]] || die "${db} already exists. keepassxcr db-create replaces a file without a warning, so this stops here."
    password="${FNOX_KEEPASS_PASSWORD:-}"
    if [[ -z "${password}" ]]; then
      password="$(ask "New master password for ${db}: ")"
      [[ "${password}" == "$(ask "Repeat the master password: ")" ]] || die "The passwords do not match."
    fi
    [[ -n "${password}" ]] || die "The master password must not be empty."
    mkdir -p "$(dirname "${db}")"
    chmod 700 "$(dirname "${db}")"
    printf '%s\n%s\n' "${password}" "${password}" | keepassxcr db-create "${db}" >/dev/null
    "${script_dir}/test_kdf.sh" "${db}"
    ;;
  set)
    entry="${2:-}"
    [[ -n "${entry}" ]] || die "usage: keepass_db.sh set GROUP/ENTRY [-]"
    [[ -e "${db}" ]] || die "${db} does not exist. Run: mise run db_create"
    password="${FNOX_KEEPASS_PASSWORD:-}"
    [[ -n "${password}" ]] || password="$(ask "Master password for ${db}: ")"
    printf '%s\n' "${password}" | keepassxcr ls "${db}" >/dev/null 2>&1 || die "Cannot open ${db}. Check the master password."
    if [[ "${3:-}" == "-" ]]; then
      value="$(cat)"
    else
      value="$(ask "New value for ${entry}: ")"
    fi
    [[ -n "${value}" && "${value}" != *$'\n'* ]] || die "The value must be one line that is not empty."
    if printf '%s\n' "${password}" | keepassxcr show "${db}" "${entry}" >/dev/null 2>&1; then
      printf '%s\n%s\n' "${password}" "${value}" | keepassxcr edit -p "${db}" "${entry}" >/dev/null
      printf 'Updated %s\n' "${entry}"
    else
      group="${entry%/*}"
      if [[ "${group}" != "${entry}" ]]; then
        printf '%s\n' "${password}" | keepassxcr mkdir "${db}" "${group}" >/dev/null
      fi
      printf '%s\n%s\n' "${password}" "${value}" | keepassxcr add -p "${db}" "${entry}" >/dev/null
      printf 'Added %s\n' "${entry}"
    fi
    ;;
  *)
    die "usage: keepass_db.sh path | create | set GROUP/ENTRY [-]"
    ;;
esac
