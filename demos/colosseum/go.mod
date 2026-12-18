module github.com/deepnoodle-ai/dive/demos/colosseum

go 1.26.0

toolchain go1.26.8

require (
	github.com/deepnoodle-ai/dive v1.46.0
	github.com/deepnoodle-ai/dive/a2a v1.46.0
	github.com/deepnoodle-ai/dive/providers/google v1.46.0
	github.com/deepnoodle-ai/dive/providers/grok v1.46.0
	github.com/deepnoodle-ai/dive/providers/openai v1.46.0
	github.com/deepnoodle-ai/wonton v0.14.2
)

require (
	cloud.google.com/go v0.123.0 // indirect
	cloud.google.com/go/auth v0.24.8 // indirect
	cloud.google.com/go/compute/metadata v0.10.0 // indirect
	github.com/a2aproject/a2a-go/v2 v2.9.0 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/coder/websocket v1.8.17 // indirect
	github.com/felixge/httpsnoop v1.1.0 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/google/go-cmp v0.7.0 // indirect
	github.com/google/s2a-go v0.1.11 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/googleapis/enterprise-certificate-proxy v0.3.26 // indirect
	github.com/googleapis/gax-go/v2 v2.27.1 // indirect
	github.com/gorilla/websocket v1.5.3 // indirect
	github.com/openai/openai-go/v3 v3.111.0 // indirect
	github.com/tidwall/gjson v1.21.3 // indirect
	github.com/tidwall/match v1.2.0 // indirect
	github.com/tidwall/pretty v1.3.1 // indirect
	github.com/tidwall/sjson v1.2.12 // indirect
	go.opentelemetry.io/auto/sdk v1.2.2 // indirect
	go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp v0.73.0 // indirect
	go.opentelemetry.io/otel v1.48.0 // indirect
	go.opentelemetry.io/otel/log v1.48.0 // indirect
	go.opentelemetry.io/otel/metric v1.48.0 // indirect
	go.opentelemetry.io/otel/trace v1.48.0 // indirect
	golang.org/x/crypto v0.62.0 // indirect
	golang.org/x/image v0.49.0 // indirect
	golang.org/x/mod v0.44.0 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	google.golang.org/api v0.319.0 // indirect
	google.golang.org/genai v1.77.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20261214173527-5f09e1c32006 // indirect
	google.golang.org/grpc v1.86.0 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
)

// The Colosseum lives inside the Dive repo and builds against the working tree
// via local replace directives (matching the examples/ multi-module pattern, no
// go.work). The anthropic provider ships inside the core module, so Claude needs
// no extra replace; openai/google/grok are separate modules and each gets one.
// To graduate this demo into a standalone forkable repo, drop these replaces and
// pin a versioned `require` for the core + provider modules.
replace (
	github.com/deepnoodle-ai/dive => ../..
	github.com/deepnoodle-ai/dive/a2a => ../../a2a
	github.com/deepnoodle-ai/dive/providers/google => ../../providers/google
	github.com/deepnoodle-ai/dive/providers/grok => ../../providers/grok
	github.com/deepnoodle-ai/dive/providers/openai => ../../providers/openai
)
