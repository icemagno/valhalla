package crc

import "github.com/icemagno/valhalla/pkg/logger"

// endOfConnection is the single exit path of the read loop of a federate connection (VAL4 or Portico),
// whatever ended it: orderly close, net.ErrClosed, connection reset or abort, protocol error or a failed
// write to the federate. IEEE 1516.1-2010 4.1.5: a federate still joined is lost, and the RTI processes a
// resign on its behalf.
//
// The resign action is the one FederationExecution.Resign applies today. That is a schedule decision, not
// a conformance claim: the Automatic Resign Directive (4.1.5, 10.2, 10.3) and the HLAreportFederateLost MOM
// interaction are registered divergences, with tests in federate_lost_pending_test.go.
//
// resignedID is the handle of a federate that resigned explicitly on this connection, so the end of the
// connection is logged as a disconnection after the resign and never resigns it a second time.
func endOfConnection(log logger.Logger, fed *FederationExecution, federateID, resignedID int32, cause error) {
	if fed != nil && federateID > 0 {
		log.Warn("Federate [%d] lost (%s); resigning it on its behalf (IEEE 1516.1-2010 4.1.5)", federateID, lossCause(cause))
		if _, err := fed.Resign(federateID); err != nil {
			log.Warn("failed to resign lost federate %d: %v", federateID, err)
		}
		return
	}
	if resignedID > 0 {
		log.Info("Federate [%d] disconnected after resigning", resignedID)
	}
}

// lossCause describes why the connection ended; a nil cause is the orderly close by the federate.
func lossCause(cause error) string {
	if cause == nil {
		return "connection closed by the federate"
	}
	return cause.Error()
}
