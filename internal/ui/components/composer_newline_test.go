package components

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBackslashNewline(t *testing.T) {
	c := NewComposer(40)
	c.Focus()
	c.SetValue(`hello\`)
	assert.True(t, c.BackslashNewline())
	assert.Equal(t, "hello\n", c.Value())
	assert.False(t, c.BackslashNewline())

	c.ClearText()
	assert.Empty(t, c.Value())
}
