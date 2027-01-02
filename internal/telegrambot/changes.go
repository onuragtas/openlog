package telegrambot

import (
	"context"
	"errors"

	"github.com/onuragtas/openlog/internal/alert"
	"github.com/onuragtas/openlog/internal/alert/notify"
	"github.com/onuragtas/openlog/internal/anomaly"
	"github.com/onuragtas/openlog/internal/security"
)

// OfferChanges handles the buttons under sudden changes (docs/contracts/alerting.md §8.6): "this is normal", once or for good.
func (b *Bots) OfferChanges(store *anomaly.Store) {
	press := func(scope string) Action {
		return func(ctx context.Context, p Press) (Done, error) {
			a, err := store.MarkExpected(ctx, p.OrgID, p.Target, scope, alert.Actor{UserID: p.Actor.UserID, Email: p.Actor.Email})
			if errors.Is(err, anomaly.ErrNotFound) {
				return Done{}, security.ErrNotFound
			}
			if err != nil {
				return Done{}, err
			}
			done := Done{Toast: p.Lang.T("Noted"), Remove: []string{notify.ButtonChangeExpected, notify.ButtonChangeMute}}
			if scope == anomaly.ScopeOnce {
				done.Line = "✓ " + p.Lang.F("%s said that this is normal: %s", p.Name, clip(a.Subject.Name, 100))
			} else {
				done.Line = "✓ " + p.Lang.F("%s switched this value off: %s. It can be switched on again in Alerts > Sudden changes > Settings.", p.Name, clip(a.Subject.Name, 100))
			}
			return done, nil
		}
	}
	b.Handle(notify.ButtonChangeExpected, press(anomaly.ScopeOnce))
	b.Handle(notify.ButtonChangeMute, press(anomaly.ScopeSignal))
}
