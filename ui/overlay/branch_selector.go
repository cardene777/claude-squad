package overlay

import (
	"claude-squad/session/git"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	selectedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("170")).
			Bold(true)

	normalStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("252"))

	headerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("99")).
			Bold(true)
)

type BranchSelector struct {
	branches       []git.BranchInfo
	selectedIndex  int
	showRemote     bool
	width          int
	height         int
	filterInput    textinput.Model
	filtering      bool
	defaultBranch  string
	currentBase    string
}

func NewBranchSelector(repoPath string, currentBaseBranch string) (*BranchSelector, error) {
	branches, err := git.GetBranches(repoPath)
	if err != nil {
		return nil, fmt.Errorf("failed to get branches: %w", err)
	}

	defaultBranch := git.GetDefaultBranch(repoPath)

	// Sort branches by priority
	sortedBranches := sortBranchesByPriority(branches, defaultBranch, currentBaseBranch)

	// Add HEAD option at the beginning
	allBranches := append([]git.BranchInfo{
		{Name: "HEAD (current commit)", IsRemote: false, FullName: "HEAD"},
	}, sortedBranches...)

	ti := textinput.New()
	ti.Placeholder = "Filter branches..."
	ti.CharLimit = 50

	return &BranchSelector{
		branches:      allBranches,
		selectedIndex: 0,
		showRemote:    false,
		filterInput:   ti,
		filtering:     false,
		defaultBranch: defaultBranch,
		currentBase:   currentBaseBranch,
	}, nil
}

// sortBranchesByPriority sorts branches: default branch, current base branch, then others
func sortBranchesByPriority(branches []git.BranchInfo, defaultBranch, currentBase string) []git.BranchInfo {
	var priorityBranches []git.BranchInfo
	var otherBranches []git.BranchInfo

	// Separate priority branches from others
	for _, branch := range branches {
		if branch.Name == defaultBranch || branch.Name == currentBase {
			priorityBranches = append(priorityBranches, branch)
		} else {
			otherBranches = append(otherBranches, branch)
		}
	}

	// Sort priority branches: default first, then current base
	var sortedPriority []git.BranchInfo
	for _, branch := range priorityBranches {
		if branch.Name == defaultBranch {
			sortedPriority = append([]git.BranchInfo{branch}, sortedPriority...)
		} else {
			sortedPriority = append(sortedPriority, branch)
		}
	}

	// Combine: priority branches first, then others
	return append(sortedPriority, otherBranches...)
}

func (b *BranchSelector) Update(msg tea.Msg) (*BranchSelector, tea.Cmd) {
	var cmd tea.Cmd

	if b.filtering {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			switch msg.String() {
			case "enter", "esc":
				b.filtering = false
				b.filterInput.Blur()
				return b, nil
			}
		}
		b.filterInput, cmd = b.filterInput.Update(msg)
		return b, cmd
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			b.Up()
		case "down", "j":
			b.Down()
		case "/":
			b.filtering = true
			b.filterInput.Focus()
			return b, textinput.Blink
		case "r":
			b.showRemote = !b.showRemote
			b.selectedIndex = 0
		}
	}

	return b, cmd
}

func (b *BranchSelector) View() string {
	var s strings.Builder

	// Header
	header := "Select base branch"
	if b.filtering {
		header = "Filter branches (ESC to exit)"
	}
	s.WriteString(headerStyle.Render(header) + "\n")
	s.WriteString(strings.Repeat("─", 60) + "\n\n")

	// Filter input
	if b.filtering {
		s.WriteString(b.filterInput.View() + "\n\n")
	}

	// Branch list
	filteredBranches := b.getFilteredBranches()

	// Show branch type toggle hint
	branchType := "local"
	if b.showRemote {
		branchType = "remote"
	}
	s.WriteString(normalStyle.Render(fmt.Sprintf("Showing %s branches (press 'r' to toggle, '/' to filter)", branchType)) + "\n\n")

	maxDisplay := 10
	start := 0
	end := len(filteredBranches)

	if len(filteredBranches) > maxDisplay {
		if b.selectedIndex > maxDisplay/2 {
			start = b.selectedIndex - maxDisplay/2
		}
		end = start + maxDisplay
		if end > len(filteredBranches) {
			end = len(filteredBranches)
			start = end - maxDisplay
			if start < 0 {
				start = 0
			}
		}
	}

	for i := start; i < end; i++ {
		branch := filteredBranches[i]
		cursor := "  "
		style := normalStyle

		if i == b.selectedIndex {
			cursor = "▶ "
			style = selectedStyle
		}

		branchDisplay := branch.Name
		if branch.IsRemote {
			branchDisplay = "origin/" + branch.Name
		}

		s.WriteString(cursor + style.Render(branchDisplay) + "\n")
	}

	if len(filteredBranches) > maxDisplay {
		s.WriteString(fmt.Sprintf("\n%s", normalStyle.Render(
			fmt.Sprintf("Showing %d-%d of %d branches", start+1, end, len(filteredBranches)))))
	}

	s.WriteString("\n\n")
	s.WriteString(normalStyle.Render("↑/↓: Navigate • Enter: Select • r: Toggle remote • /: Filter • Ctrl+C: Cancel"))

	return s.String()
}

func (b *BranchSelector) getFilteredBranches() []git.BranchInfo {
	filter := strings.ToLower(b.filterInput.Value())

	var filtered []git.BranchInfo
	for _, branch := range b.branches {
		// Filter by remote/local
		if b.showRemote && !branch.IsRemote {
			continue
		}
		if !b.showRemote && branch.IsRemote {
			continue
		}

		// Filter by search term
		if filter != "" && !strings.Contains(strings.ToLower(branch.Name), filter) {
			continue
		}

		filtered = append(filtered, branch)
	}

	return filtered
}

func (b *BranchSelector) Up() {
	filteredCount := len(b.getFilteredBranches())
	if b.selectedIndex > 0 {
		b.selectedIndex--
	} else {
		b.selectedIndex = filteredCount - 1
	}
}

func (b *BranchSelector) Down() {
	filteredCount := len(b.getFilteredBranches())
	if b.selectedIndex < filteredCount-1 {
		b.selectedIndex++
	} else {
		b.selectedIndex = 0
	}
}

func (b *BranchSelector) GetSelectedBranch() string {
	filtered := b.getFilteredBranches()
	if b.selectedIndex >= 0 && b.selectedIndex < len(filtered) {
		branch := filtered[b.selectedIndex]
		if branch.FullName == "HEAD" {
			return ""
		}
		if branch.IsRemote {
			return "origin/" + branch.Name
		}
		return branch.Name
	}
	return ""
}

func (b *BranchSelector) SetSize(width, height int) {
	b.width = width
	b.height = height
}
