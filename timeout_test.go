//go:build go1.25
// +build go1.25

package healthcheck

import (
	"context"
	"testing"
	"testing/synctest"
)

func TestTimeoutCheckerLateResult(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		release := make(chan struct{})
		checker := timeoutChecker{CheckerFunc(func(context.Context) error {
			<-release
			return nil
		})}

		err := checker.Check(ctx)
		close(release)
		if err == nil {
			t.Fatal("expected timeout")
		}
		// synctest waits for the checker goroutine to exit.
	})
}
