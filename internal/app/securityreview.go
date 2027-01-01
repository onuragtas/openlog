package app

import (
	"context"
	"log/slog"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/onuragtas/openlog/internal/api"
	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/internal/security/aireview"
	"github.com/onuragtas/openlog/internal/version"
)

// startSecurityReviews offers reviews of findings with AI and works on those that are asked for (docs/contracts/security-review.md, D-173).
// Every organization switches them on itself and pays with its own key; without that nothing is sent anywhere. The work is done here and
// not in the alert evaluator, because the timeline of a finding is put together by the API. The returned function waits until what runs
// has ended and is recorded.
func startSecurityReviews(ctx context.Context, cfg config.Config, store *security.Store, srv *api.Server, reg prometheus.Registerer, log *slog.Logger) func() {
	o := aireview.Options{BaseURL: cfg.Alert.AnthropicBaseURL, BlockPrivate: cfg.Alert.BlockPrivateDestinations, UserAgent: "openlog/" + version.String()}
	srv.SetSecurityReviews(o)
	runner := aireview.NewRunner(store, srv.ReviewSource, aireview.RunnerOptions{Options: o, Owner: instanceID(), Log: log.With("job", "security-reviews"), Registerer: reg})
	// openlog-reviewer, which starts a tool of the operator's own instead (D-184). Nothing is asked of it until an organization chooses it.
	store.SetReviewer(cfg.Alert.ReviewerToken != "", cfg.Usage.SaaSMode || cfg.API.Auth.SignupEnabled)
	srv.SetReviewer(cfg.Alert.ReviewerToken, runner)
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() { defer close(done); runner.Run(ctx) }()
	return func() { cancel(); <-done }
}
