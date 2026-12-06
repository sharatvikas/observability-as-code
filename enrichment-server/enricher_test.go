package main

import (
	"strings"
	"testing"
)

func TestBuildAlertPromptIncludesLabels(t *testing.T) {
	p := buildAlertPrompt(&Alert{Labels: map[string]string{
		"alertname": "HighErrorRate", "severity": "critical", "namespace": "payments", "pod": "api-7d9",
	}})
	for _, want := range []string{"Alert: HighErrorRate", "Severity: critical", "Namespace: payments", "Pod: api-7d9"} {
		if !strings.Contains(p, want) {
			t.Errorf("prompt missing %q:\n%s", want, p)
		}
	}
	if strings.Contains(p, "Node:") {
		t.Errorf("prompt should omit absent labels:\n%s", p)
	}
}
