package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/awesome-gocui/gocui"
	"github.com/miguelmnts/lazybw-go/internal/bitwarden"
	"github.com/miguelmnts/lazybw-go/internal/localvault"
	"github.com/miguelmnts/lazybw-go/internal/terminalkeys"
	"github.com/miguelmnts/lazybw-go/internal/vault"
)

// terminalEventBinding describes terminal input transport. Its labels identify
// events reported by gocui; they must never choose an action, default binding,
// or footer hint. Add user-facing shortcuts only in config.DefaultKeybinds so
// they are written to and completed in keybinds.jsonc.
type terminalEventBinding struct {
	key      interface{}
	name     string
	modifier gocui.Modifier
	fallback func() error
}

const terminalEnterLabel = "enter"

func terminalEventBindings() []terminalEventBinding {
	return []terminalEventBinding{
		{gocui.KeyArrowUp, "up", gocui.ModNone, nil},
		{gocui.KeyArrowDown, "down", gocui.ModNone, nil},
		{gocui.KeyArrowLeft, "left", gocui.ModNone, nil},
		{gocui.KeyArrowRight, "right", gocui.ModNone, nil},
		{gocui.KeyCtrlW, "ctrl+w", gocui.ModNone, nil},
		{gocui.KeyEnter, "enter", gocui.ModNone, nil},
		{gocui.KeyCtrlJ, "ctrl+j", gocui.ModNone, nil},
		{gocui.KeyEsc, "escape", gocui.ModNone, nil},
		{gocui.KeyBackspace2, "backspace", gocui.ModNone, nil},
		{gocui.KeyBackspace, "backspace", gocui.ModNone, nil},
		{gocui.KeyTab, "tab", gocui.ModNone, nil},
		{gocui.KeyDelete, "delete", gocui.ModNone, nil},
		{gocui.KeyHome, "home", gocui.ModNone, nil},
		{gocui.KeyEnd, "end", gocui.ModNone, nil},
		{gocui.KeyCtrlQ, "ctrl+q", gocui.ModNone, nil},
		{gocui.KeyCtrlS, "ctrl+s", gocui.ModNone, nil},
		{gocui.KeyCtrlP, "ctrl+p", gocui.ModNone, nil},
		{gocui.KeyCtrlD, "ctrl+d", gocui.ModNone, nil},
		{gocui.KeyCtrlR, "ctrl+r", gocui.ModNone, nil},
		{gocui.KeyCtrlB, "ctrl+b", gocui.ModNone, nil},
		{gocui.KeyCtrlZ, "ctrl+z", gocui.ModNone, nil},
		{gocui.KeyCtrlY, "ctrl+y", gocui.ModNone, nil},
		{gocui.KeyCtrlC, "ctrl+c", gocui.ModNone, nil},
		{gocui.KeyCtrlV, "ctrl+v", gocui.ModNone, nil},
		{gocui.KeyCtrlN, "ctrl+n", gocui.ModNone, nil},
	}
}

// nativeTerminalLabel prevents a duplicate gocui registration for an event
// already captured by terminalEventBindings. This is transport bookkeeping,
// not a keymap: configuredBindings remains the only action resolver.
func nativeTerminalLabel(label string) bool {
	label = normalizedBindingKey(label)
	for _, binding := range terminalEventBindings() {
		if normalizedBindingKey(binding.name) == label {
			return true
		}
	}
	return false
}

// bind registers terminal events only. It must dispatch the configured action
// and never assign a user-facing key combination or fallback shortcut here.
func (a *App) bind(g *gocui.Gui) error {
	a.TerminalBS = terminalBackspaceCode()

	for _, entry := range terminalEventBindings() {
		spec := entry
		if err := g.SetKeybinding("", spec.key, spec.modifier,
			func(_ *gocui.Gui, _ *gocui.View) error {
				name := spec.name
				if key, ok := spec.key.(gocui.Key); ok && name == "backspace" && TerminalWordBackspaceKey(key, a.TerminalBS) {
					name = "ctrl+backspace"
				}
				handled, err := a.DispatchConfiguredKey(name)
				if handled {
					return err
				}
				if spec.fallback != nil {
					return a.HandleKey(keyLabel(spec.key), spec.fallback)
				}
				if !a.textEntryActive() {
					a.ReportKey(hintLabel(spec.name), "unbound")
				}
				return nil
			}); err != nil {
			return err
		}
	}
	for _, entry := range []struct {
		key    interface{}
		action func() error
	}{{gocui.MouseLeft, a.click},
		{gocui.MouseWheelUp, func() error { return a.Arrow(-1, 0) }},
		{gocui.MouseWheelDown, func() error { return a.Arrow(1, 0) }}} {
		spec := entry
		if err := g.SetKeybinding("", spec.key, gocui.ModNone,
			func(_ *gocui.Gui, _ *gocui.View) error { return a.QuitResult(spec.action()) }); err != nil {
			return err
		}
	}
	if err := a.BindWordKeys(func(key interface{}, mod gocui.Modifier, fn func(*gocui.Gui, *gocui.View) error) error {
		return g.SetKeybinding("", key, mod, fn)
	}); err != nil {
		return err
	}
	for _, native := range a.NativeWordKeys {
		if native.Action != terminalkeys.PreviousBlankLine && native.Action != terminalkeys.NextBlankLine {
			continue
		}
		spec := native
		if err := g.SetKeybinding("", gocui.Key(spec.Key), gocui.ModNone,
			func(_ *gocui.Gui, _ *gocui.View) error {
				if handled, err := a.DispatchConfiguredKey(spec.Label); handled || err != nil {
					return err
				}
				return nil
			}); err != nil {
			return err
		}
	}
	// Ctrl+arrow labels below are terminal transport identifiers only. They
	// dispatch solely through Config.Keys; do not assign or display a shortcut
	// here—add defaults in config.DefaultKeybinds instead.
	for _, binding := range []struct {
		key   gocui.Key
		label string
		toEnd bool
	}{
		{gocui.KeyArrowUp, "ctrl+up", false},
		{gocui.KeyArrowDown, "ctrl+down", true},
	} {
		spec := binding
		if err := g.SetKeybinding("", spec.key, gocui.ModMouseCtrl,
			func(_ *gocui.Gui, _ *gocui.View) error {
				if handled, err := a.DispatchConfiguredKey(spec.label); handled || err != nil {
					return err
				}
				return nil
			}); err != nil {
			return err
		}
	}
	// Selection-modified arrow labels are likewise transport syntax, never a
	// fallback keymap. The configured detail action decides whether they work.
	for _, binding := range []struct {
		key       gocui.Key
		direction int
	}{
		{gocui.KeyArrowLeft, -1}, {gocui.KeyArrowRight, 1},
		{gocui.KeyArrowUp, -1}, {gocui.KeyArrowDown, 1},
	} {
		spec := binding
		if err := g.SetKeybinding("", spec.key, gocui.ModShift,
			func(_ *gocui.Gui, _ *gocui.View) error {
				label := "shift+up"
				if spec.key == gocui.KeyArrowLeft {
					label = "shift+left"
				}
				if spec.key == gocui.KeyArrowRight {
					label = "shift+right"
				}
				if spec.key == gocui.KeyArrowDown {
					label = "shift+down"
				}
				if handled, err := a.DispatchConfiguredKey(label); handled || err != nil {
					return err
				}
				return nil
			}); err != nil {
			return err
		}
		if err := g.SetKeybinding("", spec.key, gocui.ModMouseCtrl|gocui.ModShift,
			func(_ *gocui.Gui, _ *gocui.View) error {
				label := "ctrl+shift+up"
				if spec.key == gocui.KeyArrowLeft {
					label = "ctrl+shift+left"
				}
				if spec.key == gocui.KeyArrowRight {
					label = "ctrl+shift+right"
				}
				if spec.key == gocui.KeyArrowDown {
					label = "ctrl+shift+down"
				}
				if handled, err := a.DispatchConfiguredKey(label); handled || err != nil {
					return err
				}
				return nil
			}); err != nil {
			return err
		}
	}
	return a.bindAliases(g)
}

