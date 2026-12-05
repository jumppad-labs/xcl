package plugins

import (
	"bytes"
	"log"
	"testing"

	"github.com/hashicorp/go-plugin"
	"github.com/stretchr/testify/require"

	"github.com/jumppad-labs/xcl/events"
	"github.com/jumppad-labs/xcl/internal/testutil"
	"github.com/jumppad-labs/xcl/logger"
)

// initPlugin is a plugin with no types that can be initialised, so it can
// stand behind the gRPC server go-plugin's test connection starts
type initPlugin struct {
	PluginBase
}

func (p *initPlugin) Init(logger.Logger, State) error {
	return nil
}

// captureStandardLog sends the standard library's default logger to a
// buffer until the test ends, the logger go-plugin writes some errors to
func captureStandardLog(t *testing.T) *bytes.Buffer {
	t.Helper()

	var buffer bytes.Buffer
	writer := log.Writer()
	log.SetOutput(&buffer)
	t.Cleanup(func() { log.SetOutput(writer) })

	return &buffer
}

// TestHostCallbackServiceOnClosedBrokerLogsThroughPluginLogger asserts that
// setting up the host callback service after the plugin's broker has closed,
// as happens when a plugin is stopped while it loads, reports the failure
// through the plugin's logger and writes nothing to the standard library's
// logger, which would reach the program's standard error
func TestHostCallbackServiceOnClosedBrokerLogsThroughPluginLogger(t *testing.T) {
	standardLog := captureStandardLog(t)
	recorder := &testutil.EventRecorder{}
	pluginLogger := logger.New(recorder.Record, events.Event{Source: "external", Operation: events.OperationLoad})
	host := &GRPCPlugin{Impl: &initPlugin{}, logger: pluginLogger, calls: newCallLoggers()}

	client, _ := plugin.TestPluginGRPCConn(t, false, map[string]plugin.Plugin{pluginName: host})
	_, err := client.Dispense(pluginName)
	require.NoError(t, err)

	require.NoError(t, client.Close())

	host.SetupHostCallbackService()

	require.Empty(t, standardLog.String())

	recorded := recorder.Events()
	require.Len(t, recorded, 1)
	require.Equal(t, map[string]any{
		"level":   "debug",
		"message": "host callback service not served",
		"error":   "broker closed",
	}, recorded[0].Meta)
}
