// Copyright (c) Tailscale Inc & AUTHORS
// SPDX-License-Identifier: BSD-3-Clause

//go:build android

package hosttun

import (
	"errors"
	"os"
	"sync"

	"github.com/tailscale/wireguard-go/tun"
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
	return &androidHost{dev: dev, name: name, logf: logf, apply: apply}, nil
}

// Open is not supported on Android; a VpnService descriptor is required.
func Open(OpenConfig) (Host, error) {
	return nil, errors.New("hosttun: Android needs NewAndroidHost with a VpnService descriptor")
}

type androidHost struct {
	dev   tun.Device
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
