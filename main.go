package main

import (
	"context"
	"fmt"
	"os"

	baml "github.com/boundaryml/baml/engine/language_client_go/pkg"
	b "github.com/invakid404/baml-client-options-serialization-issue/baml_client"
)

func runTest(clientOptions map[string]any) {
	ctx := context.Background()
	clientRegistry := baml.NewClientRegistry()

	clientRegistry.AddLlmClient("example", "anthropic", clientOptions)
	clientRegistry.SetPrimaryClient("example")

	result, err := b.ExtractResume(
		ctx,
		"Vaibhav Gupta\nvbv@boundaryml.com\n\nExperience:\n- Founder at BoundaryML\n- CV Engineer at Google\n- CV Engineer at Microsoft\n\nSkills:\n- Rust\n- C++",
		b.WithClientRegistry(clientRegistry),
	)
	if err != nil {
		panic(err)
	}

	fmt.Printf("%+v", result)
}

func main() {
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		panic("ANTHROPIC_API_KEY env var not set")
	}

	goodClientOptions := map[string]any{
		"api_key": apiKey,
		"model":   "claude-haiku-4-5-20251001",
		// no metadata
	}
	runTest(goodClientOptions)

	badClientOptions := map[string]any{
		"api_key": apiKey,
		"model":   "claude-haiku-4-5-20251001",
		"metadata": map[string]any{
			"user_id": "some-metadata",
		},
	}
	runTest(badClientOptions)
}
