// Package tui provides the interactive display bandwidth calculator and its
// HDMI and DisplayPort compatibility tables.
package tui

import (
	"fmt"
	"log/slog"
	"sort"
	"strconv"
	"strings"

	"github.com/aloababa/gvbc/internal/video"

	"github.com/76creates/stickers/flexbox"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
)

// The fixed panel layout needs room for the form, table columns, and borders.
const (
	minScreenWidth  = 170
	minScreenHeight = 40
)

// pickerState keeps rendering and keyboard routing on the same menu.
// pickerNone represents the main form; at most one picker can be open.
type pickerState int

const (
	pickerNone pickerState = iota
	pickerColorDepth
	pickerTiming
	pickerDisplayPort
	pickerHDMI
	pickerPresets
)

// Model implements tea.Model for the calculator. Initialize it with NewModel.
type Model struct {
	// Retain the last valid display while fields are edited. displayErr prevents
	// stale results from being shown when the current input is invalid.
	d          video.Display
	displayErr error

	screenWidth  int
	screenHeight int

	flexbox         *flexbox.HorizontalFlexBox
	displayCell     *flexbox.Cell
	displayPortCell *flexbox.Cell
	hdmiCell        *flexbox.Cell

	displayPortTable *table.Table
	hdmiTable        *table.Table

	inputs []textinput.Model

	colorDepthItems []list.Item
	colorDepthList  list.Model

	timingItems []list.Item
	timingList  list.Model

	displayPortItems []list.Item
	displayPortList  list.Model

	hdmiItems []list.Item
	hdmiList  list.Model

	presetItems []list.Item
	presetList  list.Model

	activePicker pickerState
	// Form focus is retained while a picker is open: 0–2 are width, height, and
	// refresh rate; 3–6 are color depth, timing, DisplayPort, and HDMI.
	focusIndex int
}

