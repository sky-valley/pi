package coding

import (
	"context"
	"slices"
	"testing"
)

// TestLocalPowerShellOperationsTelemetryOptOut ports pi "turns PowerShell 7
// telemetry off unless the env sets it" (upstream e89292e28, #13102): the
// local PowerShell operations set POWERSHELL_TELEMETRY_OPTOUT=1 on the
// environment they run with (the given one, else this process's), keeping a
// value the caller or a spawn hook set.
func TestLocalPowerShellOperationsTelemetryOptOut(t *testing.T) {
	const optOut = "POWERSHELL_TELEMETRY_OPTOUT"
	t.Setenv("PI_POWERSHELL_TELEMETRY_PROBE", "inherited")
	for _, tc := range []struct {
		name string
		env  []string
		want []string
	}{
		{"inherits and opts out", nil, nil},
		{"given env opts out", []string{"A=1"}, []string{"A=1", optOut + "=1"}},
		{"kept when set", []string{optOut + "=0", "A=1"}, []string{optOut + "=0", "A=1"}},
		{"kept when set empty", []string{optOut + "="}, []string{optOut + "="}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls []recordedExec
			ops := recordingPowerShellOperations(`C:\Program Files\PowerShell\7\pwsh.exe`, &calls)
			if _, err := ops.Exec(context.Background(), "1", "/work", BashExecOptions{Env: slices.Clone(tc.env)}); err != nil {
				t.Fatal(err)
			}
			got := calls[0].env
			if tc.want == nil {
				if !slices.Contains(got, "PI_POWERSHELL_TELEMETRY_PROBE=inherited") || !slices.Contains(got, optOut+"=1") {
					t.Fatalf("env = %q, want this process's environment plus %s=1", got, optOut)
				}
				return
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("env = %q, want %q", got, tc.want)
			}
		})
	}
}
