package engine

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// AppVersion is the current semantic version of Anhe Player.
// Keep in sync with nsgo.yaml and release tags.
const AppVersion = "0.1.0"

// ReleaseInfo represents the minimal payload from GitHub's latest release API.
type ReleaseInfo struct {
	TagName string `json:"tag_name"`
	HTMLURL string `json:"html_url"`
}

var updateHTTPClient = &http.Client{
	Timeout: 10 * time.Second,
}

// CheckForUpdate queries endpoint (defaults to GitHub Releases API when empty)
// and reports whether a newer semantic version than currentVersion is available.
func CheckForUpdate(endpoint, currentVersion string) (hasUpdate bool, latestTag, releaseURL string, err error) {
	if endpoint == "" {
		endpoint = "https://api.github.com/repos/jameingh/anhe/releases/latest"
	}
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return false, "", "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "AnhePlayer/"+currentVersion)

	resp, err := updateHTTPClient.Do(req)
	if err != nil {
		return false, "", "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return false, "", "", fmt.Errorf("update check HTTP %d", resp.StatusCode)
	}
	var rel ReleaseInfo
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return false, "", "", err
	}
	if compareSemver(rel.TagName, currentVersion) > 0 {
		return true, rel.TagName, rel.HTMLURL, nil
	}
	return false, rel.TagName, rel.HTMLURL, nil
}

// compareSemver returns 1 if a > b, -1 if a < b, 0 if equal.
func compareSemver(a, b string) int {
	pa := parseSemver(a)
	pb := parseSemver(b)
	for i := 0; i < 3; i++ {
		if pa[i] > pb[i] {
			return 1
		}
		if pa[i] < pb[i] {
			return -1
		}
	}
	return 0
}

func parseSemver(v string) [3]int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if idx := strings.IndexAny(v, "-+"); idx >= 0 {
		v = v[:idx]
	}
	parts := strings.Split(v, ".")
	var out [3]int
	for i := 0; i < 3 && i < len(parts); i++ {
		n, err := strconv.Atoi(parts[i])
		if err == nil && n >= 0 {
			out[i] = n
		}
	}
	return out
}
