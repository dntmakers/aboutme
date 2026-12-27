#!/usr/bin/env bash
set -euo pipefail

usage() {
  echo "usage: check-store-build.sh mobile-vX.Y.Z [flutter build arguments]" >&2
  exit 2
}

fail() {
  echo "check-store-build: $1" >&2
  failed=1
}

[ "$#" -ge 1 ] || usage
tag=$1
shift
[[ $tag =~ ^mobile-v[0-9]+\.[0-9]+\.[0-9]+$ ]] || usage

app=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
root=$(git -C "$app" rev-parse --show-toplevel)
identifier=vn.aboutme.app
origin=https://aboutme.vn
failed=0

version=$(sed -n 's/^version:[[:space:]]*//p' "$app/pubspec.yaml")
if [[ ! $version =~ ^([0-9]+\.[0-9]+\.[0-9]+)\+([0-9]+)$ ]]; then
  fail "pubspec.yaml version is not X.Y.Z+BUILD: $version"
elif [ "mobile-v${BASH_REMATCH[1]}" != "$tag" ]; then
  fail "pubspec.yaml version ${BASH_REMATCH[1]} does not match $tag"
elif [ "${BASH_REMATCH[2]}" -lt 1 ]; then
  fail "the build number must be 1 or more"
fi

android=$(sed -n 's/^[[:space:]]*applicationId = "\(.*\)"$/\1/p' \
  "$app/android/app/build.gradle.kts")
[ "$android" = "$identifier" ] ||
  fail "the Android application ID is '$android', not $identifier"

if ! grep -q "PRODUCT_BUNDLE_IDENTIFIER = $identifier;" \
  "$app/ios/Runner.xcodeproj/project.pbxproj"; then
  fail "the iOS bundle identifier $identifier is missing"
fi

check_origin() {
  [ "$1" = "$origin" ] || fail "$2 sets ABOUTME_ORIGIN to '$1', not $origin"
}

check_origin "$(tr -d '\n' <"$app/lib/app/config.dart" |
  sed -n "s/.*'ABOUTME_ORIGIN',[[:space:]]*defaultValue:[[:space:]]*'\([^']*\)'.*/\1/p")" \
  "lib/app/config.dart"

for argument in "$@"; do
  case $argument in
    *ABOUTME_ORIGIN=*) check_origin "${argument#*ABOUTME_ORIGIN=}" "a build argument" ;;
    --dart-define-from-file*) fail "pass each value with --dart-define, not a file" ;;
  esac
done

generated=$app/ios/Flutter/Generated.xcconfig
if [ -f "$generated" ]; then
  while IFS= read -r define; do
    value=$(printf '%s' "$define" | base64 --decode)
    case $value in
      ABOUTME_ORIGIN=*) check_origin "${value#ABOUTME_ORIGIN=}" "ios/Flutter/Generated.xcconfig" ;;
    esac
  done < <(sed -n 's/^DART_DEFINES=//p' "$generated" | tr ',' '\n')
fi

[ -z "$(git -C "$root" status --porcelain)" ] ||
  fail "the working tree has changes"

tagged=$(git -C "$root" rev-parse --verify --quiet "refs/tags/$tag^{commit}" || true)
if [ -z "$tagged" ]; then
  fail "the tag $tag does not exist here"
elif [ "$tagged" != "$(git -C "$root" rev-parse HEAD)" ]; then
  fail "HEAD is not the commit of $tag"
fi

keys=$(git -C "$app" ls-files -- \
  '*.jks' '*.keystore' '*.p8' '*.p12' '*.pem' '*.mobileprovision' \
  '*key.properties' '*Signing.xcconfig')
[ -z "$keys" ] || fail "key files are tracked: $keys"

[ "$failed" -eq 0 ] || exit 1
echo "check-store-build: $tag is ready to build"
