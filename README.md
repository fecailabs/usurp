# usurp

A fast, dependency-free subdomain takeover scanner. usurp resolves each host's canonical
name, matches it against a curated catalogue of cloud and SaaS providers, fetches the host
to confirm an unclaimed-resource page, and separately flags dangling delegations whose
targets no longer resolve.

## Features

- Takeover detection for a curated catalogue of providers including GitHub Pages, Heroku,
  Amazon S3 and CloudFront, Microsoft Azure, Bitbucket, Shopify, Fastly, Ghost, Pantheon,
  Tumblr, Zendesk, Read the Docs, Surge, Webflow, Vercel and more.
- Canonical-name matching combined with provider-specific unclaimed-page fingerprints, so a
  finding reflects an actually claimable resource rather than a bare CNAME.
- A dependency-free raw DNS resolver that reads the real CNAME and A records, so dangling
  delegations are detected reliably regardless of the host's resolver build.
- Per-provider status tiers: confirmed providers report high confidence, edge-case
  providers report medium and are promoted to high only when corroborated by the response
  status code or characteristic headers, and low-signal providers surface only in `-all`
  mode.
- Confirmed and dangling verdicts by default, with an optional mode that also reports
  unconfirmed potentials.
- Host input from arguments, a list file (`-l`) or standard input, de-duplicated and
  normalised.
- Concurrent resolution and fetching with timeout, proxy and insecure-TLS control.
- Human-readable and JSON output.
- A single static binary with no third-party dependencies.

## Install

```bash
go install github.com/fecailabs/usurp@latest
```

Or build from source:

```bash
git clone https://github.com/fecailabs/usurp
cd usurp
go build -o usurp .
```

## Usage

```bash
usurp blog.example.com shop.example.com
```

From a file or a pipeline:

```bash
usurp -l subdomains.txt
cat subdomains.txt | usurp -json
```

### Options

| Flag | Description |
| --- | --- |
| `-l` | File with one host per line |
| `-c` | Concurrent hosts (default 40) |
| `-t` | Per-request timeout in seconds (default 10) |
| `-k` | Skip TLS certificate verification (default on) |
| `-proxy` | HTTP or SOCKS proxy URL |
| `-a` | User-Agent |
| `-all` | Report potential as well as confirmed takeovers |
| `-json` | Write results as JSON |
| `-o` | Write output to a file |
| `-nc` | Disable coloured output |
| `-q` | Suppress the banner |
| `-version` | Print the version and exit |

## Scope

usurp is for authorised security testing and research. Only test domains you own or are
explicitly permitted to assess.

## License

MIT, see [LICENSE](LICENSE).
