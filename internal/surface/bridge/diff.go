package bridge

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/LeeSwallow/stickypane/internal/adapter/git"
	"github.com/LeeSwallow/stickypane/internal/adapter/store"
	"github.com/LeeSwallow/stickypane/internal/core/widget/diff"
	"github.com/LeeSwallow/stickypane/internal/usecase/diffbook"
)

// A diff note (type: diff) is drawn from git, not from its file, as on the
// terminal (internal/surface/app/diffbook.go). board.load carries the
// list only: the worktrees, the files two of them changed and the files
// the chosen one changed. The lines of one file come with diff.page, a
// page at a time, so a large diff never rides on board.load. The worktree
// and the base chosen are kept in the note's entry in sticky.json, where
// the terminal's enter and b keep them.

// diffFresh is how long what was read of git is answered again before git
// is asked once more: a board that changes often redraws every note.
const diffFresh = 2 * time.Second

// DiffLines is how many lines of a file's diff one page of diff.page
// holds.
const DiffLines = 400

// DiffData is a diff note's Data: what its first page lists.
type DiffData struct {
	Worktree  string          `json:"worktree"` // the worktree whose files are listed, "" when there is none
	Base      string          `json:"base"`     // what it is compared with
	Pinned    bool            `json:"pinned"`   // the note's front matter names the worktree: it cannot be chosen
	Worktrees []diff.Worktree `json:"worktrees"`
	Overlaps  []diff.Overlap  `json:"overlaps"`
	Files     []git.Change    `json:"files"`
	Error     string          `json:"error,omitempty"` // why git could not be read
}

// DiffPage is what diff.page answers: one page of one changed file's
// diff.
type DiffPage struct {
	Path       string     `json:"path"`
	Old        string     `json:"old,omitempty"`
	Status     string     `json:"status"`
	Where      string     `json:"where,omitempty"`
	OldMode    string     `json:"oldMode,omitempty"`
	NewMode    string     `json:"newMode,omitempty"`
	Similarity string     `json:"similarity,omitempty"`
	Binary     bool       `json:"binary,omitempty"`
	Hunks      []DiffHunk `json:"hunks"`
	Page       int        `json:"page"`          // from 0
	Pages      int        `json:"pages"`         // at least 1
	Cut        bool       `json:"cut,omitempty"` // the diff is over git.MaxDiff: the rest was not read
}

// DiffHunk is the part of one @@ block a page holds.
type DiffHunk struct {
	Header string     `json:"header"`
	Lines  []DiffLine `json:"lines"`
}

// DiffLine is a line of a hunk: Op is " " kept, "+" added, "-" removed or
// "\" for git's "\ No newline at end of file".
type DiffLine struct {
	Op   string `json:"op"`
	Text string `json:"text"`
}

// diffCache is what was last read of git for each diff note.
type diffCache struct {
	mu   sync.Mutex
	read map[string]diffRead
}

type diffRead struct {
	key  string // the worktree and base it was read for
	at   time.Time
	book diffbook.Book
	err  error
}

// isDiff says whether n is a diff note.
func (s *server) isDiff(n store.Note) bool {
	return n.Err == nil && !n.Book() && s.reg.For(n.Name, n.Doc).Name == diff.Kind.Name
}

// diffChoice is the worktree and base a diff note shows: the front matter
// pins a worktree, sticky.json keeps what was chosen, and the front
// matter's base stands when none was chosen.
func (s *server) diffChoice(n store.Note) (chosen, base string, pinned bool) {
	v := s.api.Settings().Views()[n.Name]
	chosen, base = v.Worktree, v.Base
	if pin, _ := n.Doc.Get("worktree"); pin != "" {
		chosen, pinned = pin, true
	}
	if base == "" {
		base, _ = n.Doc.Get("base")
	}
	return chosen, base, pinned
}

// diffBook reads git for a diff note, unless what was read for the same
// choice is fresh.
func (s *server) diffBook(n store.Note) (diffbook.Book, error) {
	chosen, base, _ := s.diffChoice(n)
	key := chosen + "\x00" + base
	s.diffs.mu.Lock()
	defer s.diffs.mu.Unlock()
	if r, ok := s.diffs.read[n.Name]; ok && r.key == key && s.api.Now().Sub(r.at) < diffFresh {
		return r.book, r.err
	}
	book, err := diffbook.Read(s.project(), chosen, base)
	if s.diffs.read == nil {
		s.diffs.read = map[string]diffRead{}
	}
	s.diffs.read[n.Name] = diffRead{key, s.api.Now(), book, err}
	return book, err
}

