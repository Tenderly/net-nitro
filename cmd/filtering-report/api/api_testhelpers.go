// Copyright 2026, Offchain Labs, Inc.
// For license information, see https://github.com/OffchainLabs/nitro/blob/master/LICENSE.md

package api

import (
	"testing"

	"github.com/tenderly/net-nitro/go-ethereum/node"

	"github.com/tenderly/net-nitro/cmd/filtering-report/signer"
	"github.com/tenderly/net-nitro/cmd/genericconf"
	"github.com/tenderly/net-nitro/util/sqsclient"
)

func NewTestStack(t testing.TB, queueClient sqsclient.QueueClient, filterSetReporterConfig *genericconf.HTTPClientConfig, sgn *signer.Signer) *node.Node {
	t.Helper()
	stackConfig := DefaultStackConfig
	stackConfig.HTTPHost = "127.0.0.1"
	stackConfig.HTTPPort = 0
	stackConfig.WSHost = "127.0.0.1"
	stackConfig.WSPort = 0
	stack, err := NewStack(&stackConfig, queueClient, filterSetReporterConfig, sgn)
	if err != nil {
		t.Fatal(err)
	}
	if err := stack.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := stack.Close(); err != nil {
			t.Error(err)
		}
	})
	return stack
}
