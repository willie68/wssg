package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// GenerateFile the file name of the generator config
const GenerateFile = "generate.yaml"

// Generate the configuration for the generator
type Generate struct {
	// Output where to output the generated site files
	Output string `yaml:"output"`
	// Processors conect mime types with processors
	ProcMime map[string]string `yaml:"procmime"`
	// Autoreload script
	Autoreload string `yaml:"autoreload"`
	// force forces to create everything newly
	Force bool `yaml:"force"`
	// this is the part before all of the website starts, used when a page is deployed with a subpath
	Basepath string `yaml:"basepath"`
}

var (
	// GenDefault the default generator config
	GenDefault = Generate{
		Output: fmt.Sprintf("./%s/output", WssgFolder),
		ProcMime: map[string]string{
			"text/html":     "plain",
			"text/markdown": "markdown",
			"text/plain":    "plain",
		},
		Autoreload: "",
		Basepath:   "/",
	}
	// cfg the actual generator config
	cfg      Generate
	genLoded bool
)

func init() {
	cfg = GenDefault
}

// NormalizeBasepath returns a URL prefix that always starts and ends with /.
// An empty value becomes /.
func NormalizeBasepath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" || path == "/" {
		return "/"
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	if !strings.HasSuffix(path, "/") {
		path += "/"
	}
	return path
}

// JoinBasepath appends elem to a normalized base path.
func JoinBasepath(base, elem string) string {
	base = NormalizeBasepath(base)
	elem = strings.TrimPrefix(elem, "/")
	return base + elem
}

// JoinSitePath prefixes a site asset or page path with the base path.
// Absolute URLs and mailto links are returned unchanged.
func JoinSitePath(base, path string) string {
	if path == "" {
		return NormalizeBasepath(base)
	}
	if strings.Contains(path, "://") || strings.HasPrefix(path, "mailto:") {
		return path
	}
	return JoinBasepath(base, path)
}

// LoadGenConfig loading the generator config from the site
func LoadGenConfig(rootFolder string) Generate {
	if genLoded {
		return cfg
	}
	fd := filepath.Join(rootFolder, WssgFolder, GenerateFile)
	if _, err := os.Stat(fd); err != nil {
		if os.IsNotExist(err) {
			cfg.Basepath = NormalizeBasepath(cfg.Basepath)
			return cfg
		}
		log.Errorf("site config: %v", err)
	}
	dt, err := os.ReadFile(fd)
	if err != nil {
		log.Errorf("can't read generator config: %v", err)
		os.Exit(-1)
	}
	err = yaml.Unmarshal(dt, &cfg)
	if err != nil {
		log.Errorf("can't read generator config: %v", err)
		os.Exit(-1)
	}
	genLoded = true
	cfg.Basepath = NormalizeBasepath(cfg.Basepath)
	return cfg
}
