#!/bin/sh
# Installs the latest ccx release for Linux.
# Set CCX_INSTALL_DIR to change the target folder (default: ~/.local/bin).
set -eu

main() {
	dir="${CCX_INSTALL_DIR:-$HOME/.local/bin}"
	base="https://github.com/sushmoyr/ccx/releases/latest/download"

	[ "$(uname -s)" = Linux ] || fail "this script is for Linux; see the README for Windows"
	case "$(uname -m)" in
		x86_64 | amd64) asset=ccx_linux_amd64 ;;
		aarch64 | arm64) asset=ccx_linux_arm64 ;;
		*) fail "no build for $(uname -m); install with Go instead" ;;
	esac

	tmp="$(mktemp -d)"
	trap 'rm -rf "$tmp"' EXIT
	curl -fsSL -o "$tmp/$asset" "$base/$asset"
	curl -fsSL -o "$tmp/checksums.txt" "$base/checksums.txt"
	(cd "$tmp" && grep " $asset\$" checksums.txt | sha256sum -c - >/dev/null) || fail "checksum mismatch"

	mkdir -p "$dir"
	install -m 755 "$tmp/$asset" "$dir/ccx"
	echo "Installed $dir/ccx"
	case ":$PATH:" in
		*":$dir:"*) ;;
		*) echo "$dir is not in your PATH. Add this to your shell profile:"
			echo "  export PATH=\"$dir:\$PATH\"" ;;
	esac
}

fail() {
	echo "install: $1" >&2
	exit 1
}

main