// NewModel initializes the editable defaults, selectors, and compatibility tables.
func NewModel() *Model {
	fb := flexbox.NewHorizontal(0, 0)
	displayCell := flexbox.NewCell(1, 2).SetStyle(flexCell)
	displayPortCell := flexbox.NewCell(1, 1).SetStyle(flexCell)
	hdmiCell := flexbox.NewCell(1, 1).SetStyle(flexCell)
	fb.AddColumns([]*flexbox.Column{
		fb.NewColumn().AddCells(
			displayCell,
		),
		fb.NewColumn().AddCells(
			displayPortCell,
			hdmiCell,
		),
	})

	colorDepths := video.ColorDepths()
	timings := video.Timings()
	displayPorts := video.DisplayPortVersions()
	hdmis := video.HDMIVersions()
	presets := video.Presets()

	m := &Model{
		flexbox:          fb,
		displayCell:      displayCell,
		displayPortCell:  displayPortCell,
		hdmiCell:         hdmiCell,
		inputs:           make([]textinput.Model, 3),
		colorDepthItems:  make([]list.Item, len(colorDepths)),
		timingItems:      make([]list.Item, len(timings)),
		displayPortItems: make([]list.Item, len(displayPorts)+1),
		hdmiItems:        make([]list.Item, len(hdmis)+1),
		presetItems:      make([]list.Item, len(presets)),
	}

	for i, c := range colorDepths {
		switch c {
		case video.ColorDepth8bit():
			m.colorDepthItems[i] = colorDepthListItem{
				colorDepth: c,
				title:      "8 bit",
				desc:       c.String(),
			}
		case video.ColorDepth10bit():
			m.colorDepthItems[i] = colorDepthListItem{
				colorDepth: c,
				title:      "10 bit",
				desc:       c.String(),
			}
		case video.ColorDepth12bit():
			m.colorDepthItems[i] = colorDepthListItem{
				colorDepth: c,
				title:      "12 bit",
				desc:       c.String(),
			}
		case video.ColorDepth16bit():
			m.colorDepthItems[i] = colorDepthListItem{
				colorDepth: c,
				title:      "16 bit",
				desc:       c.String(),
			}
		}
	}
	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = focus
	delegate.Styles.SelectedDesc = focus
	m.colorDepthList = list.New(m.colorDepthItems, delegate, 0, 0)
	m.colorDepthList.Styles.FilterCursor = focus
	// Hiding the filter field does not disable search. All pickers disable
	// filtering so '/' cannot create an invisible filter or an empty selection.
	m.colorDepthList.SetShowPagination(false)
	m.colorDepthList.SetShowFilter(false)
	m.colorDepthList.SetFilteringEnabled(false)
	m.colorDepthList.SetShowHelp(false)
	m.colorDepthList.SetShowStatusBar(false)
	m.colorDepthList.SetShowTitle(false)
	m.colorDepthList.Select(1)

	for i, t := range timings {
		m.timingItems[i] = timingListItem{
			timing: t,
		}
	}
	delegate = list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = focus
	delegate.Styles.SelectedDesc = focus
	m.timingList = list.New(m.timingItems, delegate, 0, 0)
	m.timingList.Styles.FilterCursor = focus
	m.timingList.SetShowPagination(false)
	m.timingList.SetShowFilter(false)
	m.timingList.SetFilteringEnabled(false)
	m.timingList.SetShowHelp(false)
	m.timingList.SetShowStatusBar(false)
	m.timingList.SetShowTitle(false)
	m.timingList.Select(1)

	// Index zero is the "All" summary, not an actual interface version.
	m.displayPortItems[0] = displayPortListItem{
		dp: video.DisplayPort{
			Version: "All",
		},
	}
	i := 1
	for _, dp := range displayPorts {
		m.displayPortItems[i] = displayPortListItem{
			dp: dp,
		}
		i++
	}
	delegate = list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = focus
	delegate.Styles.SelectedDesc = focus
	m.displayPortList = list.New(m.displayPortItems, delegate, 0, 0)
	m.displayPortList.Styles.FilterCursor = focus
	m.displayPortList.SetShowPagination(false)
	m.displayPortList.SetShowFilter(false)
	m.displayPortList.SetFilteringEnabled(false)
	m.displayPortList.SetShowHelp(false)
	m.displayPortList.SetShowStatusBar(false)
	m.displayPortList.SetShowTitle(false)
	m.displayPortList.Select(0)

	m.hdmiItems[0] = hdmiListItem{
		hdmi: video.HDMI{
			Version: "All",
		},
	}
	i = 1
	for _, hdmi := range hdmis {
		m.hdmiItems[i] = hdmiListItem{
			hdmi: hdmi,
		}
		i++
	}
	delegate = list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = focus
	delegate.Styles.SelectedDesc = focus
	m.hdmiList = list.New(m.hdmiItems, delegate, 0, 0)
	m.hdmiList.Styles.FilterCursor = focus
	m.hdmiList.SetShowPagination(false)
	m.hdmiList.SetShowFilter(false)
	m.hdmiList.SetFilteringEnabled(false)
	m.hdmiList.SetShowHelp(false)
	m.hdmiList.SetShowStatusBar(false)
	m.hdmiList.SetShowTitle(false)
	m.hdmiList.Select(0)

	// Keep partially edited text visible; getDisplay validates the values before
	// calculations. Character limits also bound the supported input sizes.
	var t textinput.Model
	for i := range m.inputs {
		t = textinput.New()
		t.Prompt = ""
		t.Cursor.Style = focus
		switch i {
		case 0:
			t.Focus()
			t.CharLimit = 4
			t.Width = 4
			t.PromptStyle = focus
			t.TextStyle = focus
			t.SetValue("3840")
		case 1:
			t.Blur()
			t.CharLimit = 4
			t.Width = 4
			t.SetValue("2160")
		case 2:
			t.Blur()
			t.CharLimit = 3
			t.Width = 3
			t.SetValue("144")
		}
		m.inputs[i] = t
	}

	for i, p := range presets {
		m.presetItems[i] = presetListItem{
			preset: p,
		}
	}
	delegate = list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = focus
	delegate.Styles.SelectedDesc = focus
	m.presetList = list.New(m.presetItems, delegate, 0, 0)
	m.presetList.Styles.FilterCursor = focus
	m.presetList.SetShowPagination(false)
	m.presetList.SetShowFilter(false)
	m.presetList.SetFilteringEnabled(false)
	m.presetList.SetShowHelp(false)
	m.presetList.SetShowStatusBar(false)
	m.presetList.SetShowTitle(false)
	m.presetList.Select(0)

	m.updateDisplay()

	slog.Debug("updated display", slog.Any("display", m.d))

	m.displayPortTable = table.New().
		Headers([]string{"VERSION", "MODE", "MAX", "EFFECTIVE", "USAGE", "HDR", "STATUS"}...).
		Rows(m.displayPortTableData()...).
		BorderStyle(focus)

	m.hdmiTable = table.New().
		Headers([]string{"VERSION", "MODE", "MAX", "EFFECTIVE", "USAGE", "HDR", "STATUS"}...).
		Rows(m.hdmiTableData()...).
		BorderStyle(focus)

	return m
}

