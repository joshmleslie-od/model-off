package display

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// StreamUpdate is sent when new text arrives from a model
type StreamUpdate struct {
	ModelIndex int
	Text       string
	Done       bool
	Error      error
}

// Model represents the bubbletea model for the UI
type Model struct {
	leftName      string
	rightName     string
	leftOutput    string
	rightOutput   string
	leftDone      bool
	rightDone     bool
	leftError     error
	rightError    error
	leftStarted   bool
	rightStarted  bool
	leftStart     time.Time
	rightStart    time.Time
	leftFinish    time.Time
	rightFinish   time.Time
	width         int
	height        int
	prompt        string
	startTime     time.Time
}

// NewModel creates a new display model
func NewModel(leftName, rightName, prompt string) Model {
	return Model{
		leftName:  leftName,
		rightName: rightName,
		prompt:    prompt,
		startTime: time.Now(),
	}
}

// Init implements tea.Model
func (m Model) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case StreamUpdate:
		if msg.Error != nil {
			if msg.ModelIndex == 0 {
				m.leftError = msg.Error
				m.leftDone = true
				m.leftFinish = time.Now()
			} else {
				m.rightError = msg.Error
				m.rightDone = true
				m.rightFinish = time.Now()
			}
		} else if msg.Done {
			if msg.ModelIndex == 0 {
				m.leftDone = true
				m.leftFinish = time.Now()
			} else {
				m.rightDone = true
				m.rightFinish = time.Now()
			}
		} else {
			if msg.ModelIndex == 0 {
				if !m.leftStarted {
					m.leftStarted = true
					m.leftStart = time.Now()
				}
				m.leftOutput += msg.Text
			} else {
				if !m.rightStarted {
					m.rightStarted = true
					m.rightStart = time.Now()
				}
				m.rightOutput += msg.Text
			}
		}
		// Don't auto-quit - wait for user to press 'q'
	}

	return m, nil
}

// View implements tea.Model
func (m Model) View() string {
	if m.width == 0 {
		return "Loading..."
	}

	// Calculate column widths (leave space for divider)
	colWidth := (m.width - 3) / 2

	// Styles
	headerStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("86")).
		Width(colWidth).
		Align(lipgloss.Center)

	subHeaderStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("245")).
		Width(colWidth).
		Align(lipgloss.Center)

	dividerStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240"))

	contentStyle := lipgloss.NewStyle().
		Width(colWidth).
		Padding(0, 1)

	promptStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("245")).
		Italic(true).
		Width(m.width)

	// Build header with timestamps
	leftHeader := headerStyle.Render(m.leftName)
	rightHeader := headerStyle.Render(m.rightName)
	headerDivider := dividerStyle.Render(" │ ")
	headers := lipgloss.JoinHorizontal(lipgloss.Top, leftHeader, headerDivider, rightHeader)

	// Timestamp sub-headers
	leftTime := m.formatTimestamp(m.leftStarted, m.leftStart, m.leftDone, m.leftFinish)
	rightTime := m.formatTimestamp(m.rightStarted, m.rightStart, m.rightDone, m.rightFinish)
	leftSubHeader := subHeaderStyle.Render(leftTime)
	rightSubHeader := subHeaderStyle.Render(rightTime)
	subHeaders := lipgloss.JoinHorizontal(lipgloss.Top, leftSubHeader, headerDivider, rightSubHeader)

	// Separator line
	separator := dividerStyle.Render(strings.Repeat("─", colWidth) + "─┼─" + strings.Repeat("─", colWidth))

	// Calculate visible area (account for prompt, headers, subheaders, separator, status)
	visibleLines := m.height - 7
	if visibleLines < 1 {
		visibleLines = 1
	}

	// Only process the tail of content to avoid memory issues with long responses
	maxCharsToProcess := visibleLines * colWidth * 2 // generous buffer

	leftContent := m.leftOutput
	rightContent := m.rightOutput

	if len(leftContent) > maxCharsToProcess {
		leftContent = leftContent[len(leftContent)-maxCharsToProcess:]
	}
	if len(rightContent) > maxCharsToProcess {
		rightContent = rightContent[len(rightContent)-maxCharsToProcess:]
	}

	if m.leftError != nil {
		leftContent = fmt.Sprintf("Error: %v", m.leftError)
	}
	if m.rightError != nil {
		rightContent = fmt.Sprintf("Error: %v", m.rightError)
	}

	// Add streaming indicator
	if !m.leftDone && m.leftError == nil {
		leftContent += "▊"
	}
	if !m.rightDone && m.rightError == nil {
		rightContent += "▊"
	}

	// Wrap content to column width
	leftWrapped := wrapText(leftContent, colWidth-2)
	rightWrapped := wrapText(rightContent, colWidth-2)

	// Split into lines
	leftLines := strings.Split(leftWrapped, "\n")
	rightLines := strings.Split(rightWrapped, "\n")
	maxLines := max(len(leftLines), len(rightLines))

	// Pad to same height
	for len(leftLines) < maxLines {
		leftLines = append(leftLines, "")
	}
	for len(rightLines) < maxLines {
		rightLines = append(rightLines, "")
	}

	// Auto-scroll to show latest content
	startLine := 0
	if maxLines > visibleLines {
		startLine = maxLines - visibleLines
	}
	endLine := startLine + visibleLines
	if endLine > maxLines {
		endLine = maxLines
	}

	// Build content rows (only visible portion)
	var contentRows []string
	for i := startLine; i < endLine; i++ {
		left := contentStyle.Render(leftLines[i])
		right := contentStyle.Render(rightLines[i])
		row := lipgloss.JoinHorizontal(lipgloss.Top, left, headerDivider, right)
		contentRows = append(contentRows, row)
	}
	content := strings.Join(contentRows, "\n")

	// Prompt display
	promptDisplay := promptStyle.Render(fmt.Sprintf("Prompt: %s", m.prompt))

	// Status
	status := ""
	if m.leftDone && m.rightDone {
		status = "\n\nBoth models finished. Press 'q' to quit."
	}

	return fmt.Sprintf("%s\n%s\n%s\n%s\n%s%s", promptDisplay, headers, subHeaders, separator, content, status)
}

func (m Model) formatTimestamp(started bool, start time.Time, done bool, finish time.Time) string {
	if !started {
		// Still waiting for first token - show init time
		elapsed := time.Since(m.startTime).Round(time.Millisecond)
		return fmt.Sprintf("init: %s...", elapsed)
	}

	initDuration := start.Sub(m.startTime).Round(time.Millisecond)

	if done {
		streamDuration := finish.Sub(start).Round(time.Millisecond)
		return fmt.Sprintf("init: %s | stream: %s | done: %s", initDuration, streamDuration, finish.Format("15:04:05"))
	}

	// Still streaming - show init + elapsed streaming time
	streamElapsed := time.Since(start).Round(time.Millisecond)
	return fmt.Sprintf("init: %s | streaming: %s...", initDuration, streamElapsed)
}

func wrapText(text string, width int) string {
	if width <= 0 {
		return text
	}

	var result strings.Builder
	lines := strings.Split(text, "\n")

	for i, line := range lines {
		if i > 0 {
			result.WriteString("\n")
		}

		for len(line) > width {
			// Find last space within width
			breakPoint := width
			for j := width - 1; j > 0; j-- {
				if line[j] == ' ' {
					breakPoint = j
					break
				}
			}

			result.WriteString(line[:breakPoint])
			result.WriteString("\n")
			line = strings.TrimPrefix(line[breakPoint:], " ")
		}
		result.WriteString(line)
	}

	return result.String()
}
