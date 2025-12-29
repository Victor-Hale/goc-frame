package transaction

import "context"

type Transaction interface {
	Within(ctx context.Context, fn func(context.Context) error) error
}
