#!/usr/bin/env bash
# Builds the static Rust library and copies it to lib/<goos>_<goarch>/.
# Usage: scripts/build-lib.sh [rust-target]   (default: the host target)
# Cross targets work from any host, e.g. aarch64-unknown-linux-gnu, aarch64-apple-darwin.
set -euo pipefail
cd "$(dirname "$0")/.."
git submodule update --init --recursive

target="${1:-$(rustc -vV | sed -n 's/^host: //p')}"
case "$target" in
  x86_64-unknown-linux-*)  dir=linux_amd64 ;;
  aarch64-unknown-linux-*) dir=linux_arm64 ;;
  x86_64-apple-darwin)     dir=darwin_amd64 ;;
  aarch64-apple-darwin)    dir=darwin_arm64 ;;
  *) echo "unsupported target $target" >&2; exit 1 ;;
esac

host="$(rustc -vV | sed -n 's/^host: //p')"
# A static library is never linked here, so any target builds on any host with just the target's
# std (no cross linker, no SDK): `rustup target add` is all it takes.
[ "$target" = "$host" ] || rustup target add "$target"
cargo build --release -p twig-ffi --target "$target"
mkdir -p "lib/$dir"
cp "target/$target/release/libtwig_ffi.a" "lib/$dir/"
echo "lib/$dir/libtwig_ffi.a ($(du -h "lib/$dir/libtwig_ffi.a" | cut -f1))"
