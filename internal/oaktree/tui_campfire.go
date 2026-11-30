package oaktree

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	clipgloss "charm.land/lipgloss/v2"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const (
	minCampfireReplyWidth  = 32
	minCampfireReplyHeight = 12
)

type campfireFeedItem struct {
	key     string
	project string
	message CampfireMessage
}

type campfireReplyModel struct {
	post      *CampfireMessage
	recipient string
	input     textinput.Model
	target    campfireTarget
	checking  bool
	sending   bool
	err       error
}

type campfireTargetMsg struct {
	post   *CampfireMessage
	target campfireTarget
	err    error
}

type campfireSteerMsg struct{ err error }

func (m DashboardModel) campfireVisible() bool {
	return m.kanbanView && !m.campfireHidden && m.width >= 120
}

func (m DashboardModel) campfireFeed() []campfireFeedItem {
	items := make([]campfireFeedItem, 0, len(m.campfire))
	seen := make(map[string]struct{}, len(m.campfire))
	add := func(project string, message CampfireMessage) {
		key := message.SourceSessionID + "\x00" + message.At.UTC().Format(time.RFC3339Nano) + "\x00" + message.Kind + "\x00" + message.Message
		if _, exists := seen[key]; exists {
			return
		}
		seen[key] = struct{}{}
		items = append(items, campfireFeedItem{key: key, project: project, message: message})
	}
	for _, message := range m.campfire {
		add(message.Project, message)
	}
	for _, session := range m.sessions {
		for _, message := range session.Campfire {
			message.SourceSessionID = session.ID
			add(sessionProjectName(session), message)
		}
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].message.At.After(items[j].message.At) })
	return items
}

func (m DashboardModel) campfireIndex(items []campfireFeedItem) int {
	for i, item := range items {
		if item.key == m.campfireSelection {
			return i
		}
	}
	return -1
}

func (m DashboardModel) focusCampfire() DashboardModel {
	m.campfireFocused = true
	if items := m.campfireFeed(); len(items) > 0 && m.campfireIndex(items) == -1 {
		m.campfireSelection = items[0].key
	}
	return m
}

func (m DashboardModel) updateCampfire(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	items := m.campfireFeed()
	selected := m.campfireIndex(items)
	switch msg.String() {
	case "esc", "h", "left":
		m.campfireFocused = false
	case "r":
		if selected >= 0 {
			return m.beginCampfireReply(items[selected])
		}
	case "k", "up", "j", "down", "home", "end":
		if len(items) == 0 {
			break
		}
		switch msg.String() {
		case "k", "up":
			selected = max(0, selected-1)
		case "j", "down":
			selected = min(len(items)-1, selected+1)
		case "home":
			selected = 0
		case "end":
			selected = len(items) - 1
		}
		m.campfireSelection = items[selected].key
	}
	return m, nil
}

func campfireReplyWidth(width int) int { return max(14, min(76, width-6)) }

func (m DashboardModel) beginCampfireReply(item campfireFeedItem) (tea.Model, tea.Cmd) {
	post := item.message
	recipient := item.project
	for _, session := range m.sessions {
		if session.ID == post.SourceSessionID {
			recipient = sessionDisplayTitle(session)
			break
		}
	}
	if recipient == "" {
		recipient = "Unknown agent"
	}
	if post.AgentRole != "" {
		recipient += " · " + post.AgentRole
	}
	input := newCreateInput("› ", "Type a private steer…")
	input.CharLimit = campfireReplyLimit
	input.SetWidth(campfireReplyWidth(m.width) - 2)
	m.mode = modeCampfireReply
	m.campfireReply = campfireReplyModel{post: &post, recipient: recipient, input: input}
	if m.svc == nil || m.svc.Store == nil {
		m.campfireReply.err = errCampfireRunClosed
		return m, nil
	}
	m.campfireReply.checking = true
	store := m.svc.Store
	focus := m.campfireReply.input.Focus()
	return m, batchCommands(focus, func() tea.Msg {
		target, err := findCampfireTarget(store, post)
		return campfireTargetMsg{post: &post, target: target, err: err}
	})
}

