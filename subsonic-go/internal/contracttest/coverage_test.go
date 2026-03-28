package contracttest

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCoverageReport_Count(t *testing.T) {
	cwd, _ := os.Getwd()
	projectRoot := filepath.Join(cwd, "..", "..")
	registry := NewFixtureRegistryWithBase(projectRoot)
	report := registry.GetCoverageReport()

	t.Logf("Total Endpoints: %d", report.TotalEndpoints)
	t.Logf("Covered Endpoints: %d", report.CoveredEndpoints)
	t.Logf("Coverage: %.1f%%", float64(report.CoveredEndpoints)/float64(report.TotalEndpoints)*100)

	if len(report.UncoveredEndpoints) > 0 {
		t.Logf("Uncovered endpoints (%d):", len(report.UncoveredEndpoints))
		for _, name := range report.UncoveredEndpoints {
			t.Logf("  - %s", name)
		}
	}

	streamingEndpoints := []string{"stream", "download", "hls", "getCoverArt", "getAvatar", "videoPlayer"}
	for _, name := range streamingEndpoints {
		ep, ok := registry.GetEndpoint(name)
		if !ok {
			t.Errorf("Streaming endpoint %s not found in registry", name)
			continue
		}
		if !ep.HasFixture {
			t.Errorf("Streaming endpoint %s has no fixture detected", name)
		} else {
			t.Logf("%s: HasFixture=%v, FixtureType=%s", name, ep.HasFixture, ep.FixtureType)
		}
	}
}
