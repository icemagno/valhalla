package crc

// VAL4 error responses of DDM (clause 9), of the handle lookups of the support services (clause 10)
// and of the internal VAL4 messages handled in native_dispatch_ddm_omt.go (T0.4.0.7, TM-020, TM-030).

import (
	"encoding/binary"
	"testing"

	"github.com/icemagno/valhalla/pkg/common"
)

// Inline FOM: class A (attribute x), interaction I (parameter p) and dimension D.
const clause9FOM = `<objectModel>` +
	`<objects><objectClass><name>HLAobjectRoot</name><objectClass><name>A</name>` +
	`<attribute><name>x</name><dataType>HLAinteger32BE</dataType></attribute>` +
	`</objectClass></objectClass></objects>` +
	`<interactions><interactionClass><name>HLAinteractionRoot</name><interactionClass><name>I</name>` +
	`<parameter><name>p</name><dataType>HLAinteger32BE</dataType></parameter>` +
	`</interactionClass></interactionClass></interactions>` +
	`<dimensions><dimension><name>D</name><dataType>HLAinteger32BE</dataType><upperBound>100</upperBound></dimension></dimensions>` +
	`</objectModel>`

const clause9Federation = "Clause9Fed"

type clause9Env struct {
	srv   *Server
	a, b  *val4TestConn
	class common.ObjectClassHandle
	attrX common.AttributeHandle
	inter common.InteractionClassHandle
	dim   uint32
}

func newClause9Env(t *testing.T) *clause9Env {
	t.Helper()
	srv := newVAL4TestServer(t)
	a := dialVAL4Test(t, srv)
	a.expectType("4.5", NativeMsgCreateFederation,
		mustMarshal(t, common.FederationExecutionPayload{FederationName: clause9Federation, FOMModules: []string{clause9FOM}}), NativeMsgSuccessOK)
	a.expectType("4.9", NativeMsgJoin,
		mustMarshal(t, common.JoinFederationPayload{FederateName: "A", FederateType: "t", FederationName: clause9Federation}), NativeMsgJoinSuccess)
	b := dialVAL4Test(t, srv)
	b.expectType("4.9", NativeMsgJoin,
		mustMarshal(t, common.JoinFederationPayload{FederateName: "B", FederateType: "t", FederationName: clause9Federation}), NativeMsgJoinSuccess)
	fed, ok := srv.fedManager.GetFederation(clause9Federation)
	if !ok {
		t.Fatal("federation not found")
	}
	omt := fed.OMT()
	cls, ok := omt.GetObjectClassByName("A")
	if !ok {
		t.Fatal("class A not loaded")
	}
	x, err := omt.ResolveAttributeByName(cls.Handle, "x")
	if err != nil {
		t.Fatalf("attribute x: %v", err)
	}
	inter, err := omt.ResolveInteractionClass("I")
	if err != nil {
		t.Fatalf("interaction I: %v", err)
	}
	dim, ok := omt.GetDimensionByName("D")
	if !ok {
		t.Fatal("dimension D not loaded")
	}
	return &clause9Env{srv: srv, a: a, b: b, class: cls.Handle, attrX: x.Handle, inter: inter.Handle, dim: uint32(dim.Handle)}
}

func (e *clause9Env) notJoined(t *testing.T, clause string, msgType uint8, payload []byte, want common.ExceptionCode) {
	t.Helper()
	dialVAL4Test(t, e.srv).expectException(clause+" not joined", msgType, common.FlagNativeSSZ, payload, want)
}

// createRegion creates a region with dimension D owned by c and returns its handle.
func (e *clause9Env) createRegion(t *testing.T, c *val4TestConn) uint32 {
	t.Helper()
	hdr, body := c.request(NativeMsgCreateRegion, common.FlagNativeSSZ, mustMarshal(t, common.CreateRegionPayload{Dimensions: []uint32{e.dim}}))
	if hdr.MsgType != NativeMsgRegionCreated {
		t.Fatalf("9.2: response type %d", hdr.MsgType)
	}
	var resp common.CreateRegionResponsePayload
	if err := resp.UnmarshalBinary(body); err != nil {
		t.Fatalf("9.2: response payload: %v", err)
	}
	return resp.RegionHandle
}