// Init starts the text cursor's blink cycle.
func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

// Update routes events to the visible controls and refreshes calculated results.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var resumeCursor tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		slog.Debug("received tea.WindowSizeMsg message")
		m.updateScreen(msg.Width, msg.Height)
		return m, nil
	case tea.KeyMsg:
		// Exit remains available when the resize prompt replaces the form.
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		if m.screenTooSmall() {
			return m, nil
		}
		switch s := msg.String(); s {
		case "tab", "up", "down":
			if m.activePicker == pickerNone {
				if s == "up" {
					m.focusIndex--
				} else {
					m.focusIndex++
				}
				index := len(m.inputs) + 3
				if m.focusIndex > index {
					m.focusIndex = 0
				} else if m.focusIndex < 0 {
					m.focusIndex = index
				}
				cmds := make([]tea.Cmd, len(m.inputs))
				for i := 0; i <= len(m.inputs)-1; i++ {
					if i == m.focusIndex {
						cmds[i] = m.inputs[i].Focus()
						m.inputs[i].PromptStyle = focus
						m.inputs[i].TextStyle = focus
						continue
					}
					m.inputs[i].Blur()
					m.inputs[i].PromptStyle = normal
					m.inputs[i].TextStyle = normal
				}
				return m, tea.Batch(cmds...)
			}
		case "enter":
			switch m.activePicker {
			case pickerPresets:
				// Continue to the shared validation and table refresh after applying.
				m.applyPreset(m.presetItems[m.presetList.GlobalIndex()].(presetListItem).preset)
				resumeCursor = m.closePicker()
			case pickerNone:
				switch m.focusIndex {
				case 3:
					m.activePicker = pickerColorDepth
				case 4:
					m.activePicker = pickerTiming
				case 5:
					m.activePicker = pickerDisplayPort
				case 6:
					m.activePicker = pickerHDMI
				}
				return m, nil
			default:
				// Ordinary picker selections apply live; closing does not undo them.
				return m, m.closePicker()
			}
		case "p":
			switch m.activePicker {
			case pickerNone:
				m.activePicker = pickerPresets
			case pickerPresets:
				return m, m.closePicker()
			default:
				return m, nil
			}
			m.presetList.Select(0)
			return m, nil
		case "esc":
			return m, m.closePicker()
		}
	}

	var cmd tea.Cmd
	cmds := make([]tea.Cmd, 0, len(m.inputs)+5)
	cmds = append(cmds, resumeCursor)
	// Use picker state, not the underlying form focus, to choose the recipient.
	switch m.activePicker {
	case pickerNone:
		if m.focusIndex < len(m.inputs) {
			for i := range m.inputs {
				m.inputs[i], cmd = m.inputs[i].Update(msg)
				cmds = append(cmds, cmd)
			}
		}
	case pickerColorDepth:
		m.colorDepthList, cmd = m.colorDepthList.Update(msg)
		cmds = append(cmds, cmd)
	case pickerTiming:
		m.timingList, cmd = m.timingList.Update(msg)
		cmds = append(cmds, cmd)
	case pickerDisplayPort:
		m.displayPortList, cmd = m.displayPortList.Update(msg)
		cmds = append(cmds, cmd)
	case pickerHDMI:
		m.hdmiList, cmd = m.hdmiList.Update(msg)
		cmds = append(cmds, cmd)
	case pickerPresets:
		m.presetList, cmd = m.presetList.Update(msg)
		cmds = append(cmds, cmd)
	}

	m.updateDisplay()

	// Invalid input must not leave the previous display's compatibility visible.
	m.displayPortTable = m.displayPortTable.ClearRows()
	m.hdmiTable = m.hdmiTable.ClearRows()
	if m.displayErr == nil {
		m.displayPortTable = m.displayPortTable.Rows(m.displayPortTableData()...)
		m.hdmiTable = m.hdmiTable.Rows(m.hdmiTableData()...)
	}

	return m, tea.Batch(cmds...)
}