// wordKeyBinding describes a terminal key event used for editing words.
type wordKeyBinding struct {
	key       interface{}
	modifier  gocui.Modifier
	label     string
	direction int
	remove    bool
}

// WordKeyBindings supports native Ctrl-modified keys and widely used Meta
// editing keys. These are terminal event labels, not bindings to actions: each
// event is resolved through Config.Keys. Do not add defaults here; put them in
// config.DefaultKeybinds so JSONC creation and completion use the same values.
func WordKeyBindings() []wordKeyBinding {
	return []wordKeyBinding{
		{gocui.KeyArrowLeft, gocui.ModMouseCtrl, "ctrl+left", -1, false},
		{gocui.KeyArrowRight, gocui.ModMouseCtrl, "ctrl+right", 1, false},
		{gocui.KeyBackspace, gocui.ModMouseCtrl, "ctrl+backspace", -1, true},
		{gocui.KeyBackspace2, gocui.ModMouseCtrl, "ctrl+backspace", -1, true},
		{gocui.KeyDelete, gocui.ModMouseCtrl, "ctrl+delete", 1, true},
		{gocui.KeyArrowLeft, gocui.ModAlt, "alt+left", -1, false},
		{gocui.KeyArrowRight, gocui.ModAlt, "alt+right", 1, false},
		{gocui.KeyBackspace, gocui.ModAlt, "alt+backspace", -1, true},
		{gocui.KeyBackspace2, gocui.ModAlt, "alt+backspace", -1, true},
		{gocui.KeyDelete, gocui.ModAlt, "alt+delete", 1, true},
		{'b', gocui.ModAlt, "alt+b", -1, false},
		{'f', gocui.ModAlt, "alt+f", 1, false},
		{'d', gocui.ModAlt, "alt+d", 1, true},
	}
}

// BindWordKeys connects reported key events to the active editor instead of
// exercising editing methods without testing the input dispatch path.
func (a *App) BindWordKeys(register func(interface{}, gocui.Modifier, func(*gocui.Gui, *gocui.View) error) error) error {
	bindings := WordKeyBindings()
	for _, native := range a.NativeWordKeys {
		direction := 1
		remove := false
		switch native.Action {
		case terminalkeys.PreviousWord:
			direction = -1
		case terminalkeys.NextWord:
		case terminalkeys.DeleteNextWord:
			remove = true
		default:
			continue
		}
		bindings = append(bindings, wordKeyBinding{
			key: gocui.Key(native.Key), modifier: gocui.ModNone,
			label: native.Label, direction: direction, remove: remove,
		})
	}
	for _, binding := range bindings {
		spec := binding
		if err := register(spec.key, spec.modifier, func(_ *gocui.Gui, _ *gocui.View) error {
			if handled, err := a.DispatchConfiguredKey(spec.label); handled || err != nil {
				return err
			}
			if a.textEntryActive() {
				return nil
			}
			return nil
		}); err != nil {
			return err
		}
	}
	return nil
}

// WordEdit never changes navigation outside a textbox. The lookup is
// shared by Master password, API credentials, Find and the detail editor.
func (a *App) WordEdit(direction int, remove bool) error {
	s := a.S
	if s.Popup != nil || (s.Mode == DialogServer || s.Mode == DialogBackend) || s.Screen == AuthChecking ||
		a.creationTextInputLocked() {
		return nil
	}
	if s.Screen != Workspace || s.Mode == DialogReprompt {
		if s.Screen != Workspace && s.AuthFocus >= 2 {
			return nil
		}
		value := []rune(a.AuthValue())
		start := max(0, min(s.Caret, len(value)))
		end := WordBoundary(string(value), start, direction)
		if remove {
			if end < start {
				value = append(value[:end], value[start:]...)
				s.Caret = end
			} else if end > start {
				value = append(value[:start], value[end:]...)
			}
			a.SetAuthValue(string(value))
		} else {
			s.Caret = end
		}
		return nil
	}
	if !a.inputMode() || (s.Mode == DialogName || s.Mode == DialogField ||
		s.Mode == DialogFolder) && s.FormFocus != 0 {
		return nil
	}
	if remove {
		s.DeleteWord(direction)
	} else {
		s.WordCursor(direction)
	}
	if s.Mode == Find {
		s.Search = s.Input
		s.recompute()
	}
	return nil
}

func (a *App) EditEvent(_ *gocui.View, key gocui.Key, ch rune, mod gocui.Modifier) {
	if ch != 0 && mod == gocui.ModNone {
		name := string(ch)
		if handled, _ := a.DispatchConfiguredKey(name); handled {
			return
		}
		if a.textEntryActive() {
			_ = a.HandleKey(name, func() error { return a.Char(ch) })
		} else {
			a.ReportKey(name, "unbound")
		}
	} else if key == gocui.KeySpace {
		if handled, _ := a.DispatchConfiguredKey("space"); handled {
			return
		}
		if a.textEntryActive() {
			_ = a.HandleKey("space", func() error { return a.Char(' ') })
		}
	} else if !a.textEntryActive() {
		a.ReportKey(keyLabel(key), "unbound")
	}
}
func (a *App) inputMode() bool {
	s := a.S
	return s.Mode == DialogReprompt || s.Screen != Workspace && s.AuthFocus < 2 || s.Mode == Find || s.Mode == Edit || isCreationNameMode(s.Mode)
}

func isCreationNameMode(mode Mode) bool {
	return mode == DialogName || mode == DialogField || mode == DialogFolder
}

func (a *App) creationValidationPending() bool {
	return isCreationNameMode(a.S.Mode) &&
		(a.S.Busy || a.SubmitFlash == SubmitFlashDialog)
}

func (a *App) creationTextInputLocked() bool {
	return isCreationNameMode(a.S.Mode) &&
		(a.S.FormFocus != 0 || a.creationValidationPending())
}

// Char handles text input only; DefaultKeybinds is the sole source of
// character-command bindings and dispatches them through configuredShortcut.
func (a *App) Char(r rune) error {
	s := a.S
	if s.Mode == DialogServer || s.Mode == DialogBackend || s.Screen == AuthChecking || s.Screen == AuthOffline {
		return nil
	}
	if s.Popup != nil {
		if s.Popup.Blocking {
			return nil
		}
		_, err := a.DispatchConfiguredKey(string(r))
		return err
	}
	if s.Mode == DialogFoldersChoice {
		_, err := a.DispatchConfiguredKey(string(r))
		return err
	}
	if s.Mode == DialogCardBrand || s.Mode == DialogIdentityTitle {
		return nil
	}
	if s.Mode == DialogReprompt {
		text := []rune(s.MasterText())
		idx := max(0, min(s.Caret, len(text)))
		text = append(text[:idx], append([]rune{r}, text[idx:]...)...)
		if err := s.SetMasterText(string(text)); err != nil {
			return err
		}
		s.Caret++
		return nil
	}
	if s.Screen != Workspace {
		if !s.LocalMode && !s.ServerConnected &&
			(s.Screen == AuthClient || s.Screen == AuthMaster) {
			return nil
		}
		if s.AuthFocus >= 2 {
			return nil
		}
		text := []rune(a.AuthValue())
		idx := max(0, min(s.Caret, len(text)))
		text = append(text[:idx], append([]rune{r}, text[idx:]...)...)
		a.SetAuthValue(string(text))
		s.Caret++
		return nil
	}
	if s.Busy && s.Screen == Workspace && s.Mode != Find {
		return nil
	}
	// A type picker accepts navigation and Enter, not character commands.
	if s.Mode == DialogCreate || s.Mode == DialogFieldType || s.Mode == DialogWebsite || s.Mode == DialogLinkedChoice {
		return nil
	}
	if a.inputMode() {
		if a.creationTextInputLocked() {
			return nil
		}
		s.Insert(r)
		if s.Mode == DialogName || s.Mode == DialogFolder || s.Mode == DialogField {
			s.FormError = ""
		}
		if s.Mode == Find {
			s.Search = s.Input
			s.recompute()
		}
		return nil
	}
	_, err := a.DispatchConfiguredKey(string(r))
	return err
}

