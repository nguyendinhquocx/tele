package ui

import (
	"encoding/json"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/sorokin-vladimir/tele/internal/ui/screens"
)

// WithLastChat remembers the chat last opened in the file at path, and when
// restore is set opens it again once the main screen appears.
func (m RootModel) WithLastChat(path string, restore bool) RootModel {
	m.lastChatPath = path
	m.restoreLastChat = restore
	return m
}

// saveLastChat is best effort: losing it only costs a keypress next time.
func (m RootModel) saveLastChat(open screens.OpenChatMsg) {
	if m.lastChatPath == "" {
		return
	}
	data, err := json.Marshal(open)
	if err != nil {
		return
	}
	_ = os.WriteFile(m.lastChatPath, data, 0o600)
}

// lastChatCmd reopens the remembered chat, or does nothing without one.
func (m RootModel) lastChatCmd() tea.Cmd {
	if !m.restoreLastChat || m.lastChatPath == "" {
		return nil
	}
	data, err := os.ReadFile(m.lastChatPath)
	if err != nil {
		return nil
	}
	var open screens.OpenChatMsg
	if json.Unmarshal(data, &open) != nil || open.ChatID == 0 {
		return nil
	}
	return func() tea.Msg { return open }
}
