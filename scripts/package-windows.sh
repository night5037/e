#!/usr/bin/env bash
set -euo pipefail

version=$(sed -n 's/^const Version = "\([0-9.]*\)"$/v\1/p' internal/app/app.go)
if [[ ! "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo "Missing or invalid app version" >&2
  exit 1
fi
if [[ ${GITHUB_REF_TYPE:-} == tag && ${GITHUB_REF_NAME:-} != "$version" ]]; then
  echo "The release tag must match $version" >&2
  exit 1
fi

out=${1:?Pass a new output directory}
mkdir "$out"
export GOOS=windows GOARCH=amd64 CGO_ENABLED=0
build_gui() {
  go build -trimpath -buildvcs=false -ldflags="-H=windowsgui" -o "$out/$1" "./cmd/$2"
}
build_gui "RageGPT-$version.exe" ragebot
build_gui RageGPT-SignIn.exe ragesignin
go build -trimpath -buildvcs=false -o "$out/RageGPT-Images.exe" ./cmd/rageimages
cp docs/images/{CHATTERINO.md,SHAREX.md,RageGPT.sxcu} "$out/"
cp STEP_BY_STEP.txt COMMANDS.txt "$out/"
{
  echo "RageGPT $version | Windows x64"
  echo "Source revision ${GITHUB_SHA:-local}"
  echo "Extract each version into a separate folder. Quit before switching versions."
  echo "Keep the previous folder and a separate copy of your settings and channel files."
  echo "See STEP_BY_STEP.txt for rollback instructions."
  echo
  echo "Embedded project migration checksums (PostgreSQL development tools only)"
  sha256sum internal/storage/migrations/*.sql
} > "$out/RELEASE.txt"
(
  cd "$out"
  sha256sum ./*.exe ./*.txt ./*.md ./*.sxcu > SHA256SUMS
  sha256sum --check SHA256SUMS
)
if [[ -n ${GITHUB_OUTPUT:-} ]]; then
  echo "version=$version" >> "$GITHUB_OUTPUT"
fi
