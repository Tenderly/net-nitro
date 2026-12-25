// Copyright 2026, Offchain Labs, Inc.
// For license information, see https://github.com/OffchainLabs/nitro/blob/master/LICENSE.md

package systest

import (
	"encoding/json"
	"testing"

	"github.com/tenderly/net-nitro/go-ethereum/core/tracing"
	"github.com/tenderly/net-nitro/go-ethereum/eth/tracers"

	"github.com/tenderly/net-nitro/execution/gethexec"
)

// liveTracer builds the live tracer cfg.VmTrace names, or returns nil when it names none.
func liveTracer(t *testing.T, cfg *gethexec.Config) *tracing.Hooks {
	t.Helper()
	if cfg.VmTrace.TracerName == "" {
		return nil
	}
	tracer, err := tracers.LiveDirectory.New(cfg.VmTrace.TracerName, json.RawMessage(cfg.VmTrace.JSONConfig))
	if err != nil {
		t.Fatalf("live tracer %q: %v", cfg.VmTrace.TracerName, err)
	}
	return tracer
}
