#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

if ! command -v grpcurl >/dev/null 2>&1; then
  echo "grpcurl is required but not found in PATH"
  exit 1
fi

if [[ -f .env ]]; then
  set -a
  # shellcheck disable=SC1091
  source .env
  set +a
fi

: "${SERVICE_TOKEN:?SERVICE_TOKEN required (set in .env or env)}"

GRPC_HOST="${GRPC_HOST:-localhost:50051}"
PROTO_DIR="${PROTO_DIR:-./proto}"
PROTO_FILE="${PROTO_FILE:-sso.proto}"

EMAIL="alex_$(date +%s)@example.com"
PASSWORD="qwerty123"
NAME="Alex"

call_grpc() {
  local method="$1"
  local payload="$2"

  grpcurl -plaintext \
    -import-path "$PROTO_DIR" \
    -proto "$PROTO_FILE" \
    -H "x-service-token: ${SERVICE_TOKEN}" \
    -d "$payload" \
    "$GRPC_HOST" "$method"
}

extract_json_string() {
  local key="$1"
  local json="$2"

  echo "$json" | tr -d '\n' | sed -n "s/.*\"$key\"[[:space:]]*:[[:space:]]*\"\([^\"]*\)\".*/\1/p"
}

echo "[1/6] Register: $EMAIL"
REGISTER_RESP="$(call_grpc 'sso.Auth/Register' "{\"name\":\"$NAME\",\"email\":\"$EMAIL\",\"password\":\"$PASSWORD\"}")"
echo "$REGISTER_RESP"

echo "[2/6] Login"
LOGIN_RESP="$(call_grpc 'sso.Auth/Login' "{\"email\":\"$EMAIL\",\"password\":\"$PASSWORD\"}")"
echo "$LOGIN_RESP"

ACCESS_TOKEN="$(extract_json_string 'accessToken' "$LOGIN_RESP")"
REFRESH_TOKEN="$(extract_json_string 'refreshToken' "$LOGIN_RESP")"

if [[ -z "$ACCESS_TOKEN" || -z "$REFRESH_TOKEN" ]]; then
  echo "failed to parse access/refresh token from Login response"
  exit 1
fi

echo "[3/6] ValidateToken"
VALIDATE_RESP="$(call_grpc 'sso.Auth/ValidateToken' "{\"access_token\":\"$ACCESS_TOKEN\"}")"
echo "$VALIDATE_RESP"

echo "[4/6] RefreshTokens"
REFRESH_RESP="$(call_grpc 'sso.Auth/RefreshTokens' "{\"refresh_token\":\"$REFRESH_TOKEN\"}")"
echo "$REFRESH_RESP"

NEW_REFRESH_TOKEN="$(extract_json_string 'refreshToken' "$REFRESH_RESP")"
if [[ -z "$NEW_REFRESH_TOKEN" ]]; then
  echo "failed to parse rotated refresh token"
  exit 1
fi

echo "[5/6] Logout"
LOGOUT_RESP="$(call_grpc 'sso.Auth/Logout' "{\"refresh_token\":\"$NEW_REFRESH_TOKEN\"}")"
echo "$LOGOUT_RESP"

echo "[6/6] Reuse refresh after logout (expected: Unauthenticated)"
set +e
REUSE_RESP="$(call_grpc 'sso.Auth/RefreshTokens' "{\"refresh_token\":\"$NEW_REFRESH_TOKEN\"}" 2>&1)"
REUSE_CODE=$?
set -e

echo "$REUSE_RESP"

if [[ $REUSE_CODE -eq 0 ]]; then
  echo "expected refresh token reuse to fail, but call succeeded"
  exit 1
fi

if ! echo "$REUSE_RESP" | grep -q "Unauthenticated"; then
  echo "expected Unauthenticated error, got different response"
  exit 1
fi

echo "SMOKE OK"
