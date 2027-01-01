module github.com/onuragtas/openlog/agents/go/instrumentation/chi

go 1.26.0

require (
	github.com/onuragtas/openlog/agents/go v0.1.163
	go.opentelemetry.io/otel/sdk v1.47.0
)

require go.opentelemetry.io/otel/log v1.47.0 // indirect

require (
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/felixge/httpsnoop v1.1.0 // indirect
	github.com/go-chi/chi/v5 v5.3.2
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/google/uuid v1.6.0 // indirect
	go.opentelemetry.io/auto/sdk v1.2.1 // indirect
	go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp v0.71.0 // indirect
	go.opentelemetry.io/otel v1.47.0 // indirect
	go.opentelemetry.io/otel/metric v1.47.0 // indirect
	go.opentelemetry.io/otel/trace v1.47.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
)

// Development: the core module from this repository. Release tooling replaces the
// require above with the tagged version (see README "Versioning").
replace github.com/onuragtas/openlog/agents/go => ../..
