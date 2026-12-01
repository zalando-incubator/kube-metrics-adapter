package server

import (
	"testing"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/util/wait"
)

func TestConfigureLogLevel(t *testing.T) {
	origLevel := logrus.GetLevel()
	t.Cleanup(func() {
		logrus.SetLevel(origLevel)
	})

	for _, tc := range []struct {
		name      string
		level     string
		wantLevel logrus.Level
		wantErr   bool
	}{
		{name: "debug", level: "debug", wantLevel: logrus.DebugLevel},
		{name: "info", level: "info", wantLevel: logrus.InfoLevel},
		{name: "warn", level: "warn", wantLevel: logrus.WarnLevel},
		{name: "error", level: "error", wantLevel: logrus.ErrorLevel},
		{name: "invalid", level: "verbose", wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := configureLogLevel(tc.level)
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.wantLevel, logrus.GetLevel())
		})
	}
}

func TestLogLevelFlag(t *testing.T) {
	cmd := NewCommandStartAdapterServer(wait.NeverStop)
	flag := cmd.Flags().Lookup("log-level")
	require.NotNil(t, flag)
	require.Equal(t, "info", flag.DefValue)
}
