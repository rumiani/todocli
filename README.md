# 📝 Todo CLI in Go

This is my very first project written in **Go** — a simple **command-line Todo application** that helps you manage your daily tasks directly from the terminal.

---

## 🚀 Features

- ➕ **Add tasks**
- 🗑️ **Delete tasks** (by ID or all at once)
- ✏️ **Edit tasks**
- ✅ **Mark tasks as Done/Undone**
- 📋 **List all tasks** in a clean table format
- ❓ **Help command** with available options
- 💾 **Persistent storage** in JSON

---

## 📖 Commands

| Command | Aliases                                       | Description                          |
| ------- | --------------------------------------------- | ------------------------------------ |
| `a`     | `add`                                         | Add a new task                       |
| `d`     | `r`, `delete`, `remove`                       | Delete a task by ID                  |
| `c`     | `dall`, `clean`, `delete all`, `remove all`   | Delete all tasks                     |
| `l`     | `ls`, `list`, `tasks`                         | Show list of tasks                   |
| `e`     | `edit`                                        | Edit a task by ID                    |
| `s`     | `status`                                      | Toggle a task’s status (Done/Undone) |
| `o`     | `0`, `opt`,`options`, `help`, *(empty input)* | Show available commands              |
| `q`     | `quit`, `exit`                                | Exit the program                     |


---

## 🛠️ Installation & Usage
# Installing `todocli` CLI App

After downloading or extracting the [todocli](https://github.com/rumiani/todocli/releases) binary, follow the instructions for your OS.

---

### Linux | MacOS

1. Open Terminal and navigate to the folder containing the extracted binary:

```bash
cd ~/Downloads
#Linux:
   chmod +x todocli_linux
   mv todocli_linux ~/.local/bin/
#now just type todocli_linux and hit enter

#macos:
   chmod +x todocli_macos
   mv todocli_macos ~/.local/bin/
#now just type todocli_macos and hit enter
```

### Developers
1. **Clone the repo:**

   ```bash
   git clone https://github.com/rumiani/todocli.git
   cd todocli/cmd/todocli
   ```

2. **Run tests:**

   ```bash
   go test ./...
   ```

3. **Run the program (development mode):**

   ```bash
   go run ./cmd/todocli   
   ```

4. **Build an executable:**

   ```bash
   --------------------
   Enter a new command: a
   Enter a task: Learn Go
   Task added successfully: Learn Go

   --------------------
   Enter a new command: l
   ID   STATUS   TASK
   1    Undone   Learn Go
   ```

---

## 🏗️ Future Improvements

- Add due dates
- Add categories/tags
- Improve CLI experience (colors, shortcuts, filtering)

---

## 📂 File Structure (Simplified)

```
.
├── cmd/
│   └── todocli/
│       └── main.go
├── cli/
│   ├── input.go
│   └── prompt.go
├── command/
│   ├── add_task.go
│   ├── delete_task.go
│   ├── edit_task.go
│   └── ...
├── jsonfile/
│   ├── create_json_file.go
│   └── load_json_file.go
├── ui/
│   └── command_list.go
└── tasks/
    └── tasks.json
```

---

## 📚 License

MIT — Feel free to use, share, and contribute.