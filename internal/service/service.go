package service

import (
	"net/http"
	"strings"
)

const (
	Vulnerable    = "vulnerable"
	Edge          = "edge"
	Informational = "informational"
)

type Service struct {
	Name         string
	Targets      []string
	Fingerprints []string
	Dangling     bool
	Status       string
	StatusHints  []int
	HeaderHints  map[string]string
}

var catalog = []Service{
	{"GitHub Pages", []string{"github.io", "github.map.fastly.net"}, []string{
		"There isn't a GitHub Pages site here.",
		"For root URLs (like http://example.com/) you must provide an index.html file",
	}, false, Edge, []int{404}, map[string]string{"Server": "GitHub.com"}},
	{"Heroku", []string{"herokuapp.com", "herokudns.com", "herokussl.com"}, []string{
		"No such app",
		"There's nothing here, yet.",
		"herokucdn.com/error-pages/no-such-app.html",
	}, false, Edge, []int{404}, nil},
	{"Amazon S3", []string{"s3.amazonaws.com", "s3-website", ".s3-website-", ".s3.", "amazons3"}, []string{
		"The specified bucket does not exist",
		"NoSuchBucket",
	}, false, Vulnerable, []int{404}, map[string]string{"Server": "AmazonS3"}},
	{"Amazon CloudFront", []string{"cloudfront.net"}, []string{
		"The request could not be satisfied",
		"ERROR: The request could not be satisfied",
	}, false, Informational, nil, map[string]string{"X-Cache": "cloudfront"}},
	{"AWS Elastic Beanstalk", []string{"elasticbeanstalk.com"}, nil, true, Vulnerable, nil, nil},
	{"Microsoft Azure", []string{"azurewebsites.net", "cloudapp.net", "cloudapp.azure.com", "trafficmanager.net", "blob.core.windows.net", "azureedge.net", "azure-api.net", "azurecontainer.io"}, []string{
		"404 Web Site not found",
		"The specified blob does not exist",
	}, true, Vulnerable, nil, nil},
	{"Bitbucket", []string{"bitbucket.io"}, []string{
		"Repository not found",
		"The page you have requested does not exist",
	}, false, Vulnerable, []int{404}, nil},
	{"Shopify", []string{"myshopify.com"}, []string{
		"Sorry, this shop is currently unavailable.",
		"Only one step left!",
	}, false, Edge, nil, nil},
	{"Fastly", []string{"fastly.net"}, []string{
		"Fastly error: unknown domain",
		"Please check that this domain has been added to a service",
	}, false, Informational, nil, nil},
	{"Ghost", []string{"ghost.io"}, []string{
		"The thing you were looking for is no longer here, or never was",
		"Domain error",
	}, false, Vulnerable, nil, nil},
	{"Pantheon", []string{"pantheonsite.io"}, []string{
		"The gods are wise, but do not know of the site which you seek.",
		"404 error unknown site!",
	}, false, Vulnerable, []int{404}, nil},
	{"Tumblr", []string{"domains.tumblr.com"}, []string{
		"Whatever you were looking for doesn't currently exist at this address.",
		"There's nothing here.",
	}, false, Edge, nil, nil},
	{"WordPress", []string{"wordpress.com"}, []string{
		"Do you want to register",
	}, false, Informational, nil, nil},
	{"Zendesk", []string{"zendesk.com"}, []string{
		"Help Center Closed",
		"this help center no longer exists",
	}, false, Informational, nil, nil},
	{"Read the Docs", []string{"readthedocs.io", "readthedocs.org"}, []string{
		"unknown to Read the Docs",
	}, false, Vulnerable, nil, nil},
	{"Surge", []string{"surge.sh"}, []string{
		"project not found",
	}, false, Vulnerable, nil, nil},
	{"Unbounce", []string{"unbouncepages.com"}, []string{
		"The requested URL was not found on this server.",
	}, false, Informational, nil, nil},
	{"Webflow", []string{"proxy-ssl.webflow.com", "proxy.webflow.com", "webflow.io"}, []string{
		"The page you are looking for doesn't exist or has been moved.",
	}, false, Edge, []int{404}, nil},
	{"Help Scout", []string{"helpscoutdocs.com"}, []string{
		"No settings were found for this company:",
	}, false, Vulnerable, nil, nil},
	{"Helpjuice", []string{"helpjuice.com"}, []string{
		"We could not find what you're looking for.",
	}, false, Vulnerable, nil, nil},
	{"Teamwork", []string{"teamwork.com"}, []string{
		"Oops - We didn't find your site.",
	}, false, Vulnerable, nil, nil},
	{"Cargo", []string{"cargocollective.com"}, []string{
		"If you're moving your domain away from Cargo you must make this configuration through your registrar's DNS control panel.",
	}, false, Vulnerable, nil, nil},
	{"Intercom", []string{"custom.intercom.help"}, []string{
		"This page is reserved for artistic dog thanks.",
		"Uh oh. That page doesn't exist.",
	}, false, Edge, nil, nil},
	{"Campaign Monitor", []string{"createsend.com"}, []string{
		"Double check the URL",
		"Trying to access your account?",
	}, false, Vulnerable, nil, nil},
	{"Aftership", []string{"aftership.com"}, []string{
		"Oops.</h2><p class=\"text-muted\">The page you're looking for doesn't exist.",
	}, false, Vulnerable, nil, nil},
	{"Tilda", []string{"tilda.ws"}, []string{
		"Please renew your subscription",
		"Domain has been assigned",
	}, false, Edge, nil, nil},
	{"Strikingly", []string{"s.strikinglydns.com", "strikinglydns.com"}, []string{
		"But if you're looking to build your own website",
		"page not found",
	}, false, Vulnerable, nil, nil},
	{"LaunchRock", []string{"launchrock.com"}, []string{
		"It looks like you may have taken a wrong turn somewhere.",
	}, false, Vulnerable, nil, nil},
	{"Netlify", []string{"netlify.app", "netlify.com"}, []string{
		"Not found - Request ID",
	}, true, Edge, []int{404}, nil},
	{"Vercel", []string{"vercel.app", "vercel-dns.com", "now.sh"}, []string{
		"The deployment could not be found on Vercel.",
		"DEPLOYMENT_NOT_FOUND",
	}, false, Edge, nil, nil},
	{"Wix", []string{"wixdns.net", "wix.com"}, []string{
		"Error ConnectYourDomain occurred",
	}, false, Edge, nil, nil},
}

func ByTarget(canonical string) (Service, bool) {
	lower := strings.ToLower(canonical)
	for _, item := range catalog {
		for _, suffix := range item.Targets {
			if strings.Contains(lower, strings.ToLower(suffix)) {
				return item, true
			}
		}
	}
	return Service{}, false
}

func (s Service) Unclaimed(body string) bool {
	for _, fingerprint := range s.Fingerprints {
		if strings.Contains(body, fingerprint) {
			return true
		}
	}
	return false
}

func (s Service) Corroborated(status int, header http.Header) bool {
	for _, hint := range s.StatusHints {
		if hint == status {
			return true
		}
	}
	for name, substring := range s.HeaderHints {
		if strings.Contains(strings.ToLower(header.Get(name)), strings.ToLower(substring)) {
			return true
		}
	}
	return false
}

func Count() int {
	return len(catalog)
}
