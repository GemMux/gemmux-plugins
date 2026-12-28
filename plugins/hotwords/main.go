// Official GemMux Track B WASM Example Plugin: Custom Glossary / Hotwords Injection.
//
// Build:
//   GOOS=wasip1 GOARCH=wasm go build -o hotwords.wasm ./plugins/examples/hotwords
package main

import (
	"encoding/json"
	"os"
	"strings"
)

type input struct {
	Hook   string         `json:"hook"`
	Body   string         `json:"body"`
	Config map[string]any `json:"config"`
}

type output struct {
	Action string `json:"action"`
	Body   string `json:"body,omitempty"`
}

func main() {
	var in input
	if err := json.NewDecoder(os.Stdin).Decode(&in); err != nil || in.Hook != "request_json" || in.Body == "" {
		_ = json.NewEncoder(os.Stdout).Encode(output{Action: "pass"})
		return
	}

	var terms []string
	if rawList, ok := in.Config["hotwords"].([]any); ok {
		for _, v := range rawList {
			if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
				terms = append(terms, strings.TrimSpace(s))
			}
		}
	}
	if len(terms) == 0 {
		_ = json.NewEncoder(os.Stdout).Encode(output{Action: "pass"})
		return
	}

	var doc map[string]any
	if err := json.Unmarshal([]byte(in.Body), &doc); err != nil {
		_ = json.NewEncoder(os.Stdout).Encode(output{Action: "pass"})
		return
	}

	hint := "Domain vocabulary (preserve exact spelling): " + strings.Join(terms, ", ") + "."
	if cur, ok := doc["system_instruction"].(string); ok && cur != "" {
		doc["system_instruction"] = cur + "\n" + hint
	} else if _, hasInput := doc["input"]; hasInput {
		doc["system_instruction"] = hint
	} else if sysObj, ok := doc["systemInstruction"].(map[string]any); ok {
		if parts, ok := sysObj["parts"].([]any); ok {
			sysObj["parts"] = append(parts, map[string]any{"text": hint})
		}
	} else {
		doc["systemInstruction"] = map[string]any{
			"parts": []map[string]any{{"text": hint}},
		}
	}

	outBytes, err := json.Marshal(doc)
	if err != nil {
		_ = json.NewEncoder(os.Stdout).Encode(output{Action: "pass"})
		return
	}
	_ = json.NewEncoder(os.Stdout).Encode(output{
		Action: "mutate",
		Body:   string(outBytes),
	})
}
