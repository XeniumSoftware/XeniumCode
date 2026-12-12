# Xenium Code

Xenium Code is a Windows-first, interactive terminal prototype for local file commands, inspired by the supplied dark terminal screenshots. It does not connect to an AI model and does not run arbitrary shell commands.

## Use

After installing, open a terminal in a project folder and run:

```powershell
cd C:\path\to\your\project
xenium
```

Type `/` or `/help` to see commands. Paths can be relative to the current Xenium Code directory or absolute; quote paths and text containing spaces.

| Command | Description |
| --- | --- |
| `/help` | Show commands and examples |
| `/pwd` | Show the current directory |
| `/cd <path>` | Change Xenium Code's current directory |
| `/ls [path]` | List a directory |
| `/read <path>` | Print a file |
| `/write <path> "text"` | Create or overwrite a file |
| `/append <path> "text"` | Append text to a file |
| `/rename <source> <destination>` | Rename a file or directory; refuses an existing destination |
| `/delete <path>` | Delete a file or an empty directory |
| `/changes [count]` | Show recent changes (20 by default) |
| `/exit` | Exit |

File commands can address paths anywhere on the PC. Overwrites and deletes do not ask for confirmation. Each successful write, append, rename, and delete is recorded in `.xenium-changes.jsonl` in the folder where Xenium Code was launched. Entries contain the time, operation, and path(s), not file contents. A directory cannot be deleted while it contains files.

## Build on Windows

Install Go 1.23 or later and Inno Setup 6, then run `build.bat` from the repository. It creates `dist\XeniumCode.exe`, `dist\xenium.exe`, and `dist\XeniumCode-Setup.exe`. The per-user installer adds the command directory to the user's `PATH`; open a new terminal afterward.

## Build and test the Go app

```sh
go test ./...
go build .
```
