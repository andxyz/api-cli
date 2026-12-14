#!/usr/bin/env bash
set -euo pipefail

project_name="${1:-logbook}"
script_dir="$(dirname "$(realpath "${BASH_SOURCE[0]}")")"
api_key=""

if [[ -z "${api_key}" ]]; then
  api_key="$(fnox --config "${script_dir}/fnox.toml" get LINEAR_API_KEY)"
fi

hurl --secret "api_key=${api_key}" \
     --variable "project_name=${project_name}" \
     "${script_dir}/todos.hurl" \
     | jq '.data.issues.nodes | map(.identifier, .url)'
