package main

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#7D56F4")).
			Padding(0, 1)

	selectedStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#7D56F4")).
			Padding(0, 1)

	normalStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FAFAFA")).
			Padding(0, 1)

	errorStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FF6B6B")).
			Padding(0, 1)

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#626262")).
			Padding(0, 1)

	loadingStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFD93D")).
			Padding(0, 1)
)

// Init initializes the application
func (a App) Init() tea.Cmd {
	return tea.Batch(
		tea.EnterAltScreen,
		loadUsers,
	)
}

// Update handles messages and updates the application state
func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		return a, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return a, tea.Quit

		case "esc":
			if a.state == PostListState {
				a.state = UserListState
				a.cursor = 0
				return a, nil
			}
			return a, tea.Quit

		case "up", "k":
			if a.cursor > 0 {
				a.cursor--
			}
			return a, nil

		case "down", "j":
			if a.state == UserListState && a.cursor < len(a.users)-1 {
				a.cursor++
			} else if a.state == PostListState && a.cursor < len(a.posts)-1 {
				a.cursor++
			}
			return a, nil

		case "enter", " ":
			if a.state == UserListState && len(a.users) > 0 {
				a.selectedUserID = a.users[a.cursor].ID
				a.selectedUser = a.users[a.cursor]
				a.state = PostListState
				a.cursor = 0
				return a, loadPosts(a.selectedUserID)
			}
			return a, nil

		case "r":
			if a.state == UserListState {
				return a, loadUsers
			} else if a.state == PostListState {
				return a, loadPosts(a.selectedUserID)
			}
			return a, nil
		}

	case usersLoadedMsg:
		a.users = msg.users
		a.loading = false
		a.error = ""
		return a, nil

	case postsLoadedMsg:
		a.posts = msg.posts
		a.loading = false
		a.error = ""
		return a, nil

	case errorMsg:
		a.loading = false
		a.error = msg.err.Error()
		return a, nil
	}

	return a, nil
}

// View renders the application UI
func (a App) View() string {
	if a.width == 0 {
		return "Loading..."
	}

	var content strings.Builder

	// Title
	title := "User Manager"
	if a.state == PostListState {
		title = fmt.Sprintf("Posts by %s", a.selectedUser.Name)
	}
	content.WriteString(titleStyle.Render(title))
	content.WriteString("\n\n")

	// Loading indicator
	if a.loading {
		content.WriteString(loadingStyle.Render("Loading..."))
		content.WriteString("\n\n")
	}

	// Error message
	if a.error != "" {
		content.WriteString(errorStyle.Render("Error: " + a.error))
		content.WriteString("\n\n")
	}

	// Content based on state
	if a.state == UserListState {
		content.WriteString(a.renderUserList())
	} else if a.state == PostListState {
		content.WriteString(a.renderPostList())
	}

	// Help text
	content.WriteString("\n")
	content.WriteString(a.renderHelp())

	return content.String()
}

// renderUserList renders the user list view
func (a App) renderUserList() string {
	if len(a.users) == 0 {
		return "No users found."
	}

	var content strings.Builder
	content.WriteString("Users:\n\n")

	for i, user := range a.users {
		style := normalStyle
		if i == a.cursor {
			style = selectedStyle
		}

		userInfo := fmt.Sprintf("%d. %s (%s)", user.ID, user.Name, user.Email)
		content.WriteString(style.Render(userInfo))
		content.WriteString("\n")
	}

	return content.String()
}

// renderPostList renders the post list view
func (a App) renderPostList() string {
	if len(a.posts) == 0 {
		return "No posts found for this user."
	}

	var content strings.Builder
	content.WriteString("Posts:\n\n")

	for i, post := range a.posts {
		style := normalStyle
		if i == a.cursor {
			style = selectedStyle
		}

		// Truncate title if too long
		title := post.Title
		if len(title) > 60 {
			title = title[:57] + "..."
		}

		postInfo := fmt.Sprintf("%d. %s", post.ID, title)
		content.WriteString(style.Render(postInfo))
		content.WriteString("\n")
	}

	return content.String()
}

// renderHelp renders the help text
func (a App) renderHelp() string {
	var help strings.Builder
	help.WriteString(helpStyle.Render("Shortcuts: "))

	if a.state == UserListState {
		help.WriteString(helpStyle.Render("↑/↓ Navigate • Enter Select • R Refresh • Esc/Q Quit"))
	} else if a.state == PostListState {
		help.WriteString(helpStyle.Render("↑/↓ Navigate • R Refresh • Esc Back • Q Quit"))
	}

	return help.String()
}

