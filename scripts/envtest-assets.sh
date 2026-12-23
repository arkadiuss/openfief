#!/usr/bin/env bash
# Installs the Kubernetes API server and etcd that the operator's envtest suite runs against
# (internal/plugins/operator), from controller-tools' envtest releases, checked against pinned SHA-512 sums.
# Run once by `task tools`; tests then run offline with KUBEBUILDER_ASSETS pointing at the result.
# Usage: envtest-assets.sh <kubernetes version, e.g. 1.37.0> <directory>; installs into <directory>/<version>.
# The sums come from controller-tools' envtest-releases.yaml; bump them together with ENVTEST_K8S_VERSION.
set -euo pipefail

version="${1:?kubernetes version}"
dir="${2:?install directory}"

platform="$(go env GOOS)-$(go env GOARCH)"
# The pinned SHA-512 of the envtest archive for this platform.
case "$version/$platform" in
1.37.0/linux-amd64) want=1d1c453633b72c161a5d5a886cde7ac850be1a2ac796a9e1d4ffacacc64868295bdd2d57aa66cd0c158f5ce510f5dfe3fbc61ac21bd3dcfb875bd70658aa663a ;;
1.37.0/linux-arm64) want=ae6a670502988200b0131c943758cfd3d3a58cf4e6247ef7f0e6a6467f1cd9a333c802e86101f0446b1b92a0e327387224e1e44fe1a4693da0929c6e529cfe9a ;;
1.37.0/darwin-amd64) want=19a2a5376a8aa57a7b25ec5198834db29bf2ba0d6ff572d7f45ba683b13fb14c3ebec8069e92db66c39f1c7a9cff1bc2be879e2aacdc9fa8b8a7e861959bdf7b ;;
1.37.0/darwin-arm64) want=fb38cfacdd71b5e97a4d4cceac861af5f55069cf783f0e49cf181bfc32eb3e557c2091a534dc5d38f1b92c5ba142bc1979f215a5385b3630ea6a661be6fa161b ;;
*)
  echo "envtest-assets: no pinned checksum for envtest $version on $platform" >&2
  exit 1
  ;;
esac
archive="envtest-v${version}-${platform}.tar.gz"
url="https://github.com/kubernetes-sigs/controller-tools/releases/download/envtest-v${version}/${archive}"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
bash "$(dirname "$0")/retry.sh" curl -fsSL -o "$tmp/$archive" "$url"
if command -v sha512sum >/dev/null; then
  got="$(sha512sum "$tmp/$archive" | cut -d' ' -f1)"
else
  got="$(shasum -a 512 "$tmp/$archive" | cut -d' ' -f1)"
fi
if [ "$got" != "$want" ]; then
  echo "envtest-assets: $archive: SHA-512 $got does not match the pinned $want" >&2
  exit 1
fi

mkdir -p "$tmp/out"
tar -xzf "$tmp/$archive" -C "$tmp/out"
rm -rf "${dir:?}/$version"
mkdir -p "$dir"
mv "$tmp/out/controller-tools/envtest" "$dir/$version"
echo "envtest $version installed in $dir/$version"
