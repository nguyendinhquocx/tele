package components

// rowSpan is the viewport rows one item was drawn on by the last View.
type rowSpan struct{ top, bottom, item int }

// SelectAtRow puts the cursor on the message drawn at a viewport row and returns
// its id. ok is false on a separator, padding or a queued send.
func (ml *MessageList) SelectAtRow(row int) (int, bool) {
	for _, s := range ml.rowSpans {
		if row < s.top || row >= s.bottom || s.item >= len(ml.items) || !ml.selectable(s.item) {
			continue
		}
		ml.placeCursor(s.item)
		return ml.cursorMsgID, ml.cursorMsgID != 0
	}
	return 0, false
}
