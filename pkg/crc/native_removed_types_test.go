package crc

// VAL4 message types 1 and 2 (the former NativeMsgConnect and NativeMsgDisconnect) were removed:
// connect and disconnect are local to the LRC (TM-019). The CRC treats them as unknown types,
// answering RTIinternalError (decision I-2; T0.4.0.8, TM-032).

import (
	"testing"

	"github.com/icemagno/valhalla/pkg/common"
)

func TestVAL4_RemovedTypesOneAndTwoAreUnknown(t *testing.T) {
	c := dialVAL4Test(t, newVAL4TestServer(t))
	for _, msgType := range []uint8{1, 2} {
		hdr, body := c.request(msgType, common.FlagNativeSSZ, nil)
		if hdr.MsgType != NativeMsgError {
			t.Fatalf("type %d: response type %d, want error (%d)", msgType, hdr.MsgType, NativeMsgError)
		}
		var resp common.ErrorResponsePayload
		if err := resp.UnmarshalBinary(body); err != nil {
			t.Fatalf("type %d: error payload: %v", msgType, err)
		}
		if resp.ErrorCode != common.ExcRTIinternalError {
			t.Fatalf("type %d: exception %s, want RTIinternalError (message %q)", msgType, resp.ErrorCode.Name(), resp.Message)
		}
	}
	// The session stays usable after the unknown types.
	c.expectType("4.5", NativeMsgCreateFederation, mustMarshal(t, common.FederationExecutionPayload{FederationName: "AfterRemovedTypes"}), NativeMsgSuccessOK)
}
