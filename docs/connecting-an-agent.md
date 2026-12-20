# Connecting an agent

`opr` works with Claude Code sessions and `apl` documents by default. To use any other agent, write a small
program that knows about it and name that program in the configuration. `opr` itself does not change.

The program is the only part that knows the agent: how to sign in, where its sessions are, and how to deliver
a message. `opr` runs it, reads the JSON it prints, and draws the boards.

The README lists the exact arguments and JSON for [sessions](../README.md#sessions-from-another-agent) and
[documents](../README.md#documents-from-another-program). This guide explains how to put a program together.

## Try the example

[`example-agents.py`](example-agents.py) is a complete program with one made-up session and one made-up plan.
It needs Python 3.10 or later and nothing else.

Save this as `example.toml`, with the two paths changed to yours. The checkout can be any directory named
`storefront`.

```toml
plugins = ["agent_plans", "agent_sessions"]

[agent_sessions]
provider = "external"
command = ["~/git/operator/docs/example-agents.py"]
chat = true

[agent_plans]
repositories = ["~/git/storefront"]
command = ["~/git/operator/docs/example-agents.py", "docs"]
```

Then run `opr --config example.toml`. The plan has a 🤖, `enter` reads it, `s` changes its status, and `c` opens
a chat with its session.

## One program for both

Sessions and documents are two settings, but one program can serve both. Give `[agent_plans] command` an extra
word, such as `docs`, and treat it as a subcommand. Both halves then share the sign-in and the cache.

Build it in this order, since each step is useful without the next:

1. `list`, which puts the session mark on pull requests.
2. `send`, which makes `c` work.
3. `docs ls` and `docs types`, which fill the plans board.
4. `docs set` and `docs log`, for changing a status and showing notes.
5. `watch`, with `chat = true`, for a live conversation.

## Linking things together

`opr` matches what the program prints against its boards. A wrong name gives no error; the mark or title is just
missing.

| To link | Print |
| --- | --- |
| A session to a pull request | The pull request in the session's `pull_requests`, or its head branch in `branch` along with `repository` |
| A session to a document | The same `file` in the session's `documents` and in `docs ls`, with a `repository` whose name is the checkout's directory name |
| A document to a pull request | The head branch and its last commit in the document's `links`. The `Plan` column uses the branch, and the `Pull requests` column uses the commit |

If your agent only knows pull request numbers, look the branch and commit up, for example with `gh`. Let each
document say which pull requests it is about. Guessing from its text links the wrong ones.

## Decide what counts as a session

If your agents start other agents, choose whether to list those too. Listing only the one you talk to, with the
pull requests and documents of everything it started, keeps one mark for each piece of work.

## Keep it quick

`opr` runs `list` and `docs ls` again each time a board that needs them refreshes, and stops any command except
`watch` after two minutes. If your agent's server is slow:

- Fetch in parallel.
- Keep what cannot change, such as a merged pull request or one version of a document, in a cache on disk.
- Lock the cache while you write it, because `opr` can run several commands at once.

`docs ls` runs once in each of `repositories`, from that directory. With more than one, print only the documents
that belong to the current directory, or each of them is listed several times.

## When something fails

- Print one plain sentence to standard error and exit with an error. `opr` shows it.
- If only one session or document cannot be read, leave it out and print the rest. An error hides them all.
- Every session needs an `id`, and a `url` must start with `https://` or `http://`. One bad entry fails the whole
  list.
- Do not retry a `send`. The first try may have worked, and the agent would get the message twice.

## Changing a status

`opr` runs `docs ls` again right after `docs set`. If your agent takes a while to save the change, remember the
new status and print it until the agent's own copy catches up.

## Watching a conversation

`watch` prints the recent messages first and then each new one. Flush after every line, or `opr` sees nothing until
the buffer fills. Stop when the parent process changes, because nothing else stops the program if `opr` is killed.

## Testing it

Run the commands by hand before `opr` does:

```bash
docs/example-agents.py list
echo "Please rebase." | AGENTS_DRY_RUN=1 docs/example-agents.py send 41
cd ~/git/storefront && ~/git/operator/docs/example-agents.py docs ls --json
```

Give your program a way to show what it would send without sending it, as `AGENTS_DRY_RUN` does here, so that a
test never reaches a real agent. `opr --once` then prints the boards and exits.

Keep credentials out of `opr`'s configuration. The program should use a login that already exists, such as the one
of the agent's own command-line tool.
