#!/usr/bin/env bash
set -euo pipefail

account="$1"
base="/subete/rutas"
arn_prefix="arn:aws:ssm:${AWS_REGION}:$account:parameter"
container="$(cat)"
secret_refs='[]'
secret_versions='{}'

require_config() {
  local key
  for key in "$@"; do
    if [[ -z "${!key:-}" ]]; then
      echo "::error::Falta configurar $key en production-runtime." >&2
      exit 1
    fi
  done
}

sync_secret() {
  local key="$1" path="$base/$2" value="${!1}" previous version=""
  if previous="$(aws ssm get-parameter --name "$path" --with-decryption \
      --query Parameter --output json 2>&1)"; then
    if SSM_INPUT_VALUE="$value" jq -e '.Value == env.SSM_INPUT_VALUE' <<< "$previous" >/dev/null; then
      version="$(jq -er '.Version' <<< "$previous")"
    fi
  elif [[ "$previous" != *ParameterNotFound* ]]; then
    echo "::error::No se pudo leer el parámetro $path." >&2
    return 1
  fi

  if [[ -z "${version:-}" ]]; then
    version="$(
      umask 077
      input="$(mktemp)"
      trap 'rm -f -- "$input"' EXIT
      SSM_INPUT_VALUE="$value" jq -n --arg path "$path" \
        '{Name:$path, Value:env.SSM_INPUT_VALUE, Type:"SecureString", Overwrite:true}' > "$input"
      aws ssm put-parameter --cli-input-json "file://$input" --query Version --output text
    )"
  fi
  [[ "$version" =~ ^[1-9][0-9]*$ ]]
  secret_refs="$(jq -c --arg key "$key" --arg arn "$arn_prefix$path" \
    '. + [{name:$key,valueFrom:$arn}]' <<< "$secret_refs")"
  secret_versions="$(jq -c --arg key "$key" --arg version "$version" \
    '. + {($key):$version}' <<< "$secret_versions")"
}

managed_env=(HTTP_ADDR MID_URL MONGODB_DB CORS_ORIGINS GATEWAY_URL MID_CLIENT_ID)
managed_secrets=(GATEWAY_SECRET MONGODB_URI MID_CLIENT_SECRET)
require_config HTTP_ADDR MONGODB_DB GATEWAY_SECRET MONGODB_URI GATEWAY_URL MID_CLIENT_ID MID_CLIENT_SECRET
# Retira la variable del contenedor al migrar revisiones antiguas.
unset MID_URL

sync_secret GATEWAY_SECRET gateway-secret
sync_secret MONGODB_URI mongodb-uri
sync_secret MID_CLIENT_SECRET crud-mid-client-secret

env_keys="$(jq -cn --args '$ARGS.positional' "${managed_env[@]}" SSM_PARAMETER_VERSIONS)"
secret_keys="$(jq -cn --args '$ARGS.positional' "${managed_secrets[@]}")"

# La versión se guarda como metadato no sensible para desplegar también una rotación
# cuando el digest de la imagen se mantiene.
jq -ce --argjson env_keys "$env_keys" --argjson secret_keys "$secret_keys" \
  --argjson refs "$secret_refs" --arg versions "$secret_versions" '
  .environment = (
    [(.environment // [])[] | select(.name as $name | $env_keys | index($name) | not)]
    + [$env_keys[] as $name | env[$name] | select(. != null and . != "") | {name:$name,value:.}]
    + [{name:"SSM_PARAMETER_VERSIONS",value:$versions}]
    | sort_by(.name)
  )
  | .secrets = (
    [(.secrets // [])[] | select(.name as $name | $secret_keys | index($name) | not)]
    + $refs | sort_by(.name)
  )' <<< "$container"