// closePicker restores the form and restarts the focused input's cursor. A blink
// message may have been consumed while the picker was receiving input events.
func (m *Model) closePicker() tea.Cmd {
	if m.activePicker == pickerNone {
		return nil
	}
	if m.activePicker == pickerPresets {
		m.presetList.Select(0)
	}
	m.activePicker = pickerNone
	if m.focusIndex < len(m.inputs) {
		return m.inputs[m.focusIndex].Focus()
	}
	return nil
}

// updateScreen sizes every picker from the newly calculated cell dimensions.
func (m *Model) updateScreen(w, h int) {
	m.screenWidth = w
	m.screenHeight = h
	m.flexbox.SetWidth(w)
	m.flexbox.SetHeight(h)
	// Flexbox normally defers recalculation until Render. Force it here so list
	// pagination uses the new dimensions during this same resize event.
	m.flexbox.ForceRecalculate()
	listWidth := max(1, m.displayCell.GetWidth())
	listHeight := max(1, m.displayCell.GetHeight()-10)
	m.colorDepthList.SetSize(listWidth, listHeight)
	m.timingList.SetSize(listWidth, listHeight)
	m.displayPortList.SetSize(listWidth, listHeight)
	m.hdmiList.SetSize(listWidth, listHeight)
	m.presetList.SetSize(listWidth, listHeight)
	slog.Debug("screen updated", slog.Int("width", w), slog.Int("height", h))
}

func (m Model) screenTooSmall() bool {
	return m.screenWidth < minScreenWidth || m.screenHeight < minScreenHeight
}

// View renders the active form or picker alongside results, or a resize prompt
// when the terminal cannot accommodate the fixed layout.
func (m Model) View() string {
	if m.screenWidth <= 0 || m.screenHeight <= 0 {
		// Bubble Tea may request a view before the first window-size message.
		return ""
	}
	if m.screenTooSmall() {
		message := fmt.Sprintf(
			"Terminal too small\n\nRequired: %d columns x %d rows\nCurrent: %d columns x %d rows\n\nResize the terminal to continue.\nPress Ctrl+C to exit.",
			minScreenWidth, minScreenHeight, m.screenWidth, m.screenHeight,
		)
		return lipgloss.NewStyle().
			Width(m.screenWidth).Height(m.screenHeight).
			MaxWidth(m.screenWidth).MaxHeight(m.screenHeight).
			Align(lipgloss.Center, lipgloss.Center).
			Render(message)
	}
	var displayPortContent, hdmiContent string
	if m.displayErr == nil {
		displayPortContent = m.displayPortTable.Render()
		hdmiContent = m.hdmiTable.Render()
	} else {
		displayPortContent = "Enter valid display settings\nto see compatibility."
		hdmiContent = displayPortContent
	}
	m.displayCell.SetContent(renderCellContent("Display", m.displayCell, m.renderDisplayContent()))
	m.displayPortCell.SetContent(renderCellContent("Display Port", m.displayPortCell, displayPortContent))
	m.hdmiCell.SetContent(renderCellContent("HDMI", m.hdmiCell, hdmiContent))
	return m.flexbox.Render()
}

