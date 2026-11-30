//go:build ((linux && !android) || (darwin && !ios) || freebsd || openbsd || plan9) && !ts_omit_ssh

package daemon

// Register Tailscale's SSH server and related LocalBackend hooks.
import _ "tailscale.com/feature/ssh"
