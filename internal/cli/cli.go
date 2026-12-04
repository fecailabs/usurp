package cli

import (
	"bufio"
	"flag"
	"io"
	"os"
	"strings"
)

type Config struct {
	Hosts       []string
	List        string
	Concurrency int
	Timeout     int
	Insecure    bool
	Resolver    string
	Proxy       string
	Agent       string
	All         bool
	JSON        bool
	Output      string
	NoColor     bool
	Quiet       bool
	Version     bool
}

func Parse(args []string) (*Config, error) {
	set := flag.NewFlagSet("usurp", flag.ContinueOnError)
	config := &Config{}
	set.StringVar(&config.List, "l", "", "file with one host per line")
	set.IntVar(&config.Concurrency, "c", 40, "concurrent hosts")
	set.IntVar(&config.Timeout, "t", 10, "per-request timeout in seconds")
	set.BoolVar(&config.Insecure, "k", true, "skip TLS certificate verification")
	set.StringVar(&config.Proxy, "proxy", "", "HTTP or SOCKS proxy URL")
	set.StringVar(&config.Resolver, "resolver", "", "custom DNS resolver (host or host:port)")
	set.StringVar(&config.Agent, "a", "usurp", "User-Agent")
	set.BoolVar(&config.All, "all", false, "report potential as well as confirmed takeovers")
	set.BoolVar(&config.JSON, "json", false, "write results as JSON")
	set.StringVar(&config.Output, "o", "", "write output to a file")
	set.BoolVar(&config.NoColor, "nc", false, "disable coloured output")
	set.BoolVar(&config.Quiet, "q", false, "suppress the banner")
	set.BoolVar(&config.Version, "version", false, "print the version and exit")

	flagArgs, positional := partition(args)
	if err := set.Parse(flagArgs); err != nil {
		return nil, err
	}
	config.Hosts = append(positional, set.Args()...)
	if config.List != "" {
		config.Hosts = append(config.Hosts, readFile(config.List)...)
	}
	if len(config.Hosts) == 0 {
		config.Hosts = readStdin(os.Stdin)
	}
	config.Hosts = clean(config.Hosts)
	return config, nil
}

func partition(args []string) ([]string, []string) {
	valueFlags := map[string]bool{
		"l": true, "c": true, "t": true, "proxy": true, "resolver": true, "a": true, "o": true,
	}
	var flagArgs []string
	var positional []string
	for index := 0; index < len(args); index++ {
		token := args[index]
		if strings.HasPrefix(token, "-") && token != "-" {
			flagArgs = append(flagArgs, token)
			name := strings.TrimLeft(token, "-")
			if !strings.Contains(name, "=") && valueFlags[name] && index+1 < len(args) {
				index++
				flagArgs = append(flagArgs, args[index])
			}
			continue
		}
		positional = append(positional, token)
	}
	return flagArgs, positional
}

func readStdin(reader io.Reader) []string {
	info, err := os.Stdin.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice != 0 {
		return nil
	}
	return scan(reader)
}

func readFile(path string) []string {
	file, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer file.Close()
	return scan(file)
}

func scan(reader io.Reader) []string {
	var out []string
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}

func clean(hosts []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, host := range hosts {
		host = strings.TrimSpace(host)
		host = strings.TrimPrefix(host, "http://")
		host = strings.TrimPrefix(host, "https://")
		host = strings.TrimSuffix(host, "/")
		if host == "" || seen[host] {
			continue
		}
		seen[host] = true
		out = append(out, host)
	}
	return out
}
