package config

import (
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestListTrimsAndDropsEmpty(t *testing.T) {
	t.Setenv("BROKERS", " a:1, ,b:2,")
	require.Equal(t, []string{"a:1", "b:2"}, List("BROKERS"))
}

func TestListUnset(t *testing.T) {
	t.Setenv("BROKERS", "")
	require.Empty(t, List("BROKERS"))
}

func TestReadsTypedValues(t *testing.T) {
	t.Setenv("POOL", " 40 ")
	t.Setenv("SECURE", "true")
	t.Setenv("TTL", "15m")
	require.Equal(t, 40, Int("POOL"))
	require.True(t, Bool("SECURE"))
	require.Equal(t, 15*time.Minute, Duration("TTL"))
}

func TestExitsOnMissingOrBadValue(t *testing.T) {
	if read := os.Getenv("CONFIG_TEST_READ"); read != "" {
		if read == "duration" {
			Duration("ACCESS_TTL")
		} else {
			String("TOKEN")
		}
		return
	}
	for name, tc := range map[string]struct {
		env  []string
		want string
	}{
		"blank string": {[]string{"CONFIG_TEST_READ=string", "TOKEN=  "}, "TOKEN is not set"},
		"bad duration": {[]string{"CONFIG_TEST_READ=duration", "ACCESS_TTL=15"}, "ACCESS_TTL="},
	} {
		t.Run(name, func(t *testing.T) {
			cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestExitsOnMissingOrBadValue$")
			cmd.Env = append(os.Environ(), tc.env...)
			out, err := cmd.CombinedOutput()
			var exit *exec.ExitError
			require.ErrorAs(t, err, &exit, string(out))
			require.Equal(t, 1, exit.ExitCode())
			require.Contains(t, string(out), tc.want)
			require.NotContains(t, string(out), "--- FAIL")
		})
	}
}
