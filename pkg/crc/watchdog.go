package crc

import "time"

// ServerOption configures a Server when NewServer creates it.
type ServerOption func(*Server)

// WithAntiStall enables the anti-stall watchdog, which is off by default (T0.4.0.10.5a.2.2, TM-040, TM-041).
// The watchdog excludes a time-regulating federate that has been silent in the Granted state for longer
// than its timeout from the time advance of the others, without a resign. That lets a time-constrained
// federate be granted past its GALT (IEEE 1516.1-2010 8.1.5), and a later TSO message of the silent
// regulator may arrive in its past. Since every federate whose connection ends is resigned on its behalf
// (4.1.5, TM-040), the watchdog is not needed against ghost federates; it stays only as an explicit
// operator option outside the standard.
func WithAntiStall() ServerOption {
	return func(s *Server) { s.antiStallEnabled = true }
}

// SetAntiStall configures the stall timeout and monitor interval for the Anti-Stall resilience engine.
func (s *Server) SetAntiStall(timeout, interval time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if timeout > 0 {
		s.antiStallTimeout = timeout
	}
	if interval > 0 {
		s.antiStallInterval = interval
	}
}

func (s *Server) antiStallMonitorLoop() {
	defer s.wg.Done()

	s.mu.Lock()
	interval := s.antiStallInterval
	s.mu.Unlock()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-s.stopChan:
			return
		case <-ticker.C:
			s.checkStalledFederates()
		}
	}
}

func (s *Server) checkStalledFederates() {
	s.mu.Lock()
	enabled := s.antiStallEnabled
	timeout := s.antiStallTimeout
	s.mu.Unlock()

	if !enabled {
		return
	}

	for _, fed := range s.fedManager.GetAllFederations() {
		evicted, grants := fed.TimeManager().EvictStalledFederates(timeout)
		if len(evicted) > 0 {
			logCRC.Warn("Anti-Stall: Federate(s) %v stalled in federation [%s]; quarantined from LBTS calculations", evicted, fed.Name)
			dispatchTimeGrants(fed, grants)
		}
	}
}
