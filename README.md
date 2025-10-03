# User Manager CLI

An interactive command-line tool for managing users and their posts, built with Go and inspired by k9s. This tool provides a terminal-based interface to browse users and their posts from the JSONPlaceholder API.

## Features

- **Interactive Terminal UI**: Navigate through users and posts using keyboard shortcuts
- **User Management**: View all users with their details
- **Post Browsing**: View posts for any selected user
- **Keyboard Navigation**: Intuitive keyboard shortcuts for navigation
- **Real-time Data**: Fetches live data from JSONPlaceholder API
- **Error Handling**: Graceful error handling with user-friendly messages

## Installation

1. Make sure you have Go 1.21 or later installed
2. Clone or download this repository
3. Install dependencies:
   ```bash
   go mod tidy
   ```
4. Build and run:
   ```bash
   go run .
   ```

## Usage

### Navigation

- **↑/↓ or j/k**: Navigate up and down through the list
- **Enter**: Select a user to view their posts
- **Esc**: Go back to user list (when viewing posts) or exit the application
- **R**: Refresh the current view
- **Q or Ctrl+C**: Exit the application

### Screens

1. **User List Screen**: Shows all users with their ID, name, and email
2. **Post List Screen**: Shows all posts for the selected user

## API Endpoints

The application uses the following JSONPlaceholder API endpoints:
- `GET /users` - Fetch all users
- `GET /posts?userId={id}` - Fetch posts for a specific user

## Keyboard Shortcuts

| Key | Action |
|-----|--------|
| ↑/↓ or j/k | Navigate |
| Enter | Select/View details |
| Esc | Back/Exit |
| R | Refresh |
| Q or Ctrl+C | Quit |

## Dependencies

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) - Styling
- [Termenv](https://github.com/muesli/termenv) - Terminal environment

## Example

```bash
$ go run .

User Manager
============

Users:

1. Leanne Graham (Sincere@april.biz)
2. Ervin Howell (Shanna@melissa.tv)
3. Clementine Bauch (Nathan@yesenia.net)
...

Shortcuts: ↑/↓ Navigate • Enter Select • R Refresh • Esc/Q Quit
```

## Error Handling

The application handles various error scenarios:
- Network connectivity issues
- API rate limiting
- Invalid responses
- Timeout errors

All errors are displayed in a user-friendly format with suggestions for resolution.

