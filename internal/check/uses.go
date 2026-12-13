package check

import (
	"fmt"
	"sort"

	"github.com/tfaller/docsweb/internal/collect"
	"github.com/tfaller/docsweb/internal/mdlink"
	"github.com/tfaller/docsweb/internal/model"
)

// UsageIssue is one @uses or @link reference whose referenced version is behind the
// referenced target's current version, per README.md's "Pipeline" section:
// major differences are breaking ("outdated"), minor are informational.
// Patch-only differences are ignored entirely and never produce an issue.
type UsageIssue struct {
	// User is the target that declared the @uses reference or contains the
	// @link.
	User *model.Target
	// Use is the reference as written (the old version).
	Use model.TargetRef
	// Current is the referenced target's current version.
	Current model.Version
	// Kind is either model.DiffMajor (breaking) or model.DiffMinor
	// (informational) - never DiffNone/DiffPatch.
	Kind model.DiffKind
}

// checkUses validates that every target's @uses references an existing
// target in the registry (a hard error otherwise, per README.md's "check
// that all @link and @uses land at an existing target"), and populates
// ctx.issues with every major/minor outdated usage.
func checkUses(ctx *context) error {
	issues, err := ResolveUses(ctx.registry)
	if err != nil {
		return err
	}
	ctx.issues = issues
	return nil
}

// ResolveUses validates that every target's @uses references an existing
// target in the registry (a hard error otherwise, per README.md's "check
// that all @link and @uses land at an existing target"), and returns every
// major/minor outdated usage - both @uses and @link references (see
// Dependencies); a dangling @link is left to checkLinks to report - sorted deterministically by user then
// referenced target.
func ResolveUses(reg *collect.Registry) ([]UsageIssue, error) {
	var issues []UsageIssue

	for _, t := range reg.Targets() {
		explicit := make(map[string]bool, len(t.Uses))
		for _, u := range t.Uses {
			explicit[u.String()] = true
		}
		for _, use := range Dependencies(t) {
			referenced, ok := reg.Get(use.Key())
			if !ok {
				if explicit[use.String()] {
					return nil, fmt.Errorf("%s: @uses %s: target does not exist", t.Key(), use)
				}
				// A dangling @link is reported by checkLinks.
				continue
			}

			kind := model.Diff(use.Version, referenced.Version)
			switch kind {
			case model.DiffMajor, model.DiffMinor:
				issues = append(issues, UsageIssue{
					User:    t,
					Use:     use,
					Current: referenced.Version,
					Kind:    kind,
				})
			case model.DiffNone, model.DiffPatch:
				// Up to date, or only a patch behind: ignored by the
				// pipeline per README.md's "Pipeline" section.
			}
		}
	}

	sort.Slice(issues, func(i, j int) bool {
		a, b := issues[i], issues[j]
		if a.User.Key() != b.User.Key() {
			return a.User.Key() < b.User.Key()
		}
		return a.Use.Key() < b.Use.Key()
	})

	return issues, nil
}

// Dependencies lists everything t depends on for display in the "Uses" /
// "Used by" lists: its explicit @uses references (source order) followed by
// every other target it @links to from its Markdown (summary, doc,
// changelog), first occurrence wins. A reference is deduplicated by its
// exact ref (target + version); links to t itself (e.g. an in-page anchor
// link) are not dependencies. Both kinds participate in outdated-version
// checks (see ResolveUses).
func Dependencies(t *model.Target) []model.TargetRef {
	deps := append([]model.TargetRef(nil), t.Uses...)
	seen := map[string]bool{}
	for _, u := range deps {
		seen[u.String()] = true
	}
	for _, p := range t.Pieces() {
		for _, ref := range mdlink.CollectLinks(p, t.Scope) {
			if ref.Key() == t.Key() || seen[ref.String()] {
				continue
			}
			seen[ref.String()] = true
			deps = append(deps, ref)
		}
	}
	return deps
}

// UsedByRef records that a target depends on another via @uses. User is the
// dependent target's own current ref; Use is the exact (possibly outdated)
// ref it declared in its @uses.
type UsedByRef struct {
	User model.TargetRef
	Use  model.TargetRef
}

// ForVersion returns the entries whose Use references exactly version v of
// the target they were computed for: "Used by" is shown per version, so a
// page only lists dependants of the version it documents, not of every
// version the target ever had.
func ForVersion(refs []UsedByRef, v model.Version) []UsedByRef {
	var out []UsedByRef
	for _, r := range refs {
		if r.Use.Version == v {
			out = append(out, r)
		}
	}
	return out
}

// ComputeUsedBy inverts every target's @uses list into a "who depends on me"
// index keyed by the referenced target's Key(), sorted deterministically by
// dependant. Per README.md's "Usage graph" section @uses already implies its
// own reverse edge, so this is derived straight from the registry - no
// separate annotation is needed to declare a dependant. Never errors, so it
// is not itself a Check - it's derived once every check has already passed,
// as part of assembling a Result.
func ComputeUsedBy(reg *collect.Registry) map[string][]UsedByRef {
	usedBy := make(map[string][]UsedByRef)
	for _, t := range reg.Targets() {
		for _, use := range Dependencies(t) {
			usedBy[use.Key()] = append(usedBy[use.Key()], UsedByRef{User: t.Ref(), Use: use})
		}
	}
	for key, entries := range usedBy {
		sort.Slice(entries, func(i, j int) bool { return entries[i].User.Key() < entries[j].User.Key() })
		usedBy[key] = entries
	}
	return usedBy
}
