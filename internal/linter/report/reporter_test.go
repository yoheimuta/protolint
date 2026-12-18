package report_test

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/yoheimuta/protolint/internal/linter/report"
	lreport "github.com/yoheimuta/protolint/linter/report"
)

type stubReporter struct{}

func (stubReporter) Report(w io.Writer, _ []lreport.Failure) error {
	_, err := io.WriteString(w, "reported")
	return err
}

func TestReporterWithOutput_ReportWithFallback(t *testing.T) {
	t.Run("writes to the console writer when the target is -", func(t *testing.T) {
		var buf bytes.Buffer
		ro := report.NewReporterWithOutput(stubReporter{}, report.WriteToConsole)

		if err := ro.ReportWithFallback(&buf, nil); err != nil {
			t.Fatalf("got err %v, but want nil", err)
		}
		if got := buf.String(); got != "reported" {
			t.Errorf("got %q, but want %q", got, "reported")
		}
	})

	t.Run("writes to an existing directory", func(t *testing.T) {
		target := filepath.Join(t.TempDir(), "out.txt")
		ro := report.NewReporterWithOutput(stubReporter{}, target)

		if err := ro.ReportWithFallback(io.Discard, nil); err != nil {
			t.Fatalf("got err %v, but want nil", err)
		}
		assertFileContent(t, target, "reported")
	})

	t.Run("creates missing parent directories", func(t *testing.T) {
		target := filepath.Join(t.TempDir(), "a", "b", "out.txt")
		ro := report.NewReporterWithOutput(stubReporter{}, target)

		if err := ro.ReportWithFallback(io.Discard, nil); err != nil {
			t.Fatalf("got err %v, but want nil", err)
		}
		assertFileContent(t, target, "reported")
	})

	t.Run("fails when a parent path is a regular file", func(t *testing.T) {
		dir := t.TempDir()
		blocker := filepath.Join(dir, "blocker")
		if err := os.WriteFile(blocker, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		ro := report.NewReporterWithOutput(stubReporter{}, filepath.Join(blocker, "out.txt"))

		if err := ro.ReportWithFallback(io.Discard, nil); err == nil {
			t.Error("got nil, but want an error")
		}
	})

	t.Run("fails when the target is a directory", func(t *testing.T) {
		ro := report.NewReporterWithOutput(stubReporter{}, t.TempDir())

		if err := ro.ReportWithFallback(io.Discard, nil); err == nil {
			t.Error("got nil, but want an error")
		}
	})
}

func assertFileContent(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("got %q, but want %q", got, want)
	}
}
