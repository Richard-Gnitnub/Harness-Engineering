package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Expected membership is independent of the imported metadata. Moving a skill
// into engineering or productivity makes it a candidate for global installation.
func TestCodexCollection(t *testing.T) {
	groups := map[string]string{
		"automatic": "prototype diagnosing-bugs research tdd domain-modeling codebase-design code-review pr grilling writing-for-agents",
		"explicit":  "ask-matt grill-with-docs triage improve-codebase-architecture setup-matt-pocock-skills to-spec to-tickets implement implement-spec wayfinder retro wizard grill-me handoff teach to-questionnaire wait-what",
		"inactive":  "loop-me writing-beats writing-fragments writing-shape claude-handoff setup-ts-deep-modules software-factory ea perfect-docs git-guardrails-claude-code migrate-to-shoehorn scaffold-exercises",
	}
	expected := make(map[string]string)
	for mode, names := range groups {
		for _, name := range strings.Fields(names) {
			expected[name] = mode
		}
	}
	entries, err := filepath.Glob("skills/*/*/SKILL.md")
	if err != nil || len(entries) != 39 {
		t.Fatalf("want 39 skill guides, got %d (%v)", len(entries), err)
	}
	for _, file := range entries {
		dir := filepath.Dir(file)
		name := filepath.Base(dir)
		category := filepath.Base(filepath.Dir(dir))
		mode, ok := expected[name]
		if !ok {
			t.Errorf("unexpected or duplicate skill %s", dir)
			continue
		}
		delete(expected, name)
		active := category == "engineering" || category == "productivity"
		if active != (mode != "inactive") || (!active && category != "in-progress" && category != "misc") {
			t.Errorf("wrong category for %s", dir)
		}
		guide := readGuide(t, file)
		meta := strings.SplitN(guide, "\n---\n", 2)
		if len(meta) != 2 || !strings.HasPrefix(guide, "---\nname: "+name+"\ndescription: ") || strings.TrimSpace(meta[1]) == "" {
			t.Errorf("invalid guide %s", file)
		}
		if !active {
			continue
		}
		ui := readGuide(t, filepath.Join(dir, "agents", "openai.yaml"))
		explicit := strings.Contains("\n"+ui+"\n", "\npolicy:\n  allow_implicit_invocation: false\n")
		if (mode == "explicit") != explicit || (mode == "automatic" && strings.Contains(ui, "allow_implicit_invocation:")) || strings.Count(ui, "allow_implicit_invocation:") > 1 {
			t.Errorf("%s must be %s", name, mode)
		}
		for _, legacy := range []string{"disable-model-invocation:", "argument-hint:", "Skill tool", "CLAUDE.md", "claude --bg"} {
			if strings.Contains(guide, legacy) {
				t.Errorf("%s still uses %q", file, legacy)
			}
		}
	}
	if len(expected) != 0 {
		t.Errorf("missing skills %v", expected)
	}
}

func readGuide(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestInstructionBudget(t *testing.T) {
	guide := readGuide(t, "AGENTS.md")
	if lines := len(strings.Split(strings.TrimSuffix(guide, "\n"), "\n")); lines > 10 {
		t.Errorf("AGENTS.md has %d lines, maximum 10", lines)
	}
	for _, file := range []string{"docs/agents/workflow.md", "docs/agents/checks.md"} {
		if !strings.Contains(guide, file) || strings.TrimSpace(readGuide(t, file)) == "" {
			t.Errorf("missing procedure %s", file)
		}
	}
}
