#!/usr/bin/env python3
"""A made-up agent for opr, with one session and one plan. docs/connecting-an-agent.md explains it.

Replace the parts marked "Your agent" with calls to the real one.
"""
import argparse
import json
import os
import sys
import time
from datetime import datetime, timezone
from pathlib import Path

CACHE = Path(os.environ.get("XDG_CACHE_HOME") or Path.home() / ".cache") / "example-agents"
REPOSITORY = "acme/storefront"
SESSION = "41"
PLAN = "plan/sign-in.md"
STATUSES = {"plan": ["draft", "active", "completed"]}


def now():
    return datetime.now(timezone.utc).isoformat()


def messages():
    """Your agent: the session's conversation."""
    try:
        return [json.loads(line) for line in (CACHE / "messages").read_text().splitlines()]
    except FileNotFoundError:
        return [{"from": "agent", "text": "The form is ready for review.", "at": "2026-01-05T09:00:00Z"}]


def send(session, text):
    """Your agent: deliver the message. This one keeps it and answers at once."""
    if session != SESSION:
        raise ValueError(f"there is no session {session}")
    if not text:
        raise ValueError("there is no message to send")
    if os.environ.get("AGENTS_DRY_RUN"):
        print(f"would send to {session}: {text}", file=sys.stderr)
        return
    said = messages() + [{"from": "you", "text": text, "at": now()}, {"from": "agent", "text": "On it.", "at": now()}]
    (CACHE / "messages").write_text("".join(json.dumps(message) + "\n" for message in said))


def list_sessions():
    """Your agent: its sessions, and what each one works on."""
    reply = [message for message in messages() if message["from"] == "agent"][-1]
    return {"sessions": [{
        "id": SESSION,
        "name": "Sign-in form",
        "repository": REPOSITORY,
        "branch": "feature/sign-in",
        "status": "idle",
        "last_active": reply["at"],
        "pull_requests": [{"repository": REPOSITORY, "number": 1}],
        "documents": [{"file": PLAN}],
        "url": "https://agents.example.com/41",
        "last_reply": {"text": reply["text"], "at": reply["at"]},
    }]}


def watch(session):
    """Prints the conversation and then each new message, until opr goes away."""
    if session != SESSION:
        raise ValueError(f"there is no session {session}")
    parent, shown = os.getppid(), 0
    while os.getppid() == parent:
        said = messages()
        for message in said[shown:]:
            print(json.dumps({"message": message}), flush=True)
        shown = len(said)
        time.sleep(1)


def status_file():
    return CACHE / "status"


def list_documents():
    """Your agent: the documents for the checkout that opr runs this in."""
    if Path.cwd().name != REPOSITORY.split("/")[1]:
        return {"files": []}
    text = CACHE / "sign-in.md"
    text.write_text("# Plan the sign-in form\n\n1. Add the form.\n2. Show errors.\n")
    return {"files": [{
        "file": PLAN,
        "path": str(text),
        "type": "plan",
        "meta": {
            "title": "Plan the sign-in form",
            "status": status_file().read_text() if status_file().exists() else "active",
            "tags": ["auth"],
            "updated": "2026-01-05",
            "author": "Sign-in form",
        },
        "links": [{"branch": "feature/sign-in", "commit": "4f2a9c1"}],
    }]}


def set_status(file, status):
    """Your agent: save the status. It is kept here, so the next `docs ls` already shows it."""
    if file != PLAN or status not in STATUSES["plan"]:
        raise ValueError(f"cannot set {file} to {status}")
    status_file().write_text(status)


def notes(file, count):
    note = {"hash": "1", "date": "2026-01-05T09:00:00Z", "author": "Sign-in form", "doc": file, "text": "Started."}
    return {"entries": [note][:count]}


def arguments():
    parser = argparse.ArgumentParser()
    commands = parser.add_subparsers(dest="command", required=True)
    commands.add_parser("list")
    commands.add_parser("send").add_argument("session")
    commands.add_parser("watch").add_argument("session")
    documents = commands.add_parser("docs").add_subparsers(dest="documents", required=True)
    for name in ("ls", "types", "log"):
        documents.add_parser(name).add_argument("--json", action="store_true")
    documents.choices["log"].add_argument("file")
    documents.choices["log"].add_argument("-n", type=int, default=20)
    status = documents.add_parser("set")
    status.add_argument("file")
    status.add_argument("--status", required=True)
    return parser.parse_args()


def run(options):
    match options.command, getattr(options, "documents", None):
        case "list", _:
            return list_sessions()
        case "send", _:
            return send(options.session, sys.stdin.read().strip())
        case "watch", _:
            return watch(options.session)
        case _, "ls":
            return list_documents()
        case _, "types":
            return {"types": [{"name": name, "statuses": statuses} for name, statuses in STATUSES.items()]}
        case _, "log":
            return notes(options.file, options.n)
        case _, "set":
            return set_status(options.file, options.status)


if __name__ == "__main__":
    CACHE.mkdir(parents=True, exist_ok=True)
    try:
        printed = run(arguments())
    except ValueError as error:
        sys.exit(str(error))
    if printed is not None:
        print(json.dumps(printed))