// Clause: IEEE 1516.1-2010 9.2 (Create Region).
func TestVAL4Exceptions_CreateRegion(t *testing.T) {
	e := newClause9Env(t)
	ok := mustMarshal(t, common.CreateRegionPayload{Dimensions: []uint32{e.dim}})
	e.notJoined(t, "9.2", NativeMsgCreateRegion, ok, common.ExcFederateNotExecutionMember)
	e.a.expectException("9.2 malformed payload", NativeMsgCreateRegion, common.FlagNativeSSZ, malformedPayload, common.ExcRTIinternalError)
	e.createRegion(t, e.a)
}

// Clause: IEEE 1516.1-2010 10.30 (Set Range Bounds).
func TestVAL4Exceptions_SetRangeBounds(t *testing.T) {
	e := newClause9Env(t)
	region := e.createRegion(t, e.a)
	ok := mustMarshal(t, common.SetRangeBoundsPayload{RegionHandle: region, DimensionHandle: e.dim, LowerBound: 10, UpperBound: 20})
	e.notJoined(t, "10.30", NativeMsgSetRangeBounds, ok, common.ExcFederateNotExecutionMember)
	e.a.expectException("10.30 malformed payload", NativeMsgSetRangeBounds, common.FlagNativeSSZ, malformedPayload, common.ExcRTIinternalError)
	e.a.expectException("10.30 unknown region", NativeMsgSetRangeBounds, common.FlagNativeSSZ,
		mustMarshal(t, common.SetRangeBoundsPayload{RegionHandle: 999999, DimensionHandle: e.dim, LowerBound: 10, UpperBound: 20}), common.ExcInvalidRegion)
	e.a.expectException("10.30 lower above upper", NativeMsgSetRangeBounds, common.FlagNativeSSZ,
		mustMarshal(t, common.SetRangeBoundsPayload{RegionHandle: region, DimensionHandle: e.dim, LowerBound: 20, UpperBound: 10}), common.ExcInvalidRangeBound)
	e.a.expectType("10.30", NativeMsgSetRangeBounds, ok, NativeMsgSuccessOK)
}

// Internal VAL4 message that carries out 10.30 with metric coordinates (to be removed, matrix
// "Sobrando"): it uses the setRangeBounds throws clause (TM-030).
func TestVAL4Exceptions_SetMetricBounds(t *testing.T) {
	e := newClause9Env(t)
	region := e.createRegion(t, e.a)
	ok := mustMarshal(t, common.SetMetricBoundsPayload{RegionHandle: region, MinX: 0, MaxX: 1, MinY: 0, MaxY: 1, MinZ: 0, MaxZ: 1})
	e.notJoined(t, "metric bounds", NativeMsgSetMetricBounds, ok, common.ExcFederateNotExecutionMember)
	e.a.expectException("metric bounds malformed payload", NativeMsgSetMetricBounds, common.FlagNativeSSZ, malformedPayload, common.ExcRTIinternalError)
	e.a.expectException("metric bounds unknown region", NativeMsgSetMetricBounds, common.FlagNativeSSZ,
		mustMarshal(t, common.SetMetricBoundsPayload{RegionHandle: 999999, MaxX: 1, MaxY: 1, MaxZ: 1}), common.ExcInvalidRegion)
	e.a.expectType("metric bounds", NativeMsgSetMetricBounds, ok, NativeMsgSuccessOK)
}

