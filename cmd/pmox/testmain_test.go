package main

import (
	"context"
	"os"
	"testing"

	"github.com/eugenetaranov/pmox/internal/pveclient"
	"github.com/eugenetaranov/pmox/internal/vmwait"
)

// TestMain keeps the tests off the network: VMs are reached at the
// address their config prefers, without dialing it.
func TestMain(m *testing.M) {
	guestAddrFn = func(_ context.Context, ifaces []pveclient.AgentIface, preferOverlay bool) string {
		return vmwait.PickGuestIPv4(ifaces, preferOverlay)
	}
	os.Exit(m.Run())
}
