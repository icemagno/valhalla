package crc

// Confirmation of clause 4 (T0.4.2), only through the wire: the tests use the val4TestConn client and
// check only what a client observes (responses, exceptions, notifications). Cases already confirmed by
// other tests are cited in TM-057, not repeated here.

import (
	"io"
	"testing"
	"time"

	"github.com/icemagno/valhalla/pkg/common"
)

const clause4Federation = "Clause4Sync"

// val4Message is one message read from the wire.
type val4Message struct {
	hdr  NativeHeader
	body []byte
}

// requestKeepingNotifications sends a request and returns its response and the notifications (ReqID 0)
// that arrived before it, in order.
func (c *val4TestConn) requestKeepingNotifications(msgType uint8, payload []byte) (val4Message, []val4Message) {
	c.t.Helper()
	c.nextID++
	reqID := c.nextID
	hdr := NativeHeader{Magic: NativeHeaderMagic, Version: NativeProtocolVer, Flags: common.FlagNativeSSZ, MsgType: msgType, ReqID: reqID}
	if err := c.sess.SendMessage(hdr, payload); err != nil {
		c.t.Fatalf("send of type %d: %v", msgType, err)
	}
	_ = c.conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	defer func() { _ = c.conn.SetReadDeadline(time.Time{}) }()
	var notifications []val4Message
	for {
		resp, err := ReadNativeHeader(c.conn)
		if err != nil {
			c.t.Fatalf("response to type %d: %v", msgType, err)
		}
		body := make([]byte, resp.PayloadLen)
		if _, err := io.ReadFull(c.conn, body); err != nil {
			c.t.Fatalf("payload after type %d: %v", msgType, err)
		}
		if resp.ReqID == reqID {
			return val4Message{resp, body}, notifications
		}
		if resp.ReqID == 0 {
			notifications = append(notifications, val4Message{resp, body})
		}
	}
}

// expectLabelNotification reads the next notification, requires the given type and returns its label.
func (c *val4TestConn) expectLabelNotification(clause string, want uint8) string {
	c.t.Helper()
	var p common.SyncPointLabelPayload
	if err := p.UnmarshalBinary(c.expectNotification(clause, want)); err != nil {
		c.t.Fatalf("%s: label payload: %v", clause, err)
	}
	return p.Label
}

// syncTag is the user-supplied tag of the registrations; 4.13 requires the announcement to carry it.
var syncTag = []byte("tag-P1")

func registerPayload(t *testing.T, label string) []byte {
	return mustMarshal(t, common.RegisterSyncPointPayload{Label: label, Tag: syncTag})
}

// expectAnnounce reads the next notification, requires an announcement of the label with the tag supplied
// to the registration (4.13).
func (c *val4TestConn) expectAnnounce(clause, label string) {
	c.t.Helper()
	var p common.RegisterSyncPointPayload
	if err := p.UnmarshalBinary(c.expectNotification(clause, NativeMsgAnnounceSyncPoint)); err != nil {
		c.t.Fatalf("%s: announce payload: %v", clause, err)
	}
	if p.Label != label || string(p.Tag) != string(syncTag) {
		c.t.Fatalf("%s: announced label %q tag %q, want %q and the registered tag %q", clause, p.Label, p.Tag, label, syncTag)
	}
}

func labelPayload(t *testing.T, label string) []byte {
	return mustMarshal(t, common.SyncPointLabelPayload{Label: label})
}

// Clause: IEEE 1516.1-2010 4.11 (Register Federation Synchronization Point)
// Clause: IEEE 1516.1-2010 4.12 (Confirm Synchronization Point Registration: success)
// Clause: IEEE 1516.1-2010 4.13 (Announce Synchronization Point)
func TestVAL4_SyncPoint_RegistrationSucceeded(t *testing.T) {
	a := dialVAL4Test(t, newVAL4TestServer(t))
	a.createAndJoin(clause4Federation, "A")
	a.expectType("4.11", NativeMsgRegisterSyncPoint, registerPayload(t, "P1"), NativeMsgSuccessOK)
	if got := a.expectLabelNotification("4.12 registration succeeded", common.NativeMsgSyncPointRegSucceeded); got != "P1" {
		t.Fatalf("4.12: label %q, want P1", got)
	}
	a.expectAnnounce("4.13 announce", "P1")
}

// Clause: IEEE 1516.1-2010 4.12 (Confirm Synchronization Point Registration: failure, with the label and a
// failure reason)
// The response to the repeated registration is not checked here: what it must be is a divergence in
// quarantine (TestVAL4Pending_SyncPoint_RepeatedLabelHasNoException, TM-057).
func TestVAL4_SyncPoint_RepeatedLabelRegistrationFailed(t *testing.T) {
	a := dialVAL4Test(t, newVAL4TestServer(t))
	a.createAndJoin(clause4Federation, "A")
	a.expectType("4.11", NativeMsgRegisterSyncPoint, registerPayload(t, "P1"), NativeMsgSuccessOK)
	_, notifications := a.requestKeepingNotifications(NativeMsgRegisterSyncPoint, registerPayload(t, "P1"))
	for _, n := range notifications {
		if n.hdr.MsgType != common.NativeMsgSyncPointRegFailed {
			continue
		}
		var p common.SyncPointFailurePayload
		if err := p.UnmarshalBinary(n.body); err != nil {
			t.Fatalf("4.12 failure payload: %v", err)
		}
		if p.Label != "P1" || p.Reason == "" {
			t.Fatalf("4.12 failure: label %q reason %q; want P1 and a reason", p.Label, p.Reason)
		}
		return
	}
	t.Fatalf("4.12: no registration failure callback among the notifications %v", notifications)
}

// Clause: IEEE 1516.1-2010 4.13 (the joined federates informed of the label form the synchronization set)
// Clause: IEEE 1516.1-2010 4.14 (Synchronization Point Achieved)
// Clause: IEEE 1516.1-2010 4.15 (Federation Synchronized, at all federates of the set)
func TestVAL4_SyncPoint_TwoFederates_FederationSynchronized(t *testing.T) {
	srv := newVAL4TestServer(t)
	a := dialVAL4Test(t, srv)
	a.createAndJoin(clause4Federation, "A")
	b := dialVAL4Test(t, srv)
	b.joinVAL4(clause4Federation, "B")
	a.expectType("4.11", NativeMsgRegisterSyncPoint, registerPayload(t, "P1"), NativeMsgSuccessOK)
	a.expectLabelNotification("4.12", common.NativeMsgSyncPointRegSucceeded)
	for _, c := range []*val4TestConn{a, b} {
		c.expectAnnounce("4.13 announce", "P1")
	}
	a.expectType("4.14 A", NativeMsgAchieveSyncPoint, labelPayload(t, "P1"), NativeMsgSuccessOK)
	b.expectType("4.14 B", NativeMsgAchieveSyncPoint, labelPayload(t, "P1"), NativeMsgSuccessOK)
	for _, c := range []*val4TestConn{a, b} {
		if got := c.expectLabelNotification("4.15 federation synchronized", NativeMsgFederationSynchronized); got != "P1" {
			t.Fatalf("4.15: label %q, want P1", got)
		}
	}
}
