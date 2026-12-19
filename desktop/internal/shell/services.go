package shell

import (
	"context"
	"encoding/json"

	"github.com/LeeSwallow/stickypane/desktop/internal/bridgeclient"
	"github.com/LeeSwallow/stickypane/desktop/internal/canvas"
	"github.com/LeeSwallow/stickypane/desktop/internal/index"
	installsvc "github.com/LeeSwallow/stickypane/desktop/internal/install/service"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// HomeService is what the home window calls (bound to the frontend).
type HomeService struct{ S *Shell }

// Ensure makes ~/.stickypane (or $STICKYPANE_HOME) and its overlay.json,
// and returns its path.
func (h *HomeService) Ensure() (string, error) { return h.S.Ensure() }

// Sessions is the home list.
func (h *HomeService) Sessions() (index.Groups, error) { return h.S.Sessions() }

// Restore brings back a project that was tidied away.
func (h *HomeService) Restore(id int64) error { return h.S.Restore(id) }

// PickFolder asks for a folder; "" when the person cancelled.
func (h *HomeService) PickFolder() (string, error) { return h.S.PickFolder() }

// Inspect says whether dir already has a board; it changes nothing.
func (h *HomeService) Inspect(dir string) Inspection { return h.S.Inspect(dir) }

// InitProject makes a board in dir, its welcome note in lang (the
// language the home draws in), and opens its window.
func (h *HomeService) InitProject(dir, lang string) error {
	if err := h.S.InitProjectIn(dir, lang); err != nil {
		return err
	}
	h.S.OpenProject(dir)
	return nil
}

// OpenProject opens (or brings forward) the window of a project.
func (h *HomeService) OpenProject(path string) uint { return h.S.OpenProject(path) }

// StickypaneStatus says whether stickypane was found, and its version.
func (h *HomeService) StickypaneStatus() StickypaneState { return h.S.StickypaneStatus() }

// Notices are the lines the home window shows (a hotkey that could not be
// registered, say).
func (h *HomeService) Notices() []Notice { return h.S.Notices() }

// Quit ends the app (the title bar's menu: "Quit stickypane").
func (h *HomeService) Quit() { h.S.Quit() }

// Prefs and SetPrefs are the home window's settings in overlay.json.
func (h *HomeService) Prefs() Prefs           { return h.S.Prefs() }
func (h *HomeService) SetPrefs(p Prefs) error { return h.S.SetPrefs(p) }

// OpenSettings opens the settings window on a section, with no board.
func (h *HomeService) OpenSettings(section string) uint { return h.S.OpenSettings(0, section) }

// CheckHotkey says whether a hotkey can be had; it changes nothing.
func (h *HomeService) CheckHotkey(accel string) HotkeyCheck { return h.S.CheckHotkey(accel) }

// Peeks are what each board looked like when this computer last opened it.
func (h *HomeService) Peeks() map[string]BoardPeek { return h.S.Peeks() }

// Autostart says whether the app opens at login, and whether it can here.
func (h *HomeService) Autostart() AutostartState { return h.S.AutostartState() }

// SetAutostart makes the app open at login, or not.
func (h *HomeService) SetAutostart(on bool) (AutostartState, error) { return h.S.SetAutostart(on) }

// About is the app's version and its stickypane's.
func (h *HomeService) About() About { return h.S.About() }

// Hosts are the computers whose boards open over ssh (remote.go).
func (h *HomeService) Hosts() []Host { return h.S.Hosts() }

// SaveHost adds a host (oldName "") or changes the one named oldName.
func (h *HomeService) SaveHost(host Host, oldName string) error { return h.S.SaveHost(host, oldName) }

// RemoveHost takes a host out of the list and closes its boards.
func (h *HomeService) RemoveHost(name string) error { return h.S.RemoveHost(name) }

// CheckHost asks a host's stickypane its version over ssh.
func (h *HomeService) CheckHost(name string) HostCheck { return h.S.CheckHost(name) }

// AddBoard and RemoveBoard change a host's boards: folders on the host.
func (h *HomeService) AddBoard(name, path string) error    { return h.S.AddBoard(name, path) }
func (h *HomeService) RemoveBoard(name, path string) error { return h.S.RemoveBoard(name, path) }

// OpenRemote opens the window of a board on a host.
func (h *HomeService) OpenRemote(name, path string) (uint, error) { return h.S.OpenRemote(name, path) }

// SSHAliases are the hosts of the ssh config not in the list yet.
func (h *HomeService) SSHAliases() []SSHAlias { return h.S.SSHAliases() }

// The parameters of the bridge's methods (docs/desktop/10 §10.7), mirrored
// from the main module's internal/surface/bridge, which this one cannot import.
type (
	ActParams struct {
		Note    string          `json:"note"`
		Version string          `json:"version"`
		Action  json.RawMessage `json:"action"` // a widget.Action, the note kind's own
	}
	// CreateParams is note.create. The app sends a shape's create options
	// (kinds.list names them) and never a body: the shape's own Go code
	// writes the file (RA12). Body stays for a caller that has the text.
	CreateParams struct {
		Tab     string                     `json:"tab"`
		Kind    string                     `json:"kind"`
		Title   string                     `json:"title"`
		Body    string                     `json:"body,omitempty"`
		Options map[string]json.RawMessage `json:"options,omitempty"`
	}
	ArrangeParams struct {
		Note  string  `json:"note"`
		Open  *bool   `json:"open,omitempty"`
		Size  *string `json:"size,omitempty"`
		Rows  *int    `json:"rows,omitempty"`
		Pin   *bool   `json:"pin,omitempty"`
		Color *string `json:"color,omitempty"`
		Title *string `json:"title,omitempty"`
		// Paging is a book's: "single" or "" (every page).
		Paging *string `json:"paging,omitempty"`
		// Worktree and Base are a diff note's: the worktree whose files
		// it lists and what it is compared with; "" gives the choice back.
		Worktree *string `json:"worktree,omitempty"`
		Base     *string `json:"base,omitempty"`
	}
	// DiffPageParams is diff.page: one page of one changed file's diff.
	DiffPageParams struct {
		Note  string `json:"note"`
		File  string `json:"file"`
		Where string `json:"where"` // "" committed, "uncommitted" or "untracked"
		Page  int    `json:"page"`
	}
	OrderParams struct {
		Tab   string   `json:"tab"`
		Order []string `json:"order"`
	}
	MoveParams struct {
		Note string `json:"note"`
		To   string `json:"to"`
	}
	SendParams struct {
		Note    string          `json:"note"`
		Request json.RawMessage `json:"request"` // its title or part, or its number from 1
	}
	SettingsParams struct {
		Theme    *string `json:"theme,omitempty"`
		Style    *string `json:"style,omitempty"`
		View     *string `json:"view,omitempty"`
		Language *string `json:"language,omitempty"`
		Columns  *string `json:"columns,omitempty"`
	}
	noteParams struct {
		Note string `json:"note"`
	}
)

// ProjectService is what a project window calls. Each method acts on the
// board of the window that called it. Answers are the bridge's JSON as it
// is; the frontend reads them with its own types.
type ProjectService struct{ S *Shell }

// Quit ends the app (the title bar's menu: "Quit stickypane").
func (p *ProjectService) Quit() { p.S.Quit() }

// window is the id of the window a call came from.
func window(ctx context.Context) (uint, error) {
	if w, ok := ctx.Value(application.WindowKey).(application.Window); ok && w != nil {
		return w.ID(), nil
	}
	return 0, ErrNoCaller
}

// from runs f for the window a call came from; a call from no window is
// ErrNoCaller.
func from[T any](ctx context.Context, f func(window uint) (T, error)) (T, error) {
	id, err := window(ctx)
	if err != nil {
		var none T
		return none, err
	}
	return f(id)
}

// fromDo is from for what answers only an error.
func fromDo(ctx context.Context, f func(window uint) error) error {
	_, err := from(ctx, func(id uint) (struct{}, error) { return struct{}{}, f(id) })
	return err
}

func (p *ProjectService) call(ctx context.Context, method string, params any) (json.RawMessage, error) {
	return from(ctx, func(id uint) (json.RawMessage, error) {
		var out json.RawMessage
		err := p.S.Call(ctx, id, method, params, &out)
		return out, err
	})
}

// Status is the window's project, its bridge's state and its pin.
func (p *ProjectService) Status(ctx context.Context) (Status, error) {
	return from(ctx, func(id uint) (Status, error) { return p.S.Status(id), nil })
}

// Pin keeps the window on top and shown when it loses focus.
func (p *ProjectService) Pin(ctx context.Context, on bool) error {
	return fromDo(ctx, func(id uint) error { return p.S.SetPin(id, on) })
}

// MakeBoard makes a board in the window's folder, which had none, with
// the app's own stickypane init, its welcome note in lang (the language
// the window draws in), and opens it.
func (p *ProjectService) MakeBoard(ctx context.Context, lang string) error {
	return fromDo(ctx, func(id uint) error { return p.S.MakeBoardIn(id, lang) })
}

// OpenSettings opens the settings window on a section, for this window's board.
func (p *ProjectService) OpenSettings(ctx context.Context, section string) (uint, error) {
	return from(ctx, func(id uint) (uint, error) { return p.S.OpenSettings(id, section), nil })
}

// InitHere runs stickypane init again in the window's project (the agent
// guide, after connecting the agents) and answers what it printed.
func (p *ProjectService) InitHere(ctx context.Context) (installsvc.Result, error) {
	return from(ctx, p.S.InitHere)
}

// Load is board.load.
func (p *ProjectService) Load(ctx context.Context) (json.RawMessage, error) {
	return p.call(ctx, bridgeclient.MethodBoardLoad, nil)
}

// Act is note.act.
func (p *ProjectService) Act(ctx context.Context, a ActParams) (json.RawMessage, error) {
	return p.call(ctx, bridgeclient.MethodAct, a)
}

// Arrange is note.arrange: open, size, rows, pin, colour, title, paging,
// and a diff note's worktree and base.
func (p *ProjectService) Arrange(ctx context.Context, a ArrangeParams) (json.RawMessage, error) {
	return p.call(ctx, bridgeclient.MethodArrange, a)
}

// DiffPage is diff.page: the lines of one file a diff note lists, a page
// at a time. A stickypane older than the method answers that it knows
// none by that name.
func (p *ProjectService) DiffPage(ctx context.Context, d DiffPageParams) (json.RawMessage, error) {
	return p.call(ctx, bridgeclient.MethodDiffPage, d)
}

// DiffPR is diff.pr: the pull request of the worktree a diff note shows.
func (p *ProjectService) DiffPR(ctx context.Context, note string) (json.RawMessage, error) {
	return p.call(ctx, bridgeclient.MethodDiffPR, map[string]string{"note": note})
}

// Order is tab.order.
func (p *ProjectService) Order(ctx context.Context, o OrderParams) (json.RawMessage, error) {
	return p.call(ctx, bridgeclient.MethodOrder, o)
}

// Move is note.move. The note's place on the canvas, and its torn-off
// window, go with it to its new name.
func (p *ProjectService) Move(ctx context.Context, m MoveParams) (json.RawMessage, error) {
	out, err := p.call(ctx, bridgeclient.MethodMove, m)
	if err != nil {
		return out, err
	}
	if to := movedTo(out); to != "" {
		if id, werr := window(ctx); werr == nil {
			p.S.Renamed(id, m.Note, to)
		}
	}
	return out, nil
}

// movedTo is the new name note.move answered with, or "".
func movedTo(out json.RawMessage) string {
	var moved struct {
		Note string `json:"note"`
	}
	if json.Unmarshal(out, &moved) != nil {
		return ""
	}
	return moved.Note
}

// Archive is note.archive.
func (p *ProjectService) Archive(ctx context.Context, note string) (json.RawMessage, error) {
	return p.call(ctx, bridgeclient.MethodArchive, noteParams{note})
}

// Trash is note.trash.
func (p *ProjectService) Trash(ctx context.Context, note string) (json.RawMessage, error) {
	return p.call(ctx, bridgeclient.MethodTrash, noteParams{note})
}

// Restore is note.restore.
func (p *ProjectService) Restore(ctx context.Context, note string) (json.RawMessage, error) {
	return p.call(ctx, bridgeclient.MethodRestore, noteParams{note})
}

// Create is note.create.
func (p *ProjectService) Create(ctx context.Context, c CreateParams) (json.RawMessage, error) {
	return p.call(ctx, bridgeclient.MethodCreate, c)
}

// Run is note.run: it answers when the script is done.
func (p *ProjectService) Run(ctx context.Context, note string) (json.RawMessage, error) {
	return p.call(ctx, bridgeclient.MethodRun, noteParams{note})
}

// Send is note.send: it answers when the request is done.
func (p *ProjectService) Send(ctx context.Context, s SendParams) (json.RawMessage, error) {
	return p.call(ctx, bridgeclient.MethodSend, s)
}

// Open is note.open: the note in the person's editor.
func (p *ProjectService) Open(ctx context.Context, note string) (json.RawMessage, error) {
	return p.call(ctx, bridgeclient.MethodOpen, noteParams{note})
}

// Kinds is kinds.list, with the examples in language: the language the
// window draws in ("ko", "en"). "" asks for the board's.
func (p *ProjectService) Kinds(ctx context.Context, language string) (json.RawMessage, error) {
	if language == "" {
		return p.call(ctx, bridgeclient.MethodKinds, nil)
	}
	return p.call(ctx, bridgeclient.MethodKinds, map[string]string{"language": language})
}

// Themes is themes.list: every theme's palette.
func (p *ProjectService) Themes(ctx context.Context) (json.RawMessage, error) {
	return p.call(ctx, bridgeclient.MethodThemes, nil)
}

// Index is board.index.
func (p *ProjectService) Index(ctx context.Context) (json.RawMessage, error) {
	return p.call(ctx, bridgeclient.MethodBoardIndex, nil)
}

// Settings is settings.get.
func (p *ProjectService) Settings(ctx context.Context) (json.RawMessage, error) {
	return p.call(ctx, bridgeclient.MethodSettings, nil)
}

// SetSetting is settings.set. The board's windows read it again at once
// (from the settings window, they would wait for the file to be seen).
func (p *ProjectService) SetSetting(ctx context.Context, s SettingsParams) (json.RawMessage, error) {
	out, err := p.call(ctx, bridgeclient.MethodSetSetting, s)
	if err == nil {
		if id, werr := window(ctx); werr == nil {
			p.S.Touched(id)
		}
	}
	return out, err
}

// CanvasService is what a project window, and a torn-off note's window,
// call for where notes sit on this computer (docs/desktop/03 §3.6.1): the
// canvas's layout and the notes torn off it. Each acts on the project of
// the window that called it.
type CanvasService struct{ S *Shell }

// Layout is the project's canvas: its mode, snap, places and torn-off notes.
func (c *CanvasService) Layout(ctx context.Context) (Layout, error) {
	return from(ctx, func(id uint) (Layout, error) { return c.S.Layout(c.S.boardWindow(id)) })
}

// SetMode is canvas or grid. From the settings window it is the board's
// it was opened from, and that board's window is told.
func (c *CanvasService) SetMode(ctx context.Context, mode string) error {
	return fromDo(ctx, func(id uint) error {
		board := c.S.boardWindow(id)
		if err := c.S.SetMode(board, mode); err != nil {
			return err
		}
		if board != id {
			c.S.layoutChanged(board)
		}
		return nil
	})
}

// ResetPlaces forgets where the notes sit on the canvas (03 §3.6.2).
func (c *CanvasService) ResetPlaces(ctx context.Context) error {
	return fromDo(ctx, func(id uint) error { return c.S.ResetPlaces(c.S.boardWindow(id)) })
}

// SetSnap makes notes land on the canvas's grid, or anywhere.
func (c *CanvasService) SetSnap(ctx context.Context, on bool) error {
	return fromDo(ctx, func(id uint) error { return c.S.SetSnap(id, on) })
}

// Place keeps where notes are on the canvas, by note name.
func (c *CanvasService) Place(ctx context.Context, places map[string]canvas.Place) error {
	return fromDo(ctx, func(id uint) error { return c.S.SetPlaces(id, places) })
}

// TearOff opens a note in a window of its own and returns its id.
func (c *CanvasService) TearOff(ctx context.Context, note string) (uint, error) {
	return from(ctx, func(id uint) (uint, error) { return c.S.TearOff(id, note) })
}

// TearOffAll opens each note given, a tab's, in a window of its own, side
// by side across the screen, and returns the windows it opened.
func (c *CanvasService) TearOffAll(ctx context.Context, notes []string) ([]uint, error) {
	return from(ctx, func(id uint) ([]uint, error) { return c.S.TearOffAll(id, notes) })
}

// PutBackAll puts the notes given back on the board and closes their
// windows.
func (c *CanvasService) PutBackAll(ctx context.Context, notes []string) error {
	return fromDo(ctx, func(id uint) error { return c.S.PutBackAll(id, notes) })
}

// PutBack puts a torn-off note back on the board and closes its window;
// from that window, note "" is its own.
func (c *CanvasService) PutBack(ctx context.Context, note string) error {
	return fromDo(ctx, func(id uint) error { return c.S.PutBack(id, note) })
}
