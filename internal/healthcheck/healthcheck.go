package healthcheck

import "context"

type HealthCheck interface {
	Name() string
	Start(ctx context.Context)
	State() CheckState
}