// Clause: IEEE 1516.1-2010 9.8 (Subscribe Object Class Attributes With Regions).
func TestVAL4Exceptions_SubscribeObjectClassAttributesWithRegions(t *testing.T) {
	e := newClause9Env(t)
	region := e.createRegion(t, e.a)
	ok := mustMarshal(t, common.SubscribeWithRegionPayload{ObjectClass: uint32(e.class), Attributes: []uint32{uint32(e.attrX)}, RegionHandle: region})
	e.notJoined(t, "9.8", NativeMsgSubscribeWithRegion, ok, common.ExcFederateNotExecutionMember)
	e.a.expectException("9.8 malformed payload", NativeMsgSubscribeWithRegion, common.FlagNativeSSZ, malformedPayload, common.ExcRTIinternalError)
	e.a.expectException("9.8 unknown region", NativeMsgSubscribeWithRegion, common.FlagNativeSSZ,
		mustMarshal(t, common.SubscribeWithRegionPayload{ObjectClass: uint32(e.class), Attributes: []uint32{uint32(e.attrX)}, RegionHandle: 999999}), common.ExcInvalidRegion)
	e.a.expectException("9.8 undefined class", NativeMsgSubscribeWithRegion, common.FlagNativeSSZ,
		mustMarshal(t, common.SubscribeWithRegionPayload{ObjectClass: uint32(undefinedObjectClass), RegionHandle: region}), common.ExcObjectClassNotDefined)
	e.a.expectException("9.8 undefined attribute", NativeMsgSubscribeWithRegion, common.FlagNativeSSZ,
		mustMarshal(t, common.SubscribeWithRegionPayload{ObjectClass: uint32(e.class), Attributes: []uint32{uint32(undefinedAttribute)}, RegionHandle: region}), common.ExcAttributeNotDefined)
	e.a.expectType("9.8", NativeMsgSubscribeWithRegion, ok, NativeMsgSuccessOK)
}

// Internal VAL4 message that carries out 6.10 with a position (to be removed, matrix "Sobrando"): it
// uses the updateAttributeValues throws clause (TM-030).
func TestVAL4Exceptions_UpdateAttributesSpatial(t *testing.T) {
	e := newClause9Env(t)
	e.a.expectType("5.2", NativeMsgPublishObjectClass,
		mustMarshal(t, common.PublishObjectClassPayload{ClassHandle: e.class, AttributeHandles: []common.AttributeHandle{e.attrX}}), NativeMsgSuccessOK)
	hdr, body := e.a.request(NativeMsgRegisterObject, common.FlagNativeSSZ, mustMarshal(t, common.RegisterObjectInstancePayload{ClassHandle: e.class}))
	if hdr.MsgType != NativeMsgSuccessOK || len(body) != 4 {
		t.Fatalf("6.8: response type %d with %d bytes", hdr.MsgType, len(body))
	}
	obj := common.ObjectInstanceHandle(binary.LittleEndian.Uint32(body))
	ok := mustMarshal(t, common.UpdateAttributesSpatialPayload{ObjectHandle: obj, Attributes: map[common.AttributeHandle][]byte{e.attrX: {1}}})
	e.notJoined(t, "spatial update", NativeMsgUpdateAttributesSpatial, ok, common.ExcFederateNotExecutionMember)
	e.a.expectException("spatial update malformed payload", NativeMsgUpdateAttributesSpatial, common.FlagNativeSSZ, malformedPayload, common.ExcRTIinternalError)
	e.a.expectException("spatial update unknown object", NativeMsgUpdateAttributesSpatial, common.FlagNativeSSZ,
		mustMarshal(t, common.UpdateAttributesSpatialPayload{ObjectHandle: 999999, Attributes: map[common.AttributeHandle][]byte{e.attrX: {1}}}), common.ExcObjectInstanceNotKnown)
	e.b.expectException("spatial update attribute of another federate", NativeMsgUpdateAttributesSpatial, common.FlagNativeSSZ, ok, common.ExcAttributeNotOwned)
	e.a.expectType("spatial update", NativeMsgUpdateAttributesSpatial, ok, NativeMsgSuccessOK)
}

