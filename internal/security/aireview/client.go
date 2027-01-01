// Package aireview gets a second opinion on a security finding from Claude (docs/contracts/security-review.md, D-173).
//
// Claude is given the finding and a handful of questions it may ask about the same organization. All of them read, none of them changes
// anything or reaches the internet. What they answer comes from monitored hosts, so it may have been written by an attacker: it is masked,
// marked as data, and what Claude concludes from it is checked here before a person sees it. The answer is an opinion next to the finding and
// never changes it.
package aireview

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/onuragtas/openlog/internal/alert/notify"
	"github.com/onuragtas/openlog/internal/security"
)

// requestTimeout bounds one request. The answer arrives in one piece when Claude has finished, so this is thinking time.
const requestTimeout = 3 * time.Minute

// Options say how Anthropic is reached.
type Options struct {
	// BaseURL is the operator's own gateway to the API; "" = https://api.anthropic.com. It is not a setting of an organization, which could
	// otherwise have its key and its data sent anywhere, or make this server ask its own network.
	BaseURL string
	// BlockPrivate refuses connections to internal addresses, as for alert channels. An address of the operator is not checked.
	BlockPrivate bool
	UserAgent    string
}

// client is made per review, because every organization has its own key.
func (o Options) client(key string) anthropic.Client {
	opts := []option.RequestOption{
		// The library would otherwise take a key, an address or headers from this process's environment: one organization's reviews must
		// not be paid by another or by the operator.
		option.WithoutEnvironmentDefaults(),
		// The requests hold log lines, and who traces openlog itself is not who may read them.
		option.WithoutOpenTelemetry(), option.WithOpenTelemetryPropagation(false),
		option.WithAPIKey(key),
		option.WithHTTPClient(notify.HTTPClient(notify.Options{Timeout: requestTimeout, BlockPrivate: o.BlockPrivate && o.BaseURL == ""})),
		option.WithRequestTimeout(requestTimeout),
	}
	if o.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(o.BaseURL))
	}
	if o.UserAgent != "" {
		opts = append(opts, option.WithHeader("User-Agent", o.UserAgent))
	}
	return anthropic.NewClient(opts...)
}

// Why a review or a test failed, besides the codes of the store. The consoles have a text for each.
const (
	ErrAuth          = "auth"
	ErrPermission    = "permission"
	ErrBilling       = "billing"
	ErrModel         = "model"
	ErrRejected      = "rejected"
	ErrRateLimited   = "rate_limited"
	ErrOverloaded    = "overloaded"
	ErrNetwork       = "network"
	ErrTimeout       = "timeout"
	ErrRefused       = "refused"
	ErrInvalidAnswer = "invalid_answer"
	ErrLimit         = "limit"
	ErrInternal      = "internal"
)

// Error is a failure with its code.
type Error struct {
	Code   string
	Detail string
}

func (e *Error) Error() string { return e.Code + ": " + e.Detail }

func fail(code, detail string) error { return &Error{code, detail} }

// classify turns an error of the API into one a person can do something about. The details are Anthropic's own words, without the request.
func classify(ctx context.Context, err error) *Error {
	var own *Error
	if errors.As(err, &own) {
		return own
	}
	var api *anthropic.Error
	if errors.As(err, &api) {
		detail := security.Clean(security.Mask(api.Message), 500)
		switch {
		case api.Type() == "billing_error", api.StatusCode == http.StatusPaymentRequired, strings.Contains(strings.ToLower(api.Message), "credit balance"):
			return &Error{ErrBilling, detail}
		case api.StatusCode == http.StatusUnauthorized:
			return &Error{ErrAuth, detail}
		case api.StatusCode == http.StatusForbidden:
			return &Error{ErrPermission, detail}
		case api.StatusCode == http.StatusNotFound:
			return &Error{ErrModel, detail}
		case api.StatusCode == http.StatusTooManyRequests:
			return &Error{ErrRateLimited, detail}
		case api.StatusCode >= 500:
			return &Error{ErrOverloaded, detail}
		}
		return &Error{ErrRejected, detail}
	}
	var ne net.Error
	if ctx.Err() != nil || errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &ne) && ne.Timeout()) {
		return &Error{ErrTimeout, ""}
	}
	if errors.As(err, &ne) || errors.Is(err, notify.ErrBlockedDestination) {
		detail := "cannot connect to Anthropic"
		if errors.Is(err, notify.ErrBlockedDestination) {
			detail = notify.ErrBlockedDestination.Error()
		}
		return &Error{ErrNetwork, detail}
	}
	return &Error{ErrInternal, security.Clean(security.Mask(err.Error()), 300)}
}

// TestResult is what a test of the connection found.
type TestResult struct {
	Model string
	Took  time.Duration
	Usage security.ReviewUsage
}

// Test sends one small request that holds nothing of the organization: it shows whether the key works, has credit and may use the model.
func Test(ctx context.Context, o Options, key, model string) (*TestResult, *Error) {
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	c := o.client(key)
	start := time.Now()
	resp, err := c.Beta.Messages.New(ctx, anthropic.BetaMessageNewParams{Model: model, MaxTokens: 1000,
		OutputConfig: anthropic.BetaOutputConfigParam{Effort: anthropic.BetaOutputConfigEffortLow},
		Messages:     []anthropic.BetaMessageParam{anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock("This is a test of the connection. Answer with the word OK."))}},
		option.WithMaxRetries(0))
	if err != nil {
		return nil, classify(ctx, err)
	}
	out := &TestResult{Model: resp.Model, Took: time.Since(start)}
	addUsage(&out.Usage, resp)
	return out, nil
}

func addUsage(u *security.ReviewUsage, resp *anthropic.BetaMessage) {
	u.Requests++
	u.InputTokens += resp.Usage.InputTokens + resp.Usage.CacheCreationInputTokens + resp.Usage.CacheReadInputTokens
	u.CachedTokens += resp.Usage.CacheReadInputTokens
	u.OutputTokens += resp.Usage.OutputTokens
}
