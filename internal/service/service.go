package service

import "strings"

type Service struct {
	Name         string
	Targets      []string
	Fingerprints []string
	Dangling     bool
}

var catalog = []Service{
	{"GitHub Pages", []string{"github.io", "github.map.fastly.net"}, []string{
		"There isn't a GitHub Pages site here.",
		"For root URLs (like http://example.com/) you must provide an index.html file",
	}, false},
	{"Heroku", []string{"herokuapp.com", "herokudns.com", "herokussl.com"}, []string{
		"No such app",
		"There's nothing here, yet.",
		"herokucdn.com/error-pages/no-such-app.html",
	}, false},
	{"Amazon S3", []string{"s3.amazonaws.com", "s3-website", "amazonaws.com"}, []string{
		"The specified bucket does not exist",
		"NoSuchBucket",
	}, false},
	{"Amazon CloudFront", []string{"cloudfront.net"}, []string{
		"The request could not be satisfied",
		"ERROR: The request could not be satisfied",
	}, false},
	{"Microsoft Azure", []string{"azurewebsites.net", "cloudapp.net", "cloudapp.azure.com", "trafficmanager.net", "blob.core.windows.net", "azureedge.net", "azure-api.net", "azurecontainer.io"}, []string{
		"404 Web Site not found",
		"The specified blob does not exist",
	}, true},
	{"Bitbucket", []string{"bitbucket.io"}, []string{
		"Repository not found",
		"The page you have requested does not exist",
	}, false},
	{"Shopify", []string{"myshopify.com"}, []string{
		"Sorry, this shop is currently unavailable.",
		"Only one step left!",
	}, false},
	{"Fastly", []string{"fastly.net"}, []string{
		"Fastly error: unknown domain",
		"Please check that this domain has been added to a service",
	}, false},
	{"Ghost", []string{"ghost.io"}, []string{
		"The thing you were looking for is no longer here, or never was",
		"Domain error",
	}, false},
	{"Pantheon", []string{"pantheonsite.io"}, []string{
		"The gods are wise, but do not know of the site which you seek.",
		"404 error unknown site!",
	}, false},
	{"Tumblr", []string{"domains.tumblr.com"}, []string{
		"Whatever you were looking for doesn't currently exist at this address.",
		"There's nothing here.",
	}, false},
	{"WordPress", []string{"wordpress.com"}, []string{
		"Do you want to register",
	}, false},
	{"Zendesk", []string{"zendesk.com"}, []string{
		"Help Center Closed",
		"this help center no longer exists",
	}, false},
	{"Read the Docs", []string{"readthedocs.io", "readthedocs.org"}, []string{
		"unknown to Read the Docs",
	}, false},
	{"Surge", []string{"surge.sh"}, []string{
		"project not found",
	}, false},
	{"Unbounce", []string{"unbouncepages.com"}, []string{
		"The requested URL was not found on this server.",
	}, false},
	{"Webflow", []string{"proxy-ssl.webflow.com", "proxy.webflow.com", "webflow.io"}, []string{
		"The page you are looking for doesn't exist or has been moved.",
	}, false},
	{"Help Scout", []string{"helpscoutdocs.com"}, []string{
		"No settings were found for this company:",
	}, false},
	{"Helpjuice", []string{"helpjuice.com"}, []string{
		"We could not find what you're looking for.",
	}, false},
	{"Teamwork", []string{"teamwork.com"}, []string{
		"Oops - We didn't find your site.",
	}, false},
	{"Cargo", []string{"cargocollective.com"}, []string{
		"If you're moving your domain away from Cargo you must make this configuration through your registrar's DNS control panel.",
	}, false},
	{"Intercom", []string{"custom.intercom.help"}, []string{
		"This page is reserved for artistic dog thanks.",
		"Uh oh. That page doesn't exist.",
	}, false},
	{"Agile CRM", []string{"agilecrm.com"}, []string{
		"Sorry, this page is no longer available.",
	}, false},
	{"Aftership", []string{"aftership.com"}, []string{
		"Oops.</h2><p class=\"text-muted\">The page you're looking for doesn't exist.",
	}, false},
	{"Tilda", []string{"tilda.ws"}, []string{
		"Please renew your subscription",
		"Domain has been assigned",
	}, false},
	{"Netlify", []string{"netlify.app", "netlify.com"}, []string{
		"Not found - Request ID",
	}, true},
	{"Vercel", []string{"vercel.app", "vercel-dns.com", "now.sh"}, []string{
		"The deployment could not be found on Vercel.",
		"DEPLOYMENT_NOT_FOUND",
	}, false},
	{"Wix", []string{"wixdns.net", "wix.com"}, []string{
		"Error ConnectYourDomain occurred",
	}, false},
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

func Count() int {
	return len(catalog)
}