// nextPopupPage advances the current popup page without depending on its key.
func (a *App) nextPopupPage() error {
	s := a.S
	pageSize := 10
	if s.Popup.RemoteReview != nil {
		pageSize = a.reviewPageSize()
	}
	if len(s.Popup.Lines) > pageSize {
		s.Popup.Page = (s.Popup.Page + 1) % ((len(s.Popup.Lines) + pageSize - 1) / pageSize)
	}
	return nil
}

// chooseRemoteSync selects a sync-popup action without encoding a shortcut.
func (a *App) chooseRemoteSync(choice int) error {
	if choice == 1 && a.S.Stage.Len() == 0 {
		return nil
	}
	a.S.Popup.RemoteChoice = choice
	return a.Enter()
}

func (a *App) setPopupConfirmation(yes bool) error {
	a.S.Popup.Yes = yes
	return a.Enter()
}

func (a *App) cancelPopup() error {
	a.S.Popup = nil
	return nil
}

func (a *App) toggleFolderChoice() error {
	s := a.S
	if s.ChoiceIndex < 0 || s.ChoiceIndex >= len(s.Folders) {
		return nil
	}
	id := fmt.Sprint(s.Folders[s.ChoiceIndex]["id"])
	if s.FolderChoiceID == id {
		s.FolderChoiceID = ""
	} else {
		s.FolderChoiceID = id
	}
	return nil
}

func (a *App) startSearch() error {
	s := a.S
	s.Mode = Find
	s.Input = s.Search
	s.Caret = len([]rune(s.Input))
	return nil
}

func (a *App) toggleFavorite() error {
	a.S.ToggleFavourite()
	return nil
}

func (a *App) createWorkspaceItem() error {
	s := a.S
	switch s.Focus {
	case PaneItems:
		s.NewType, s.InputEncryptedLimit, s.FormFocus, s.FormError = 0, 0, 0, ""
		s.Mode = DialogCreate
	case PaneFolders:
		s.Input, s.Caret = "", 0
		s.InputEncryptedLimit, s.FormFocus, s.FormError = vault.Schema().EditableTextLimits.FolderName, 0, ""
		s.Mode = DialogFolder
	case PaneContent:
		s.Input, s.Caret, s.InputEncryptedLimit, s.CustomType, s.FormFocus, s.FormError = "", 0, 0, 0, 0, ""
		s.Mode = DialogFieldType
	}
	return nil
}

func (a *App) deleteWorkspaceItem() error {
	s := a.S
	switch s.Focus {
	case PaneItems:
		it := s.CurrentItem()
		a.confirm("Delete item?", "Delete "+it.Name()+"?", nil, false, false, func(ok bool) {
			if !ok {
				return
			}
			if it.Raw["reprompt"] == 1 || it.Raw["reprompt"] == float64(1) {
				a.StartReprompt(it.ID())
				s.RepromptDeleteID = it.ID()
				return
			}
			s.DeleteItem()
		})
	case PaneChanges:
		if !s.ImportedChangeAt(s.ChangeIndex) {
			a.ConfirmStage(false, false)
		}
	case PaneFolders:
		folder := s.Folders[s.Filters[2]-1]
		a.confirm("Delete folder?", "Delete "+fmt.Sprint(folder["name"])+"?", nil, false, false, func(ok bool) {
			if ok {
				s.DeleteFolder()
			}
		})
	case PaneContent:
		it, f := s.SelectedItem(), s.CurrentField()
		a.confirm("Delete field?", "Delete "+f.Name+"?", nil, false, false, func(ok bool) {
			if !ok {
				return
			}
			arr, _ := it.Raw["fields"].([]any)
			idx := f.Path[1].(int)
			it.Raw["fields"] = append(arr[:idx], arr[idx+1:]...)
			s.Stage.Record("item", it.Raw, vault.TypeNames[it.Type()], s.Originals)
			s.LoadFields()
		})
	}
	return nil
}

func (a *App) copyCurrentField() error {
	f := a.S.CurrentField()
	v, err := f.Reveal(a.S.CLI.Cipher)
	if err == nil {
		err = a.clipboard(v)
	}
	if err != nil {
		a.S.SetWorkspaceNotice("Clipboard copy failed", CRed)
	} else {
		a.S.SetWorkspaceNotice("Copied to clipboard", CWhite)
	}
	return nil
}

func (a *App) revealCurrentField() error {
	a.S.Reveal()
	return nil
}

// StartReprompt opens a protected input without revealing the selected item.
func (a *App) StartReprompt(id string) {
	s := a.S
	s.RepromptTargetID = id
	s.RepromptDeleteID = ""
	s.Focus = PaneItems
	s.RepromptApprovedID = ""
	s.RepromptError = ""
	s.ClearMaster()
	s.AuthVisible = false // A new master-password prompt always starts masked.
	s.Caret = 0
	s.Mode = DialogReprompt
}

// OpenItem enforces a master-password re-prompt before showing protected content.
func (a *App) OpenItem() {
	s := a.S
	item := s.CurrentItem()
	if item == nil {
		return
	}
	if item.Raw["reprompt"] == 1 || item.Raw["reprompt"] == float64(1) {
		a.StartReprompt(item.ID())
		return
	}
	s.OpenItem()
}

func (a *App) AuthValue() string {
	s := a.S
	if s.Screen == AuthMaster || s.Mode == DialogReprompt {
		return s.MasterText()
	}
	if s.AuthFocus == 0 {
		return s.AuthID
	}
	return s.AuthSecret
}
func (a *App) SetAuthValue(v string) {
	s := a.S
	if s.Screen == AuthMaster || s.Mode == DialogReprompt {
		if err := s.SetMasterText(v); err != nil {
			s.Notice = "Cannot encrypt the master password"
		}
	} else if s.AuthFocus == 0 {
		s.AuthID = v
	} else {
		s.AuthSecret = v
	}
}

// DeleteForward removes the next character from any active text input.
func (a *App) nextHintPage() {
	width := 90
	if a.Gui != nil {
		width = max(18, 3*a.width()/4)
	}
	pages := PaginateHints(a.Hints(), width)
	a.S.HintPage = (a.S.HintPage + 1) % len(pages)
}

func (a *App) DeleteForward() error {
	s := a.S
	if s.Popup != nil || (s.Mode == DialogServer || s.Mode == DialogBackend) || s.Screen == AuthChecking {
		return nil
	}
	if s.Mode == DialogReprompt {
		runes := []rune(s.MasterText())
		if s.Caret >= 0 && s.Caret < len(runes) {
			return s.SetMasterText(string(append(runes[:s.Caret], runes[s.Caret+1:]...)))
		}
		return nil
	}
	if s.Screen != Workspace && s.AuthFocus < 2 {
		runes := []rune(a.AuthValue())
		if s.Caret >= 0 && s.Caret < len(runes) {
			a.SetAuthValue(string(append(runes[:s.Caret], runes[s.Caret+1:]...)))
		}
		return nil
	}
	if a.inputMode() {
		if a.creationTextInputLocked() {
			return nil
		}
		s.DeleteForward()
		if s.Mode == Find {
			s.Search = s.Input
			s.recompute()
		}
	}
	return nil
}

