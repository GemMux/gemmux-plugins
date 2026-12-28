// Official GemMux Track B WASM Example Plugin: DLP Sensitive Data Redaction.
//
// Build with standard Go (no TinyGo required):
//   GOOS=wasip1 GOARCH=wasm go build -o dlp-mask.wasm ./plugins/examples/dlp-mask
package main

import (
	"encoding/json"
	"os"
	"regexp"
)

type input struct {
	Hook string `json:"hook"`
	Body string `json:"body"`
}

type output struct {
	Action string `json:"action"`
	Body   string `json:"body,omitempty"`
}

var (
	emailRe  = regexp.MustCompile(`[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`)
	apiKeyRe = regexp.MustCompile(`(AIza[0-9A-Za-z\-_]{20,}|sk-[0-9A-Za-z\-_]{20,})`)
	cnIDRe   = regexp.MustCompile(`\b[1-9]\d{5}(19|20)\d{2}(0[1-9]|1[0-2])(0[1-9]|[12]\d|3[01])\d{3}[\dXx]\b`)
)

func main() {
	var in input
	if err := json.NewDecoder(os.Stdin).Decode(&in); err != nil {
		_ = json.NewEncoder(os.Stdout).Encode(output{Action: "pass"})
		return
	}
	if in.Hook != "request_json" || in.Body == "" {
		_ = json.NewEncoder(os.Stdout).Encode(output{Action: "pass"})
		return
	}

	masked := emailRe.ReplaceAllString(in.Body, "[REDACTED_EMAIL]")
	masked = apiKeyRe.ReplaceAllString(masked, "[REDACTED_KEY]")
	masked = cnIDRe.ReplaceAllString(masked, "[REDACTED_CN_ID]")

	if masked == in.Body {
		_ = json.NewEncoder(os.Stdout).Encode(output{Action: "pass"})
		return
	}
	_ = json.NewEncoder(os.Stdout).Encode(output{
		Action: "mutate",
		Body:   masked,
	})
}
