package orchestrator

import "context"

// RescheduleStaleOnce and RerouteDeclinedOnce run one pass of the reapers
// that StartDeclineRerouteLoop runs on every tick, for the external
// integration tests in this directory.
func (o *Orchestrator) RescheduleStaleOnce(ctx context.Context) { o.rescheduleStale(ctx) }

// RerouteDeclinedOnce runs one pass of rerouteDeclined.
func (o *Orchestrator) RerouteDeclinedOnce(ctx context.Context) { o.rerouteDeclined(ctx) }
