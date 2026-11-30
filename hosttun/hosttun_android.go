// Copyright (c) Tailscale Inc & AUTHORS
// SPDX-License-Identifier: BSD-3-Clause

//go:build android

package hosttun

import (
	"errors"
	"fmt"
	"os"
	"sync"

	"github.com/tailscale/wireguard-go/tun"
	"golang.org/x/sys/unix"
	"tailscale.com/types/logger"
)

// androidMTU is the interface MTU of an Android VpnService descriptor.
// Android clamps larger values on cellular links, so use the conservative
// value Tailscale uses on Android.
const androidMTU = 1280

// AndroidConfigurer applies a Config to the VpnService behind the descriptor:
// it sets addresses and routes on the builder and establishes a new interface.
// The new descriptor stays valid because Android keeps it open until the
// previous interface is closed.
type AndroidConfigurer func(Config) error

// NewAndroidHost wraps a VpnService file descriptor as a Host.
// apply is called with each normalized config; it must configure the
// VpnService builder and establish the interface.
func NewAndroidHost(fd int, name string, logf logger.Logf, apply AndroidConfigurer) (Host, error) {
	if fd < 0 {
		return nil, errors.New("hosttun: invalid VpnService descriptor")
	}
	if apply == nil {
		return nil, errors.New("hosttun: nil Android configurer")
	}
	file := os.NewFile(uintptr(fd), name)
	dev, err := tun.CreateTUNFromFile(file, androidMTU)
	if err != nil {
		file.Close()
		return nil, err
	}
	return &androidHost{dev: dev, fd: fd, name: name, logf: logf, apply: apply}, nil
}

// SetDescriptor installs the descriptor of a freshly established VpnService
// interface in place of the one this host was created with. VpnService only
// accepts addresses and routes before establish, so the host has to keep the
// old descriptor number alive and retarget it: dup2 closes the old interface
// and points the same number at the new one, which keeps the device wrapper
// and every blocked read working.
//
// A caller of Establish must not close fd afterwards; SetDescriptor owns it.
func (h *androidHost) SetDescriptor(fd int) error {
	if fd < 0 {
		return errors.New("hosttun: invalid VpnService descriptor")
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return errors.New("hosttun: host is closed")
	}
	if fd == h.fd {
		return nil
	}
	if err := unix.Dup2(fd, h.fd); err != nil {
		return fmt.Errorf("hosttun: dup2 descriptor: %w", err)
	}
	if err := unix.Close(fd); err != nil {
		h.logf("hosttun: closing duplicate descriptor: %v", err)
	}
	return nil
}

// Open is not supported on Android; a VpnService descriptor is required.
func Open(OpenConfig) (Host, error) {
	return nil, errors.New("hosttun: Android needs NewAndroidHost with a VpnService descriptor")
}

type androidHost struct {
	dev   tun.Device
	fd    int
	name  string
	logf  logger.Logf
	apply AndroidConfigurer

	mu     sync.Mutex
	config Config
	closed bool
}

func (h *androidHost) Device() tun.Device { return h.dev }
func (h *androidHost) Name() string       { return h.name }

func (h *androidHost) Configure(cfg Config) error {
	if _, _, err := normalizeConfig(cfg); err != nil {
		return err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return errors.New("hosttun: host is closed")
	}
	if err := h.apply(cfg); err != nil {
		h.logf("hosttun: applying Android config: %v", err)
		return err
	}
	h.config = cfg
	return nil
}

func (h *androidHost) Close() error {
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return nil
	}
	h.closed = true
	h.mu.Unlock()
	// The VpnService closes its descriptor; closing the device would close
	// a descriptor Android still owns.
	return nil
}
