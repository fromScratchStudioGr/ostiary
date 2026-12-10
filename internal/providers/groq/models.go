package groq

import "github.com/fromScratchStudioGr/ostiary/internal/providers"

var GroqModels = map[string]providers.Model{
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
}
