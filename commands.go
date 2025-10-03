package main

import (
	tea "github.com/charmbracelet/bubbletea"
)

// Message types for the application
type usersLoadedMsg struct {
	users []User
}

type postsLoadedMsg struct {
	posts []Post
}

type errorMsg struct {
	err error
}

// loadUsers command to fetch users from the API
func loadUsers() tea.Msg {
	client := NewAPIClient()
	users, err := client.GetUsers()
	if err != nil {
		return errorMsg{err: err}
	}
	return usersLoadedMsg{users: users}
}

// loadPosts command to fetch posts for a specific user
func loadPosts(userID int) tea.Cmd {
	return func() tea.Msg {
		client := NewAPIClient()
		posts, err := client.GetPostsByUserID(userID)
		if err != nil {
			return errorMsg{err: err}
		}
		return postsLoadedMsg{posts: posts}
	}
}
