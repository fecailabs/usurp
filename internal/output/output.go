package output

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/fecailabs/usurp/internal/scan"
)

type Writer struct {
	target io.Writer
	color  bool
	json   bool
}

func New(target io.Writer, color, asJSON bool) *Writer {
	return &Writer{target: target, color: color, json: asJSON}
}

func (w *Writer) Report(findings []scan.Finding) error {
	if w.json {
		encoder := json.NewEncoder(w.target)
		encoder.SetIndent("", "  ")
		return encoder.Encode(findings)
	}
	for _, item := range findings {
		fmt.Fprintf(w.target, "%s %s\n", w.tag(item.State), item.Host)
		service := item.Service
		if service == "" {
			service = "unknown"
		}
		fmt.Fprintf(w.target, "    service %s canonical %s\n", service, item.Canonical)
		fmt.Fprintf(w.target, "    %s\n", item.Detail)
	}
	return nil
}

func (w *Writer) Summary(count, hosts int) {
	fmt.Fprintf(w.target, "%d finding(s) across %d host(s)\n", count, hosts)
}

func (w *Writer) tag(state string) string {
	label := "VULNERABLE"
	code := "31"
	if state == "potential" {
		label = "POTENTIAL"
		code = "33"
	}
	if !w.color {
		return "[" + label + "]"
	}
	return "\x1b[" + code + "m[" + label + "]\x1b[0m"
}
