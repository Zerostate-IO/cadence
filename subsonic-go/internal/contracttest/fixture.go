package contracttest

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const (
	fixtureDir   = "testdata/contract/rest"
	streamingDir = "testdata/contract/streaming"
	xsdPath      = "testdata/subsonic-rest-api.xsd"
	apiVersion   = "1.13.0"
)

type EndpointClassification string

const (
	V1Core     EndpointClassification = "v1-core"
	V1LateWave EndpointClassification = "v1-late-wave"
	V1Future   EndpointClassification = "future"
	Dropped    EndpointClassification = "dropped"
)

type FixtureType string

const (
	FixtureTypeXML      FixtureType = "xml"
	FixtureTypeBinary   FixtureType = "binary"
	FixtureTypeBehavior FixtureType = "behavior"
	FixtureTypeHTML     FixtureType = "html"
)

type Endpoint struct {
	Name           string
	Classification EndpointClassification
	RequiresAuth   bool
	HasFixture     bool
	FixturePath    string
	FixtureType    FixtureType
}

type FixtureRegistry struct {
	endpoints map[string]Endpoint
	basePath  string
}

func NewFixtureRegistry() *FixtureRegistry {
	return NewFixtureRegistryWithBase(".")
}

func NewFixtureRegistryWithBase(basePath string) *FixtureRegistry {
	r := &FixtureRegistry{
		endpoints: make(map[string]Endpoint),
		basePath:  basePath,
	}
	r.initInScopeEndpoints()
	return r
}

func (r *FixtureRegistry) initInScopeEndpoints() {
	// v1-core endpoints per parity matrix (50 total)
	// Organized by section in feature-matrix.md
	v1Core := []string{
		// Section 1: System and License (2)
		"ping", "getLicense",
		// Section 2: Library Browsing (10)
		"getMusicFolders", "getIndexes", "getMusicDirectory",
		"getGenres", "getSongsByGenre", "getArtists", "getArtist", "getAlbum", "getSong",
		// Section 3: Search (3)
		"search", "search2", "search3",
		// Section 4: Album Lists (4)
		"getAlbumList", "getAlbumList2", "getRandomSongs", "getVideos",
		// Section 5: Now Playing and Scrobbling (2)
		"getNowPlaying", "scrobble",
		// Section 6: Streaming and Download (5)
		"stream", "download", "hls", "getCoverArt", "getAvatar",
		// Section 7: Playlists (5)
		"getPlaylists", "getPlaylist", "createPlaylist", "updatePlaylist", "deletePlaylist",
		// Section 8: Play Queue (2)
		"getPlayQueue", "savePlayQueue",
		// Section 9: Starred/Rating (5)
		"star", "unstar", "getStarred", "getStarred2", "setRating",
		// Section 10: Bookmarks (3)
		"getBookmarks", "createBookmark", "deleteBookmark",
		// Section 11: Shares (4)
		"getShares", "createShare", "updateShare", "deleteShare",
		// Section 12: User Management (6)
		"getUser", "getUsers", "createUser", "updateUser", "deleteUser", "changePassword",
	}

	// v1-late-wave endpoints per parity matrix (17 total)
	v1LateWave := []string{
		// Section 13: Podcasts (7)
		"getPodcasts", "getNewestPodcasts", "refreshPodcasts", "createPodcastChannel",
		"deletePodcastChannel", "deletePodcastEpisode", "downloadPodcastEpisode",
		// Section 14: Internet Radio (1)
		"getInternetRadioStations",
		// Section 15: Chat (2)
		"getChatMessages", "addChatMessage",
		// Section 16: Lyrics (1)
		"getLyrics",
		// Section 17: Last.fm Integration (5)
		"getArtistInfo", "getArtistInfo2", "getSimilarSongs",
		"getSimilarSongs2", "getTopSongs",
		// Section 18: Video Player (1)
		"videoPlayer",
	}

	// Error response fixtures (not in parity matrix but used for contract testing)
	errorEndpoints := []string{
		"auth-failure", "missing-parameter", "not-found",
	}

	for _, name := range v1Core {
		r.endpoints[name] = Endpoint{
			Name:           name,
			Classification: V1Core,
			RequiresAuth:   name != "ping",
		}
	}

	for _, name := range v1LateWave {
		r.endpoints[name] = Endpoint{
			Name:           name,
			Classification: V1LateWave,
			RequiresAuth:   true,
		}
	}

	for _, name := range errorEndpoints {
		r.endpoints[name] = Endpoint{
			Name:           name,
			Classification: V1Core,
			RequiresAuth:   false,
		}
	}

	r.detectFixtures()
}

