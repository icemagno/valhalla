package crc

// VAL4 error responses of the time management services (clause 8) (T0.4.0.6, TM-020): each send
// carries the exception declared in the service throws clause, or RTIinternalError.

import (
	"math"
	"testing"

	"github.com/icemagno/valhalla/pkg/common"
)

const clause8Federation = "Clause8Fed"

// newClause8Env creates the federation and joins federates A and B.
func newClause8Env(t *testing.T) (srv *Server, a, b *val4TestConn) {
	t.Helper()
	srv = newVAL4TestServer(t)
	a = dialVAL4Test(t, srv)
	a.createAndJoin(clause8Federation, "A")
	b = dialVAL4Test(t, srv)
	b.expectType("4.9", NativeMsgJoin,
		mustMarshal(t, common.JoinFederationPayload{FederateName: "B", FederateType: "t", FederationName: clause8Federation}), NativeMsgJoinSuccess)
	return srv, a, b
}

func timePayload(t *testing.T, v float64) []byte {
	t.Helper()
	return mustMarshal(t, common.TimeFloat64Payload{Time: v})
}

// pendingAdvance leaves the time advance of A pending: B regulates with lookahead 1 at time 0 and A,
// constrained, requests an advance to 10.
func pendingAdvance(t *testing.T, a, b *val4TestConn) {
	t.Helper()
	b.expectType("8.2", NativeMsgEnableTimeRegulation, timePayload(t, 1), NativeMsgTimeRegulationEnabled)
	a.expectType("8.5", NativeMsgEnableTimeConstrained, nil, NativeMsgTimeConstrainedEnabled)
	a.expectType("8.8", NativeMsgTimeAdvanceRequest, timePayload(t, 10), NativeMsgSuccessOK)
}

// Clause: IEEE 1516.1-2010 8.2 (Enable Time Regulation).
func TestVAL4Exceptions_EnableTimeRegulation(t *testing.T) {
	srv, a, _ := newClause8Env(t)
	dialVAL4Test(t, srv).expectException("8.2 not joined", NativeMsgEnableTimeRegulation, common.FlagNativeSSZ, timePayload(t, 1), common.ExcFederateNotExecutionMember)
	a.expectException("8.2 malformed payload", NativeMsgEnableTimeRegulation, common.FlagNativeSSZ, malformedPayload, common.ExcRTIinternalError)
	a.expectException("8.2 negative lookahead", NativeMsgEnableTimeRegulation, common.FlagNativeSSZ, timePayload(t, -1), common.ExcInvalidLookahead)
	a.expectType("8.2", NativeMsgEnableTimeRegulation, timePayload(t, 1), NativeMsgTimeRegulationEnabled)
	a.expectException("8.2 already enabled", NativeMsgEnableTimeRegulation, common.FlagNativeSSZ, timePayload(t, 1), common.ExcTimeRegulationAlreadyEnabled)
}

// Clause: IEEE 1516.1-2010 8.4 (Disable Time Regulation).
func TestVAL4Exceptions_DisableTimeRegulation(t *testing.T) {
	srv, a, _ := newClause8Env(t)
	dialVAL4Test(t, srv).expectException("8.4 not joined", NativeMsgDisableTimeRegulation, common.FlagNativeSSZ, nil, common.ExcFederateNotExecutionMember)
	a.expectException("8.4 not enabled", NativeMsgDisableTimeRegulation, common.FlagNativeSSZ, nil, common.ExcTimeRegulationIsNotEnabled)
	a.expectType("8.2", NativeMsgEnableTimeRegulation, timePayload(t, 1), NativeMsgTimeRegulationEnabled)
	a.expectType("8.4", NativeMsgDisableTimeRegulation, nil, NativeMsgSuccessOK)
}

