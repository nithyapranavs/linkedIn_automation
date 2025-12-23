# LinkedIn Automation POC

A Go-based LinkedIn automation Proof of Concept (POC) built with clean architecture, modular code, and human-like behavior using the Rod library.

## Features

### 1. Authentication System
- Loads credentials from `.env` file
- Detects if user is already logged in (skips login if session exists)
- Gracefully handles login failures
- Detects security checkpoints (CAPTCHA, 2FA)
- Persists session using cookie save & restore
- Never re-logins unnecessarily

### 2. Search & Targeting
- Search by job title + keywords using the top search bar
- Click "All filters" via aria-label
- Apply filters via UI:
  - Location (search + select)
  - Company (search + select)
- Extract profile URLs (`/in/`)
- Handle pagination (Next button)
- Deduplicate profiles using a map/set

### 3. Connection Requests
- Navigate to profiles
- Click Connect reliably (handles "More" menu)
- Handle edge cases:
  - Already connected
  - Follow-only profiles
- Send personalized notes (respects character limits)
- Track sent requests
- Enforce daily limits

### 4. Messaging System
- Detect newly accepted connections
- Send follow-up messages automatically
- Support templates with dynamic variables:
  - `{{name}}` / `{{Name}}` / `{{NAME}}`
  - `{{company}}` / `{{Company}}` / `{{COMPANY}}`
  - `{{jobTitle}}` / `{{JobTitle}}` / `{{JOB_TITLE}}`
- Track sent messages to avoid duplicates

### 5. Human-like Behavior
- Random delays between actions
- Per-character typing simulation
- Hover before click
- Natural scrolling with variable speed
- Avoids repetitive patterns

## Architecture

```
linkedin-automation/
├── auth/          # Authentication and session management
├── search/        # Search and profile extraction
├── connect/       # Connection request handling
├── messaging/     # Messaging system
├── utils/         # Helper functions and utilities
└── main.go        # Main orchestration logic
```

## Setup

### Prerequisites
- Go 1.21 or higher
- Chrome/Chromium browser installed
- LinkedIn account credentials

### Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd linkedin-automation
```

2. Install dependencies:
```bash
go mod download
```

3. Create a `.env` file in the root directory:
```bash
cp .env.example .env
```

4. Edit `.env` with your credentials:
```env
LINKEDIN_EMAIL=your_email@example.com
LINKEDIN_PASSWORD=your_password

# Optional: Chrome Profile Path (leave empty to use default)
# CHROME_PROFILE_PATH=/path/to/chrome/profile

# Optional: Cookie persistence file path
COOKIE_FILE=cookies.json

# Daily limits
DAILY_CONNECTION_LIMIT=20
DAILY_MESSAGE_LIMIT=10
```

## Usage

### Basic Usage

Run the automation:
```bash
go run main.go
```

### Build Binary

Build a standalone binary:
```bash
go build -o linkedin-automation
./linkedin-automation
```

### Customization

Edit the `runExampleWorkflow` function in `main.go` to customize:
- Job title and keywords for search
- Location and company filters
- Connection note templates
- Message templates
- Number of pages to search
- Number of connections/messages to send

## Configuration

### Environment Variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `LINKEDIN_EMAIL` | Yes | - | LinkedIn account email |
| `LINKEDIN_PASSWORD` | Yes | - | LinkedIn account password |
| `CHROME_PROFILE_PATH` | No | - | Path to Chrome user data directory |
| `COOKIE_FILE` | No | `cookies.json` | Path to cookie persistence file |
| `DAILY_CONNECTION_LIMIT` | No | `20` | Maximum connection requests per day |
| `DAILY_MESSAGE_LIMIT` | No | `10` | Maximum messages per day |

## File Structure

- `tracking.json` - Tracks sent connections and messages (auto-generated)
- `cookies.json` - Saved browser cookies for session persistence (auto-generated)

## Safety Features

- **Daily Limits**: Enforces configurable daily limits for connections and messages
- **Duplicate Prevention**: Tracks sent requests/messages to avoid duplicates
- **Error Handling**: Comprehensive error handling with clear logging
- **Graceful Shutdown**: Saves tracking data on interrupt signals
- **Session Persistence**: Saves cookies to avoid unnecessary re-logins

## Important Notes

⚠️ **This is a technical demonstration project, not a growth hack.**

- Focus on correctness, safety, and code quality
- Respect LinkedIn's Terms of Service
- Use responsibly and ethically
- Be aware of rate limits and LinkedIn's anti-automation measures
- This POC is for educational purposes

## Technical Details

### Selectors Strategy
- Prefers `aria-label` attributes
- Uses semantic class names
- Falls back to XPath only when needed
- Avoids dynamic IDs (ember*)

### DOM-Based Waits
- Uses DOM element presence waits
- No network-idle waits
- Timeout-based element detection

### Human-like Behavior
- Random delays: 200-400ms between actions
- Per-character typing: 50-150ms per character
- Natural scrolling: Variable speed with pauses
- Hover before click: 100-300ms delay

## Troubleshooting

### Login Issues
- Check credentials in `.env` file
- Verify CAPTCHA/2FA is completed manually
- Check browser console for errors

### Connection Request Failures
- Verify profile is not already connected
- Check if profile is follow-only
- Ensure daily limit not exceeded

### Message Sending Failures
- Verify connection was accepted
- Check message template variables
- Ensure daily limit not exceeded

## License

This project is for educational and demonstration purposes only.

## Contributing

This is a POC project. Contributions should focus on:
- Code quality improvements
- Bug fixes
- Documentation improvements
- Safety enhancements

