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

| Command | Alias(es)                  | Description                          |
| ------- | -------------------------- | ------------------------------------ |
| `a`     | `add`                      | Add a new task                       |
| `d`     | `r`, `delete`, `remove`    | Delete a task by ID                  |
| `dall`  | `delete all`, `remove all` | Delete all tasks                     |
| `l`     | `ls`, `tasks`, `list`      | Show list of tasks                   |
| `e`     | `edit`                     | Edit a task by ID                    |
| `s`     | `status`                   | Toggle a task’s status (Done/Undone) |
| `h`     | `help`                     | Show list of available commands      |
| `q`     | `quit`                     | Exit the program                     |

---

## 🛠️ Installation & Usage

1. **Clone the repo:**

   ```bash
   git clone https://github.com/rumiani/todocli.git
   cd todocli
   ```
2. **Run tests**
   
   ```bash
   go test ./...
   ```

3. **Run the program:**

   ```bash
   go run .
   ```

4. **Start managing tasks:**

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
├── main.go
├── cli/
│   └── input.go
|   └── prompt.go
├── commands/
│   ├── add.go
│   ├── delete.go
│   ├── edit.go
│   └── ...
├── JSONFile/
|   └── createJSONFile
│   └── loadJSONFile.go
├── constants/
│   └── commandList.go
└── tasks/
    └── tasks.json
```

---

## 📚 License

MIT — Feel free to use, share, and contribute.