// diffData is a diff note's Data and its summary: the lines the chosen
// worktree added and removed.
func (s *server) diffData(n store.Note) (DiffData, string) {
	book, err := s.diffBook(n)
	_, _, pinned := s.diffChoice(n)
	d := DiffData{
		Worktree: book.Overview.Chosen, Base: book.Base, Pinned: pinned,
		Worktrees: book.Overview.Worktrees, Overlaps: book.Overview.Overlaps, Files: book.Changes,
	}
	if book.Path == "" {
		d.Worktree = ""
	}
	if d.Worktrees == nil {
		d.Worktrees = []diff.Worktree{}
	}
	if d.Overlaps == nil {
		d.Overlaps = []diff.Overlap{}
	}
	if d.Files == nil {
		d.Files = []git.Change{}
	}
	// Outside a repository the list is empty, and says so itself.
	if err != nil && !errors.Is(err, git.ErrNoRepository) {
		d.Error = err.Error()
	}
	add, del := 0, 0
	for _, c := range d.Files {
		add, del = add+c.Add, del+c.Del
	}
	summary := ""
	if add+del > 0 { // as a page of the terminal's book says it
		summary = fmt.Sprintf("+%d −%d", add, del)
	}
	return d, summary
}

// diffNote finds the diff note a request names.
func (s *server) diffNote(name string) (store.Note, error) {
	n, _, err := s.find(name)
	if err != nil {
		return n, err
	}
	if !s.isDiff(n) {
		return n, badRequest(fmt.Sprintf("%s is no diff note", name))
	}
	return n, nil
}

// diffPage answers one page of one changed file's diff, read from git
// now.
func (s *server) diffPage(params json.RawMessage) (any, error) {
	var p diffPageParams
	if err := decode(params, &p); err != nil {
		return nil, err
	}
	if p.Page < 0 {
		return nil, badRequest("page cannot be negative")
	}
	n, err := s.diffNote(p.Note)
	if err != nil {
		return nil, err
	}
	book, _ := s.diffBook(n)
	if book.Path == "" {
		return nil, notFound("the worktree is gone")
	}
	i := slices.IndexFunc(book.Changes, func(c git.Change) bool { return c.Path == p.File && c.Where == p.Where })
	if i < 0 {
		return nil, notFound(fmt.Sprintf("%s did not change %q", book.Overview.Chosen, p.File))
	}
	c := book.Changes[i]
	text, cut, err := book.Diff(c)
	if err != nil {
		return nil, err
	}
	out := DiffPage{Path: c.Path, Old: c.Old, Status: c.Status, Where: c.Where, Binary: c.Binary, Hunks: []DiffHunk{}, Page: p.Page, Pages: 1, Cut: cut}
	total := 0
	if files := diff.Parse(text); len(files) > 0 {
		f := files[0]
		out.OldMode, out.NewMode, out.Similarity, out.Binary = f.OldMode, f.NewMode, f.Similarity, out.Binary || f.Binary
		from := p.Page * DiffLines
		for _, h := range f.Hunks {
			lo, hi := max(from-total, 0), min(from+DiffLines-total, len(h.Lines))
			total += len(h.Lines)
			if lo >= hi {
				continue
			}
			part := DiffHunk{Header: h.Header, Lines: make([]DiffLine, 0, hi-lo)}
			for _, l := range h.Lines[lo:hi] {
				part.Lines = append(part.Lines, DiffLine{Op: string(l.Op), Text: l.Text})
			}
			out.Hunks = append(out.Hunks, part)
		}
	}
	out.Pages = max((total+DiffLines-1)/DiffLines, 1)
	if p.Page >= out.Pages {
		return nil, badRequest(fmt.Sprintf("page %d: %s has %d", p.Page, p.File, out.Pages))
	}
	return out, nil
}

// diffPR answers the pull request of the worktree a diff note shows, as
// gh says it, or none. gh may ask the network, so the session goes on
// meanwhile.
func (s *server) diffPR(params json.RawMessage) (any, error) {
	var p noteParams
	if err := decode(params, &p); err != nil {
		return nil, err
	}
	n, err := s.diffNote(p.Note)
	if err != nil {
		return nil, err
	}
	book, _ := s.diffBook(n)
	out := struct {
		PR *diff.PR `json:"pr"`
	}{}
	if book.Path != "" {
		out.PR = diffbook.PR(book.Path)
	}
	return out, nil
}

// diffChoose keeps the worktree or the base a diff note shows, as the
// terminal's enter and b do: in the note's entry in sticky.json. "" gives
// the choice back. A worktree git does not have, and a base that is no
// commit, are refused.
func (s *server) diffChoose(n store.Note, worktree, base *string) error {
	if !s.isDiff(n) {
		return badRequest(fmt.Sprintf("%s is no diff note: only one has a worktree and a base", n.Name))
	}
	if worktree != nil && *worktree != "" {
		if _, _, pinned := s.diffChoice(n); pinned {
			return badRequest(fmt.Sprintf("%s names its worktree in its front matter", n.Name))
		}
		list, err := git.Worktrees(s.project())
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(list, func(w git.Worktree) bool { return !w.Bare && !w.Prunable && diffbook.Name(w) == *worktree }) {
			return notFound(fmt.Sprintf("there is no worktree %q", *worktree))
		}
	}
	if base != nil && *base != "" {
		if err := git.CheckBase(s.project(), *base); err != nil {
			return badRequest(err.Error())
		}
	}
	return s.api.Store().SetView(n.Name, func(v *store.View) {
		if worktree != nil {
			v.Worktree = *worktree
		}
		if base != nil {
			v.Base = *base
		}
	})
}
