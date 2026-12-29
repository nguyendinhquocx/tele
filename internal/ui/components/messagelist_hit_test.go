package components

import (
	"testing"
	"time"

	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSelectAtRow(t *testing.T) {
	ml := NewMessageList(20, 40)
	ml.SetMessages([]domain.Message{
		{ID: 1, ChatID: 1, Text: "first", Date: time.Now()},
		{ID: 2, ChatID: 1, Text: "second", Date: time.Now()},
	})
	ml.View()

	found := map[int]bool{}
	for row := 0; row < 20; row++ {
		if id, ok := ml.SelectAtRow(row); ok {
			found[id] = true
			assert.Equal(t, id, ml.SelectedMessageID())
		}
	}
	require.Equal(t, map[int]bool{1: true, 2: true}, found)
	_, ok := ml.SelectAtRow(0)
	assert.False(t, ok, "padding above a short history selects nothing")
}
