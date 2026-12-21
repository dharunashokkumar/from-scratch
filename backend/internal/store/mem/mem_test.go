package mem_test

import (
	"testing"

	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store/mem"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store/storetest"
)

func TestConformance(t *testing.T) {
	storetest.Run(t, func(t *testing.T) store.Store { return mem.New() })
}

func TestDeviceTransitionOK(t *testing.T) {
	ok := [][2]store.DeviceStatus{
		{store.DevicePending, store.DeviceApproved},
		{store.DevicePending, store.DeviceDenied},
		{store.DeviceApproved, store.DeviceConsumed},
	}
	for _, p := range ok {
		if !mem.DeviceTransitionOK(p[0], p[1]) {
			t.Errorf("%s -> %s should be allowed", p[0], p[1])
		}
	}
	if mem.DeviceTransitionOK(store.DeviceConsumed, store.DeviceApproved) {
		t.Error("consumed -> approved allowed")
	}
}
