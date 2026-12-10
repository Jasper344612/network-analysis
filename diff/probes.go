package diff

import (
	"cmp"
	"fmt"
	"maps"
	"slices"

	"github.com/Jasper344612/network-analysis/probe"
)

type probeID struct{ role, caseID string }

func idOf(result probe.Result) probeID {
	id := probeID{result.Role, result.CaseID}
	if id.caseID == "" {
		id.caseID = result.Name
	}
	return id
}

func probeIDResolver(groups ...[]probe.Result) func(probe.Result) probeID {
	// Old profiles only carry Name. Resolve a legacy role from the explicit
	// identities, if that name identifies exactly one role in these inputs.
	roles := make(map[string]map[string]bool)
	for _, group := range groups {
		for _, result := range group {
			id := idOf(result)
			if id.role != "" {
				if roles[id.caseID] == nil {
					roles[id.caseID] = make(map[string]bool)
				}
				roles[id.caseID][id.role] = true
			}
		}
	}
	return func(result probe.Result) probeID {
		id := idOf(result)
		if id.role == "" {
			id.role = "unknown"
			if len(roles[id.caseID]) == 1 {
				for role := range roles[id.caseID] {
					id.role = role
				}
			}
		}
		return id
	}
}

func compareProbes(left, right []probe.Result, options Options, add func(string, any, any)) error {
	resolveID := probeIDResolver(left, right)
	groupByID := func(results []probe.Result) map[probeID][]probe.Result {
		grouped := make(map[probeID][]probe.Result)
		for _, result := range results {
			id := resolveID(result)
			result.Role, result.CaseID, result.Name = "", "", ""
			if len(result.Records) > 0 {
				result.Response = nil
				result.Records = normalizeRecords(result.Records)
			}
			if !options.IncludeProbeTiming {
				result.FirstByteNS, result.ElapsedNS = nil, 0
				if result.H1 != nil {
					h := *result.H1
					h.ResponseCompleteNS, h.ResponseToTCPEndNS = nil, nil
					result.H1 = &h
				}
			}
			if result.H2 != nil {
				h := *result.H2
				h.PeerSettings = normalizeFrames(h.PeerSettings, true)
				result.H2 = &h
			}
			grouped[id] = append(grouped[id], result)
		}
		return grouped
	}
	a, b := groupByID(left), groupByID(right)
	keys := maps.Clone(a)
	maps.Copy(keys, b)
	for _, id := range slices.SortedFunc(maps.Keys(keys), func(a, b probeID) int {
		if order := cmp.Compare(a.role, b.role); order != 0 {
			return order
		}
		return cmp.Compare(a.caseID, b.caseID)
	}) {
		prefix := fmt.Sprintf("probes[%s:%s]", id.role, id.caseID)
		for i := range max(len(a[id]), len(b[id])) {
			path := prefix
			if len(a[id]) > 1 || len(b[id]) > 1 {
				path = fmt.Sprintf("%s[%d]", prefix, i)
			}
			var x, y any
			if i < len(a[id]) {
				fields, err := asFields(probeFields(a[id][i], options))
				if err != nil {
					return err
				}
				x = fields
			}
			if i < len(b[id]) {
				fields, err := asFields(probeFields(b[id][i], options))
				if err != nil {
					return err
				}
				y = fields
			}
			compareValue(path, x, y, add)
		}
	}
	return nil
}

func probeFields(r probe.Result, options Options) any {
	if options.Mode == ModeShallow {
		return map[string]any{
			"applied": r.Applied, "alerts": r.Alerts, "close": r.Close,
			"tcp_end": r.TCPEnd, "observation_timeout": r.ObservationTimeout,
		}
	}
	if options.DisableTiming && r.LongIdle != nil {
		idle := *r.LongIdle
		idle.StartNS, idle.WindowNS, idle.PingPeriodNS = 0, 0, nil
		idle.Events = slices.Clone(idle.Events)
		for i := range idle.Events {
			idle.Events[i].TimeNS = 0
		}
		r.LongIdle = &idle
	}
	return r
}
