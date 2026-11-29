package agentskills

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The committed pointers must match the skills today. On failure, run
// go tool -modfile tools.mod task skills.
func TestRepoSkillsInSync(t *testing.T) {
	problems, err := Check(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range problems {
		t.Error(p)
	}
}

func write(t *testing.T, root, name, body string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, root, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

const demo = "---\nname: demo\ndescription: Use when demoing.\n---\n\n# Demo body\n"

// Claude Code decides when to load a skill from the frontmatter, so the pointer
// repeats it and sends the reader to the source for everything else.
func TestSyncWritesPointer(t *testing.T) {
	root := t.TempDir()
	write(t, root, ".agents/skills/demo/SKILL.md", strings.ReplaceAll(demo, "\n", "\r\n"))
	if err := Sync(root); err != nil {
		t.Fatal(err)
	}
	got := read(t, root, ".claude/skills/demo/SKILL.md")
	if !strings.HasPrefix(got, "---\nname: demo\ndescription: Use when demoing.\n---\n") {
		t.Errorf("frontmatter not repeated:\n%s", got)
	}
	if !strings.Contains(got, "Read `.agents/skills/demo/SKILL.md` and follow it.") {
		t.Errorf("no pointer to the source:\n%s", got)
	}
	if strings.Contains(got, "# Demo body") {
		t.Errorf("body copied, want a pointer:\n%s", got)
	}
}

func TestCheckReportsDrift(t *testing.T) {
	root := t.TempDir()
	write(t, root, ".agents/skills/demo/SKILL.md", demo)
	wantProblem(t, root, ".claude/skills/demo/SKILL.md is missing or stale")
	if err := Sync(root); err != nil {
		t.Fatal(err)
	}
	wantClean(t, root)
	write(t, root, ".agents/skills/demo/SKILL.md", strings.Replace(demo, "demoing", "testing", 1))
	wantProblem(t, root, ".claude/skills/demo/SKILL.md is missing or stale")
}

// A pointer left behind by a removed skill goes away on sync.
func TestSyncRemovesOrphanedPointer(t *testing.T) {
	root := t.TempDir()
	write(t, root, ".agents/skills/demo/SKILL.md", demo)
	if err := Sync(root); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(root, ".agents", "skills", "demo")); err != nil {
		t.Fatal(err)
	}
	wantProblem(t, root, ".claude/skills/demo/SKILL.md has no source")
	if err := Sync(root); err != nil {
		t.Fatal(err)
	}
	wantClean(t, root)
}

// A skill someone wrote straight into .claude/skills is their work: sync
// neither overwrites nor deletes it.
func TestSyncKeepsHandWrittenSkill(t *testing.T) {
	for name, source := range map[string]bool{"without a source": false, "beside a source": true} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			write(t, root, ".claude/skills/demo/SKILL.md", demo)
			if source {
				write(t, root, ".agents/skills/demo/SKILL.md", demo)
			}
			if err := Sync(root); err == nil {
				t.Error("sync accepted a hand-written skill in .claude/skills")
			}
			if got := read(t, root, ".claude/skills/demo/SKILL.md"); got != demo {
				t.Errorf("hand-written skill changed:\n%s", got)
			}
		})
	}
}

// Codex ignores disable-model-invocation and reads agents/openai.yaml instead.
func TestCheckWantsCodexPolicyForManualSkill(t *testing.T) {
	root := t.TempDir()
	write(t, root, ".agents/skills/demo/SKILL.md",
		strings.Replace(demo, "name: demo\n", "name: demo\ndisable-model-invocation: true\n", 1))
	if err := Sync(root); err != nil {
		t.Fatal(err)
	}
	wantProblem(t, root, "demo/agents/openai.yaml")
	write(t, root, ".agents/skills/demo/agents/openai.yaml", "policy:\n  allow_implicit_invocation: false\n")
	wantClean(t, root)
}

func TestSyncRejectsSkillWithoutDescription(t *testing.T) {
	root := t.TempDir()
	write(t, root, ".agents/skills/demo/SKILL.md", "# Demo\n")
	if err := Sync(root); err == nil {
		t.Error("sync accepted a skill with no frontmatter description")
	}
}

func wantProblem(t *testing.T, root, part string) {
	t.Helper()
	problems, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(problems, "\n"), part) {
		t.Errorf("problems %q lack %q", problems, part)
	}
}

func wantClean(t *testing.T, root string) {
	t.Helper()
	problems, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 0 {
		t.Errorf("problems %q, want none", problems)
	}
}
