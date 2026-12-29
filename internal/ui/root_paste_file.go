package ui

import (
	"archive/zip"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/sorokin-vladimir/tele/internal/ui/components"
)

// maxZipBytes is Telegram's upload limit for a regular account.
const maxZipBytes = 2 << 30

// quitArmWindow is how long a second ctrl+c still counts as "quit".
const quitArmWindow = 2 * time.Second

type folderZippedMsg struct {
	chatID int64
	path   string
	pasted string
	err    error
}

// parsePastedPaths returns the paths when the whole pasted text names existing
// files or folders, and nil for anything else. Only absolute (or ~) paths count,
// so a word that happens to match a file name stays text.
func parsePastedPaths(text string) []string {
	// The Windows console puts a NUL in a paste for every Shift press it
	// synthesises, so "C:" arrives as "\x00C\x00:".
	text = strings.TrimSpace(strings.ReplaceAll(text, "\x00", ""))
	if text == "" || len(text) > 8192 {
		return nil
	}
	if p, ok := existingPath(strings.Trim(text, `"'`)); ok {
		return []string{p} // one path, spaces and all
	}
	var out []string
	var token strings.Builder
	var quote rune
	flush := func() bool {
		if token.Len() == 0 {
			return true
		}
		p, ok := existingPath(token.String())
		token.Reset()
		out = append(out, p)
		return ok
	}
	for _, r := range text {
		switch {
		case quote != 0 && r == quote:
			quote = 0
		case quote == 0 && (r == '"' || r == '\'') && token.Len() == 0:
			quote = r
		case quote == 0 && (r == ' ' || r == '\n' || r == '\r' || r == '\t'):
			if !flush() {
				return nil
			}
		default:
			token.WriteRune(r)
		}
	}
	if quote != 0 || !flush() {
		return nil
	}
	return out
}

func existingPath(p string) (string, bool) {
	if p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", false
		}
		p = filepath.Join(home, p[1:])
	}
	if !filepath.IsAbs(p) {
		return "", false
	}
	if _, err := os.Stat(p); err != nil {
		return "", false
	}
	return p, true
}

// stagePastedPaths turns a pasted path list into attachments. handled is false
// when the paste is ordinary text and belongs to the composer.
func (m RootModel) stagePastedPaths(pasted string) (RootModel, tea.Cmd, bool) {
	if m.focus != FocusChat || m.chat == nil || m.currentChatID == 0 ||
		m.filePicker != nil || m.chat.EditMsgID() != 0 {
		return m, nil, false
	}
	pasted = strings.ReplaceAll(pasted, "\x00", "")
	paths := parsePastedPaths(pasted)
	if len(paths) == 0 {
		return m, nil, false
	}
	var cmds []tea.Cmd
	remembered := false
	for _, p := range paths {
		info, err := os.Stat(p)
		if err != nil {
			continue
		}
		if !remembered {
			m.pastedPaths = strings.TrimSpace(strings.TrimSpace(m.pastedPaths) + "\n" + strings.TrimSpace(pasted))
			remembered = true
		}
		var cmd tea.Cmd
		if info.IsDir() {
			m.zipping++
			cmd = tea.Batch(
				func() tea.Msg {
					return StatusErrMsg{Text: "zipping " + filepath.Base(p) + "…", Sev: components.SeverityInfo}
				},
				zipFolderCmd(m.currentChatID, p, pasted),
			)
		} else {
			m, cmd = m.stageAttachmentFromPath(p)
		}
		cmds = append(cmds, cmd)
	}
	return m, tea.Batch(cmds...), true
}

func (m RootModel) handleFolderZipped(msg folderZippedMsg) (RootModel, tea.Cmd) {
	if m.zipping > 0 {
		m.zipping--
	}
	warn := func(text string) (RootModel, tea.Cmd) {
		return m, func() tea.Msg { return StatusErrMsg{Text: text, Sev: components.SeverityWarning} }
	}
	if msg.err != nil {
		return warn("zip failed: " + msg.err.Error())
	}
	// Never attach into a chat other than the one the folder was pasted into.
	if msg.chatID != m.currentChatID || m.chat == nil {
		return warn("chat changed, folder not attached")
	}
	return m.stageAttachmentFromPath(msg.path)
}

func zipFolderCmd(chatID int64, dir, pasted string) tea.Cmd {
	return func() tea.Msg {
		path, err := zipFolder(dir, filepath.Join(os.TempDir(), "tele-zip"))
		return folderZippedMsg{chatID: chatID, path: path, pasted: pasted, err: err}
	}
}

// zipFolder writes dir into a fresh subfolder of root and returns the archive
// path. Older archives are removed after a day, long past any queued upload.
func zipFolder(dir, root string) (string, error) {
	var total int64
	var files []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if total += info.Size(); total > maxZipBytes || len(files) >= 20000 {
			return errors.New("folder too large (max 2 GB, 20000 files)")
		}
		files = append(files, p)
		return nil
	})
	if err != nil {
		return "", err
	}
	if len(files) == 0 {
		return "", errors.New("folder is empty")
	}
	if old, err := os.ReadDir(root); err == nil {
		for _, e := range old {
			if info, err := e.Info(); err == nil && time.Since(info.ModTime()) > 24*time.Hour {
				_ = os.RemoveAll(filepath.Join(root, e.Name()))
			}
		}
	}
	if err := os.MkdirAll(root, 0o700); err != nil {
		return "", err
	}
	tmp, err := os.MkdirTemp(root, "z")
	if err != nil {
		return "", err
	}
	name := filepath.Base(filepath.Clean(dir))
	if strings.ContainsAny(name, `\/:`) || name == "." {
		name = "folder"
	}
	out := filepath.Join(tmp, name+".zip")
	f, err := os.Create(out)
	if err != nil {
		return "", err
	}
	zw := zip.NewWriter(f)
	add := func(p string) error {
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		w, err := zw.Create(name + "/" + filepath.ToSlash(rel))
		if err != nil {
			return err
		}
		src, err := os.Open(p)
		if err != nil {
			return err
		}
		defer src.Close()
		_, err = io.Copy(w, src)
		return err
	}
	for _, p := range files {
		if err = add(p); err != nil {
			break
		}
	}
	err = errors.Join(err, zw.Close(), f.Close())
	if err != nil {
		_ = os.RemoveAll(tmp)
		return "", err
	}
	return out, nil
}
