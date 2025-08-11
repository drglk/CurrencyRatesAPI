package scheduler

import (
	"context"
	"time"
)

type Saver interface {
	SaveDaily(ctx context.Context, day time.Time) error
}

type Clock interface {
	Now() time.Time
	Location() *time.Location
}