// Clause: IEEE 1516.1-2010 8.5 (Enable Time Constrained).
func TestVAL4Exceptions_EnableTimeConstrained(t *testing.T) {
	srv, a, _ := newClause8Env(t)
	dialVAL4Test(t, srv).expectException("8.5 not joined", NativeMsgEnableTimeConstrained, common.FlagNativeSSZ, nil, common.ExcFederateNotExecutionMember)
	a.expectType("8.5", NativeMsgEnableTimeConstrained, nil, NativeMsgTimeConstrainedEnabled)
	a.expectException("8.5 already enabled", NativeMsgEnableTimeConstrained, common.FlagNativeSSZ, nil, common.ExcTimeConstrainedAlreadyEnabled)
}

// Clause: IEEE 1516.1-2010 8.7 (Disable Time Constrained).
func TestVAL4Exceptions_DisableTimeConstrained(t *testing.T) {
	srv, a, _ := newClause8Env(t)
	dialVAL4Test(t, srv).expectException("8.7 not joined", NativeMsgDisableTimeConstrained, common.FlagNativeSSZ, nil, common.ExcFederateNotExecutionMember)
	a.expectException("8.7 not enabled", NativeMsgDisableTimeConstrained, common.FlagNativeSSZ, nil, common.ExcTimeConstrainedIsNotEnabled)
	a.expectType("8.5", NativeMsgEnableTimeConstrained, nil, NativeMsgTimeConstrainedEnabled)
	a.expectType("8.7", NativeMsgDisableTimeConstrained, nil, NativeMsgSuccessOK)
}

// Clauses: IEEE 1516.1-2010 8.8 (Time Advance Request), 8.10 (Next Message Request) and 8.12 (Flush
// Queue Request).
func TestVAL4Exceptions_TimeAdvanceServices(t *testing.T) {
	for _, svc := range []struct {
		clause  string
		msgType uint8
	}{
		{"8.8", NativeMsgTimeAdvanceRequest},
		{"8.10", NativeMsgNextMessageRequest},
		{"8.12", NativeMsgFlushQueueRequest},
	} {
		t.Run(svc.clause, func(t *testing.T) {
			srv, a, b := newClause8Env(t)
			dialVAL4Test(t, srv).expectException(svc.clause+" not joined", svc.msgType, common.FlagNativeSSZ, timePayload(t, 1), common.ExcFederateNotExecutionMember)
			a.expectException(svc.clause+" malformed payload", svc.msgType, common.FlagNativeSSZ, malformedPayload, common.ExcRTIinternalError)
			a.expectException(svc.clause+" NaN time", svc.msgType, common.FlagNativeSSZ, timePayload(t, math.NaN()), common.ExcInvalidLogicalTime)
			// Without time constraint, the advance is granted immediately.
			a.expectType(svc.clause, svc.msgType, timePayload(t, 5), NativeMsgSuccessOK)
			a.expectException(svc.clause+" time already passed", svc.msgType, common.FlagNativeSSZ, timePayload(t, 3), common.ExcLogicalTimeAlreadyPassed)
			// With the advance pending, a new request is InTimeAdvancingState.
			b.expectType("8.2", NativeMsgEnableTimeRegulation, timePayload(t, 1), NativeMsgTimeRegulationEnabled)
			a.expectType("8.5", NativeMsgEnableTimeConstrained, nil, NativeMsgTimeConstrainedEnabled)
			a.expectType(svc.clause, svc.msgType, timePayload(t, 10), NativeMsgSuccessOK)
			a.expectException(svc.clause+" time advance in progress", svc.msgType, common.FlagNativeSSZ, timePayload(t, 11), common.ExcInTimeAdvancingState)
			// B resigns: it no longer holds the advance of A, which is granted to 10 (4.10, 8.13). The test
			// does not end with a notification still pending (T0.4.0.10.5a.2).
			b.expectType("4.10", NativeMsgResign, mustMarshal(t, common.ResignFederationPayload{}), NativeMsgSuccessOK)
			var grant common.TimeFloat64Payload
			if err := grant.UnmarshalBinary(a.expectNotification("8.13 grant after the resign of B", NativeMsgTimeAdvanceGrant)); err != nil || grant.Time != 10 {
				t.Fatalf("8.13 grant: time %v, err %v; want 10", grant.Time, err)
			}
		})
	}
}
