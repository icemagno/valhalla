//go:build conformance_pending

package crc

// Quarantine (6.6): pre-existing divergences of the engine in DDM (clause 9) and in the handle
// lookups (clause 10) (TM-030).

import (
	"testing"

	"github.com/icemagno/valhalla/pkg/common"
)

// Clause: IEEE 1516.1-2010 9.2 (InvalidDimensionHandle in the createRegion throws clause)
// Target: Sprint 5
func TestVAL4Pending_CreateRegion_InvalidDimensionHandle(t *testing.T) {
	e := newClause9Env(t)
	e.a.expectException("9.2 unknown dimension", NativeMsgCreateRegion, common.FlagNativeSSZ,
		mustMarshal(t, common.CreateRegionPayload{Dimensions: []uint32{999999}}), common.ExcInvalidDimensionHandle)
}

// Clause: IEEE 1516.1-2010 10.30 (RegionNotCreatedByThisFederate in the setRangeBounds throws clause)
// Target: Sprint 5
func TestVAL4Pending_SetRangeBounds_RegionNotCreatedByThisFederate(t *testing.T) {
	e := newClause9Env(t)
	region := e.createRegion(t, e.a)
	e.b.expectException("10.30 region of another federate", NativeMsgSetRangeBounds, common.FlagNativeSSZ,
		mustMarshal(t, common.SetRangeBoundsPayload{RegionHandle: region, DimensionHandle: e.dim, LowerBound: 10, UpperBound: 20}),
		common.ExcRegionNotCreatedByThisFederate)
}

// Clause: IEEE 1516.1-2010 10.11 (InvalidObjectClassHandle in the getAttributeHandle throws clause)
// Target: Sprint 8
func TestVAL4Pending_GetAttributeHandle_InvalidObjectClassHandle(t *testing.T) {
	e := newClause9Env(t)
	e.a.expectException("10.11 unknown class", common.NativeMsgGetAttributeHandle, common.FlagNativeSSZ,
		mustMarshal(t, common.GetAttributeHandlePayload{ClassHandle: int32(undefinedObjectClass), AttributeName: "x"}),
		common.ExcInvalidObjectClassHandle)
}

// Clause: IEEE 1516.1-2010 10.17 (InvalidInteractionClassHandle in the getParameterHandle throws clause)
// Target: Sprint 8
func TestVAL4Pending_GetParameterHandle_InvalidInteractionClassHandle(t *testing.T) {
	e := newClause9Env(t)
	e.a.expectException("10.17 unknown interaction", common.NativeMsgGetParameterHandle, common.FlagNativeSSZ,
		mustMarshal(t, common.GetParameterHandlePayload{InteractionHandle: int32(undefinedInteractionClass), ParameterName: "p"}),
		common.ExcInvalidInteractionClassHandle)
}
