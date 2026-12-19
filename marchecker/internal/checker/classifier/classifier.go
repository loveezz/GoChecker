package classifier

import (
	"net/url"
	"strings"

	"marchecker/pkg/models"
)

// Match links a normalized domain to a catalog service.
type Match struct {
	Service          models.Service
	NormalizedDomain string
}

// Classifier maps cookie domains to local services and categories.
type Classifier struct {
	services      []models.Service
	byID          map[string]models.Service
	domainToSvcs  map[string][]models.Service
	sortedDomains []string
}

// New builds a fast domain classifier from the given service catalog.
func New(services []models.Service) *Classifier {
	c := &Classifier{
		services:     make([]models.Service, len(services)),
		byID:         make(map[string]models.Service, len(services)),
		domainToSvcs: make(map[string][]models.Service),
	}
	copy(c.services, services)

	seenDomain := make(map[string]bool)
	for _, s := range c.services {
		c.byID[s.ID] = s
		allDomains := make([]string, 0, len(s.Domains)+len(s.CustomDomains))
		allDomains = append(allDomains, s.Domains...)
		allDomains = append(allDomains, s.CustomDomains...)
		for _, d := range allDomains {
			nd := NormalizeDomain(d)
			if nd == "" {
				continue
			}
			c.domainToSvcs[nd] = append(c.domainToSvcs[nd], s)
			if !seenDomain[nd] {
				seenDomain[nd] = true
				c.sortedDomains = append(c.sortedDomains, nd)
			}
		}
	}
	// Sort longest domain first so "mail.google.com" matches Gmail before "google.com".
	for i := 0; i < len(c.sortedDomains); i++ {
		for j := i + 1; j < len(c.sortedDomains); j++ {
			if len(c.sortedDomains[j]) > len(c.sortedDomains[i]) {
				c.sortedDomains[i], c.sortedDomains[j] = c.sortedDomains[j], c.sortedDomains[i]
			}
		}
	}
	return c
}

// NormalizeDomain cleans leading dots, schemes, ports, paths, and whitespace.
func NormalizeDomain(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return ""
	}
	if strings.Contains(s, "://") {
		if u, err := url.Parse(s); err == nil && u.Hostname() != "" {
			s = u.Hostname()
		}
	}
	if idx := strings.IndexByte(s, '/'); idx >= 0 {
		s = s[:idx]
	}
	if idx := strings.IndexByte(s, ':'); idx >= 0 {
		s = s[:idx]
	}
	s = strings.TrimLeft(s, ".")
	s = strings.TrimRight(s, ".")
	return s
}

// ClassifyDomain returns the best matching service for a cookie domain, if any.
// When filterIDs is non-empty, only services in filterIDs are considered.
func (c *Classifier) ClassifyDomain(rawDomain string, filterIDs map[string]bool) (*Match, bool) {
	nd := NormalizeDomain(rawDomain)
	if nd == "" {
		return nil, false
	}
	for _, candidate := range c.sortedDomains {
		if nd == candidate || strings.HasSuffix(nd, "."+candidate) {
			svcs := c.domainToSvcs[candidate]
			for _, s := range svcs {
				if len(filterIDs) == 0 || filterIDs[s.ID] {
					return &Match{Service: s, NormalizedDomain: nd}, true
				}
			}
		}
	}
	return nil, false
}

// ServiceByID returns a service definition by ID.
func (c *Classifier) ServiceByID(id string) (models.Service, bool) {
	s, ok := c.byID[id]
	return s, ok
}

// Services returns all loaded services.
func (c *Classifier) Services() []models.Service {
	out := make([]models.Service, len(c.services))
	copy(out, c.services)
	return out
}

// ResolveSelectedServices expands selected category IDs and service IDs into a unique set.
func (c *Classifier) ResolveSelectedServices(categoryIDs, serviceIDs []string) map[string]bool {
	selected := make(map[string]bool)
	for _, id := range serviceIDs {
		if _, ok := c.byID[id]; ok {
			selected[id] = true
		}
	}
	for _, cat := range categoryIDs {
		if cat == "all" {
			for _, s := range c.services {
				selected[s.ID] = true
			}
			continue
		}
		for _, s := range c.services {
			if s.CategoryID == cat {
				selected[s.ID] = true
			}
		}
	}
	return selected
}