func (a *App) Backspace() error {
	if a.S.Screen == AuthChecking || a.S.Mode == DialogServer || a.S.Mode == DialogBackend {
		return nil
	}
	if a.S.Popup != nil {
		return nil
	}
	if a.S.Mode == DialogReprompt {
		r := []rune(a.S.MasterText())
		if a.S.Caret > 0 && a.S.Caret <= len(r) {
			if err := a.S.SetMasterText(string(append(r[:a.S.Caret-1], r[a.S.Caret:]...))); err != nil {
				return err
			}
			a.S.Caret--
		}
		return nil
	}
	if a.S.Screen != Workspace && a.S.AuthFocus < 2 {
		r := []rune(a.AuthValue())
		if a.S.Caret > 0 && a.S.Caret <= len(r) {
			a.SetAuthValue(string(append(r[:a.S.Caret-1], r[a.S.Caret:]...)))
			a.S.Caret--
		}
		return nil
	}
	if a.inputMode() {
		if a.creationTextInputLocked() {
			return nil
		}
		a.S.Backspace()
		if a.S.Mode == Find {
			a.S.Search = a.S.Input
			a.S.recompute()
		}
	}
	return nil
}
func (a *App) Arrow(vertical, horizontal int) error {
	s := a.S
	if s.Screen == AuthChecking || a.creationValidationPending() {
		return nil
	}
	if s.Screen == AuthOffline && s.Mode != DialogServer && s.Mode != DialogBackend {
		a.RequestQuit()
		return nil
	}
	if s.Mode == DialogServer {
		if vertical != 0 {
			choices := []int{}
			for i := 0; i < 2; i++ {
				if s.ServerReady[i] {
					choices = append(choices, i)
				}
			}
			if localvault.Available(s.Config.Local.VaultPath) {
				choices = append(choices, 2)
			}
			if len(choices) > 0 {
				index := 0
				for i, v := range choices {
					if v == s.ServerChoice {
						index = i
						break
					}
				}
				index = max(0, min(len(choices)-1, index+vertical))
				s.ServerChoice = choices[index]
			}
			s.ServerMoved = true
		}
		return nil
	}
	if s.Mode == DialogBackend {
		if vertical != 0 {
			choices := make([]int, 0, 2)
			for i := 0; i < 2; i++ {
				if s.BackendReady[i] {
					choices = append(choices, i)
				}
			}
			if len(choices) > 0 {
				index := 0
				for i, value := range choices {
					if value == s.BackendChoice {
						index = i
						break
					}
				}
				s.BackendChoice = choices[max(0, min(len(choices)-1, index+vertical))]
			}
			s.BackendMoved = true
		}
		return nil
	}
	if s.Popup != nil {
		if s.Popup.Blocking {
			return nil
		}
		if s.Popup.RemoteReview != nil {
			if horizontal != 0 {
				if s.Stage.Len() == 0 {
					if horizontal < 0 {
						s.Popup.RemoteChoice = 0
					} else {
						s.Popup.RemoteChoice = 2
					}
				} else {
					s.Popup.RemoteChoice = max(0, min(2, s.Popup.RemoteChoice+horizontal))
				}
			}

			return nil
		}
		if s.Popup.Acknowledge {
			return nil
		}
		if horizontal != 0 {
			s.Popup.Yes = horizontal < 0
		}

		return nil
	}
	if s.Mode == DialogReprompt {
		if horizontal != 0 {
			s.Caret = max(0, min(len([]rune(s.MasterText())), s.Caret+horizontal))
		}
		return nil
	}
	if s.Screen != Workspace {
		if !s.LocalMode && !s.ServerConnected &&
			(s.Screen == AuthClient || s.Screen == AuthMaster) {
			if horizontal < 0 {
				s.AuthFocus = 2
			} else if horizontal > 0 {
				s.AuthFocus = 3
			}
			return nil
		}
		if s.AuthFocus >= 2 {
			if horizontal != 0 {
				if horizontal > 0 {
					s.AuthFocus = 3
				} else {
					s.AuthFocus = 2
				}
			} else if vertical != 0 {
				s.AuthFocus = 0
				if s.Screen == AuthClient && vertical < 0 {
					s.AuthFocus = 1
				}
				s.Caret = len([]rune(a.AuthValue()))
			}
		} else if horizontal != 0 {
			s.Caret = max(0, min(len([]rune(a.AuthValue())), s.Caret+horizontal))
		} else if vertical != 0 {
			if vertical > 0 {
				s.AuthFocus++
				if s.Screen == AuthMaster || s.AuthFocus > 1 {
					s.AuthFocus = 2
				}
			} else if s.Screen == AuthClient && s.AuthFocus == 0 {
				// Complete the loop: AUTH/QUIT -> Client ID with Down,
				// and Client ID -> AUTH with Up.
				s.AuthFocus = 2
			} else {
				s.AuthFocus = max(0, s.AuthFocus-1)
			}
			s.Caret = len([]rune(a.AuthValue()))
		}
		return nil
	}
	if s.Mode == DialogCreate || s.Mode == DialogFieldType {
		if vertical != 0 {
			if s.Mode == DialogCreate {
				s.NewType = max(0, min(len(vault.Schema().CreationOrder), s.NewType+vertical))
			} else {
				s.CustomType = max(0, min(len(FieldOptions(s.SelectedItem())), s.CustomType+vertical))
			}
		}
		return nil
	}
	if s.Mode == DialogFoldersChoice || s.Mode == DialogCardBrand ||
		s.Mode == DialogIdentityTitle {
		if vertical != 0 {
			limit := len(s.Folders)
			if s.Mode == DialogCardBrand {
				limit = len(cardBrands)
			} else if s.Mode == DialogIdentityTitle {
				limit = len(identityTitles)
			}
			s.ChoiceIndex = max(0, min(limit-1, s.ChoiceIndex+vertical))
		}
		return nil
	}
	if s.Mode == DialogLinkedChoice {
		if vertical != 0 {
			s.LinkedIndex = max(0, min(len(vault.Schema().LinkedTargets)-1, s.LinkedIndex+vertical))
		}
		return nil
	}
	if s.Mode == DialogWebsite {
		if vertical != 0 {
			s.WebsiteIndex = max(0, min(len(s.CurrentField().Values),
				s.WebsiteIndex+vertical))
		}
		return nil
	}
	if a.inputMode() {
		if s.Mode == Find && vertical < 0 {
			// Up from Find returns to the Items panel without clearing the query.
			s.Mode = Browse
			s.Focus = PaneItems
			return nil
		}
		if s.Mode == DialogName || s.Mode == DialogFolder || s.Mode == DialogField {
			if s.FormFocus == 0 && vertical > 0 {
				s.FormFocus = 1
				return nil
			}
			if s.FormFocus > 0 && vertical < 0 {
				s.FormFocus = 0
				return nil
			}
			if s.FormFocus > 0 && horizontal != 0 {
				if horizontal > 0 {
					s.FormFocus = 2
				} else {
					s.FormFocus = 1
				}
				return nil
			}
		}
		if s.Mode == Edit && vertical != 0 && strings.Contains(s.Input, "\n") {
			s.CursorLine(vertical)
			return nil
		}
		if horizontal != 0 {
			s.Cursor(horizontal)
		}
		return nil
	}
	if horizontal > 0 {
		if s.Focus == PaneItems {
			a.OpenItem()
		} else if s.Focus == PaneContent && !s.LocalMode {
			if isCheckboxField(s.CurrentField()) {
				return s.SwitchCheckbox()
			}
			return s.BeginEdit()
		}
		return nil
	}
	if horizontal < 0 {
		if s.Focus == PaneContent {
			s.CloseItem()
		} else if s.Focus >= PaneVault && s.Focus <= PaneChanges {
			s.Focus = PaneItems
		}
		return nil
	}
	if vertical == 0 {
		return nil
	}
	switch s.Focus {
	case PaneVault:
		s.Filters[0] = max(0, min(1, s.Filters[0]-vertical))
	case PaneTypes:
		s.Filters[1] = max(0, min(6, s.Filters[1]+vertical))
	case PaneFolders:
		s.Filters[2] = max(0, min(len(s.Folders), s.Filters[2]+vertical))
	case PaneChanges:
		s.ChangeIndex = max(0, min(len(s.ChangesList())-1, s.ChangeIndex+vertical))
	case PaneItems:
		s.ItemIndex = max(0, min(len(s.Filtered())-1, s.ItemIndex+vertical))
	case PaneContent:
		s.FieldIndex = max(0, min(len(s.Fields)-1, s.FieldIndex+vertical))
	}
	return nil
}

