package main

import (
	"fmt"
	"os"
	"time"

	"github.com/fecailabs/usurp/internal/banner"
	"github.com/fecailabs/usurp/internal/cli"
	"github.com/fecailabs/usurp/internal/httpx"
	"github.com/fecailabs/usurp/internal/output"
	"github.com/fecailabs/usurp/internal/resolve"
	"github.com/fecailabs/usurp/internal/scan"
)

const version = "0.3.1"

func main() {
	config, err := cli.Parse(os.Args[1:])
	if err != nil {
		os.Exit(2)
	}
	if config.Version {
		fmt.Println(version)
		return
	}

	color := !config.NoColor && isTerminal(os.Stderr)
	if !config.Quiet {
		fmt.Fprint(os.Stderr, banner.Render(version, color))
	}

	if len(config.Hosts) == 0 {
		fmt.Fprintln(os.Stderr, "no hosts supplied")
		os.Exit(1)
	}

	if config.Resolver != "" {
		resolve.SetResolver(config.Resolver)
	}

	client := httpx.New(httpx.Options{
		Timeout:  time.Duration(config.Timeout) * time.Second,
		Insecure: config.Insecure,
		Proxy:    config.Proxy,
		Agent:    config.Agent,
	})

	findings := scan.Run(client, config.Hosts, scan.Options{
		Concurrency: config.Concurrency,
		All:         config.All,
	})

	sink := os.Stdout
	if config.Output != "" {
		file, createErr := os.Create(config.Output)
		if createErr != nil {
			fmt.Fprintln(os.Stderr, "output file:", createErr)
			os.Exit(1)
		}
		defer file.Close()
		sink = file
	}

	writer := output.New(sink, color && config.Output == "", config.JSON)
	if reportErr := writer.Report(findings); reportErr != nil {
		fmt.Fprintln(os.Stderr, "write:", reportErr)
		os.Exit(1)
	}
	if !config.JSON && !config.Quiet {
		output.New(os.Stderr, color, false).Summary(len(findings), len(config.Hosts))
	}
}

func isTerminal(file *os.File) bool {
	info, err := file.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}
