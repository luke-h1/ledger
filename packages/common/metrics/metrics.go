package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var Coalesced = promauto.NewCounterVec(prometheus.CounterOpts{
	Name: "coalesced_requests_total",
	Help: "Calls joined to an in-flight request instead of running again",
}, []string{"handler"})