// Internal VAL4 messages without a service of the standard: every error is RTIinternalError
// (decision I-2, TM-030).
func TestVAL4Exceptions_InternalMessages(t *testing.T) {
	e := newClause9Env(t)
	e.notJoined(t, "heartbeat", NativeMsgHeartbeat, nil, common.ExcRTIinternalError)
	e.a.expectType("heartbeat", NativeMsgHeartbeat, nil, NativeMsgSuccessOK)
	proof := mustMarshal(t, common.GetMerkleProofPayload{ObjectHandle: 999999})
	e.notJoined(t, "merkle proof", common.NativeMsgGetMerkleProof, proof, common.ExcRTIinternalError)
	e.a.expectException("merkle proof malformed payload", common.NativeMsgGetMerkleProof, common.FlagNativeSSZ, malformedPayload, common.ExcRTIinternalError)
	e.a.expectException("merkle proof unknown object", common.NativeMsgGetMerkleProof, common.FlagNativeSSZ, proof, common.ExcRTIinternalError)
}

type lookupCase struct {
	clause        string
	msgType, resp uint8
	ok, notFound  []byte
}

func runLookup(t *testing.T, e *clause9Env, c lookupCase) {
	t.Helper()
	e.notJoined(t, c.clause, c.msgType, c.ok, common.ExcFederateNotExecutionMember)
	e.a.expectException(c.clause+" malformed payload", c.msgType, common.FlagNativeSSZ, malformedPayload, common.ExcRTIinternalError)
	e.a.expectException(c.clause+" name not found", c.msgType, common.FlagNativeSSZ, c.notFound, common.ExcNameNotFound)
	e.a.expectType(c.clause, c.msgType, c.ok, c.resp)
}

// Clauses: IEEE 1516.1-2010 10.6, 10.11, 10.15, 10.17 and 10.25 (handle lookups by name).
func TestVAL4Exceptions_HandleLookups(t *testing.T) {
	e := newClause9Env(t)
	for _, c := range []lookupCase{
		{clause: "10.6", msgType: common.NativeMsgGetObjectClassHandle, resp: common.NativeMsgGetObjectClassHandleResp,
			ok: mustMarshal(t, common.GetObjectClassHandlePayload{ClassName: "A"}), notFound: mustMarshal(t, common.GetObjectClassHandlePayload{ClassName: "Nope"})},
		{clause: "10.11", msgType: common.NativeMsgGetAttributeHandle, resp: common.NativeMsgGetAttributeHandleResp,
			ok:       mustMarshal(t, common.GetAttributeHandlePayload{ClassHandle: int32(e.class), AttributeName: "x"}),
			notFound: mustMarshal(t, common.GetAttributeHandlePayload{ClassHandle: int32(e.class), AttributeName: "nope"})},
		{clause: "10.15", msgType: common.NativeMsgGetInteractionClassHandle, resp: common.NativeMsgGetInteractionClassHandleResp,
			ok: mustMarshal(t, common.GetInteractionClassHandlePayload{InteractionName: "I"}), notFound: mustMarshal(t, common.GetInteractionClassHandlePayload{InteractionName: "Nope"})},
		{clause: "10.17", msgType: common.NativeMsgGetParameterHandle, resp: common.NativeMsgGetParameterHandleResp,
			ok:       mustMarshal(t, common.GetParameterHandlePayload{InteractionHandle: int32(e.inter), ParameterName: "p"}),
			notFound: mustMarshal(t, common.GetParameterHandlePayload{InteractionHandle: int32(e.inter), ParameterName: "nope"})},
		{clause: "10.25", msgType: common.NativeMsgGetDimensionHandle, resp: common.NativeMsgGetDimensionHandleResp,
			ok: mustMarshal(t, common.GetDimensionHandlePayload{DimensionName: "D"}), notFound: mustMarshal(t, common.GetDimensionHandlePayload{DimensionName: "Nope"})},
	} {
		t.Run(c.clause, func(t *testing.T) { runLookup(t, e, c) })
	}
}
