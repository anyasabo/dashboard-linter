package lint

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestConfigurationFileLoadTargetIdx(t *testing.T) {
	// The documented .lint format: see "Multiple Entries and Specific Exclusions" in docs/index.md.
	path := filepath.Join(t.TempDir(), ".lint")
	require.NoError(t, os.WriteFile(path, []byte(`
exclusions:
  target-instance-rule:
    reason: Totals are intended to be across all instances
    entries:
    - panel: Requests Per Second
      targetIdx: 2
`), 0o600))

	config := NewConfigurationFile()
	require.NoError(t, config.Load(path))

	entries := config.Exclusions["target-instance-rule"]
	require.NotNil(t, entries)
	require.Equal(t, "Totals are intended to be across all instances", entries.Reason)
	require.Equal(t, []ConfigurationEntry{{Panel: "Requests Per Second", TargetIdx: "2"}}, entries.Entries)

	// The entry excludes only target 2 of the panel.
	dashboard := &Dashboard{Title: "dashboard"}
	panel := &Panel{Title: "Requests Per Second"}
	for idx, excluded := range map[int]bool{0: false, 1: false, 2: true} {
		res := config.Apply(ResultContext{
			Result:    RuleResults{Results: []FixableResult{{Result: Result{Severity: Error, Message: "error"}}}},
			Rule:      &TestRule{name: "target-instance-rule"},
			Dashboard: dashboard,
			Panel:     panel,
			Target:    &Target{Idx: idx},
		})
		want := Error
		if excluded {
			want = Exclude
		}
		require.Equal(t, want, res.Result.Results[0].Severity, "target %d", idx)
	}
}