// submitFlashTarget tracks which button is briefly highlighted by Enter.
type submitFlashTarget uint8

const (
	SubmitFlashNone submitFlashTarget = iota
	SubmitFlashAuth
	SubmitFlashDialog
)

const submitFlashDuration = 150 * time.Millisecond

// KeyboardSubmitTarget excludes mouse clicks and textboxes without a submit button.
func (a *App) KeyboardSubmitTarget() submitFlashTarget {
	s := a.S
	if s.Busy || s.Popup != nil || s.Mode == DialogServer || s.Screen == AuthChecking {
		return SubmitFlashNone
	}
	if s.Screen == AuthClient || s.Screen == AuthMaster {
		if s.AuthFocus < 2 {
			return SubmitFlashAuth
		}
		return SubmitFlashNone
	}
	if (s.Mode == DialogName || s.Mode == DialogField || s.Mode == DialogFolder) &&
		s.FormFocus == 0 {
		return SubmitFlashDialog
	}
	return SubmitFlashNone
}

// keyboardEnter paints the submit button before running its existing action.
func (a *App) keyboardEnter() error {
	target := a.KeyboardSubmitTarget()
	if target == SubmitFlashNone || a.Gui == nil {
		return a.Enter()
	}
	if a.SubmitFlash != SubmitFlashNone {
		return nil
	}
	screen, mode, focus := a.S.Screen, a.S.Mode, a.S.AuthFocus
	formFocus := a.S.FormFocus
	a.SubmitFlash = target
	time.AfterFunc(submitFlashDuration, func() {
		a.Gui.Update(func(*gocui.Gui) error {
			if a.SubmitFlash != target {
				return nil
			}
			a.SubmitFlash = SubmitFlashNone
			if a.S.Screen != screen || a.S.Mode != mode ||
				a.S.AuthFocus != focus || a.S.FormFocus != formFocus ||
				a.KeyboardSubmitTarget() != target {
				return nil
			}
			return a.Enter()
		})
	})
	return nil
}

func CreationNameError(mode Mode) string {
	switch mode {
	case DialogField:
		return "Field name is required"
	case DialogFolder:
		return "Folder name is required"
	default:
		return "Item name is required"
	}
}

