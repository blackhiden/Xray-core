package proxy

import (
	"context"

	"github.com/blackhiden/xray-core/app/dns/types"
	"github.com/blackhiden/xray-core/app/observatory"
	"github.com/blackhiden/xray-core/app/outbound"
	"github.com/blackhiden/xray-core/app/policy"
	"github.com/blackhiden/xray-core/app/router"
	"github.com/blackhiden/xray-core/app/routing"
	"github.com/blackhiden/xray-core/app/stats"
)

// Dependencies contains the instance's dependencies for registered proxy factories.
type Dependencies struct {
	Policy      *policy.Instance
	Stats       *stats.Instance
	DNS         dns.Client
	FakeDNS     dns.FakeDNSEngine
	Router      *router.Router
	Dispatcher  routing.Dispatcher
	Outbound    outbound.Manager
	Observatory observatory.Observatory
}

type dependenciesKey struct{}

func ContextWithDependencies(ctx context.Context, deps Dependencies) context.Context {
	return context.WithValue(ctx, dependenciesKey{}, deps)
}

func DependenciesFromContext(ctx context.Context) Dependencies {
	deps, _ := ctx.Value(dependenciesKey{}).(Dependencies)
	return deps
}
