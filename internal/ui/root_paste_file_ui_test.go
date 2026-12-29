package ui_test

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"

	"github.com/sorokin-vladimir/tele/internal/ui"
)

func TestPastedPathIsStagedAndBackspaceRestoresText(t *testing.T) {
	m, _ := newRootOnChat(t)
	path := writeTempFile(t, "note.txt", "hi")

	nm, _ := m.Update(tea.PasteMsg{Content: path})
	m = nm.(ui.RootModel)
	assert.Equal(t, 1, m.PendingAttachmentCount())
	assert.Empty(t, m.Chat().DraftText())

	nm, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
	m = nm.(ui.RootModel)
	assert.Equal(t, 0, m.PendingAttachmentCount())
	assert.Equal(t, path, m.Chat().DraftText())
}

func TestCtrlCAndCtrlUDropStagedFilesWithoutQuitting(t *testing.T) {
	for _, code := range []rune{'c', 'u'} {
		m, _ := newRootOnChat(t)
		nm, _ := m.Update(tea.PasteMsg{Content: writeTempFile(t, "note.txt", "hi")})
		m = nm.(ui.RootModel)

		nm, cmd := m.Update(tea.KeyPressMsg{Code: code, Mod: tea.ModCtrl})
		m = nm.(ui.RootModel)
		assert.Equal(t, 0, m.PendingAttachmentCount(), "ctrl+%c", code)
		assert.Nil(t, cmd, "ctrl+%c must not quit", code)
	}
}
