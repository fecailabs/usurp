package scan

import (
	"sort"
	"sync"

	"github.com/fecailabs/usurp/internal/httpx"
	"github.com/fecailabs/usurp/internal/resolve"
	"github.com/fecailabs/usurp/internal/service"
)

type Finding struct {
	Host       string `json:"host"`
	Canonical  string `json:"canonical,omitempty"`
	Service    string `json:"service,omitempty"`
	State      string `json:"state"`
	Detail     string `json:"detail"`
	Confidence string `json:"confidence"`
}

type Options struct {
	Concurrency int
	All         bool
}

func Run(client *httpx.Client, hosts []string, options Options) []Finding {
	concurrency := options.Concurrency
	if concurrency < 1 {
		concurrency = 1
	}
	semaphore := make(chan struct{}, concurrency)
	var mutex sync.Mutex
	var findings []Finding
	var waitGroup sync.WaitGroup

	for _, host := range hosts {
		waitGroup.Add(1)
		semaphore <- struct{}{}
		go func(name string) {
			defer waitGroup.Done()
			defer func() { <-semaphore }()
			if finding, ok := inspect(client, options, name); ok {
				mutex.Lock()
				findings = append(findings, finding)
				mutex.Unlock()
			}
		}(host)
	}
	waitGroup.Wait()

	sort.Slice(findings, func(a, b int) bool {
		return findings[a].Host < findings[b].Host
	})
	return findings
}

func inspect(client *httpx.Client, options Options, host string) (Finding, bool) {
	record := resolve.Lookup(host)
	matched, ok := service.ByTarget(record.Canonical)

	if ok {
		if matched.Dangling && record.Dangling {
			return Finding{
				Host: host, Canonical: record.Canonical, Service: matched.Name,
				State: "vulnerable", Confidence: "high",
				Detail: "canonical name points at " + matched.Name + " and the target no longer resolves",
			}, true
		}
		response, fetched := client.Fetch(host)
		if fetched && matched.Unclaimed(response.Body) {
			return classify(host, record.Canonical, matched, response, options)
		}
		if options.All {
			return Finding{
				Host: host, Canonical: record.Canonical, Service: matched.Name,
				State: "potential", Confidence: "low",
				Detail: "canonical name points at " + matched.Name + "; claim status was not confirmed",
			}, true
		}
		return Finding{}, false
	}

	if record.Dangling {
		return Finding{
			Host: host, Canonical: record.Canonical,
			State: "vulnerable", Confidence: "medium",
			Detail: "canonical name " + record.Canonical + " does not resolve, leaving a dangling delegation",
		}, true
	}
	return Finding{}, false
}

func classify(host, canonical string, matched service.Service, response httpx.Response, options Options) (Finding, bool) {
	corroborated := matched.Corroborated(response.Status, response.Header)
	switch matched.Status {
	case service.Informational:
		if !options.All {
			return Finding{}, false
		}
		return Finding{
			Host: host, Canonical: canonical, Service: matched.Name,
			State: "potential", Confidence: "low",
			Detail: matched.Name + " returned its shared not-found page; this provider rarely yields a takeover",
		}, true
	case service.Edge:
		confidence := "medium"
		detail := "canonical name points at " + matched.Name + " and the unclaimed-page fingerprint matched"
		if corroborated {
			confidence = "high"
			detail += ", corroborated by the response status or headers"
		}
		return Finding{
			Host: host, Canonical: canonical, Service: matched.Name,
			State: "vulnerable", Confidence: confidence, Detail: detail,
		}, true
	default:
		return Finding{
			Host: host, Canonical: canonical, Service: matched.Name,
			State: "vulnerable", Confidence: "high",
			Detail: "canonical name points at " + matched.Name + " and the service returned an unclaimed-resource page",
		}, true
	}
}