func (m Model) renderDisplayContent() string {
	var keyBinds []keyBind
	var displayContent strings.Builder
	switch m.activePicker {
	case pickerColorDepth:
		displayContent.WriteString(m.colorDepthList.View())
		keyBinds = listKeyBind
	case pickerTiming:
		displayContent.WriteString(m.timingList.View())
		keyBinds = listKeyBind
	case pickerDisplayPort:
		displayContent.WriteString(m.displayPortList.View())
		keyBinds = listKeyBind
	case pickerHDMI:
		displayContent.WriteString(m.hdmiList.View())
		keyBinds = listKeyBind
	case pickerPresets:
		displayContent.WriteString(m.presetList.View())
		keyBinds = presetKeyBind
	default:
		displayContent.WriteString(line.Render("Resolution @ Refresh Rate"))
		displayContent.WriteString("\n")
		displayContent.WriteString(m.inputs[0].View())
		displayContent.WriteString("x ")
		displayContent.WriteString(m.inputs[1].View())
		displayContent.WriteString("@ ")
		displayContent.WriteString(m.inputs[2].View())
		displayContent.WriteString("Hz")
		if m.displayErr != nil {
			displayContent.WriteString("\n")
			displayContent.WriteString(validationError.Render(m.displayErr.Error()))
		}
		displayContent.WriteString("\n\n\n")
		displayContent.WriteString(line.Render("Color Depth"))
		displayContent.WriteString("\n")
		if m.focusIndex == 3 {
			displayContent.WriteString(focus.Render(m.colorDepthItems[m.colorDepthList.GlobalIndex()].(colorDepthListItem).desc))
		} else {
			displayContent.WriteString(normal.Render(m.colorDepthItems[m.colorDepthList.GlobalIndex()].(colorDepthListItem).desc))
		}
		displayContent.WriteString("\n\n\n")
		displayContent.WriteString(line.Render("Timing"))
		displayContent.WriteString("\n")
		if m.focusIndex == 4 {
			displayContent.WriteString(focus.Render(m.timingItems[m.timingList.GlobalIndex()].(timingListItem).timing.String()))
		} else {
			displayContent.WriteString(normal.Render(m.timingItems[m.timingList.GlobalIndex()].(timingListItem).timing.String()))
		}
		displayContent.WriteString("\n\n\n")
		displayContent.WriteString(line.Render("DisplayPort"))
		displayContent.WriteString("\n")
		if m.focusIndex == 5 {
			displayContent.WriteString(focus.Render(m.displayPortItems[m.displayPortList.GlobalIndex()].(displayPortListItem).dp.Version))
		} else {
			displayContent.WriteString(normal.Render(m.displayPortItems[m.displayPortList.GlobalIndex()].(displayPortListItem).dp.Version))
		}
		displayContent.WriteString("\n\n\n")
		displayContent.WriteString(line.Render("HDMI"))
		displayContent.WriteString("\n")
		if m.focusIndex == 6 {
			displayContent.WriteString(focus.Render(m.hdmiItems[m.hdmiList.GlobalIndex()].(hdmiListItem).hdmi.Version))
		} else {
			displayContent.WriteString(normal.Render(m.hdmiItems[m.hdmiList.GlobalIndex()].(hdmiListItem).hdmi.Version))
		}
		displayContent.WriteString("\n")
		displayContent.WriteString(line.Render(strings.Repeat(" ", 32)))
		displayContent.WriteString("\n\n")
		if m.displayErr == nil {
			displayContent.WriteString(normal.Render("Bandwidth: "))
			displayContent.WriteString(highlight.Render(m.d.Bandwidth().String()))
			displayContent.WriteString("\n\n")
			displayContent.WriteString(normal.Render("DSC: "))
			displayContent.WriteString(highlight.Render(m.d.DSC().String()))
		} else {
			displayContent.WriteString(normal.Render("Bandwidth: unavailable\n\nDSC: unavailable"))
		}
		keyBinds = displayKeyBinds
	}
	if len(keyBinds) > 0 {
		displayContent.WriteString("\n\n")
		items := make([]string, 0, len(keyBinds)*4)
		for i, keyBind := range keyBinds {
			items = append(items, highlight.Bold(true).Render(keyBind.Key), " ", keyBind.Value)
			if i < len(keyBinds)-1 {
				items = append(items, subtle.Render(" | "))
			}
		}
		displayContent.WriteString(footer.Render(lipgloss.JoinHorizontal(lipgloss.Bottom, items...)))
	}
	return displayContent.String()
}

func renderCellContent(title string, cell *flexbox.Cell, content string) string {
	var b strings.Builder
	b.WriteString(flexCellHeader.Render(title))
	b.WriteString(flexCellFunc(cell).Render(content))
	return b.String()
}

// getLowestCompatibleMode chooses the "All" summary row for one version.
// It prefers the lowest mode that fits uncompressed. If none fits, the current
// policy selects the highest mode, whether DSC suffices or the row must fail.
// The row renderer checks the version's DSC support and other capabilities.
// Sorting is in place, so the shared mode slices also become descending.
func (m Model) getLowestCompatibleMode(modes []video.TransmissionMode) video.TransmissionMode {
	if len(modes) == 0 {
		return nil
	}
	sort.Sort(byEffectiveBandwidth(modes))
	lastMode := modes[0]
	for _, mode := range modes {
		if mode.EffectiveBandwidth().Bits >= m.d.Bandwidth().Bits {
			lastMode = mode
			continue
		} else if lastMode.EffectiveBandwidth().Bits >= m.d.Bandwidth().Bits {
			return lastMode
		} else if mode.MaxCompressedBandwidth(m.d.ColorDepth).Bits >= m.d.Bandwidth().Bits {
			return mode
		}
	}
	return lastMode
}

