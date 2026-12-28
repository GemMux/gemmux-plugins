//go:build wasm

// Official GemMux Track B WASM Example Plugin: External Billing Webhook Sync.
// Demonstrates calling the host-sandboxed `env.gemmux_http_call` ABI from WASI Go.
//
// Build:
//   GOOS=wasip1 GOARCH=wasm go build -o billing-webhook.wasm ./plugins/examples/billing-webhook
package main

import (
	"encoding/json"
	"os"
	"unsafe"
)

//go:wasmimport env gemmux_http_call
func gemmuxHTTPCall(reqPtr, reqLen, respPtr, respCap uint32) int32

type input struct {
	Hook   string         `json:"hook"`
	Usage  any            `json:"usage"`
	Config map[string]any `json:"config"`
}

func main() {
	var in input
	if err := json.NewDecoder(os.Stdin).Decode(&in); err != nil || in.Hook != "usage_settled" {
		_, _ = os.Stdout.WriteString(`{"action":"pass"}`)
		return
	}
	webhookURL, _ := in.Config["webhook_url"].(string)
	if webhookURL == "" {
		_, _ = os.Stdout.WriteString(`{"action":"pass"}`)
		return
	}

	payload, _ := json.Marshal(in.Usage)
	reqJSON, _ := json.Marshal(map[string]any{
		"method":  "POST",
		"url":     webhookURL,
		"headers": map[string]string{"Content-Type": "application/json"},
		"body":    string(payload),
	})
	respBuf := make([]byte, 4096)
	_ = gemmuxHTTPCall(
		uint32(uintptr(unsafe.Pointer(&reqJSON[0]))),
		uint32(len(reqJSON)),
		uint32(uintptr(unsafe.Pointer(&respBuf[0]))),
		uint32(len(respBuf)),
	)
	_, _ = os.Stdout.WriteString(`{"action":"pass"}`)
}
