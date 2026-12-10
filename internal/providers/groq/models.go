package groq

import "github.com/fromScratchStudioGr/ostiary/internal/providers"

var GroqModels = map[string]providers.Model{
	// Production models
	"openai/gpt-oss-20b": {
		Id:                   "openai/gpt-oss-20b",
		Name:                 "GPT-OSS 20B",
		Provider:             "groq",
		Endpoint:             providers.OpenAIEndpoint,
		AuthenticationHeader: providers.Bearer,
		Cost: providers.Cost{
			Input:     0.17,
			Output:    0.36,
			CacheRead: providers.Price(0.09),
		},
	},
	"openai/gpt-oss-120b": {
		Id:                   "openai/gpt-oss-120b",
		Name:                 "GPT-OSS 120B",
		Provider:             "groq",
		Endpoint:             providers.OpenAIEndpoint,
		AuthenticationHeader: providers.Bearer,
		Cost: providers.Cost{
			Input:     0.33,
			Output:    0.71,
			CacheRead: providers.Price(0.17),
		},
	},

	// Preview models
	"meta-llama/llama-prompt-guard-2-22m": {
		Id:                   "meta-llama/llama-prompt-guard-2-22m",
		Name:                 "Llama Prompt Guard 2 22M",
		Provider:             "groq",
		Endpoint:             providers.OpenAIEndpoint,
		AuthenticationHeader: providers.Bearer,
		Cost: providers.Cost{
			Input:     0.03,
			Output:    0.03,
			CacheRead: providers.Price(0.015),
		},
	},
	"meta-llama/llama-prompt-guard-2-86m": {
		Id:                   "meta-llama/llama-prompt-guard-2-86m",
		Name:                 "Prompt Guard 2 86M",
		Provider:             "groq",
		Endpoint:             providers.OpenAIEndpoint,
		AuthenticationHeader: providers.Bearer,
		Cost: providers.Cost{
			Input:     0.04,
			Output:    0.04,
			CacheRead: providers.Price(0.02),
		},
	},
	"openai/gpt-oss-safeguard-20b": {
		Id:                   "openai/gpt-oss-safeguard-20b",
		Name:                 "Safety GPT OSS 20B",
		Provider:             "groq",
		Endpoint:             providers.OpenAIEndpoint,
		AuthenticationHeader: providers.Bearer,
		Cost: providers.Cost{
			Input:     0.17,
			Output:    0.36,
			CacheRead: providers.Price(0.09),
		},
	},
	"qwen/qwen3.8-27b": {
		Id:                   "qwen/qwen3.8-27b",
		Name:                 "Qwen/Qwen3.8-27B",
		Provider:             "groq",
		Endpoint:             providers.OpenAIEndpoint,
		AuthenticationHeader: providers.Bearer,
		Cost: providers.Cost{
			Input:     0.80,
			Output:    4.00,
			CacheRead: providers.Price(0.40),
		},
	},
}
