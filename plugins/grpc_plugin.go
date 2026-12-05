package plugins

import (
	"context"
	"errors"
	"github.com/jumppad-labs/xcl/logger"
	"net/rpc"

	"github.com/hashicorp/go-plugin"
	"github.com/jumppad-labs/xcl/plugins/proto"
	"google.golang.org/grpc"
)

// GRPCPlugin implements the go-plugin Plugin interface for gRPC
type GRPCPlugin struct {
	broker *plugin.GRPCBroker
	// Impl is the concrete implementation (e.g., PersonPlugin)
	Impl           Plugin
	callbackServer *GRPCHostCallbackServer

	// logger is the host side plugin scoped logger, for messages the plugin
	// writes outside a provider call, and calls the loggers of the calls in
	// progress
	logger logger.Logger
	calls  *callLoggers

	// done is closed when go-plugin's connection to the plugin ends, after
	// the process exits or is killed, and stops the host callback server
	done <-chan struct{}
}

// Ensure GRPCPlugin implements plugin.Plugin interface
var _ plugin.Plugin = (*GRPCPlugin)(nil)
var _ plugin.GRPCPlugin = (*GRPCPlugin)(nil)

// GRPCServer is called by go-plugin to create the gRPC server
func (p *GRPCPlugin) GRPCServer(broker *plugin.GRPCBroker, s *grpc.Server) error {
	server, err := NewGRPCServer(p.Impl, broker)
	if err != nil {
		return err
	}

	// Initialize the plugin with its plugin scoped logger, which sends to the
	// host once it has connected. During a provider call the plugin logs
	// through the call's logger instead, see Logger.
	if err := p.Impl.Init(server.pluginLogger(), nil); err != nil {
		return err
	}

	// Register the server
	proto.RegisterPluginServiceServer(s, server)
	return nil
}

// Client is required by plugin.Plugin interface but not used for gRPC
func (p *GRPCPlugin) Client(*plugin.MuxBroker, *rpc.Client) (interface{}, error) {
	return nil, errors.New("this plugin only supports gRPC")
}

// SetupHostCallbackService serves the host callback service to the plugin
// through the broker, until go-plugin's connection to the plugin ends.
//
// It accepts on the broker itself rather than calling the broker's
// AcceptAndServe, which writes a failure to accept to the standard library's
// default logger, so to the program's standard error. A plugin stopped while
// it loads closes the broker before the service is accepted, and that
// failure is reported through the plugin's logger instead. The host never
// configures TLS for its plugins, so the server takes no TLS credentials.
func (p *GRPCPlugin) SetupHostCallbackService() {
	p.callbackServer = NewGRPCHostCallbackServer(p.logger, nil)
	p.callbackServer.calls = p.calls

	listener, err := p.broker.Accept(HostCallbackServiceID)
	if err != nil {
		if p.logger != nil {
			p.logger.Debug("host callback service not served", "error", err.Error())
		}
		return
	}

	server := grpc.NewServer()
	proto.RegisterHostCallbackServiceServer(server, p.callbackServer)

	if p.done != nil {
		done := p.done
		go func() {
			<-done
			server.Stop()
		}()
	}

	go func() {
		// Serve returns once the server is stopped, closing the listener
		_ = server.Serve(listener)
	}()
}

// Server is required by plugin.Plugin interface but not used for gRPC
func (p *GRPCPlugin) Server(*plugin.MuxBroker) (interface{}, error) {
	return nil, errors.New("this plugin only supports gRPC")
}

// GRPCClient is called by go-plugin to create the gRPC client
func (p *GRPCPlugin) GRPCClient(ctx context.Context, broker *plugin.GRPCBroker, c *grpc.ClientConn) (interface{}, error) {
	p.broker = broker
	p.done = ctx.Done()
	p.SetupHostCallbackService()

	return proto.NewPluginServiceClient(c), nil
}

// Handshake configuration for go-plugin. The host starts a plugin with
// XCL_PLUGIN=xcl in its environment, and a plugin serves only when it is set,
// so a plugin binary run by hand says it is not meant to be run directly. The
// protocol version stays at 1: the function RPCs, GetFunctions and
// CallFunction, were added to the service without changing any existing
// message, and a plugin built before them answers Unimplemented, which the
// host reads as offering no functions.
var HandshakeConfig = plugin.HandshakeConfig{
	ProtocolVersion:  1,
	MagicCookieKey:   "XCL_PLUGIN",
	MagicCookieValue: "xcl",
}

// PluginMap for go-plugin

// Service IDs for broker communication
const (
	HostCallbackServiceID uint32 = 1
)