func (m DashboardModel) updateCampfireReply(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	reply := &m.campfireReply
	if reply.sending {
		return m, nil
	}
	switch msg.String() {
	case "esc":
		m.mode = modeDashboard
		m.campfireReply = campfireReplyModel{}
		return m, nil
	case "enter":
		if m.width < minCampfireReplyWidth || m.height < minCampfireReplyHeight || reply.target.path == "" || strings.TrimSpace(reply.input.Value()) == "" {
			return m, nil
		}
		reply.sending = true
		reply.err = nil
		store, target, post, draft := m.svc.Store, reply.target, *reply.post, reply.input.Value()
		return m, func() tea.Msg { return campfireSteerMsg{err: sendCampfireSteer(store, target, post, draft)} }
	}
	var cmd tea.Cmd
	reply.input, cmd = reply.input.Update(msg)
	return m, cmd
}

func (m DashboardModel) finishCampfireSteer(result campfireSteerMsg) DashboardModel {
	if result.err == nil {
		m.mode = modeDashboard
		m.campfireReply = campfireReplyModel{}
		m.status = "Campfire steer queued"
		return m
	}
	m.campfireReply.sending = false
	m.campfireReply.err = result.err
	if errors.Is(result.err, errCampfireRunClosed) || errors.Is(result.err, errCampfireReplyUnconfirmed) {
		m.campfireReply.target = campfireTarget{}
	}
	return m
}

func (m DashboardModel) renderCampfireReply(width, height int) tea.View {
	const accent = "214"
	accentStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(accent)).Bold(true)
	dim := lipgloss.NewStyle().Foreground(lipgloss.Color("246"))
	innerWidth := campfireReplyWidth(width)
	reply := m.campfireReply
	heading := accentStyle.Render("Reply to Campfire") + "  " + renderTinyPill("PRIVATE", "60")
	recipient := dim.Render("To  ") + lipgloss.NewStyle().Foreground(lipgloss.Color("252")).Bold(true).Render(ansi.Truncate(reply.recipient, innerWidth-4, "…"))
	kind, kindColor := campfireKindStyle(reply.post.Kind)
	quote := strings.Split(clipgloss.Wrap(reply.post.Message, innerWidth-2, "-_/"), "\n")
	if limit := max(1, height-11); len(quote) > limit {
		quote = append(quote[:limit-1], ansi.Truncate("↕ resize to read full message", innerWidth-2, "…"))
	}
	lines := []string{heading, recipient, "", renderTinyPill(kind, kindColor) + " " + dim.Render("Original update")}
	for _, line := range quote {
		lines = append(lines, accentStyle.Render("│ ")+dim.Render(line))
	}
	lines = append(lines, "", reply.input.View())
	var hint string
	switch {
	case reply.sending:
		hint = dim.Render("Queueing steer…")
	case reply.checking:
		hint = dim.Render("Checking posting run…")
	case reply.err != nil:
		hint = lipgloss.NewStyle().Foreground(lipgloss.Color("203")).Render(clipgloss.Wrap(reply.err.Error(), innerWidth, ""))
	default:
		hint = dim.Render("Steers the next step. No public reply.")
	}
	lines = append(lines, hint, "")
	actions := renderKeycap("esc") + " Back"
	if reply.target.path != "" && !reply.sending {
		actions = renderKeycap("enter") + " Send steer   " + actions
	}
	panel := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color(accent)).Padding(0, 1).
		Render(strings.Join(append(lines, actions), "\n"))
	if width < minCampfireReplyWidth || height < minCampfireReplyHeight {
		panel = ansi.Truncate("Resize to view reply · Esc Back", width, "…")
	}
	v := tea.NewView(lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, panel))
	v.AltScreen = true
	return v
}

