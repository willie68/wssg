package config

import (
	"os"
	"path/filepath"

	"dario.cat/mergo"
	"github.com/stretchr/objx"
	"github.com/willie68/wssg/internal/logging"
	"gopkg.in/yaml.v3"
)

// SiteFile the default filename of the site config file
const SiteFile = "siteconfig.yaml"

// Site the configuration struct of the site
type Site struct {
	BaseURL        string `yaml:"baseurl"`
	Title          string `yaml:"title"`
	Description    string `yaml:"description"`
	Keywords       string `yaml:"keywords"`
	Language       string `yaml:"language"`
	UserProperties objx.Map
}

// SiteDefault the default of the site configuration
var SiteDefault = Site{
	BaseURL:     "example.com",
	Title:       "example",
	Description: "a short description of this site",
	Keywords:    "tutorial basic static website",
	Language:    "en",
	UserProperties: objx.Map{
		"font": "Tahoma, Verdana, sans-serif",
		"webcontact": map[string]string{
			"url":   "mailto:info@example.com",
			"title": "info@example.com",
		},
		"socialmedia": map[string]any{
			"facebook": map[string]string{
				"title": "FB",
				"url":   "https://www.facebook.com/wilfried.klaas/",
			},
			"youtube": map[string]string{
				"title": "YT",
				"url":   "https://www.youtube.com/channel/UCg5ZpZJGuLgz4maETfUc9EA",
			},
		},
		"cookiebanner": map[string]any{
			"enabled": false,
			"text":    "",
		},
	},
}

var (
	// SiteConfig this is the actual main configuration for this site
	SiteConfig Site
	siteLoaded bool
)

func init() {
	_ = mergo.Merge(&SiteConfig, SiteDefault)
	siteLoaded = false
}

// Reset clears cached site and generator configuration so another root can be loaded.
func Reset() {
	siteLoaded = false
	genLoded = false
	cfg = GenDefault
	SiteConfig = Site{}
	_ = mergo.Merge(&SiteConfig, SiteDefault)
}

// LoadSite loading the site config
func LoadSite(rootFolder string) Site {
	if siteLoaded {
		return SiteConfig
	}
	fd := filepath.Join(rootFolder, WssgFolder, SiteFile)
	if _, err := os.Stat(fd); err != nil {
		if os.IsNotExist(err) {
			return SiteConfig
		}
		log.Errorf("site config: %v", err)
	}
	dt, err := os.ReadFile(fd)
	if err != nil {
		log.Errorf("can't read site config: %v", err)
		os.Exit(-1)
	}
	// Load main parts
	err = yaml.Unmarshal(dt, &SiteConfig)
	if err != nil {
		log.Errorf("can't unmashal site config: %v", err)
		os.Exit(-1)
	}
	// Load user properties
	err = yaml.Unmarshal(dt, &SiteConfig.UserProperties)
	if err != nil {
		log.Errorf("can't read site config: %v", err)
		os.Exit(-1)
	}
	siteLoaded = true
	return SiteConfig
}

// MSA converting this site config into a general map
func (s *Site) MSA() objx.Map {
	log := logging.New().WithName("siteconfig")
	output := objx.Map{
		"baseurl":     s.BaseURL,
		"title":       s.Title,
		"description": s.Description,
		"keywords":    s.Keywords,
		"language":    s.Language,
	}
	err := mergo.Merge(&output, s.UserProperties)
	if err != nil {
		log.Errorf("error merging user properties: %v", err)
	}
	return output
}
