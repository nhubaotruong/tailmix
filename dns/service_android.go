// Copyright (c) Tailscale Inc & AUTHORS
// SPDX-License-Identifier: BSD-3-Clause

//go:build android

package dns

import (
	"tailscale.com/control/controlknobs"
	"tailscale.com/health"
	tailscaledns "tailscale.com/net/dns"
	"tailscale.com/types/logger"
	"tailscale.com/util/eventbus"
)

const platformGOOS = "android"

// Android has no per-app resolver configuration a VpnService can install:
// DNS reaches the tunnel because the app routes it into the interface.
const defaultRouteIsMatchDomain = true

func platformOSConfigurator(configurator tailscaledns.OSConfigurator) tailscaledns.OSConfigurator {
	return configurator
}

// newOSConfigurator returns Android's no-op OS configurator. The daemon owns
// port 53 inside its own interface, so no system resolver is changed.
func newOSConfigurator(logf logger.Logf, healthTracker *health.Tracker, bus *eventbus.Bus, knobs *controlknobs.Knobs, tunName string) (tailscaledns.OSConfigurator, error) {
	return androidConfigurator{}, nil
}

type androidConfigurator struct{}

func (androidConfigurator) SetDNS(tailscaledns.OSConfig) error { return nil }

func (androidConfigurator) SupportsSplitDNS() bool { return true }

func (androidConfigurator) GetBaseConfig() (tailscaledns.OSConfig, error) {
	return tailscaledns.OSConfig{}, tailscaledns.ErrGetBaseConfigNoResolvers
}

func (androidConfigurator) Close() error { return nil }
