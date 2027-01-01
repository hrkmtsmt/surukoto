#!/bin/sh
# Installs the latest surukoto from GitHub Releases.
#
#   SURUKOTO_INSTALL_DIR  where to put suru (default: ~/.local/bin)
#   SURUKOTO_BASE_URL     where to download from; CI points it at a local build
set -eu

fail() {
	echo "Error: $1" >&2
	exit 1
}

detect_os() {
	case "$(uname -s)" in
	Darwin) echo darwin ;;
	Linux) echo linux ;;
	*) fail "unsupported OS: $(uname -s)" ;;
	esac
}

detect_arch() {
	case "$(uname -m)" in
	x86_64 | amd64) echo amd64 ;;
	arm64 | aarch64) echo arm64 ;;
	*) fail "unsupported CPU: $(uname -m)" ;;
	esac
}

download() {
	curl -fsSL -o "$2" "$1" || fail "could not download $1"
}

# Linux has sha256sum, macOS has shasum.
sha256() {
	if command -v sha256sum >/dev/null; then
		sha256sum "$1"
	else
		shasum -a 256 "$1"
	fi | awk '{ print $1 }'
}

clean_up() {
	rm -f "$tmp/$archive" "$tmp/checksums.txt" "$tmp/suru"
	rmdir "$tmp"
}

# Everything runs from here, so a script cut off while downloading does nothing.
main() {
	os=$(detect_os)
	arch=$(detect_arch)
	archive="surukoto_${os}_${arch}.tar.gz"
	url="${SURUKOTO_BASE_URL:-https://github.com/hrkmtsmt/surukoto/releases/latest/download}"
	dir="${SURUKOTO_INSTALL_DIR:-$HOME/.local/bin}"
	tmp=$(mktemp -d)
	trap clean_up EXIT

	download "$url/$archive" "$tmp/$archive"
	download "$url/checksums.txt" "$tmp/checksums.txt"
	expected=$(awk -v name="$archive" '$2 == name { print $1 }' "$tmp/checksums.txt")

	if [ -z "$expected" ] || [ "$expected" != "$(sha256 "$tmp/$archive")" ]; then
		fail "checksum does not match: $archive"
	fi

	tar -xzf "$tmp/$archive" -C "$tmp" suru
	mkdir -p "$dir"
	mv -f "$tmp/suru" "$dir/suru"
	echo "Installed surukoto to $dir/suru"

	case ":$PATH:" in
	*":$dir:"*) ;;
	*) echo "$dir is not in your PATH. Add it to run suru by name." ;;
	esac
}

main
