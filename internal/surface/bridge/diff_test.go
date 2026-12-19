package bridge

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// diffRepo makes a board with a diff note in a repository whose worktree
// "feat" committed a change to main.go (500 lines added), renamed nothing,
// and holds a file git does not track yet.
func diffRepo(t *testing.T) (dir, wt string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	dir = board(t, map[string]string{
		"changes.md": "---\ntype: diff\n---\n",
		"pinned.md":  "---\ntype: diff\nworktree: feat\n---\n",
		"plan.md":    "plan\n",
	})
	root := filepath.Dir(dir)
	git := func(at string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = at
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write := func(path, text string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git(root, "init", "-q", "-b", "main")
	write(filepath.Join(root, ".gitignore"), ".sticky/\n")
	write(filepath.Join(root, "main.go"), "package main\n\nvar gap = 1\n")
	git(root, "add", "-A")
	git(root, "commit", "-q", "-m", "first")
	wt = filepath.Join(t.TempDir(), "feat")
	git(root, "worktree", "add", "-q", "-b", "feat", wt)
	var b strings.Builder
	b.WriteString("package main\n\nvar gap = 2\n")
	for i := range 500 {
		fmt.Fprintf(&b, "var v%d = %d\n", i, i)
	}
	write(filepath.Join(wt, "main.go"), b.String())
	git(wt, "commit", "-q", "-am", "gap")
	write(filepath.Join(wt, "new.txt"), "new\n")
	return dir, wt
}

// into decodes a note's Data.
func into(t *testing.T, n loaded, v any) {
	t.Helper()
	if err := json.Unmarshal(n.Data, v); err != nil {
		t.Fatalf("%s: %v in %s", n.Name, err, n.Data)
	}
}

type diffData struct {
	Worktree  string
	Base      string
	Pinned    bool
	Worktrees []struct {
		Name            string
		Files, Add, Del int
		Current, Closed bool
	}
	Files []struct {
		Path, Status, Where string
		Add, Del            int
	}
	Error string
}

func TestBridgeLoadListsWhatADiffNotesWorktreeChanged(t *testing.T) {
	dir, _ := diffRepo(t)
	s := serve(t, dir)
	var b loadedBoard
	s.ok("board.load", nil, &b)

	var d diffData
	n := b.note(t, "changes.md")
	into(t, n, &d)
	if n.Kind != "diff" || d.Worktree != "main" || d.Base != "main" || d.Pinned || len(d.Worktrees) != 2 {
		t.Fatalf("changes.md: kind %q, %+v", n.Kind, d)
	}
	if w := d.Worktrees[1]; w.Name != "feat" || w.Files != 1 || w.Add != 501 || w.Del != 1 {
		t.Errorf("the feat row: %+v", w)
	}

	// A note that names its worktree lists that one's files: the commits
	// since the base, then what is not committed.
	n = b.note(t, "pinned.md")
	d = diffData{}
	into(t, n, &d)
	if d.Worktree != "feat" || !d.Pinned || len(d.Files) != 2 {
		t.Fatalf("pinned.md: %+v", d)
	}
	if f := d.Files[0]; f.Path != "main.go" || f.Status != "M" || f.Where != "" || f.Add != 501 || f.Del != 1 {
		t.Errorf("the committed file: %+v", f)
	}
	if f := d.Files[1]; f.Path != "new.txt" || f.Where != "untracked" {
		t.Errorf("the file not tracked: %+v", f)
	}
	if n.Summary != "+501 −1" {
		t.Errorf("summary %q", n.Summary)
	}
	if strings.Contains(string(n.Data), "var gap") {
		t.Error("board.load carries the lines of a diff: it lists the files only")
	}
}

func TestBridgeArrangeChoosesADiffNotesWorktreeAndBase(t *testing.T) {
	dir, _ := diffRepo(t)
	s := serve(t, dir)
	s.ok("note.arrange", map[string]any{"note": "changes.md", "worktree": "feat"}, nil)
	var b loadedBoard
	s.ok("board.load", nil, &b)
	var d diffData
	into(t, b.note(t, "changes.md"), &d)
	if d.Worktree != "feat" || len(d.Files) != 2 {
		t.Fatalf("after choosing feat: %+v", d)
	}
	raw, _ := os.ReadFile(filepath.Join(dir, "sticky.json"))
	if !strings.Contains(string(raw), `"worktree": "feat"`) && !strings.Contains(string(raw), `"worktree":"feat"`) {
		t.Errorf("sticky.json does not keep the choice, where the terminal reads it: %s", raw)
	}

	// The base is a commit, or it is refused; "" gives the choice back.
	s.ok("note.arrange", map[string]any{"note": "changes.md", "base": "feat"}, nil)
	b = loadedBoard{}
	s.ok("board.load", nil, &b)
	d = diffData{}
	into(t, b.note(t, "changes.md"), &d)
	if d.Base != "feat" || len(d.Files) != 1 { // nothing committed since itself; the new file stays
		t.Errorf("after base feat: %+v", d)
	}
	for _, c := range []struct {
		params map[string]any
		code   string
	}{
		{map[string]any{"note": "changes.md", "base": "--output=x"}, CodeBadRequest},
		{map[string]any{"note": "changes.md", "base": "nope"}, CodeBadRequest},
		{map[string]any{"note": "changes.md", "worktree": "nope"}, CodeNotFound},
		{map[string]any{"note": "pinned.md", "worktree": "main"}, CodeBadRequest},
		{map[string]any{"note": "plan.md", "worktree": "feat"}, CodeBadRequest},
	} {
		if r := s.call("note.arrange", c.params); r.code != c.code {
			t.Errorf("note.arrange %v: %q, want %s", c.params, r.code+" "+r.msg, c.code)
		}
	}
	s.ok("note.arrange", map[string]any{"note": "changes.md", "base": "", "worktree": ""}, nil)
	b = loadedBoard{}
	s.ok("board.load", nil, &b)
	d = diffData{}
	into(t, b.note(t, "changes.md"), &d)
	if d.Worktree != "main" || d.Base != "main" {
		t.Errorf("after giving the choice back: %+v", d)
	}
}

func TestBridgeDiffPageAnswersAFilesLinesAPageAtATime(t *testing.T) {
	dir, _ := diffRepo(t)
	s := serve(t, dir)
	type page struct {
		Path, Status, Where string
		Hunks               []struct {
			Header string
			Lines  []struct{ Op, Text string }
		}
		Page, Pages int
	}
	lines := func(p page) (n int) {
		for _, h := range p.Hunks {
			n += len(h.Lines)
		}
		return n
	}
	var first, last page
	s.ok("diff.page", map[string]any{"note": "pinned.md", "file": "main.go"}, &first)
	if first.Path != "main.go" || first.Status != "M" || first.Pages != 2 || lines(first) != DiffLines {
		t.Fatalf("the first page: %s %s, %d pages, %d lines", first.Path, first.Status, first.Pages, lines(first))
	}
	h := first.Hunks[0]
	if !strings.HasPrefix(h.Header, "@@ ") || h.Lines[2].Op != "-" || h.Lines[2].Text != "var gap = 1" || h.Lines[3].Op != "+" || h.Lines[3].Text != "var gap = 2" {
		t.Errorf("the first hunk: %q %+v", h.Header, h.Lines[:4])
	}
	s.ok("diff.page", map[string]any{"note": "pinned.md", "file": "main.go", "page": 1}, &last)
	if last.Page != 1 || lines(first)+lines(last) != 504 || last.Hunks[0].Header != h.Header {
		t.Errorf("the last page: page %d, %d lines, header %q", last.Page, lines(last), last.Hunks[0].Header)
	}

	var fresh page
	s.ok("diff.page", map[string]any{"note": "pinned.md", "file": "new.txt", "where": "untracked"}, &fresh)
	if fresh.Status != "A" || lines(fresh) != 1 || fresh.Hunks[0].Lines[0].Text != "new" {
		t.Errorf("the file not tracked: %+v", fresh)
	}

	for _, c := range []struct {
		params map[string]any
		code   string
	}{
		{map[string]any{"note": "pinned.md", "file": "main.go", "page": 2}, CodeBadRequest},
		{map[string]any{"note": "pinned.md", "file": "main.go", "page": -1}, CodeBadRequest},
		{map[string]any{"note": "pinned.md", "file": "gone.go"}, CodeNotFound},
		{map[string]any{"note": "pinned.md", "file": "new.txt"}, CodeNotFound}, // not committed: where says which
		{map[string]any{"note": "plan.md", "file": "main.go"}, CodeBadRequest},
		{map[string]any{"note": "nope.md", "file": "main.go"}, CodeNotFound},
	} {
		if r := s.call("diff.page", c.params); r.code != c.code {
			t.Errorf("diff.page %v: %q, want %s", c.params, r.code+" "+r.msg, c.code)
		}
	}
}

func TestBridgeDiffNoteOutsideARepositoryListsNothing(t *testing.T) {
	dir := board(t, map[string]string{"changes.md": "---\ntype: diff\n---\n"})
	s := serve(t, dir)
	var b loadedBoard
	s.ok("board.load", nil, &b)
	var d diffData
	into(t, b.note(t, "changes.md"), &d)
	if d.Worktree != "" || len(d.Worktrees) != 0 || len(d.Files) != 0 || d.Error != "" {
		t.Errorf("outside a repository: %+v", d)
	}
}
