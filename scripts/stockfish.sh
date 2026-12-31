#!/bin/sh
# Downloads Stockfish for Linux: stockfish.sh <amd64|arm64> <folder>
# For a new version, change the version and both checksums.
set -eu
version=sf_19
case "$1" in
  amd64) name=x86-64 sum=9defc0d4e55d49c65a6d042f3e571a39fcea499ade6dbe741b53b8c65e03611f ;;
  arm64) name=arm64 sum=fe26cfd1d9db4c8af3d21e24d9ff34cacb31c1f940085a7583da11796f2bac01 ;;
  *) echo "no Stockfish for $1" >&2 && exit 1 ;;
esac
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
url="https://github.com/official-stockfish/Stockfish/releases/download/$version/stockfish-linux-$name-universal.tar.gz"
for try in 1 2 3 4 5; do # 80 MB; a broken download goes on where it stopped
  wget -qcO "$tmp/stockfish.tar.gz" "$url" && break
  sleep "$try"
done
echo "$sum  $tmp/stockfish.tar.gz" | sha256sum -c - >&2
tar -xzf "$tmp/stockfish.tar.gz" -C "$tmp"
mkdir -p "$2"
mv "$tmp/stockfish/stockfish-linux-$name-universal" "$2/stockfish"
mv "$tmp/stockfish/Copying.txt" "$2/COPYING"
echo "https://github.com/official-stockfish/Stockfish/tree/$version" > "$2/SOURCE"