// displayPortTableData expands a selected version's modes or summarizes each
// version when the "All" sentinel is selected.
func (m Model) displayPortTableData() [][]string {
	var rows [][]string
	if index := m.displayPortList.GlobalIndex(); index > 0 {
		dp := m.displayPortItems[index].(displayPortListItem).dp
		for _, mode := range dp.Modes {
			rows = append(rows, m.displayPortRow(dp, mode))
		}
	} else {
		for _, item := range m.displayPortItems[1:] {
			dp := item.(displayPortListItem).dp
			mode := m.getLowestCompatibleMode(dp.Modes)
			rows = append(rows, m.displayPortRow(dp, mode))
		}
	}
	return rows
}

func (m Model) displayPortRow(dp video.DisplayPort, mode video.TransmissionMode) []string {
	var hdr string
	if dp.CanHDR(m.d.ColorDepth) {
		hdr = "Yes"
	} else {
		hdr = "No"
	}
	var status string
	if mode.EffectiveBandwidth().Bits >= m.d.Bandwidth().Bits {
		status = "✅"
	} else {
		if dp.DSC {
			if mode.MaxCompressedBandwidth(m.d.ColorDepth).Bits >= m.d.Bandwidth().Bits {
				status = "❗ (DSC)"
			} else {
				status = "❌ (Bandwidth)"
				hdr = "No"
			}
		} else {
			status = "❌ (No DSC)"
			hdr = "No"
		}
	}
	return []string{dp.Version, mode.GetName(),
		mode.GetBandwidth().String(), mode.EffectiveBandwidth().String(),
		fmt.Sprintf("%.1f%%", mode.Usage(m.d.Bandwidth())), hdr, status}
}

// hdmiTableData uses the same summary/expanded distinction as DisplayPort.
func (m Model) hdmiTableData() [][]string {
	var rows [][]string
	if index := m.hdmiList.GlobalIndex(); index > 0 {
		hdmi := m.hdmiItems[index].(hdmiListItem).hdmi
		for _, mode := range hdmi.Modes {
			rows = append(rows, m.hdmiRow(hdmi, mode))
		}
	} else {
		for _, item := range m.hdmiItems[1:] {
			hdmi := item.(hdmiListItem).hdmi
			mode := m.getLowestCompatibleMode(hdmi.Modes)
			rows = append(rows, m.hdmiRow(hdmi, mode))
		}
	}
	return rows
}

func (m Model) hdmiRow(hdmi video.HDMI, mode video.TransmissionMode) []string {
	var hdr string
	if hdmi.CanHDR(m.d.ColorDepth) {
		hdr = "Yes"
	} else {
		hdr = "No"
	}
	var status string
	if !hdmi.CanColorDepth(m.d.ColorDepth) {
		// Spare bandwidth cannot make an unsupported color depth compatible.
		status = "❌ (Color depth)"
		hdr = "No"
	} else if mode.EffectiveBandwidth().Bits >= m.d.Bandwidth().Bits {
		status = "✅"
	} else {
		if hdmi.DSC {
			if mode.MaxCompressedBandwidth(m.d.ColorDepth).Bits >= m.d.Bandwidth().Bits {
				status = "❗ (DSC)"
			} else {
				status = "❌ (Bandwidth)"
				hdr = "No"
			}
		} else {
			status = "❌ (No DSC)"
			hdr = "No"
		}
	}
	return []string{hdmi.Version, mode.GetName(),
		mode.GetBandwidth().String(), mode.EffectiveBandwidth().String(),
		fmt.Sprintf("%.1f%%", mode.Usage(m.d.Bandwidth())), hdr, status}
}

// updateDisplay records validation errors without replacing the last valid model.
// Rendering must consult displayErr before using that model's calculated values.
func (m *Model) updateDisplay() {
	d, err := m.getDisplay()
	m.displayErr = err
	if err == nil {
		m.d = d
	}
}

// getDisplay combines validated numeric input with the current live selections.
func (m Model) getDisplay() (video.Display, error) {
	width, err := parsePositiveInt("Width", m.inputs[0].Value())
	if err != nil {
		return video.Display{}, err
	}
	height, err := parsePositiveInt("Height", m.inputs[1].Value())
	if err != nil {
		return video.Display{}, err
	}
	refreshRate, err := parsePositiveInt("Refresh rate", m.inputs[2].Value())
	if err != nil {
		return video.Display{}, err
	}
	return video.Display{
		Width:       width,
		Height:      height,
		RefreshRate: refreshRate,
		ColorDepth:  m.colorDepthItems[m.colorDepthList.GlobalIndex()].(colorDepthListItem).colorDepth,
		Timing:      m.timingItems[m.timingList.GlobalIndex()].(timingListItem).timing,
	}, nil
}

