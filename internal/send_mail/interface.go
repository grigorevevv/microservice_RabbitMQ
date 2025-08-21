package send_mail

import "context"

type Emailer interface {
	Send(ctx context.Context, emails []string, msg []byte) error
}
