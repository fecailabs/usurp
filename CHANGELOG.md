# Changelog

## 0.3.1

- Added a `-resolver host[:port]` flag to query a custom DNS server instead of the system
  resolver, which also makes takeover detection testable against a controlled DNS fixture.


## 0.3.0

- Added nameserver (lame-delegation) takeover detection: the raw resolver reads the host's
  and parent's NS records and flags a delegated nameserver that no longer resolves.
- Added a wildcard-DNS guard that suppresses dangling-delegation findings on zones where a
  random sibling label also resolves.

## 0.2.0

- Replaced the standard-library CNAME lookup with a dependency-free raw DNS resolver that
  reads the actual CNAME and A records, so dangling delegations whose targets no longer
  resolve are detected reliably instead of depending on the host's resolver build.
- Dangling detection now keys on the canonical target failing to resolve, not only on the
  host returning NXDOMAIN.
- Each provider now carries a status tier: confirmed providers report high confidence,
  edge-case providers report medium and are promoted to high only when corroborated by the
  response status or headers, and low-signal providers surface only in `-all` mode.
- Findings corroborate body fingerprints with HTTP status codes and characteristic headers.
- Added AWS Elastic Beanstalk, Campaign Monitor, Strikingly and LaunchRock, and tightened
  the Amazon S3 target patterns.

## 0.1.0

Initial release.

- Subdomain takeover detection across a curated catalogue of cloud and SaaS providers.
- CNAME resolution with service-target matching and unclaimed-resource fingerprinting.
- Dangling-delegation detection for canonical names that no longer resolve.
- Confirmed, dangling and optional potential verdicts with confidence levels.
- Host input from arguments, a list file or standard input, de-duplicated and normalised.
- Concurrent resolution and fetching with timeout, proxy and insecure-TLS control.
- Human-readable and JSON output.
