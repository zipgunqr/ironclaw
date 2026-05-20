package main

import (
	"context"
	"fmt"
	"strings"
)

type Assistant struct {
	Name         string
	LocalBackend ModelBackend
	WebBackend   ModelBackend
	Memory       *MemoryStore
}

func (a Assistant) Handle(ctx context.Context, rawPrompt string) (string, error) {
	intent := ParseIntent(rawPrompt)

	if intent.Mode == ModeLearn {
		return a.learn(intent.Prompt)
	}

	spinner := NewSpinner(fmt.Sprintf("%s is thinking in %s mode", a.Name, intent.Mode))
	spinner.Start()
	defer spinner.Stop()

	memoryContext := ""
	if a.Memory != nil {
		memoryContext = a.Memory.Context(12)
	}

	backend := a.route(intent)
	req := ModelRequest{
		Mode:          intent.Mode,
		SystemPrompt:  SystemPromptForMode(intent.Mode),
		UserPrompt:    intent.Prompt,
		MemoryContext: memoryContext,
	}

	return backend.Generate(ctx, req)
}

func (a Assistant) learn(note string) (string, error) {
	note = strings.TrimSpace(note)
	if note == "" {
		return "Usage: :learn <durable DevOps fact, preference, environment detail, or runbook note>", nil
	}

	if a.Memory == nil {
		return "", fmt.Errorf("memory store is not available")
	}

	entry := MemoryEntry{
		Kind: "learned_fact",
		Text: note,
		Tags: []string{"devops", "aws"},
	}

	if err := a.Memory.Append(entry); err != nil {
		return "", err
	}

	return "Learned and saved locally. I will include this in future DevOps context.", nil
}

func (a Assistant) route(intent Intent) ModelBackend {
	if intent.ForceBackend == ForceLocal {
		return a.LocalBackend
	}

	if intent.ForceBackend == ForceWeb {
		return a.WebBackend
	}

	if intent.Mode == ModeAWS || intent.Mode == ModeWeb || shouldUseWeb(intent.Prompt) {
		return a.WebBackend
	}

	return a.LocalBackend
}
