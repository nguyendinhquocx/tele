package ui

import (
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/assert"
)

func TestConsoleSafe(t *testing.T) {
	for in, want := range map[string]string{
		"\u0295\u00b7\u0361\u02d1\u00b7\u0f7b\u0294":   "\u0295\u00b7\u02d1\u00b7\u0294",
		"\U0001F1FB\U0001F1F3":                         "VN",
		"1\uFE0F\u20E3":                                "1 ",
		"\U0001F468\u200D\U0001F469\u200D\U0001F467 x": "\U0001F468 x",
		"\u2764\uFE0F":                                 "\u2764\uFE0F",
		"tie\u0302\u0301ng":                            "ti\u1ebfng",
	} {
		assert.Equal(t, want, consoleSafe(in))
		assert.Equal(t, lipgloss.Width(in), lipgloss.Width(consoleSafe(in)), "width of %q", in)
	}
}
