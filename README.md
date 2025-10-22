# Claude Squad [![CI](https://github.com/smtg-ai/claude-squad/actions/workflows/build.yml/badge.svg)](https://github.com/smtg-ai/claude-squad/actions/workflows/build.yml) [![GitHub Release](https://img.shields.io/github/v/release/smtg-ai/claude-squad)](https://github.com/smtg-ai/claude-squad/releases/latest)

[Claude Squad](https://smtg-ai.github.io/claude-squad/) is a terminal app that manages multiple [Claude Code](https://github.com/anthropics/claude-code), [Codex](https://github.com/openai/codex), [Gemini](https://github.com/google-gemini/gemini-cli) (and other local agents including [Aider](https://github.com/Aider-AI/aider)) in separate workspaces, allowing you to work on multiple tasks simultaneously.


![Claude Squad Screenshot](assets/screenshot.png)

### Highlights
- Complete tasks in the background (including yolo / auto-accept mode!)
- Manage instances and tasks in one terminal window
- Review changes before applying them, checkout changes before pushing them
- Each task gets its own isolated git workspace, so no conflicts

<br />

https://github.com/user-attachments/assets/aef18253-e58f-4525-9032-f5a3d66c975a

<br />

### Installation

Both Homebrew and manual installation will install Claude Squad as `cs` on your system.

#### Homebrew

```bash
brew install claude-squad
ln -s "$(brew --prefix)/bin/claude-squad" "$(brew --prefix)/bin/cs"
```

#### Manual

Claude Squad can also be installed by running the following command:

```bash
curl -fsSL https://raw.githubusercontent.com/smtg-ai/claude-squad/main/install.sh | bash
```

This puts the `cs` binary in `~/.local/bin`.

To use a custom name for the binary:

```bash
curl -fsSL https://raw.githubusercontent.com/smtg-ai/claude-squad/main/install.sh | bash -s -- --name <your-binary-name>
```

### Prerequisites

- [tmux](https://github.com/tmux/tmux/wiki/Installing)
- [gh](https://cli.github.com/)

### Usage

```
Usage:
  cs [flags]
  cs [command]

Available Commands:
  completion  Generate the autocompletion script for the specified shell
  debug       Print debug information like config paths
  help        Help about any command
  reset       Reset all stored instances
  version     Print the version number of claude-squad

Flags:
  -y, --autoyes          [experimental] If enabled, all instances will automatically accept prompts for claude code & aider
  -h, --help             help for claude-squad
  -p, --program string   Program to run in new instances (e.g. 'aider --model ollama_chat/gemma3:1b')
```

Run the application with:

```bash
cs
```
NOTE: The default program is `claude` and we recommend using the latest version.

<br />

<b>Using Claude Squad with other AI assistants:</b>
- For [Codex](https://github.com/openai/codex): Set your API key with `export OPENAI_API_KEY=<your_key>`
- Launch with specific assistants:
   - Codex: `cs -p "codex"`
   - Aider: `cs -p "aider ..."`
   - Gemini: `cs -p "gemini"`
- Make this the default, by modifying the config file (locate with `cs debug`)

<br />

#### Menu
The menu at the bottom of the screen shows available commands: 

##### Instance/Session Management
- `n` - Create a new session (from HEAD)
- `N` - Create a new session with a prompt
- `b` - Create a new session from a selected base branch
- `D` - Kill (delete) the selected session
- `↑/j`, `↓/k` - Navigate between sessions

##### Actions
- `↵/o` - Attach to the selected session to reprompt
- `ctrl-q` - Detach from session
- `p` - Commit and push branch to GitHub (opens PR page)
- `m` - Merge current branch into base branch (local merge only)
- `c` - Checkout. Commits changes and pauses the session
- `r` - Resume a paused session
- `?` - Show help menu

##### Navigation
- `tab` - Switch between preview tab and diff tab
- `q` - Quit the application
- `shift-↓/↑` - scroll in diff view

### Configuration

Claude Squad stores its configuration in `~/.claude-squad/config.json`. You can locate this file using the `cs debug` command.

#### Auto-Copy Files to Worktrees

You can configure Claude Squad to automatically copy specific files (e.g., git-ignored configuration files) from your main repository to each worktree when creating a new session.

Add a `copy_files` array to your config file:

```json
{
  "default_program": "claude",
  "auto_yes": false,
  "daemon_poll_interval": 1000,
  "branch_prefix": "username/",
  "copy_files": [
    "Makefile.toml",
    "CLAUDE.local.md",
    ".env.local"
  ]
}
```

**Use cases:**
- Copy custom configuration files that aren't tracked by git
- Ensure each session has the same development environment setup
- Avoid manually copying files to each worktree

**Note:** Files that don't exist in the main repository will be skipped with a warning. File copy failures won't prevent session creation.

#### Base Branch Selection

Claude Squad offers two ways to create new sessions:

**Option 1: Quick session from HEAD (press `n`)**
- Creates a new branch from your current HEAD position
- No branch selection required
- Fastest way to start a new session

**Option 2: Branch from a specific base (press `b`)**
1. Press `b` to create a new session
2. Enter the session name
3. **Select base branch** from the interactive menu:
   - **HEAD (current commit)** - Default option, creates branch from your current position
   - **Local branches** - Choose from your local git branches
   - **Remote branches** - Choose from origin/* branches (press `r` to toggle)
   - **Filter** - Press `/` to search for specific branches

**Branch selector controls:**
- `↑/↓` or `j/k` - Navigate through branches
- `r` - Toggle between local and remote branches
- `/` - Filter branches by name
- `Enter` - Select the highlighted branch
- `Ctrl+C` - Cancel and return to main menu

**Visual indicator:**
Each session in the instance list will display the base branch it was created from on a separate line:
```
 1. ● my-feature
    Ꮧ username/my-feature              +10,-5
    ← from main
```
This makes it easy to see which branch your session was branched from, even with long branch names.

#### Local Merge (press `m`)

When you're done with a session and want to merge it into the base branch **without creating a GitHub PR**:

1. Select the session you want to merge
2. Press `m`
3. Confirm the merge
4. The current branch will be merged into the base branch locally

**Important notes:**
- This performs a local merge only (no push to GitHub)
- Use this when you want to integrate changes directly without going through a PR
- The merge uses `--no-ff` to create a merge commit
- If the merge fails, it will be automatically aborted

### FAQs

#### Failed to start new session

If you get an error like `failed to start new session: timed out waiting for tmux session`, update the
underlying program (ex. `claude`) to the latest version.

### How It Works

1. **tmux** to create isolated terminal sessions for each agent
2. **git worktrees** to isolate codebases so each session works on its own branch
3. A simple TUI interface for easy navigation and management

### License

[AGPL-3.0](LICENSE.md)

### Star History

[![Star History Chart](https://api.star-history.com/svg?repos=smtg-ai/claude-squad&type=Date)](https://www.star-history.com/#smtg-ai/claude-squad&Date)