func (m DashboardModel) renderCampfireRail(width, height int) string {
	innerWidth := max(12, width-4)
	accent := "60"
	if m.campfireFocused {
		accent = "214"
	}
	panelStyle := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color(accent)).Padding(0, 1).Width(width).Height(max(5, height))
	title := lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Bold(true).Render("🔥 Campfire")
	dim := lipgloss.NewStyle().Foreground(lipgloss.Color("246"))
	badge := lipgloss.NewStyle().Foreground(lipgloss.Color("82")).Bold(true).Render("LIVE") + dim.Render(" · ] focus")
	if m.campfireFocused {
		badge = renderTinyPill("FOCUSED", "214")
	}
	items := m.campfireFeed()
	selected := -1
	lines := []string{title + strings.Repeat(" ", max(1, innerWidth-lipgloss.Width(title)-lipgloss.Width(badge))) + badge}
	if m.campfireFocused {
		selected = m.campfireIndex(items)
		if selected == -1 && m.campfireSelection != "" {
			lines = append(lines, dim.Render("Post left the feed · ↑↓ select"))
		} else {
			lines = append(lines, dim.Render("↑↓ select · r reply · esc back"))
		}
	}
	lines = append(lines, m.renderCampfireTyping(innerWidth, min(2, height-len(lines)-4))...)
	if len(items) == 0 {
		return panelStyle.Render(strings.Join(append(lines, "", dim.Render("No sparks yet.")), "\n"))
	}
	now := m.renderTime()
	remaining := max(0, height-len(lines)-2)
	postLines := func(index int) []string {
		return renderCampfirePost(items[index], innerWidth, now, m.campfireFocused, index == selected)
	}
	start := max(0, selected)
	if selected > 0 {
		used := len(postLines(selected))
		for start > 0 {
			used += 1 + len(postLines(start-1))
			if used > remaining {
				break
			}
			start--
		}
	}
	for i := start; i < len(items); i++ {
		row := postLines(i)
		if i > start {
			if len(row)+1 > remaining {
				break
			}
			lines = append(lines, "")
			remaining--
		}
		if len(row) > remaining {
			if remaining >= 2 {
				lines = append(lines, row[:remaining-1]...)
				lines = append(lines, dim.Render("↕ resize to read full message"))
			} else if remaining == 1 {
				lines = append(lines, row[0])
			}
			break
		}
		lines = append(lines, row...)
		remaining -= len(row)
	}
	return panelStyle.Render(strings.Join(lines, "\n"))
}

func renderCampfirePost(item campfireFeedItem, width int, now time.Time, focused, selected bool) []string {
	prefix := ""
	if focused {
		prefix = "  "
		width -= 2
	}
	cursor := prefix
	if selected {
		cursor = lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Bold(true).Render("› ")
	}
	kind, color := campfireKindStyle(item.message.Kind)
	age := formatRelativeAge(item.message.At, now)
	project := strings.TrimSpace(item.project)
	if project == "" {
		project = "session"
	}
	if item.message.AgentRole != "" {
		project += " · " + item.message.AgentRole
	}
	meta := cursor + renderTinyPill(kind, color) + " " + lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Bold(true).
		Render(ansi.Truncate(project, max(1, width-lipgloss.Width(kind)-lipgloss.Width(age)-5), "…"))
	if age != "" {
		meta += " " + lipgloss.NewStyle().Foreground(lipgloss.Color("242")).Render(age)
	}
	rows := []string{meta}
	body := lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
	if selected {
		body = body.Foreground(lipgloss.Color("229")).Bold(true)
	}
	for _, line := range strings.Split(clipgloss.Wrap(item.message.Message, width, "-_/"), "\n") {
		rows = append(rows, prefix+body.Render(line))
	}
	return rows
}

func (m DashboardModel) renderCampfireTyping(width, maxRows int) []string {
	if maxRows <= 0 {
		return nil
	}
	now := m.renderTime()
	dotCount := m.motionFrame/(animationFrameRate/4)%3 + 1
	style := lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	var rows []string
	writers := 0
	for _, session := range m.sessions {
		for _, role := range []string{"", "architect", "junior"} {
			if !session.CampfireTyping[role].ExpiresAt.After(now) {
				continue
			}
			writers++
			if len(rows) >= maxRows {
				continue
			}
			name := sessionProjectName(session)
			if role != "" {
				name += " · " + role
			}
			rows = append(rows, ansi.Truncate(name, width-12, "…")+" writing")
		}
	}
	if writers > maxRows {
		rows[len(rows)-1] = fmt.Sprintf("%d more writing", writers-maxRows+1)
	}
	for i, row := range rows {
		rows[i] = style.Render(row + strings.Repeat(".", dotCount))
	}
	return rows
}
