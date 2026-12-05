---
tags: [plugins, go-plugin, testing, ci, errors]
---

# go-plugin writes some errors to the standard library logger, and before v1.8.0 races in Start

Two go-plugin behaviours have made xcl's plugin tests flaky. Both only show up when a plugin is stopped or fails
while it loads.

**Stray stderr from `GRPCBroker.AcceptAndServe`.** It reports a failed `Accept` with `log.Printf("[ERR] plugin:
plugin acceptAndServe error: ...")`. That goes to the standard library's default logger, which is the program's
stderr, not the `hclog.Logger` xcl gives go-plugin. A plugin stopped before the host callback service is accepted
(a type-name clash, or a quick Stop) closes the broker first, so the host printed "broker closed" to the user's
stderr. `TestExternalPluginRejectedForTypeClashWritesNothing` caught it intermittently.
`GRPCPlugin.SetupHostCallbackService` (`plugins/grpc_plugin.go`) therefore calls `broker.Accept` itself, sends a
failure to the plugin's logger at Debug, and stops its own gRPC server when go-plugin's `doneCtx` (the `ctx`
passed to `GRPCClient`) ends. Do not go back to `AcceptAndServe`. Any other go-plugin call that takes no logger
may also use `log.Printf`, so check with `grep -n 'log.Printf' $(go env GOMODCACHE)/github.com/hashicorp/go-plugin@<v>/*.go`.

**WaitGroup race in `Client.Start` (fixed in v1.8.0, not in v1.7.0).** v1.6.3 called `pipesWaitGroup.Add(1)` for
the stdout reader after starting the goroutine that calls `pipesWaitGroup.Wait()`. Under `-race` this is reported
with no useful frames: a bare `runtime.racewrite` in a goroutine created in `Client.Start`, and a read in
`(*Client).Client()`. It surfaced as "race detected during execution of test" in
`TestFailingRegisteredPluginFailsTheLoad`, whose plugin is a script that exits straight away. It did not
reproduce locally in about 7,000 stressed runs. xcl requires go-plugin v1.8.0, which brings go-hclog v1.x, and
go-hclog v1.x's `Logger` interface needs `GetLevel` (implemented on `hclogAdapter`).

**How to apply:** a race report whose stack is only `runtime.racewrite`/`raceread` on a `sync` primitive inside
a dependency is usually that dependency misusing the primitive. Diff the dependency's newer releases before
looking for the bug in xcl.
