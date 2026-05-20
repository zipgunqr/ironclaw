package main

import "strings"

type Mode string

const (
	ModeAsk      Mode = "ask"
	ModeAWS      Mode = "aws"
	ModeK8s      Mode = "k8s"
	ModeIncident Mode = "incident"
	ModeTF       Mode = "terraform"
	ModeCICD     Mode = "cicd"
	ModeLogs     Mode = "logs"
	ModeRunbook  Mode = "runbook"
	ModeLearn    Mode = "learn"
	ModeWeb      Mode = "web"
)

type ForceBackend string

const (
	ForceNone  ForceBackend = ""
	ForceLocal ForceBackend = "local"
	ForceWeb   ForceBackend = "web"
)

type Intent struct {
	Mode         Mode
	ForceBackend ForceBackend
	Prompt       string
}

func ParseIntent(raw string) Intent {
	prompt := strings.TrimSpace(raw)
	lower := strings.ToLower(prompt)

	prefixes := []struct {
		Prefix       string
		Mode         Mode
		ForceBackend ForceBackend
	}{
		{":aws ", ModeAWS, ForceNone},
		{":k8s ", ModeK8s, ForceNone},
		{":kubectl ", ModeK8s, ForceNone},
		{":incident ", ModeIncident, ForceNone},
		{":tf ", ModeTF, ForceNone},
		{":terraform ", ModeTF, ForceNone},
		{":cicd ", ModeCICD, ForceNone},
		{":logs ", ModeLogs, ForceNone},
		{":runbook ", ModeRunbook, ForceNone},
		{":learn ", ModeLearn, ForceNone},
		{":web ", ModeWeb, ForceWeb},
		{":local ", ModeAsk, ForceLocal},
	}

	for _, candidate := range prefixes {
		if strings.HasPrefix(lower, candidate.Prefix) {
			return Intent{
				Mode:         candidate.Mode,
				ForceBackend: candidate.ForceBackend,
				Prompt:       strings.TrimSpace(prompt[len(candidate.Prefix):]),
			}
		}
	}

	if shouldUseWeb(lower) {
		return Intent{Mode: ModeWeb, Prompt: prompt}
	}

	return Intent{Mode: ModeAsk, Prompt: prompt}
}

func shouldUseWeb(prompt string) bool {
	webSignals := []string{
		"current",
		"latest",
		"today",
		"news",
		"search",
		"research",
		"compare",
		"documentation",
		"docs",
		"price",
		"release",
		"version",
		"cve",
		"support window",
		"end of life",
		"eol",
	}

	for _, signal := range webSignals {
		if strings.Contains(prompt, signal) {
			return true
		}
	}

	return false
}
