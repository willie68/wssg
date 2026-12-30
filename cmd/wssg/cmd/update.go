package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"golang.org/x/term"
)

const (
	latestReleaseAPI   = "https://api.github.com/repos/willie68/wssg/releases/latest"
	updateCheckTimeout = 2 * time.Second
	maxReleaseBody     = 1 << 20
)

type githubRelease struct {
	TagName string `json:"tag_name"`
	HTMLURL string `json:"html_url"`
}

func checkForUpdate() {
	checkForUpdateWith(CmdVersion.Version(), latestReleaseAPI, &http.Client{Timeout: updateCheckTimeout}, os.Stderr)
}

func checkForUpdateWith(current, apiURL string, client *http.Client, out io.Writer) {
	current = strings.TrimSpace(current)
	if current == "" || current == "dev" {
		return
	}

	release, err := fetchLatestRelease(apiURL, client)
	if err != nil {
		return
	}
	if !isNewerVersion(release.TagName, current) {
		return
	}
	if strings.TrimSpace(release.HTMLURL) == "" {
		return
	}

	fmt.Fprintf(out, "newer wssg version available: %s (current: %s)\n%s\n", release.TagName, displayVersion(current), formatReleaseLink(release.HTMLURL, out))
}

func fetchLatestRelease(apiURL string, client *http.Client) (githubRelease, error) {
	req, err := http.NewRequest(http.MethodGet, apiURL, nil)
	if err != nil {
		return githubRelease{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "wssg-update-check")

	resp, err := client.Do(req)
	if err != nil {
		return githubRelease{}, err
	}
	defer func() {
		_ = resp.Body.Close()
	}()
	if resp.StatusCode != http.StatusOK {
		return githubRelease{}, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxReleaseBody+1))
	if err != nil {
		return githubRelease{}, err
	}
	if len(body) > maxReleaseBody {
		return githubRelease{}, fmt.Errorf("release response too large")
	}

	var release githubRelease
	if err := json.Unmarshal(body, &release); err != nil {
		return githubRelease{}, err
	}
	if strings.TrimSpace(release.TagName) == "" {
		return githubRelease{}, fmt.Errorf("missing tag_name")
	}
	return release, nil
}

func isNewerVersion(latest, current string) bool {
	latestParts, ok := parseVersion(latest)
	if !ok {
		return false
	}
	currentParts, ok := parseVersion(current)
	if !ok {
		return false
	}
	for i := 0; i < 3; i++ {
		if latestParts[i] > currentParts[i] {
			return true
		}
		if latestParts[i] < currentParts[i] {
			return false
		}
	}
	return false
}

func parseVersion(value string) ([3]int, bool) {
	value = strings.TrimSpace(value)
	value = strings.TrimPrefix(value, "v")
	value = strings.TrimPrefix(value, "V")
	parts := strings.Split(value, ".")
	if len(parts) < 2 || len(parts) > 3 {
		return [3]int{}, false
	}

	var parsed [3]int
	for i, part := range parts {
		if part == "" {
			return [3]int{}, false
		}
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return [3]int{}, false
		}
		parsed[i] = n
	}
	return parsed, true
}

func displayVersion(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return value
	}
	if strings.HasPrefix(strings.ToLower(value), "v") {
		return value
	}
	return "v" + value
}

func formatReleaseLink(url string, out io.Writer) string {
	file, ok := out.(*os.File)
	if !ok || !term.IsTerminal(int(file.Fd())) {
		return url
	}
	return "\x1b]8;;" + url + "\x1b\\" + url + "\x1b]8;;\x1b\\"
}
