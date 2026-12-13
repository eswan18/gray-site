---
title: The command line
description: Install gray, the command-line client, and manage your tasks from a terminal.
---

gray runs on macOS and Linux, on arm64 and x86_64.

## Install

```sh
curl -fsSL https://graytasks.com/install.sh | sh
```

This downloads the latest release for your machine, checks its SHA-256 checksum, and puts it in `~/.local/bin/gray`. It never uses `sudo`. If that directory is not on your `PATH`, it says so and prints the line to add.

To install somewhere else, set `GRAY_INSTALL_DIR` to an absolute path:

```sh
curl -fsSL https://graytasks.com/install.sh | GRAY_INSTALL_DIR="$HOME/bin" sh
```

To upgrade, run the install command again. To remove gray, sign out and delete it:

```sh
gray logout --forget
rm ~/.local/bin/gray
```

Its configuration is in `~/Library/Application Support/gray` on macOS and `~/.config/gray` on Linux, if you want that gone too.

## Sign in

```sh
gray login
```

This opens your browser to sign in, and keeps you signed in on this machine. Gray is invite-only for now, so gray signs in only an account that has access. To ask for it, sign in at [app.graytasks.com](https://app.graytasks.com).

Over SSH, or anywhere without a browser, run `gray login --no-browser`. It prints an address to open in any browser; once you have signed in, the browser lands on an address that does not load. Copy that address and paste it back into gray.

## Shell completion

```sh
# zsh: in ~/.zshrc, after compinit
source <(gray completion zsh)

# bash, with the bash-completion package: in ~/.bashrc
source <(gray completion bash)

# fish
gray completion fish > ~/.config/fish/completions/gray.fish
```

Completion offers commands, flags, your tasks' short ids, and the names of your projects, labels and saved filters.

## Add a task

gray reads a task's details from its title:

```terminal
add.txt
```

| Type | For |
|---|---|
| `due fri`, `due tom 2pm`, `due apr 15` | The due date, and a time if you like |
| `+3d`, `+2w`, `+1m` | A due date that long from today |
| `every week`, `every weekday`, `every mon,wed,fri` | A repeat |
| `p1` to `p4` | The priority, 1 the highest |
| `/Home` | The project |
| `+errand` | A label of that project |

A name that matches none of your projects or labels stays in the title, and gray says so. Type `+errand` rather than `#errand`: bash, and many zsh setups, take an unquoted `#` as the start of a comment and drop it and every word after it.

Each of these has a flag too: `--due`, `--at`, `--every`, `-p`, `-P` for the project and `-l` for a label. `-n` adds a note.

## List tasks

```terminal
ls.txt
```

Each line is a task: its short id, title, priority, due date and labels, with ↻ if it repeats. `gray ls` shows the tasks that are ready and not done; `--project Home` keeps one project's, and `--all` shows every task.

## Complete and change tasks

Other commands name a task by its short id:

```terminal
done.txt
edit.txt
```

A repeating task moves to its next date when you complete it. `gray reopen` undoes a completion.

`gray edit` changes only what you give it: `-t` for the title, `--due`, `--at`, `--every`, `-p`, `-n`, and `--add-label` and `--rm-label`. `none` clears a date, a time or a repeat, as in `--due none`.

```sh
gray show 8d56           # everything about a task
gray skip e297           # a repeating task's next date, without completing it
gray move 8d56 -P Work   # to another project, which takes its labels off
gray comment 8d56 Asked for a quote
gray rm 8d56             # asks first
```

Run any of these without a short id and gray lists your tasks to pick from: the arrow keys move, typing narrows the list, and Enter chooses.

## Filter with SQL

`--where` takes a real SQL `WHERE` clause over your tasks:

```terminal
where.txt
```

The columns are `id`, `title`, `description`, `project`, `labels`, `priority`, `due_date`, `due_time`, `is_overdue`, `is_ready`, `is_recurring`, `completed_at`, `created_at` and `updated_at`. `CURRENT_DATE` is today in your Gray time zone. To match text, use `LIKE` or `ILIKE`; regular expressions are not supported.

To keep a filter:

```sh
gray filter save soon "priority <= 2 AND due_date < CURRENT_DATE + 7"
gray ls --filter soon
```

## Projects and labels

```sh
gray project add Home
gray label add repairs --project Home
gray project list
gray label list
```

A task with no project goes in your personal project. A label belongs to one project and goes only on that project's tasks.

## Scripts

`--json` prints the server's JSON instead of text:

```sh
gray ls --where "is_overdue" --json
```

Errors go to standard error. Without a terminal there is no list to pick from and no question, so give each command a task's id, and `gray rm` `--yes`. Add tasks with `gray add --literal`, which takes the title exactly as given.

## More

`gray --help` lists every command, and `gray help add` explains one, with examples. `gray feedback` sends a bug report to Gray's owner, and `gray feedback --idea` an idea.
