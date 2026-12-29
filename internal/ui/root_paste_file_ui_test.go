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
