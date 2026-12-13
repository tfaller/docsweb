package check

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tfaller/docsweb/internal/model"
)

func TestDependencies(t *testing.T) {
	v := func(maj int) model.Version { return model.Version{Major: maj} }
	tgt := &model.Target{
		Scope: "s", Name: "me", Version: v(1),
		Uses:    []model.TargetRef{{Scope: "s", Name: "a", Version: v(1)}},
		Summary: "[x](@link:a@v1.0.0) [self](@link:me@v1.0.0#top)",
		Doc:     "[y](@link:b@v2.0.0#frag) [again](@link:b@v2.0.0) [other](@link:b@v1.0.0)",
	}
	deps := Dependencies(tgt)
	got := make([]string, len(deps))
	for i, d := range deps {
		got[i] = d.String()
	}
	// @uses first; duplicate of @uses, self link and repeated link dropped;
	// the same target at a different version is kept.
	require.Equal(t, []string{"s.a@v1.0.0", "s.b@v2.0.0", "s.b@v1.0.0"}, got)
	assert.Equal(t, []model.TargetRef{{Scope: "s", Name: "a", Version: v(1)}}, tgt.Uses, "Uses must not be mutated")
}

func TestDependenciesNone(t *testing.T) {
	assert.Empty(t, Dependencies(&model.Target{Name: "x"}))
}