func (r *FixtureRegistry) detectFixtures() {
	for name, ep := range r.endpoints {
		// Check for XML fixture in fixtureDir
		xmlPath := filepath.Join(r.basePath, fixtureDir, name+"-response.xml")
		if _, err := os.Stat(xmlPath); err == nil {
			ep.HasFixture = true
			ep.FixturePath = xmlPath
			ep.FixtureType = FixtureTypeXML
			r.endpoints[name] = ep
			continue
		}

		// Check for metadata JSON fixture in fixtureDir (binary endpoints)
		metaPath := filepath.Join(r.basePath, fixtureDir, name+"-metadata.json")
		if _, err := os.Stat(metaPath); err == nil {
			ep.HasFixture = true
			ep.FixturePath = metaPath
			ep.FixtureType = FixtureTypeBinary
			r.endpoints[name] = ep
			continue
		}

		// Check for metadata JSON fixture in streamingDir (streaming endpoints)
		streamingPath := filepath.Join(r.basePath, streamingDir, name+"-metadata.json")
		if _, err := os.Stat(streamingPath); err == nil {
			ep.HasFixture = true
			ep.FixturePath = streamingPath
			ep.FixtureType = FixtureTypeBinary
			r.endpoints[name] = ep
			continue
		}
	}
}

func (r *FixtureRegistry) GetEndpoint(name string) (Endpoint, bool) {
	ep, ok := r.endpoints[name]
	return ep, ok
}

func (r *FixtureRegistry) GetAllEndpoints() []Endpoint {
	var result []Endpoint
	for _, ep := range r.endpoints {
		result = append(result, ep)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})
	return result
}

func (r *FixtureRegistry) GetEndpointsByClassification(classification EndpointClassification) []Endpoint {
	var result []Endpoint
	for _, ep := range r.endpoints {
		if ep.Classification == classification {
			result = append(result, ep)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})
	return result
}

type CoverageReport struct {
	TotalEndpoints      int
	CoveredEndpoints    int
	UncoveredEndpoints  []string
	ClassificationStats map[EndpointClassification]StatDetail
}

type StatDetail struct {
	Total    int
	Covered  int
	Coverage float64
}

func (r *FixtureRegistry) GetCoverageReport() CoverageReport {
	report := CoverageReport{
		ClassificationStats: make(map[EndpointClassification]StatDetail),
	}

	classificationCounts := make(map[EndpointClassification]struct{ total, covered int })

	for _, ep := range r.endpoints {
		if ep.Classification == Dropped || ep.Classification == V1Future {
			continue
		}

		report.TotalEndpoints++
		stats := classificationCounts[ep.Classification]
		stats.total++
		if ep.HasFixture {
			report.CoveredEndpoints++
			stats.covered++
		} else {
			report.UncoveredEndpoints = append(report.UncoveredEndpoints, ep.Name)
		}
		classificationCounts[ep.Classification] = stats
	}

	sort.Strings(report.UncoveredEndpoints)

	for class, stats := range classificationCounts {
		coverage := 0.0
		if stats.total > 0 {
			coverage = float64(stats.covered) / float64(stats.total) * 100
		}
		report.ClassificationStats[class] = StatDetail{
			Total:    stats.total,
			Covered:  stats.covered,
			Coverage: coverage,
		}
	}

	return report
}

func (r *FixtureRegistry) PrintCoverageReport() string {
	report := r.GetCoverageReport()
	var sb strings.Builder

	sb.WriteString("=== Fixture Coverage Report ===\n")
	sb.WriteString(fmt.Sprintf("Total: %d | Covered: %d | Coverage: %.1f%%\n\n",
		report.TotalEndpoints, report.CoveredEndpoints,
		float64(report.CoveredEndpoints)/float64(report.TotalEndpoints)*100))

	sb.WriteString("By Classification:\n")
	for class, stats := range report.ClassificationStats {
		sb.WriteString(fmt.Sprintf("  %s: %d/%d (%.1f%%)\n", class, stats.Covered, stats.Total, stats.Coverage))
	}

	if len(report.UncoveredEndpoints) > 0 {
		sb.WriteString(fmt.Sprintf("\nUncovered (%d):\n", len(report.UncoveredEndpoints)))
		for _, name := range report.UncoveredEndpoints {
			sb.WriteString(fmt.Sprintf("  - %s\n", name))
		}
	}

	return sb.String()
}

func LoadFixture(path string) ([]byte, error) {
	return os.ReadFile(path)
}

func LoadFixtureByName(name string) ([]byte, error) {
	path := filepath.Join(fixtureDir, name+"-response.xml")
	return os.ReadFile(path)
}

var timestampPattern = regexp.MustCompile(`(lastModified|created|changed|starred|expires|lastVisited|publishDate)="[^"]*"`)
var datetimePattern = regexp.MustCompile(`(licenseExpires|trialExpires)="[^"]*"`)

func NormalizeTimestamps(xmlContent []byte) []byte {
	result := timestampPattern.ReplaceAll(xmlContent, []byte(`$1="NORMALIZED_TIMESTAMP"`))
	result = datetimePattern.ReplaceAll(result, []byte(`$1="NORMALIZED_DATETIME"`))
	return result
}
