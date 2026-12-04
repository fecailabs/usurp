# Changelog

## 0.1.0

Initial release.

- Subdomain takeover detection across a curated catalogue of cloud and SaaS providers.
- CNAME resolution with service-target matching and unclaimed-resource fingerprinting.
- Dangling-delegation detection for canonical names that no longer resolve.
- Confirmed, dangling and optional potential verdicts with confidence levels.
- Host input from arguments, a list file or standard input, de-duplicated and normalised.
- Concurrent resolution and fetching with timeout, proxy and insecure-TLS control.
- Human-readable and JSON output.
