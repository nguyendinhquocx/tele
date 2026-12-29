package ui

import (
	"path/filepath"
	"testing"

	"github.com/sorokin-vladimir/tele/internal/ui/screens"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLastChatRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "last-chat.json")
	m := NewRootModel(false).WithLastChat(path, true)
	assert.Nil(t, m.lastChatCmd(), "nothing remembered yet")

	open := screens.OpenChatMsg{ChatID: 7, Title: "a", IsForum: true, TopicID: 3, TopicTitle: "b"}
	m.saveLastChat(open)
	cmd := m.lastChatCmd()
	require.NotNil(t, cmd)
	assert.Equal(t, open, cmd())

	assert.Nil(t, m.WithLastChat(path, false).lastChatCmd())
}
