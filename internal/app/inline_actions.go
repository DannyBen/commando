package app

import (
	"image"

	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
)

// Inline actions are temporary file-list rows. The list owns their placement,
// focus, navigation and styling; callers provide labels and decision callbacks.
// They never enter the underlying listing, selection, marks or persisted state.
type inlineActionSession struct {
	panel, row, selected int
	subjectRow           int // Optional preceding file row, kept visible with its actions.
	fileTarget           *fileTargeting
	headers              []string
	options              []string
	choose               func(int)
	canChoose            func() bool
	navigate             func(direction int, cycle bool) // Optional navigation that carries the inline interaction between panels.
	cancel               func()
	previousPosition     layout.Position
	previousReveal       bool
}

func (v *view) startInlineActions(panel, row int, title, detail string, options []string, choose func(int), cancel func()) {
	if !v.interaction.idle() {
		return
	}
	v.placeInlineActions(panel, row, title, detail, options, choose, cancel)
}

// Moving an existing choice updates its session without closing or opening it.
func (v *view) placeInlineActions(panel, row int, title, detail string, options []string, choose func(int), cancel func()) {
	if !v.interaction.idle() && v.inlineInteraction() == nil {
		return
	}
	var headers []string
	for _, value := range []string{title, detail} {
		if value != "" {
			headers = append(headers, value)
		}
	}
	if len(headers) == 0 && len(options) == 0 {
		return
	}
	p := &v.panels[panel]
	next := &inlineActionSession{panel: panel, row: max(0, min(row, len(p.items))), subjectRow: -1, headers: headers,
		options: options, choose: choose, cancel: cancel, previousPosition: p.list.Position, previousReveal: p.reveal}
	if current := v.inlineInteraction(); current != nil {
		v.restoreInlinePosition(current)
		*current = *next
	} else {
		v.startInteraction(next)
	}
	p.rows = make(map[int]*fileRow)
	p.prefix, p.reveal = "", true
}

func (a *inlineActionSession) count() int { return len(a.headers) + len(a.options) }

func (v *view) stopInlineActions(accept bool) *inlineActionSession {
	a := v.inlineInteraction()
	v.restoreInlinePosition(a)
	v.resolveInteraction(a, accept)
	return a
}

func (v *view) restoreInlinePosition(a *inlineActionSession) {
	p := &v.panels[a.panel]
	p.list.Position, p.reveal = a.previousPosition, a.previousReveal
	if a.fileTarget == nil && a.subjectRow >= 0 && a.subjectRow < len(p.items) {
		p.selected, p.reveal = a.subjectRow, true
		p.markRange = nil
	}
	p.rows = make(map[int]*fileRow)
}

func (v *view) cancelInlineActions() {
	a := v.stopInlineActions(false)
	if a.cancel != nil {
		a.cancel()
	}
}

func (v *view) chooseInlineAction() {
	if len(v.inlineInteraction().options) == 0 || v.inlineInteraction().canChoose != nil && !v.inlineInteraction().canChoose() {
		return
	}
	a := v.stopInlineActions(true)
	if a.choose != nil {
		a.choose(a.selected)
	}
}

func (v *view) inlineActionKey(gtx layout.Context, ke key.Event) {
	a := v.inlineInteraction()
	if ke.State != key.Press {
		return
	}
	if ke.Name == key.NameTab && ke.Modifiers&^key.ModShift == 0 {
		direction := 1
		if ke.Modifiers&key.ModShift != 0 {
			direction = -1
		}
		v.navigateInlineActions(direction, true)
		return
	}
	if ke.Modifiers != 0 {
		return
	}
	if a.fileTarget != nil && v.moveFileTarget(ke.Name) {
		return
	}
	previous := a.selected
	switch ke.Name {
	case key.NameUpArrow:
		a.selected = max(0, a.selected-1)
	case key.NameDownArrow:
		a.selected = max(0, min(len(a.options)-1, a.selected+1))
	case key.NameHome:
		a.selected = 0
	case key.NameEnd:
		a.selected = max(0, len(a.options)-1)
	case key.NameReturn, key.NameEnter:
		v.chooseInlineAction()
		return
	case key.NameEscape:
		v.escape(gtx)
		return
	case key.NameLeftArrow:
		v.navigateInlineActions(-1, false)
		return
	case key.NameRightArrow:
		v.navigateInlineActions(1, false)
		return
	}
	if a.selected != previous {
		v.announceInteraction(eventSelectionChanged)
	}
}

func (v *view) navigateInlineActions(direction int, cycle bool) {
	if navigate := v.inlineInteraction().navigate; navigate != nil {
		previous := v.active
		navigate(direction, cycle)
		if v.active != previous {
			v.announceInteraction(eventSelectionChanged)
		}
	} else {
		v.switchPanelTo(v.panelNeighbor(direction, cycle, -1))
	}
}

func (v *view) transientRows(panel int) (row, count int) {
	if a := v.inlineInteraction(); a != nil && a.panel == panel {
		return a.row, a.count()
	}
	if row := v.draftRow(panel); row >= 0 {
		return row, 1
	}
	return -1, 0
}

func (v *view) inlineActionRow(panel, row int) bool {
	a := v.inlineInteraction()
	return a != nil && a.panel == panel && row >= a.row && row < a.row+a.count()
}

func (v *view) clickInlineAction(gtx layout.Context, panel, row int) {
	a := v.inlineInteraction()
	v.active = panel
	if option := row - a.row - len(a.headers); option >= 0 && option < len(a.options) {
		a.selected = option
		if a.fileTarget != nil {
			v.chooseInlineAction()
		}
	}
	gtx.Execute(key.FocusCmd{Tag: &v.focus})
}

func (v *view) inlineActionContents(gtx layout.Context, row, rowHeight int) layout.Dimensions {
	a := v.inlineInteraction()
	index := row - a.row
	bg, fg := v.appearance.Colors.InlineSurface, v.appearance.Colors.InlineText
	value := ""
	if index < len(a.headers) {
		value = a.headers[index]
	} else {
		option := index - len(a.headers)
		value = "  " + a.options[option]
		state := targetState{Selected: option == a.selected}
		if target := v.panels[a.panel].rows[row]; target != nil {
			state = target.state(gtx, option == a.selected)
		}
		if option == a.selected {
			value = "> " + a.options[option]
		}
		if state.selectedAppearance() {
			if v.active == a.panel || state.pressedInside() {
				bg, fg = v.appearance.Colors.Selected, v.appearance.Colors.SelectedName
			} else {
				bg = v.appearance.Colors.InlineInactiveSelected
			}
		}
		bg = state.background(bg, v.appearance.HoverStrength)
	}
	size := image.Pt(gtx.Constraints.Max.X, rowHeight)
	paint.FillShape(gtx.Ops, bg, clip.Rect{Max: size}.Op())
	paint.FillShape(gtx.Ops, v.appearance.Colors.InlineEdge, clip.Rect{Max: image.Pt(gtx.Dp(3), rowHeight)}.Op())
	gtx.Constraints = layout.Exact(size)
	return layout.Flex{}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			width := 0
			if iconSize := v.fileIconSize(gtx); iconSize > 0 {
				width = iconSize + gtx.Dp(max(0, v.appearance.ContentPaddingHorizontal))
			}
			return layout.Dimensions{Size: image.Pt(width, 0)}
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return v.contentInset().Layout(gtx, v.textOn(bg, func(gtx layout.Context) layout.Dimensions {
				return layout.W.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.Y = 0
					return v.label(gtx, value, v.appearance.TextSize, fg, text.Start)
				})
			}))
		}),
	)
}
