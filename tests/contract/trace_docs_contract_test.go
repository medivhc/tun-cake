package contract_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/medivhc/tun-cake/internal/trace"
)

// TestTraceVocabularyDocumented keeps the operator docs aligned with the event
// names actually emitted through tracekit. internal/trace owns the vocabulary;
// README, observability and troubleshooting must mention every event.
func TestTraceVocabularyDocumented(t *testing.T) {
	events := []string{
		trace.EventQueueEnqueue,
		trace.EventQueueDequeue,
		trace.EventQueueDrop,
		trace.EventQueueMark,
		trace.EventQueueEmpty,
		trace.EventTinSelect,
		trace.EventFlowNew,
		trace.EventFlowClose,
		trace.EventAckFilter,
		trace.EventSessionStart,
		trace.EventSessionStop,
		trace.EventSessionError,
		trace.EventEngineError,
		trace.EventControlError,
		trace.EventMetricsError,
		trace.EventRunnerError,
		trace.EventRuntimeExport,
	}
	files := []string{
		filepath.Join("..", "..", "README.md"),
		filepath.Join("..", "..", "docs", "manual", "observability.md"),
		filepath.Join("..", "..", "docs", "manual", "troubleshooting.md"),
	}
	for _, name := range files {
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		body := string(raw)
		for _, event := range events {
			if !strings.Contains(body, event) {
				t.Errorf("%s is missing trace event %q", filepath.Base(name), event)
			}
		}
	}
}