func (a *App) Enter() error {
	s := a.S
	if s.Mode == DialogReprompt {
		if !s.CLI.VerifyReprompt(s.MasterText()) {
			s.RepromptError = "Incorrect master password"
			return nil
		}
		s.RepromptApprovedID = s.RepromptTargetID
		s.RepromptTargetID = ""
		s.RepromptError = ""
		s.ClearMaster()
		s.Mode = Browse
		if deleteID := s.RepromptDeleteID; deleteID != "" {
			s.RepromptDeleteID = ""
			// Never delete a different item if the list changed while the
			// password prompt was open.
			if item := s.CurrentItem(); item != nil && item.ID() == deleteID {
				s.DeleteItem()
			}
			s.RepromptApprovedID = ""
			return nil
		}
		s.OpenItem()
		return nil
	}
	if s.Screen == AuthChecking {
		return nil
	}
	if s.Screen == AuthOffline && s.Mode != DialogServer && s.Mode != DialogBackend {
		a.RequestQuit()
		return nil
	}
	if s.Mode == DialogServer {
		a.selectServerChoice()
		return nil
	}
	if s.Mode == DialogBackend {
		a.selectBackendChoice()
		return nil
	}

	if s.Popup != nil {
		if s.Popup.Blocking {
			return nil
		}
		p := s.Popup
		if s.Busy {
			return nil
		}
		s.Popup = nil
		if p.RemoteReview != nil {
			if p.RemoteChoice != 2 && p.Action != nil {
				p.Action(p.RemoteChoice == 0)
			}
			return nil
		}
		if p.Acknowledge {
			if p.AcknowledgeAction != nil {
				p.AcknowledgeAction()
			}
			return nil
		}
		if p.Action != nil {
			p.Action(p.Yes)
		}
		return nil
	}
	if s.Screen != Workspace {
		if s.AuthFocus == 2 && !s.LocalMode && !s.ServerConnected {
			if localvault.Available(s.Config.Local.VaultPath) {
				a.SwitchToLocal()
			}
			return nil
		}
		if s.AuthFocus == 3 {
			a.RequestQuit()
			return nil
		}
		a.SubmitAuth()
		return nil
	}
	if s.Busy {
		return nil
	}
	if isCreationNameMode(s.Mode) {
		if s.FormFocus != 2 && strings.TrimSpace(s.Input) == "" {
			s.FormError = CreationNameError(s.Mode)
			return nil
		}
		s.FormError = ""
	}
	switch s.Mode {
	case DialogFoldersChoice:
		it := s.SelectedItem()
		if it != nil && it.CanEdit() {
			if s.FolderChoiceID == "" {
				it.Raw["folderId"] = nil
			} else {
				it.Raw["folderId"] = s.FolderChoiceID
			}
			s.Stage.Record("item", it.Raw, vault.TypeNames[it.Type()], s.Originals)
			s.LoadFields()
		}
		s.Mode = Browse
		return nil
	case DialogCardBrand, DialogIdentityTitle:
		it := s.SelectedItem()
		if it == nil || !it.CanEdit() {
			s.Mode = Browse
			return nil
		}
		if s.Mode == DialogCardBrand && s.ChoiceIndex == len(cardBrands)-1 {
			s.Mode = Browse
			return s.BeginTextEdit()
		}
		value := ""
		if s.Mode == DialogCardBrand {
			value = cardBrands[s.ChoiceIndex]
		} else {
			value = identityTitles[s.ChoiceIndex]
		}
		if err := it.Set(s.CurrentField().Path, value); err != nil {
			return err
		}
		s.Stage.Record("item", it.Raw, vault.TypeNames[it.Type()], s.Originals)
		s.LoadFields()
		s.Mode = Browse
		return nil
	case DialogCreate:
		if s.NewType >= len(vault.Schema().CreationOrder) {
			s.Mode = Browse
			return nil
		}
		s.Mode = DialogName
		s.FormFocus = 0
		s.FormError = ""
		s.Input = ""
		s.Caret = 0
		s.InputEncryptedLimit = vault.Schema().EditableTextLimits.ItemName
		return nil
	case DialogFieldType:
		options := FieldOptions(s.SelectedItem())
		if s.CustomType >= len(options) {
			s.Mode = Browse
			return nil
		}
		if options[s.CustomType].Name == "Website" {
			s.BeginNewWebsite()
			return nil
		}
		s.Mode = DialogField
		s.FormFocus = 0
		s.FormError = ""
		s.Input = ""
		s.Caret = 0
		s.InputEncryptedLimit = vault.Schema().EditableTextLimits.CustomFieldName
		return nil
	case DialogLinkedChoice:
		it := s.SelectedItem()
		if it == nil || !it.CanEdit() || it.Type() != vault.Login {
			s.Mode = Browse
			return nil
		}
		if s.LinkedIndex < 0 || s.LinkedIndex >= len(vault.Schema().LinkedTargets) {
			return nil
		}
		linkedID := vault.Schema().LinkedTargets[s.LinkedIndex].ID
		wasEditing := s.LinkedEdit
		if s.LinkedEdit {
			f := s.CurrentField()
			if f != nil && f.Linked && len(f.Path) == 3 {
				arr, _ := it.Raw["fields"].([]any)
				idx, _ := f.Path[1].(int)
				if idx >= 0 && idx < len(arr) {
					entry, _ := arr[idx].(map[string]any)
					entry["linkedId"] = linkedID
				}
			}
		} else {
			arr, _ := it.Raw["fields"].([]any)
			it.Raw["fields"] = append(arr, map[string]any{"name": s.NewFieldName, "type": 3, "value": nil, "linkedId": linkedID})
		}
		s.Stage.Record("item", it.Raw, vault.TypeNames[it.Type()], s.Originals)
		s.Mode = Browse
		s.LinkedEdit = false
		s.NewFieldName = ""
		s.LoadFields()
		if !wasEditing {
			s.FieldIndex = max(0, len(s.Fields)-1)
		}
		return nil
	case DialogWebsite:
		f := s.CurrentField()
		if f == nil || !f.Websites || s.WebsiteIndex >= len(f.Values) {
			s.Mode = Browse
			return nil
		}
		return s.BeginEditWebsite(s.WebsiteIndex)
	case DialogName:
		if s.FormFocus == 2 {
			s.Mode = Browse
			s.Input = ""
			return nil
		}
		if strings.TrimSpace(s.Input) != "" {
			s.CreateItem(vault.Schema().CreationOrder[s.NewType], strings.TrimSpace(s.Input))
		}
		s.Mode = Browse
		s.Input = ""
		return nil
	case DialogFolder:
		if s.FormFocus == 2 {
			s.Mode = Browse
			s.Input = ""
			return nil
		}
		if strings.TrimSpace(s.Input) != "" {
			s.CreateFolder(strings.TrimSpace(s.Input))
		}
		s.Mode = Browse
		s.Input = ""
		return nil
	case DialogField:
		if s.FormFocus == 2 {
			s.Mode = Browse
			s.Input = ""
			return nil
		}
		it := s.SelectedItem()
		if it != nil && strings.TrimSpace(s.Input) != "" && s.CustomType == 3 && it.Type() == vault.Login {
			s.NewFieldName = strings.TrimSpace(s.Input)
			s.LinkedIndex = 0
			s.LinkedEdit = false
			s.Mode = DialogLinkedChoice
			s.Input = ""
			return nil
		}
		if it != nil && strings.TrimSpace(s.Input) != "" && s.CustomType >= 0 && s.CustomType < len(CustomFieldOptions) {
			option := CustomFieldOptions[s.CustomType]
			arr, _ := it.Raw["fields"].([]any)
			it.Raw["fields"] = append(arr, map[string]any{
				"name":  strings.TrimSpace(s.Input),
				"type":  option.BitwardenType,
				"value": option.InitialValue,
			})
			s.Stage.Record("item", it.Raw, vault.TypeNames[it.Type()], s.Originals)
			s.LoadFields()
			s.FieldIndex = max(0, len(s.Fields)-1)
		}
		s.Mode = Browse
		s.Input = ""
		return nil
	case Find:
		s.Mode = Browse
		s.Focus = PaneItems
		return nil
	case Edit:
		return s.CommitEdit()
	}
	switch s.Focus {
	case PaneVault:
		s.FilterVault = s.Filters[0]
		s.recompute()
	case PaneTypes:
		s.FilterType = s.Filters[1]
		s.recompute()
	case PaneFolders:
		if s.FilterFolder == s.Filters[2] {
			s.FilterFolder = -1
		} else {
			s.FilterFolder = s.Filters[2]
		}
		s.recompute()
	case PaneChanges:
		if !s.ImportedChangeAt(s.ChangeIndex) {
			a.ConfirmStage(true, false)
		}
	case PaneItems:
		a.OpenItem()
	case PaneContent:
		if !s.LocalMode {
			if isCheckboxField(s.CurrentField()) {
				return s.SwitchCheckbox()
			}
			return s.BeginEdit()
		}
	}
	return nil
}
func (a *App) Escape() error {
	s := a.S
	if s.Screen == AuthChecking {
		return nil
	}
	if s.Screen == AuthOffline && s.Mode != DialogServer {
		a.RequestQuit()
		return nil
	}
	if s.Mode == DialogServer {
		a.closeServerPicker()
		return nil
	}
	if s.Mode == DialogBackend {
		a.closeBackendPicker()
		return nil
	}
	if s.Popup != nil {
		if s.Popup.Blocking || s.Popup.AcknowledgeAction != nil {
			return nil
		}
		if s.Busy {
			return nil
		}
		s.Popup = nil
		return nil
	}
	if s.Screen != Workspace {
		a.RequestQuit()
		return nil
	}
	switch s.Mode {
	case DialogCreate, DialogName, DialogFieldType, DialogFolder, DialogField,
		DialogWebsite, DialogLinkedChoice, DialogFoldersChoice, DialogCardBrand,
		DialogIdentityTitle, DialogReprompt, Edit:
		if s.Mode == DialogReprompt {
			s.RepromptTargetID = ""
			s.RepromptDeleteID = ""
			s.RepromptError = ""
			s.ClearMaster()
		}
		s.Mode = Browse
		s.FormError = ""
		if s.Focus == PaneDetail {
			s.ExitEdit()
		}
		s.Input = ""
	case Find:
		s.Mode = Browse
		s.Focus = PaneItems
	default:
		if s.Focus == PaneContent {
			s.CloseItem()
		} else {
			s.Focus = PaneItems
		}
	}
	return nil
}

// AuthClientCredentials uses the saved key only for the default region and
// only when the user has not started entering another pair of credentials.
func (a *App) AuthClientCredentials() (string, string) {
	s := a.S
	if s.AuthID != "" || s.AuthSecret != "" ||
		s.Server != s.Config.Authentication.DefaultServer ||
		s.Config.Authentication.ClientEnvPath == "" {
		return s.AuthID, s.AuthSecret
	}
	id, secret, err := bitwarden.ReadEnvCredentials(s.Config.Authentication.ClientEnvPath)
	if err != nil {
		return "", ""
	}
	return id, secret
}

