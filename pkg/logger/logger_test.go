package logger

import (
	"bytes"
	"strings"
	"sync"
	"testing"
)

func TestLogger_BasicLevelsAndFlush(t *testing.T) {
	var buf bytes.Buffer
	log := &valhallaLogger{
		level:  LevelDebug,
		output: &buf,
		module: "TEST_MOD",
	}

	log.Debug("debug message: %d", 42)
	log.Info("info message")
	log.Warn("warn alert")
	log.Error("error occurred")
	log.Critical("critical failure")
	log.Trace("trace ignored because the level is debug")

	Flush()

	output := buf.String()
	if !strings.Contains(output, "debug message: 42") {
		t.Errorf("expected to contain debug: %s", output)
	}
	if !strings.Contains(output, "info message") {
		t.Errorf("expected to contain info: %s", output)
	}
	if !strings.Contains(output, "warn alert") {
		t.Errorf("expected to contain warn: %s", output)
	}
	if !strings.Contains(output, "error occurred") {
		t.Errorf("expected to contain error: %s", output)
	}
	if !strings.Contains(output, "critical failure") {
		t.Errorf("expected to contain critical: %s", output)
	}
	if strings.Contains(output, "trace ignored") {
		t.Errorf("did not expect to contain trace: %s", output)
	}
}

func TestLogger_ConcurrentLogging(t *testing.T) {
	var buf bytes.Buffer
	log := &valhallaLogger{
		level:  LevelInfo,
		output: &buf,
		module: "CONC_MOD",
	}

	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				log.Info("thread %d msg %d", id, j)
			}
		}(i)
	}
	wg.Wait()
	Flush()

	logged := strings.Count(buf.String(), "CONC_MOD")
	if logged != 50*20 {
		t.Fatalf("expected 1000 concurrent log lines, got %d", logged)
	}
}
