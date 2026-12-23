// Package providers adapts package protect to the best known AI services. It is
// optional: requests and complete responses need no adapter.
//
// Use All in a Transport to restore streaming responses, whatever the client:
//
//	&protect.Transport{Adapters: providers.All()}
//
// Client is a minimal client that works in the same way with all the services, for
// applications that do not use the provider's own.
package providers

import (
	"fmt"

	"github.com/elencio-dev/anonimiza/protect"
)

// All returns the adapters of every known format.
func All() []protect.Adapter {
	return []protect.Adapter{OpenAIStream, OpenAIResponsesStream, AnthropicStream, GeminiStream, OllamaStream}
}

type object = map[string]any

func child(o object, key string) object { c, _ := o[key].(object); return c }
func list(o object, key string) []any   { l, _ := o[key].([]any); return l }

// add appends the fragment in o[field], if it has text, even if empty.
func add(fragments []protect.Fragment, id string, o object, field string, json bool) []protect.Fragment {
	if _, ok := o[field].(string); !ok {
		return fragments
	}
	return append(fragments, protect.Fragment{ID: id + "/" + field, Object: o, Field: field, JSON: json})
}

// OpenAIStream reads the Chat Completions API, also offered by compatible servers such
// as Ollama, vLLM, LM Studio and llama.cpp.
func OpenAIStream(event map[string]any) (fragments []protect.Fragment, ended []string) {
	for _, c := range list(event, "choices") {
		choice, _ := c.(object)
		id := fmt.Sprintf("chat/%v", choice["index"])
		fragments = add(fragments, id, choice, "text", false) // the older completions API
		delta := child(choice, "delta")
		for _, field := range []string{"content", "refusal", "reasoning_content", "reasoning"} {
			fragments = add(fragments, id, delta, field, false)
		}
		for _, c := range list(delta, "tool_calls") {
			call, _ := c.(object)
			fragments = add(fragments, fmt.Sprintf("%s/tool/%v", id, call["index"]), child(call, "function"), "arguments", true)
		}
		fragments = add(fragments, id+"/function", child(delta, "function_call"), "arguments", true)
		if reason, _ := choice["finish_reason"].(string); reason != "" { // some servers send "" in every event
			ended = append(ended, id+"/*")
		}
	}
	return fragments, ended
}

// OpenAIResponsesStream reads the Responses API.
func OpenAIResponsesStream(event map[string]any) (fragments []protect.Fragment, ended []string) {
	id := fmt.Sprintf("responses/%v/%v/%v", event["item_id"], event["content_index"], event["summary_index"])
	switch event["type"] {
	case "response.output_text.delta", "response.refusal.delta", "response.reasoning_text.delta",
		"response.reasoning_summary_text.delta", "response.custom_tool_call_input.delta":
		return add(nil, id, event, "delta", false), nil
	case "response.function_call_arguments.delta", "response.mcp_call_arguments.delta":
		return add(nil, id, event, "delta", true), nil
	case "response.output_text.done", "response.refusal.done", "response.reasoning_text.done",
		"response.reasoning_summary_text.done", "response.custom_tool_call_input.done",
		"response.function_call_arguments.done", "response.mcp_call_arguments.done":
		return nil, []string{id + "/*"}
	case "response.completed", "response.incomplete", "response.failed":
		return nil, []string{"responses/*"}
	}
	return nil, nil
}

// AnthropicStream reads the Messages API.
func AnthropicStream(event map[string]any) (fragments []protect.Fragment, ended []string) {
	id := fmt.Sprintf("messages/%v", event["index"])
	switch event["type"] {
	case "content_block_delta":
		delta := child(event, "delta")
		switch delta["type"] {
		case "text_delta":
			return add(nil, id, delta, "text", false), nil
		case "thinking_delta":
			return add(nil, id, delta, "thinking", false), nil
		case "input_json_delta":
			return add(nil, id, delta, "partial_json", true), nil
		}
	case "content_block_stop":
		return nil, []string{id + "/*"}
	case "message_stop":
		return nil, []string{"messages/*"}
	}
	return nil, nil
}

// GeminiStream reads streamGenerateContent with alt=sse. Function calls arrive
// complete, and are restored like any other value.
func GeminiStream(event map[string]any) (fragments []protect.Fragment, ended []string) {
	for _, c := range list(event, "candidates") {
		candidate, _ := c.(object)
		index := candidate["index"]
		if index == nil {
			index = 0
		}
		id := fmt.Sprintf("gemini/%v", index)
		for _, p := range list(child(candidate, "content"), "parts") {
			part, _ := p.(object)
			if thought, _ := part["thought"].(bool); thought {
				fragments = add(fragments, id+"/thought", part, "text", false)
			} else {
				fragments = add(fragments, id, part, "text", false)
			}
		}
		if reason, _ := candidate["finishReason"].(string); reason != "" {
			ended = append(ended, id+"/*")
		}
	}
	return fragments, ended
}

// OllamaStream reads Ollama's own API, in both /api/chat and /api/generate.
func OllamaStream(event map[string]any) (fragments []protect.Fragment, ended []string) {
	done, ok := event["done"].(bool)
	if !ok {
		return nil, nil
	}
	message := child(event, "message")
	fragments = add(fragments, "ollama", message, "content", false)
	fragments = add(fragments, "ollama", message, "thinking", false)
	fragments = add(fragments, "ollama", event, "response", false)
	fragments = add(fragments, "ollama", event, "thinking", false)
	if done {
		ended = []string{"ollama/*"}
	}
	return fragments, ended
}
