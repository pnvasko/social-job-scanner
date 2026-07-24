package telegram

import (
	"context"
	"time"

	"socialScanner/internal/common"

	"github.com/gotd/td/bin"
	gotdTelegram "github.com/gotd/td/telegram"
	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"
)

const (
	// floodWaitMaxRetries bounds how many times one call is retried.
	floodWaitMaxRetries = 5

	// floodWaitMax is the longest wait we are willing to honour. Telegram can
	// answer FLOOD_WAIT with hours after heavy abuse; blocking that long is
	// worse than failing the call.
	floodWaitMax = 5 * time.Minute

	// floodWaitSlack is added to the wait Telegram asks for, since retrying at
	// the exact boundary tends to trip the limit again.
	floodWaitSlack = time.Second
)

// floodWaitMiddleware retries calls that fail with FLOOD_WAIT, sleeping for the
// duration Telegram asks for. Without it every rate-limited call surfaces as
// "rpc error code 420: FLOOD_WAIT (n)" and the caller loses that peer.
func floodWaitMiddleware(logger *common.Logger) gotdTelegram.Middleware {
	return gotdTelegram.MiddlewareFunc(func(next tg.Invoker) gotdTelegram.InvokeFunc {
		return func(ctx context.Context, input bin.Encoder, output bin.Decoder) error {
			var err error
			for i := 0; i <= floodWaitMaxRetries; i++ {
				err = next.Invoke(ctx, input, output)

				wait, ok := tgerr.AsFloodWait(err)
				if !ok {
					return err
				}
				wait += floodWaitSlack
				if wait > floodWaitMax {
					return err
				}

				if logger != nil {
					logger.Ctx(ctx).Sugar().Warnf("flood wait %s, retry %d/%d", wait, i+1, floodWaitMaxRetries)
				}

				select {
				case <-time.After(wait):
				case <-ctx.Done():
					return ctx.Err()
				}
			}

			return err
		}
	})
}
