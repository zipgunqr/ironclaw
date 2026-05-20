package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	memory, err := NewMemoryStore("")
	if err != nil {
		fmt.Printf("%sassistant%s: memory disabled: %v\n", colorBold, colorReset, err)
	}

	assistant := Assistant{
		Name:         "IronClaw",
		LocalBackend: newLocalBackendFromEnv(),
		WebBackend:   newWebBackendFromEnv(),
		Memory:       memory,
	}

	terminal := NewTerminal(assistant)
	terminal.Run(ctx)
}

func printBanner(assistant Assistant) {
	fmt.Printf("%s%s%s AWS DevOps terminal assistant\n", colorCyan, strings.ToUpper(assistant.Name), colorReset)
	fmt.Printf("%sLocal backend: %s%s\n", colorDim, assistant.LocalBackend.Name(), colorReset)
	fmt.Printf("%sWeb backend:   %s%s\n", colorDim, assistant.WebBackend.Name(), colorReset)
	if assistant.Memory != nil {
		fmt.Printf("%sMemory:        %s%s\n", colorDim, assistant.Memory.Root(), colorReset)
	}
	fmt.Printf("%sModes: :aws :k8s :incident :tf :cicd :logs :runbook :learn :local :web%s\n", colorDim, colorReset)
	fmt.Printf("%sShell: :pwd :cd <dir> :clear :status :history%s\n", colorDim, colorReset)
	fmt.Printf("%sType ':help' for examples. Use 'exit' or Ctrl+C to quit.%s\n\n", colorDim, colorReset)
}

func printHelp() {
	fmt.Println()
	fmt.Printf("%sModes%s\n", colorBold, colorReset)
	fmt.Println("  :aws       AWS architecture, IAM, VPC, EKS, CloudWatch, cost, security")
	fmt.Println("  :k8s       Kubernetes troubleshooting, YAML, probes, scheduling, ingress")
	fmt.Println("  :incident  Triage, stabilize, investigate, recover, postmortem")
	fmt.Println("  :tf        Terraform/IaC planning, review, refactor guidance")
	fmt.Println("  :cicd      CI/CD pipelines, deploy safety, rollback, promotion")
	fmt.Println("  :logs      Log analysis and next diagnostic commands")
	fmt.Println("  :runbook   Generate or improve an operational runbook")
	fmt.Println("  :learn     Save durable operational knowledge locally")
	fmt.Println("  :local     Force local Ollama backend")
	fmt.Println("  :web       Force Perplexity backend")
	fmt.Println()
	fmt.Printf("%sTerminal%s\n", colorBold, colorReset)
	fmt.Println("  :pwd       Show current working directory")
	fmt.Println("  :cd DIR    Change IronClaw working directory")
	fmt.Println("  :clear     Clear the terminal screen")
	fmt.Println("  :status    Show backend, memory, shell, and terminal status")
	fmt.Println("  :history   Show recent prompt history")
	fmt.Println()
	fmt.Printf("%sExamples%s\n", colorBold, colorReset)
	fmt.Println("  :learn prod EKS uses Karpenter, external-dns, and ALB ingress controller")
	fmt.Println("  :incident API latency increased after the last deploy")
	fmt.Println("  :k8s pod is CrashLoopBackOff in payments namespace")
	fmt.Println("  :aws design a secure multi-account AWS baseline")
	fmt.Println("  :web latest EKS Kubernetes version support window")
	fmt.Println()
}
