#!/usr/bin/env bash
set -euo pipefail

min_memory_mib=64
min_iterations=3

script_dir="$(dirname "$(realpath "${BASH_SOURCE[0]}")")"
db="${1:-$("${script_dir}/keepass_db.sh" path)}"

fail() {
  printf 'FAIL %s: %s\n' "${db}" "$*" >&2
  printf 'Create the database with: mise run db_create. See "Setup" in README.md.\n' >&2
  exit 1
}

le() {
  local h="$1" out="" i
  for ((i = ${#h} - 2; i >= 0; i -= 2)); do out+="${h:i:2}"; done
  printf '%d' "$((16#${out}))"
}

if [[ ! -e "${db}" ]]; then
  printf 'SKIP %s: no database yet\n' "${db}"
  exit 0
fi

hex="$(xxd -p -l 65536 "${db}" | tr -d '\n')" # the outer header is not encrypted, so no password is needed
[[ "${hex:0:16}" == "03d9a29a67fb4bb5" ]] || fail "not a KDBX file"
[[ "$(le "${hex:20:4}")" == "4" ]] || fail "not KDBX 4, so the key derivation is AES-KDF and fnox cannot save the file"

pos=24
kdf=""
while ((pos + 10 <= ${#hex})); do
  id=$((16#${hex:pos:2}))
  len="$(le "${hex:pos+2:8}")"
  ((id == 11)) && kdf="${hex:pos+10:len*2}"
  pos=$((pos + 10 + len * 2))
  ((id == 0)) && break
done
[[ -n "${kdf}" ]] || fail "no key derivation parameters in the header"

uuid="" iterations=0 memory=0 parallelism=0
pos=4
while ((pos + 2 <= ${#kdf})); do
  ((16#${kdf:pos:2} == 0)) && break
  key_len="$(le "${kdf:pos+2:8}")"
  key="$(printf '%s' "${kdf:pos+10:key_len*2}" | xxd -r -p)"
  pos=$((pos + 10 + key_len * 2))
  value_len="$(le "${kdf:pos:8}")"
  value="${kdf:pos+8:value_len*2}"
  pos=$((pos + 8 + value_len * 2))
  case "${key}" in
    \$UUID) uuid="${value}" ;;
    I) iterations="$(le "${value}")" ;;
    M) memory="$(le "${value}")" ;;
    P) parallelism="$(le "${value}")" ;;
  esac
done

case "${uuid}" in
  ef636ddf8c29444b91f7a9a403e30a0c) name="Argon2d" ;;
  9e298b1956db4773b23dfc3ec6f0a1e6) name="Argon2id" ;;
  c9d9f39a628a4460bf740d08c18a4fea) fail "the key derivation is AES-KDF, which is not memory-hard" ;;
  *) fail "unknown key derivation function ${uuid}" ;;
esac

memory_mib=$((memory / 1048576))
found="${name}, ${memory_mib} MiB, ${iterations} iterations, parallelism ${parallelism}"
((memory_mib >= min_memory_mib)) || fail "${found}. Memory must be ${min_memory_mib} MiB or more"
((iterations >= min_iterations)) || fail "${found}. Iterations must be ${min_iterations} or more"
printf 'OK %s: %s\n' "${db}" "${found}"
