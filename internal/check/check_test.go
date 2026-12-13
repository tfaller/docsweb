package check

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRunPopulatesResultWithoutRendering(t *testing.T) {
	result, err := Run(Options{ConfigPath: "testdata/links_good/.docsweb.yaml"})
	require.NoError(t, err)

	require.NotNil(t, result.Config)
	assert.Equal(t, "linksgood", result.Config.Name)
	assert.NotEmpty(t, result.RootDir)
	assert.Contains(t, result.ScopeRoots, "linksgood")

	require.Len(t, result.Registry.Targets(), 2)
	assert.Contains(t, result.Anchors["linksgood.helper"], "usage")

	// "widget" @uses nothing, so no outdated-use issues; but it @links to
	// helper, which counts as a dependency in UsedBy.
	assert.Empty(t, result.Issues)
	require.Len(t, result.UsedBy["linksgood.helper"], 1)
	assert.Equal(t, "linksgood.widget", result.UsedBy["linksgood.helper"][0].User.Key())
}

func TestRunErrorsAreNamespacedByCheck(t *testing.T) {
	_, err := Run(Options{ConfigPath: "testdata/links_bad/.docsweb.yaml"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "check links:")
}

// TestRunAndRunForBuildAgreeOnSharedChecks confirms Run (CheckOnly, "docsweb
// check") and RunForBuild (BuildOnly, "docsweb build") produce the same
// pass/fail outcome for every check currently tagged Both - the phase split
// only matters once a future check is scoped to just one command.
func TestRunAndRunForBuildAgreeOnSharedChecks(t *testing.T) {
	_, errCheck := Run(Options{ConfigPath: "testdata/links_good/.docsweb.yaml"})
	_, errBuild := RunForBuild(Options{ConfigPath: "testdata/links_good/.docsweb.yaml"})
	assert.NoError(t, errCheck)
	assert.NoError(t, errBuild)

	_, errCheck = Run(Options{ConfigPath: "testdata/links_bad/.docsweb.yaml"})
	_, errBuild = RunForBuild(Options{ConfigPath: "testdata/links_bad/.docsweb.yaml"})
	assert.Error(t, errCheck)
	assert.Error(t, errBuild)
}

func TestRunMissingConfig(t *testing.T) {
	_, err := Run(Options{ConfigPath: "testdata/does-not-exist/.docsweb.yaml"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "check scopes:")
}