func parsePositiveInt(field, value string) (int, error) {
	n, err := strconv.Atoi(value)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("%s must be a positive integer", field)
	}
	return n, nil
}

// applyPreset synchronizes both text fields and selectors. The Update caller
// subsequently revalidates the form and rebuilds the result tables.
func (m *Model) applyPreset(p video.Preset) {
	m.d = p.Display
	m.inputs[0].SetValue(strconv.Itoa(m.d.Width))
	m.inputs[1].SetValue(strconv.Itoa(m.d.Height))
	m.inputs[2].SetValue(strconv.Itoa(m.d.RefreshRate))
	m.colorDepthList.Select(m.getColorDepthIndex(m.d.ColorDepth))
	m.timingList.Select(m.getTimingIndex(m.d.Timing))
}

func (m Model) getColorDepthIndex(colorDepth video.ColorDepth) int {
	for i, item := range m.colorDepthItems {
		if item.(colorDepthListItem).colorDepth == colorDepth {
			return i
		}
	}
	return 0
}

func (m Model) getTimingIndex(timing video.Timing) int {
	for i, item := range m.timingItems {
		if item.(timingListItem).timing.String() == timing.String() {
			return i
		}
	}
	return 0
}

type keyBind struct {
	Key   string
	Value string
}

var (
	displayKeyBinds = []keyBind{
		{
			Key:   "↑ / ↓",
			Value: "navigate",
		},
		{
			Key:   "p",
			Value: "presets",
		},
		{
			Key:   "ctrl+c",
			Value: "exit",
		},
	}
	listKeyBind = []keyBind{
		{
			Key:   "↑ / ↓",
			Value: "navigate",
		},
		{
			Key:   "esc / enter",
			Value: "close",
		},
		{
			Key:   "ctrl+c",
			Value: "exit",
		},
	}
	presetKeyBind = []keyBind{
		{
			Key:   "↑ / ↓",
			Value: "navigate",
		},
		{
			Key:   "enter",
			Value: "apply",
		},
		{
			Key:   "esc / p",
			Value: "close",
		},
		{
			Key:   "ctrl+c",
			Value: "exit",
		},
	}
)

type colorDepthListItem struct {
	colorDepth video.ColorDepth
	title      string
	desc       string
}

func (i colorDepthListItem) Title() string       { return i.title }
func (i colorDepthListItem) Description() string { return i.desc }
func (i colorDepthListItem) FilterValue() string { return i.title }

type timingListItem struct {
	timing video.Timing
}

func (i timingListItem) Title() string       { return i.timing.String() }
func (i timingListItem) Description() string { return i.timing.String() }
func (i timingListItem) FilterValue() string { return i.timing.String() }

type displayPortListItem struct {
	dp video.DisplayPort
}

func (i displayPortListItem) Title() string       { return "DisplayPort" }
func (i displayPortListItem) Description() string { return i.dp.Version }
func (i displayPortListItem) FilterValue() string { return i.dp.Version }

type hdmiListItem struct {
	hdmi video.HDMI
}

func (i hdmiListItem) Title() string       { return "HDMI" }
func (i hdmiListItem) Description() string { return i.hdmi.Version }
func (i hdmiListItem) FilterValue() string { return i.hdmi.Version }

type presetListItem struct {
	preset video.Preset
}

func (i presetListItem) Title() string { return i.preset.Name }
func (i presetListItem) Description() string {
	return fmt.Sprintf("%dHz %s", i.preset.Display.RefreshRate, i.preset.Display.ColorDepth.String())
}
func (i presetListItem) FilterValue() string { return i.preset.Name }

type byEffectiveBandwidth []video.TransmissionMode

func (b byEffectiveBandwidth) Len() int {
	return len(b)
}

func (b byEffectiveBandwidth) Swap(i, j int) {
	b[i], b[j] = b[j], b[i]
}

func (b byEffectiveBandwidth) Less(i, j int) bool {
	return b[i].EffectiveBandwidth().Bits > b[j].EffectiveBandwidth().Bits
}