func (a *App) SubmitAuth() {
	s := a.S
	if s.Busy {
		return
	}
	var step = s.Screen
	id, secret, password := s.AuthID, s.AuthSecret, s.MasterText()
	if step == AuthMaster && password == "" {
		if s.LocalMode {
			if h, e := localvault.Inspect(s.Config.Local.VaultPath); e == nil {
				s.Notice = "Password differs from the one used to encrypt the local vault on " + h.Created
				return
			}
		}
		s.Notice = "Incorrect master password. Try again"
		return
	}
	if step == AuthClient {
		id, secret = a.AuthClientCredentials()
		if id == "" || secret == "" {
			s.Notice = "Enter your client ID and client secret, or check client_env_path"
			return
		}
	}
	// This marker is set only by the startup status check for LazyBW's private,
	// permission-restricted profile. A login attempt consumes it so retries
	// always perform the full status check after an uncertain result.
	knownUnauthenticated := step == AuthClient && s.ClientUnauthenticated
	s.ClientUnauthenticated = false
	s.Busy = true
	s.BusyMessage = "Authenticating"
	go func() {
		ctx := context.Background()
		var err error
		if s.LocalMode {
			result, header, openErr := localvault.Decode(s.Config.Local.VaultPath,
				password, s.Config.Local.VaultEncryption)
			if openErr != nil {
				err = openErr
			} else {
				items := make([]*vault.Item, 0, len(result.Items))
				for _, raw := range result.Items {
					if sealErr := vault.SealItem(raw, s.CLI.Cipher); sealErr != nil {
						err = sealErr
						break
					}
					items = append(items, &vault.Item{Raw: raw, Cipher: s.CLI.Cipher})
				}
				if err == nil {
					vault.SortedItems(items)
					a.Gui.Update(func(*gocui.Gui) error {
						s.Busy = false
						s.LocalOrigin = header.Origin
						s.Loaded(items, result.Folders)
						s.ClearMaster()
						return nil
					})
					return
				}
				// Errors must flow through the common completion callback,
				// which clears Busy and permits another unlock attempt.
			}
		} else if step == AuthClient {
			if knownUnauthenticated {
				err = s.CLI.LoginUnauthenticated(ctx, id, secret)
			} else {
				err = s.CLI.Login(ctx, id, secret)
			}
		} else {
			err = s.CLI.Unlock(ctx, password)
		}
		var backupSession *localvault.Session
		if err == nil && step == AuthMaster && !s.LocalMode &&
			s.Config.Local.SaveVault && a.localWarning() == "" {
			backupSession, err = localvault.NewSession(password, s.CLI.Cipher)
		}
		a.Gui.Update(func(g *gocui.Gui) error {
			s.Busy = false
			if err != nil {
				if s.LocalMode {
					s.Notice = err.Error()
				} else {
					s.Notice = bitwarden.AuthenticationMessage(err, step == AuthMaster)
				}
				return nil
			}
			s.Notice = ""
			s.Caret = 0
			if step == AuthClient {
				s.Screen = AuthMaster
				s.ClientUnauthenticated = false
				s.LocalWarning = a.localWarning()
				s.AuthFocus = 0
				s.AuthSecret = ""
			} else {
				if backupSession != nil {
					if s.LocalSession != nil {
						s.LocalSession.Close()
					}
					s.LocalSession = backupSession
				}
				s.BeginVaultLoading()
				go a.loadVault(ctx, g)
			}
			return nil
		})
	}()
}
func (a *App) click() error {
	if a.S.Screen == AuthChecking {
		return nil
	}
	x, y := a.Gui.MousePosition()
	return a.ClickAt(x, y)
}

// ClickAt handles mouse coordinates in the same canvas used for rendering.
func (a *App) ClickAt(x, y int) error {
	s := a.S
	if s.Screen == AuthChecking {
		return nil
	}
	if s.Popup != nil {
		if s.Popup.Blocking {
			return nil
		}
		p := s.Popup
		by := a.DialogY + a.DialogH - 4
		if y >= by && y <= by+1 {
			if p.Acknowledge {
				label := p.AcknowledgeText
				if label == "" {
					label = "OK"
				}
				width := SymmetricButtonWidth(label, 10)
				okX := a.DialogX + (a.DialogW-width)/2
				if x < okX || x >= okX+width {
					return nil
				}
				return a.Enter()
			}
			if p.RemoteReview != nil {
				clicked := -1
				buttons := RemoteReviewButtons(a.DialogX, a.DialogW)
				if s.Stage.Len() == 0 {
					buttons[0] = remoteReviewButton{a.DialogX + (a.DialogW-30)/3, 13, "SYNC", CGreen}
					buttons[2] = remoteReviewButton{a.DialogX + (a.DialogW-30)*2/3 + 13, 14, "ABORT SYNC", CRed}
				}
				for i, b := range buttons {
					if s.Stage.Len() == 0 && i == 1 {
						continue
					}
					if x >= b.X && x < b.X+b.Width {
						clicked = i
						break
					}
				}
				if clicked < 0 {
					return nil
				}
				p.RemoteChoice = clicked
			} else {
				yesX, yesWidth, noX, noWidth := popupConfirmationButtonBounds(
					p, a.DialogX, a.DialogW)
				switch {
				case x >= yesX && x < yesX+yesWidth:
					p.Yes = true
				case x >= noX && x < noX+noWidth:
					p.Yes = false
				default:
					return nil
				}
			}
			return a.Enter()
		}
		return nil
	}
	if s.Mode == DialogBackend {
		w, h := 100, 32
		if a.Gui != nil {
			w, h = a.width(), a.height()
		}
		dx, dy, dw, _ := ServerPickerGeometry(w, h)
		if x >= dx+3 && x < dx+dw-3 && y >= dy+3 && y <= dy+4 {
			choice := y - dy - 3
			if !s.BackendReady[choice] {
				return nil
			}
			s.BackendChoice = choice
			s.BackendMoved = true
			return a.Enter()
		}
		return nil
	}
	if s.Mode == DialogServer {
		w, h := 100, 32
		if a.Gui != nil {
			w, h = a.width(), a.height()
		}
		dx, dy, dw, _ := ServerPickerGeometry(w, h)
		if x >= dx+3 && x < dx+dw-3 && y >= dy+3 && y <= dy+5 {
			choice := y - dy - 3
			if choice == 2 && !localvault.Available(s.Config.Local.VaultPath) {
				return nil
			}
			if choice < 2 && !s.ServerReady[choice] {
				return nil
			}
			s.ServerChoice = choice
			s.ServerMoved = true
			return a.Enter()
		}
		return nil
	}
	if s.Screen == AuthOffline {
		w, h := a.width(), a.height()
		if y >= h/2 && y <= h/2+3 && x >= w/2-6 && x < w/2+6 {
			a.RequestQuit()
		}
		return nil
	}
	if s.Screen != Workspace {
		if !s.LocalMode && y == 2 && x >= 2 && x < 20 {
			a.openBackendPicker()
			return nil
		}
		return a.AuthClickAt(x, y, a.width(), a.height())
	}
	if s.Mode == DialogCreate || s.Mode == DialogFieldType || s.Mode == DialogWebsite ||
		s.Mode == DialogLinkedChoice || s.Mode == DialogFoldersChoice ||
		s.Mode == DialogCardBrand || s.Mode == DialogIdentityTitle {
		base := max(2, (a.height()-16)/2)
		limit := 5
		if s.Mode == DialogLinkedChoice {
			limit = 1
		}
		if s.Mode == DialogFoldersChoice {
			limit = len(s.Folders) - 1
		} else if s.Mode == DialogCardBrand {
			limit = len(cardBrands) - 1
		} else if s.Mode == DialogIdentityTitle {
			limit = len(identityTitles) - 1
		} else if s.Mode == DialogFieldType {
			limit = len(FieldOptions(s.SelectedItem()))
		} else if s.Mode == DialogWebsite {
			limit = len(s.CurrentField().Values)
			h := min(max(9, limit+5), a.height()-4)
			base = max(2, (a.height()-h)/2)
		}
		if s.Mode == DialogFoldersChoice || s.Mode == DialogCardBrand ||
			s.Mode == DialogIdentityTitle {
			count := limit + 1
			h := min(max(9, count+5), a.height()-4)
			base = max(2, (a.height()-h)/2)
		}
		w := min(65, a.width()-6)
		x0 := (a.width() - w) / 2
		if x < x0+3 || x >= x0+w-3 {
			return nil
		}
		idx := y - base - 3
		if s.Mode == DialogWebsite || s.Mode == DialogFoldersChoice ||
			s.Mode == DialogCardBrand || s.Mode == DialogIdentityTitle {
			capacity := max(1, min(max(9, limit+5), a.height()-4)-4)
			selected := s.ChoiceIndex
			if s.Mode == DialogWebsite {
				selected = s.WebsiteIndex
			}
			if selected >= capacity {
				idx += selected - capacity + 1
			}
		}
		if idx >= 0 && idx <= limit {
			switch s.Mode {
			case DialogCreate:
				s.NewType = idx
			case DialogFieldType:
				s.CustomType = idx
			case DialogWebsite:
				s.WebsiteIndex = idx
			case DialogLinkedChoice:
				s.LinkedIndex = idx
			case DialogFoldersChoice, DialogCardBrand, DialogIdentityTitle:
				s.ChoiceIndex = idx
			}
			if s.Mode == DialogFoldersChoice {
				return a.Char('s')
			}
			return a.Enter()
		}
		return nil
	}
	if isCreationNameMode(s.Mode) {
		if a.creationValidationPending() {
			return nil
		}
		w := min(65, a.width()-6)
		x0 := (a.width() - w) / 2
		cy := max(2, (a.height()-16)/2)
		if y >= cy+10 && y <= cy+11 {
			submitX := x0 + 9
			submitWidth := SymmetricButtonWidth("SUBMIT", 16)
			cancelX := x0 + w - 26
			cancelWidth := SymmetricButtonWidth("CANCEL", 16)
			switch {
			case x >= submitX && x < submitX+submitWidth:
				s.FormFocus = 1
			case x >= cancelX && x < cancelX+cancelWidth:
				s.FormFocus = 2
			default:
				return nil
			}
			return a.Enter()
		}
		if y == cy+5 && x >= x0+4 && x < x0+w-4 {
			s.FormFocus = 0
			s.Caret = min(len([]rune(s.Input)), max(0, x-x0-4))
		}
		return nil
	}
	if s.Mode == DialogReprompt {
		return nil
	}
	if s.Mode == Edit {
		return nil
	}
	if x >= 1 && x < a.LeftWidth {
		for j := 0; j < 4; j++ {
			if s.LocalMode && (j == 0 || j == 3) {
				continue
			}
			start := a.SideY[j]
			if y >= start && y < start+a.SideH[j] {
				s.RepromptApprovedID = ""
				s.Focus = Pane(j + 1)
				index := y - start - 2 + a.sideScroll[j]
				// Blank rows focus the pane and highlight its applied filter
				// (or the first option), but never activate a filter.
				count := 0
				switch s.Focus {
				case PaneVault:
					count = 2
				case PaneTypes:
					count = 7
				case PaneFolders:
					count = 1 + len(s.Folders)
				case PaneChanges:
					count = len(s.ChangesList())
				}
				if y < start+2 || y >= start+a.SideH[j]-1 ||
					index < 0 || index >= count {
					a.selectAppliedSidebarRow()
					return nil
				}
				switch s.Focus {
				case PaneVault:
					s.Filters[0] = 1 - index
				case PaneTypes:
					s.Filters[1] = index
				case PaneFolders:
					s.Filters[2] = index
				case PaneChanges:
					s.ChangeIndex = index
				}
				return a.Enter()
			}
		}
		return nil
	}
	if s.SelectedID != "" && a.ContentX > 0 && x >= a.ContentX &&
		x < a.ContentX+a.ContentW && (a.DetailY == 0 || y < a.DetailY-1) {
		rowY := 3
		limitY := a.height() - 3
		if a.DetailY > 0 {
			limitY = a.DetailY - 1
		}
		if y >= limitY {
			return nil
		}
		for index := a.ContentScroll; index < len(s.Fields); index++ {
			rowHeight := min(FieldRowHeight(s.Fields[index]), limitY-rowY)
			if y >= rowY && y < rowY+rowHeight {
				s.Focus = PaneContent
				s.FieldIndex = index
				return a.Enter()
			}
			rowY += rowHeight
		}
		return nil
	}
	if s.SelectedID != "" && a.ContentX > 0 &&
		x >= a.ContentX && x < a.ContentX+a.ContentW &&
		y >= 0 && y < a.height()-3 {
		s.Focus = PaneContent
		return nil
	}
	if x >= a.ItemX && x < a.ItemX+a.ItemW {
		// Clicking the Name / Owner / State title bar focuses Items without
		// opening an entry or changing the selected item.
		if y == 1 {
			s.Focus = PaneItems
			return nil
		}
		if y == 2 {
			return nil // Header separator is not a focusable panel area.
		}
		// Find occupies the bottom row of Items; clicking it toggles focus.
		if y == a.height()-4 {
			if s.Mode == Find {
				s.Mode = Browse
				s.Focus = PaneItems
			} else {
				s.Mode = Find
				s.Input = s.Search
				s.Caret = len([]rune(s.Input))
			}
			return nil
		}
		// Only the actual, visible item rectangles are clickable. Clicking
		// separators, empty list space or footer does not select an item.
		items := s.Filtered()
		if index, ok := ItemHitIndex(x, y, a.ItemX, a.ItemW,
			a.height(), a.itemScroll, len(items)); ok {
			s.Focus = PaneItems
			s.ItemIndex = index
			return a.Enter()
		}
		// Empty space inside Items leaves Find and transfers keyboard focus.
		s.Mode = Browse
		s.Focus = PaneItems
	}
	return nil
}

// selectAppliedSidebarRow highlights the active filter after a blank-area click.
// This changes only the keyboard selection; it does not apply another filter.
func (a *App) selectAppliedSidebarRow() {
	s := a.S
	switch s.Focus {
	case PaneVault:
		s.Filters[0] = s.FilterVault
	case PaneTypes:
		s.Filters[1] = s.FilterType
	case PaneFolders:
		s.Filters[2] = max(0, min(len(s.Folders), s.FilterFolder))
	case PaneChanges:
		s.ChangeIndex = max(0, min(len(s.ChangesList())-1, s.ChangeIndex))
	}
}

// AuthClickAt uses the shared form geometry without requiring a GUI in tests.
// Both authentication screens use the same button hitboxes and quit path.
func (a *App) AuthClickAt(x, y, width, height int) error {
	s := a.S
	g := AuthGeometry(width, height, s.Screen)
	if y >= g.ButtonY-1 && y <= g.ButtonY+1 {
		if !s.LocalMode && !s.ServerConnected {
			leftX, leftW, rightX, rightW := AuthOfflineButtons(width)
			if x >= leftX && x < leftX+leftW {
				s.AuthFocus = 2
				return a.Enter()
			}
			if x >= rightX && x < rightX+rightW {
				s.AuthFocus = 3
				return a.Enter()
			}
			return nil
		}
		if x >= g.EnterX && x < g.EnterX+g.ButtonWidth {
			s.AuthFocus = 2
			return a.Enter()
		}
		if x >= g.QuitX && x < g.QuitX+g.ButtonWidth {
			s.AuthFocus = 3
			return a.Enter()
		}
	}
	if y == g.FirstY {
		s.AuthFocus = 0
		s.Caret = len([]rune(a.AuthValue()))
	}
	if s.Screen == AuthClient && y == g.SecondY {
		s.AuthFocus = 1
		s.Caret = len([]rune(a.AuthValue()))
	}
	return nil
}

func (a *App) width() int {
	if a.Gui == nil {
		return a.renderWidth
	}
	w, _ := a.Gui.Size()
	return w
}

func (a *App) height() int {
	if a.Gui == nil {
		return a.renderHeight
	}
	_, h := a.Gui.Size()
	return h
}

// ItemHitIndex accepts only cells within a rendered item rectangle, not
// the header, search box, separators, footer or empty scroll padding.
func ItemHitIndex(x, y, panelX, panelW, height, scroll, count int) (int, bool) {
	if x < panelX || x >= panelX+panelW || y < 3 {
		return 0, false
	}
	row := (y - 3) / ItemRowHeight
	visibleRows := max(0, (height-8)/ItemRowHeight)
	index := scroll + row
	if row >= visibleRows || index < 0 || index >= count {
		return 0, false
	}
	return index, true
}

// ToggleAuthVisibility reveals or masks authentication input without altering it.
func (a *App) ToggleAuthVisibility() error {
	if a.S.Screen == Workspace && a.S.Mode == Edit &&
		a.S.Focus == PaneDetail && a.S.InputSecret {
		// Toggle the same field-specific state used by Content.
		a.S.Reveal()
		a.S.AuthVisible = a.S.Revealed[a.S.RevealKey()]
	} else if a.S.Mode == DialogReprompt ||
		((a.S.Screen == AuthClient || a.S.Screen == AuthMaster) &&
			!a.modalOpen()) {
		a.S.AuthVisible = !a.S.AuthVisible
	}
	return nil
}
