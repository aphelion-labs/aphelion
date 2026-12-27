# Knowledge

The knowledge base is the shared memory of a [project](projects.md): decisions and notes that agents write as they work, linked to each other and to the files and other things they are about. The hub keeps it in its database ([daemon.md](daemon.md#the-database)) with who wrote what, from where and when, and never deletes anything: a decision that changes is replaced by a new one, and both stay on the record (ADR 0006).

Every repository of a project shares the project's knowledge, and nothing outside the project sees it. A repository, or a folder without git, that has joined no project is a project of its own, so the knowledge base works in any folder with nothing set up. It needs no language model, no download and no network.

The boundary between projects protects against what a folder contains and against what an agent asks the hub. It cannot stop an agent that is allowed to run any command as you, because that agent could also read the database file or run `aphelion project join` itself.

Agents reach it through the agent tools of `aphelion mcp`, which make the hub's calls ([The calls](#the-calls)) for the folder their session started in ([agent-tools.md](agent-tools.md)).

## Labels and tags

Every node and every link has a **label**, and a node can have **tags**. The rule:

- **A label is written without `#` and comes from aphelion's fixed list.** aphelion does something with each label (draft ADR 0030).
- **A tag is written with `#` and was made up by an agent.** aphelion does nothing with it but store it and find its words.

For example, a decision about card payments has the label *decision* and the tags `#payments` and `#checkout`:

```
dec-1  decision  Card payments go through Stripe Checkout   #payments #checkout
```

`decision` is on aphelion's list; `#payments` and `#checkout` are words an agent chose.

The labels of nodes:

| Label | What it is | What aphelion does with it |
|---|---|---|
| `decision` | something that was decided | a search can be narrowed to decisions; later, decisions are what a session gets at its start (ADR 0006) |
| `note` | everything else: how something works, something found out, a trap, steps to follow | nothing special; the default |
| `thing` | a file or another name that decisions and notes are about | made by a link, never written; a search returns it only when asked for |

The labels of links:

| Label | What aphelion does with it |
|---|---|
| `replaces` | closes the older node, as `supersede` does |
| `contradicts` | every search shows it with both nodes, in `contradicted_by` |
| `about` | ties a node to a thing; the thing's name becomes searchable, and a search can be narrowed to the nodes about it |
| `depends on` | when the node it rests on is closed, the answer names the nodes that depend on it |
| `related to` | nothing special; the default |

A label that is not on the list is refused with 400. A word of your own goes into the tags. A label joins the list only when aphelion learns to do something with it.

**Tags** are free. They are stored in small letters, without a leading `#` and with a hyphen for a space, so `#Payments`, `payments` and `#payments` are one tag; every answer shows them with `#`. Each tag records who added it and when, so a tag that a second agent adds later carries that agent's name (`POST /kb/tag`). When a call uses a tag that no other node of the project has, the answer lists the project's tags that look alike, with how many nodes have each, so that the agent can use the existing one: `#payment` lists `#payments`. Of many new tags, only the first 5 are looked for, or as many as the call asks for with `similar`.

## Files and other names

A write names what a node is about in two lists, so that the hub never has to guess whether `GET /users` is a path:

- `files` are file paths. A relative path starts at the call's folder. A file in a repository of the project is named by its path in that repository, such as `src/payments/stripe.ts`, so the main folder, a subfolder and every worktree give one name, and two agents writing about one file meet on one thing. A file outside every repository of the project, such as `/etc/nginx/nginx.conf`, is named by its full path.
- `about` holds any other names, such as `Stripe`, `JIRA-123`, `GET /users` or `Ana`. They are taken as they are.

Each thing belongs to a repository: `issue 7` means something else in each repository. A name that two repositories use, such as `JIRA-123`, is therefore one thing in each; a write lists the other one among its similar names, and a search finds the notes of both. Of many new names, only the first 5 are looked for, or as many as the call asks for with `similar`. A name, path, tag or folder that is not valid UTF-8 or holds the character U+FFFD is refused with 400, because it could stand for another one.

## Nothing is deleted

A node is `active` until it is closed, in one of two ways:

- `POST /kb/supersede`, or a write or link with the label `replaces`: a newer node replaces it. It becomes `superseded`.
- `POST /kb/retract`: it was wrong. It becomes `retracted`.

Any agent may close a node, and the record says who did. Closing a node answers with the active nodes that `depend on` it, so that the agent can check them. Nothing is ever deleted or changed in place, and a closed node stays on the record.

Every node and link has two times: when it was true (`valid_from` and `valid_to`) and when the hub learned and unlearned it (`recorded_at` and `expired_at`). Times are UTC RFC 3339 to the second, and `""` is an open end. A write may set `valid_from`, for something that has been true for a while; the hub's clock sets the rest. A search shows what is valid now, or what was valid at a time you name, or everything.

A replacement can also start later: a write may set `valid_from` in the future, for a rule that changes next month. When such a node replaces an old one, the old one becomes `superseded` at once, but its `valid_to` is the start of the new one, so it stays in force until then (draft ADR 0045). Nothing has to run on that day: each search reads the stored times when it runs. A node has one planned replacement at a time. If that replacement is retracted before it starts, the old node is `active` again, with an empty `valid_to` and `expired_at`; the `replaces` link stays on the record with the time of the retract as its `expired_at`, and so does the retraction. A node that has not started cannot itself be replaced: to change a plan, retract the planned node, and then replace the old one by another. To have two future decisions in turn, write the second once the first has started. So of a decision and its replacements a search returns exactly one at every moment, unless somebody retracted the one that held.

## How a search finds words

A search takes one or more phrasings of a question, one `q` each, and finds the decisions and notes of the project that hold their words, in the title, the body, the tags, or the names of the things they are about.

1. Each phrasing is split at spaces, punctuation around a word is dropped, and so are 65 common English words such as `the`, `how` and `with` (draft ADR 0030; the list is in `internal/kb/query.go`).
2. Each word is looked up in steps, and the first step that finds it in a note of the project counts:
   - **whole**: the word itself, also with another English ending (`payment` finds `payments`), without accents, and in any case.
   - **beginning**: the words that begin with it, so `chec` finds `checkout`. In a name of several parts only the last part may be unfinished, as in `clean_resp`.
   - **slip**: the words that are one typing slip away, a letter too many, too few, wrong or swapped with its neighbour, so `paymnts` finds `payments`. A slip in one form of a word finds the others: `paymnt` finds `payments`, `deplyo` finds `deploying` and `deployed`, and `paymnts` finds `payment`. Only a plural `s` is taken off the typed word, because without `-ing` or `-ed` it would often be a slip away from a different word.
   - **parts**: a name that no note holds whole is split into its parts, such as `getUserById` into `get`, `User`, `By` and `Id`, and each part is looked up as a word of its own.
3. Notes that hold all the words come first, then notes that hold some, each group in the order of SQLite's `bm25()`, which ranks rare words and short notes higher.

Names and paths are found by their parts: `getUserById`, `get_user_by_id` and `src/users/get.ts` each hold the word `user`. Text without spaces between words, such as Chinese, Japanese or Thai, is found by any part of it. A looser step never changes a number, so `8081` does not find `8080` and `1.2` does not find `1.27`. A word of one character is only looked up whole, and a word of two gets no slip, because one slip would be half of it.

Every answer says how each word was found (`words`), and each result which words it does not hold (`missing`). When a word was found by a looser step, the answer names the words it used, so a wrong guess, such as `lease` for `leave`, shows. `next` says in plain words what to try next, for example to ask again in other words: one call can hold several phrasings, and a note is placed by its best place in any of them.

Without `count`, an answer holds up to 10 results: the notes that hold all the words first, then notes that hold some. `with_all_words` says how many hold all the words, and `next_start` and `next` say how many more there are and how to get them. With `count`, it holds that many, with no maximum.

When an agent writes a node, the answer lists up to 5 active decisions and notes of the project that share words with it (`similar.nodes`), each with the words they share and the links between the two, so that the agent sees a likely duplicate. Here a word counts only whole: the looser steps would read every word of the project for each word of a long note, and would find wrong words, such as `events` for `even`. The list holds what was there when the write came, so two writes at the same moment do not name each other. Nothing is ever merged.

## The calls

The hub serves these calls on its socket, `$XDG_RUNTIME_DIR/aphelion/hub.sock` ([daemon.md](daemon.md#the-hub)), as JSON over plain HTTP:

| Call | Takes | Answers |
|---|---|---|
| `POST /kb/write` | `label` (else `note`), `title`, `body`, `tags`, `files`, `about`, `links` (each `label`, else `related to`, and `to`, an id), `valid_from`, `similar` (how many similar nodes; else 5) | the node; its links, each with whether its thing is new; the nodes it closed; similar nodes, names and tags |
| `POST /kb/link` | `from`, `label` (else `related to`), and one of `to` (an id), `file` and `name` (only for `about`) | the link; the node it closed, for `replaces`; similar names, for a new thing |
| `POST /kb/tag` | `node`, `tags` | every tag of the node with who added it; similar tags, for new ones |
| `POST /kb/supersede` | `old`, `new` | the closed node, the `replaces` link, and the nodes that depend on it |
| `POST /kb/retract` | `node` | the closed node, the retraction, the nodes that depend on it, and the nodes it reopened |
| `GET /kb/node` | one of `id`, `file` and `name` | the node with every field, who added each tag, how it was closed, and a replacement that has not started |
| `GET /kb/neighbors` | as `/kb/node`, and `label` | every link at the node, each with the node at its other end |
| `GET /kb/search` | `q` (one for each phrasing), `view` (`current`, the default, `as_of` with `at`, or `history`), `label` (several; else `decision` and `note`), `repository`, `file` or `name`, `count`, `start` | the results, each with who wrote it, how each word was found, what the view hid, and what to try next |

Every call takes `folder`, the absolute path of the folder it is made for: it works inside that folder's project. The calls that store something also take `agent`, the agent's name, `session`, its session, and `source`, one of `agent`, `hook` and `import`; only `import` may leave out `session`. The `GET` calls take their parameters in the URL. Ids are a short prefix for the label and a number, such as `dec-1`, `note-4` and `thing-2`.

The hub fills in the rest of the provenance itself: the machine, the repository, and the branch and commit of the folder's own git directory, which it reads without running git. Everything that a call stores carries them. A title and a body may hold any character, such as the output of a program. The hub answers names and text as they are stored; a program that prints them should clean them of terminal control characters first.

A request may have up to 10 MB (10,485,760 bytes). Reading never waits for writing: a search answers while a large write goes on, and finds what was written before the search began. Writes wait for each other. A call whose client closes the connection stops, and stores nothing unless it had stored everything already.

Two limits are known and accepted for now:

- A write of the largest size, 10 MB, can make other writes wait for up to about a minute. Reading and searching do not wait for it.
- One absurdly long word in a search keeps one processor busy for seconds, and that search cannot be stopped while it does. The searches of others are not slowed down.

The examples run one after the other, from two repositories that have joined the project `shop` ([projects.md](projects.md)): `shop-api` and `shop-web`. The first answer is shown in full. The others leave out `provenance` and the four times, which every node, link, tag and retraction carries.

### Write

An agent in `shop-api` records a decision about two things, a file and a name:

```sh
curl --unix-socket "$XDG_RUNTIME_DIR/aphelion/hub.sock" -d '{"folder": "/home/ana/code/shop-api", "agent": "claude-code", "session": "s-41", "source": "agent", "label": "decision", "title": "Card payments go through Stripe Checkout", "body": "We send the customer to Stripe Checkout and never see card numbers.", "tags": ["#payments", "#checkout"], "files": ["src/payments/stripe.ts"], "about": ["Stripe"]}' http://hub/kb/write
```

```json
{
  "node": {
    "id": "dec-1", "label": "decision", "title": "Card payments go through Stripe Checkout",
    "body": "We send the customer to Stripe Checkout and never see card numbers.",
    "tags": ["#payments", "#checkout"], "repository": "shop-api", "status": "active",
    "valid_from": "2026-12-26T09:14:02Z", "valid_to": "", "recorded_at": "2026-12-26T09:14:02Z", "expired_at": "",
    "provenance": {"agent": "claude-code", "session": "s-41", "machine": "ana-laptop", "repository": "shop-api",
                   "branch": "main", "commit": "4b825dc642cb6eb9a060e54bf8d69288fbee4904", "source": "agent"}
  },
  "links": [
    {"from": "dec-1", "label": "about", "to": "thing-2",
     "valid_from": "2026-12-26T09:14:02Z", "valid_to": "", "recorded_at": "2026-12-26T09:14:02Z", "expired_at": "",
     "provenance": {"agent": "claude-code", "session": "s-41", "machine": "ana-laptop", "repository": "shop-api",
                    "branch": "main", "commit": "4b825dc642cb6eb9a060e54bf8d69288fbee4904", "source": "agent"},
     "other": {"id": "thing-2", "label": "thing", "name": "src/payments/stripe.ts", "file": true, "repository": "shop-api", "status": "active"},
     "created": true},
    {"from": "dec-1", "label": "about", "to": "thing-3",
     "valid_from": "2026-12-26T09:14:02Z", "valid_to": "", "recorded_at": "2026-12-26T09:14:02Z", "expired_at": "",
     "provenance": {"agent": "claude-code", "session": "s-41", "machine": "ana-laptop", "repository": "shop-api",
                    "branch": "main", "commit": "4b825dc642cb6eb9a060e54bf8d69288fbee4904", "source": "agent"},
     "other": {"id": "thing-3", "label": "thing", "name": "Stripe", "repository": "shop-api", "status": "active"},
     "created": true}
  ],
  "closed": [],
  "similar": {"nodes": [], "names": [], "tags": []}
}
```

An agent in `shop-web` writes a note that depends on the decision. The answer lists the decision as a similar node, with the words they share and the link between them:

```sh
curl --unix-socket "$XDG_RUNTIME_DIR/aphelion/hub.sock" -d '{"folder": "/home/ana/code/shop-web", "agent": "codex", "session": "s-7", "source": "agent", "title": "The checkout page redirects to Stripe", "body": "After paying, the customer comes back to /checkout/done.", "tags": ["#checkout"], "files": ["src/pages/checkout.tsx"], "links": [{"label": "depends on", "to": "dec-1"}]}' http://hub/kb/write
```

```json
{
  "node": {"id": "note-4", "label": "note", "title": "The checkout page redirects to Stripe",
           "body": "After paying, the customer comes back to /checkout/done.", "tags": ["#checkout"],
           "repository": "shop-web", "status": "active"},
  "links": [
    {"from": "note-4", "label": "about", "to": "thing-5",
     "other": {"id": "thing-5", "label": "thing", "name": "src/pages/checkout.tsx", "file": true, "repository": "shop-web", "status": "active"},
     "created": true},
    {"from": "note-4", "label": "depends on", "to": "dec-1",
     "other": {"id": "dec-1", "label": "decision", "title": "Card payments go through Stripe Checkout", "repository": "shop-api", "status": "active"}}
  ],
  "closed": [],
  "similar": {
    "nodes": [
      {"id": "dec-1", "label": "decision", "title": "Card payments go through Stripe Checkout", "repository": "shop-api", "status": "active",
       "shared": ["checkout", "Stripe", "customer"], "links": ["depends on"]}
    ],
    "names": [],
    "tags": []
  }
}
```

### Link

The note is also about Stripe. From `shop-web` that is a new thing, because each thing belongs to a repository, and the answer lists the names of the project that look alike:

```sh
curl --unix-socket "$XDG_RUNTIME_DIR/aphelion/hub.sock" -d '{"folder": "/home/ana/code/shop-web", "agent": "codex", "session": "s-7", "source": "agent", "from": "note-4", "label": "about", "name": "Stripe"}' http://hub/kb/link
```

```json
{
  "link": {"from": "note-4", "label": "about", "to": "thing-6",
           "other": {"id": "thing-6", "label": "thing", "name": "Stripe", "repository": "shop-web", "status": "active"},
           "created": true},
  "similar": {
    "nodes": [],
    "names": [
      {"id": "thing-3", "label": "thing", "name": "Stripe", "repository": "shop-api", "status": "active"},
      {"id": "thing-2", "label": "thing", "name": "src/payments/stripe.ts", "file": true, "repository": "shop-api", "status": "active"}
    ],
    "tags": []
  }
}
```

### Tag

Another agent adds a tag to the note. The answer shows every tag with who added it, and the tag of the project that looks like the new one:

```sh
curl --unix-socket "$XDG_RUNTIME_DIR/aphelion/hub.sock" -d '{"folder": "/home/ana/code/shop-web", "agent": "claude-code", "session": "s-9", "source": "agent", "node": "note-4", "tags": ["#payment"]}' http://hub/kb/tag
```

```json
{
  "node": "note-4",
  "tags": [
    {"tag": "#checkout", "recorded_at": "2026-12-26T09:15:40Z",
     "provenance": {"agent": "codex", "session": "s-7", "machine": "ana-laptop", "repository": "shop-web",
                    "branch": "main", "commit": "9fceb02d0ae598e95dc970b74767f19372d61af8", "source": "agent"}},
    {"tag": "#payment", "recorded_at": "2026-12-26T09:17:12Z",
     "provenance": {"agent": "claude-code", "session": "s-9", "machine": "ana-laptop", "repository": "shop-web",
                    "branch": "main", "commit": "9fceb02d0ae598e95dc970b74767f19372d61af8", "source": "agent"}}
  ],
  "similar": {"nodes": [], "names": [], "tags": [{"tag": "#payments", "nodes": 1}]}
}
```

### Get a node

`GET /kb/node` returns one node of the project, whatever its status, with who added each tag, what superseded it (`superseded_by`) and its `retraction`. A thing can also be named by `file` or `name`, as in a write, but is never created by it. A node with a replacement that has not started also has `replacement` and `notice`, and that replacement has `replaces` and `notice`, as in a search ([Supersede](#supersede)).

```sh
curl --unix-socket "$XDG_RUNTIME_DIR/aphelion/hub.sock" -G http://hub/kb/node --data-urlencode 'folder=/home/ana/code/shop-web' --data-urlencode 'id=dec-1'
```

```json
{
  "node": {"id": "dec-1", "label": "decision", "title": "Card payments go through Stripe Checkout",
           "body": "We send the customer to Stripe Checkout and never see card numbers.",
           "tags": ["#payments", "#checkout"], "repository": "shop-api", "status": "active"},
  "tagged": [{"tag": "#payments"}, {"tag": "#checkout"}]
}
```

### Neighbors

`GET /kb/neighbors` lists every link at a node, in both directions, each with the node at its other end; `label` keeps only the links with that label. The times of a `replaces` link say what became of the replacement: its `valid_from` is when the new node takes over, so a time that lies ahead is a plan, and an `expired_at` is when that plan was retracted, so it never happened.

```sh
curl --unix-socket "$XDG_RUNTIME_DIR/aphelion/hub.sock" -G http://hub/kb/neighbors --data-urlencode 'folder=/home/ana/code/shop-web' --data-urlencode 'id=dec-1'
```

```json
{
  "node": {"id": "dec-1", "label": "decision", "title": "Card payments go through Stripe Checkout", "repository": "shop-api", "status": "active"},
  "links": [
    {"from": "dec-1", "label": "about", "to": "thing-2",
     "other": {"id": "thing-2", "label": "thing", "name": "src/payments/stripe.ts", "file": true, "repository": "shop-api", "status": "active"}},
    {"from": "dec-1", "label": "about", "to": "thing-3",
     "other": {"id": "thing-3", "label": "thing", "name": "Stripe", "repository": "shop-api", "status": "active"}},
    {"from": "note-4", "label": "depends on", "to": "dec-1",
     "other": {"id": "note-4", "label": "note", "title": "The checkout page redirects to Stripe", "repository": "shop-web", "status": "active"}}
  ]
}
```

### Search

A search in two phrasings, one with a slip. No note holds `paymnts`, so it was found by a slip, and the answer says which word it used instead. Both notes hold all the words of a phrasing, and `missing` is empty:

```sh
curl --unix-socket "$XDG_RUNTIME_DIR/aphelion/hub.sock" -G http://hub/kb/search --data-urlencode 'folder=/home/ana/code/shop-web' --data-urlencode 'q=stripe paymnts' --data-urlencode 'q=card checkout'
```

```json
{
  "project": "shop",
  "matches": 2, "with_all_words": 2,
  "results": [
    {"id": "dec-1", "label": "decision", "tags": ["#payments", "#checkout"], "repository": "shop-api",
     "title": "Card payments go through Stripe Checkout", "body": "We send the customer to Stripe Checkout and never see card numbers.",
     "written_by": {"agent": "claude-code", "session": "s-41", "at": "2026-12-26T09:14:02Z"},
     "about": [{"id": "thing-2", "name": "src/payments/stripe.ts"}, {"id": "thing-3", "name": "Stripe"}],
     "missing": [], "contradicted_by": []},
    {"id": "note-4", "label": "note", "tags": ["#checkout", "#payment"], "repository": "shop-web",
     "title": "The checkout page redirects to Stripe", "body": "After paying, the customer comes back to /checkout/done.",
     "written_by": {"agent": "codex", "session": "s-7", "at": "2026-12-26T09:15:40Z"},
     "about": [{"id": "thing-5", "name": "src/pages/checkout.tsx"}, {"id": "thing-6", "name": "Stripe"}],
     "missing": [], "contradicted_by": []}
  ],
  "words": [
    {"q": "stripe paymnts", "words": [{"word": "stripe", "found": "whole"}, {"word": "paymnts", "found": "slip", "as": ["payments"]}]},
    {"q": "card checkout", "words": [{"word": "card", "found": "whole"}, {"word": "checkout", "found": "whole"}]}
  ],
  "hidden": {"matches": 0, "results": []},
  "next": []
}
```

Each result, and each node listed under `hidden`, says who wrote it in `written_by`: the `agent`, its `session` and `at`, when the hub recorded it. A node stored without a session, as an `import` may be, has no `session` there. `GET /kb/node` has the whole provenance. A word that no note holds is `"found": "none"`, and a common word `"found": "common"`. When there are more results than the answer holds, it also has `next_start`, the place to ask for with `start`. When a filter left out matches, `next` says how many and in which repositories. `things` names the things that `file` or `name` stood for. A node whose replacement has not started carries `replacement`, that replacement carries `replaces`, and the answer then starts with `notice` ([Supersede](#supersede)).

### Supersede

A new decision replaces the old one. First the new decision is written; the old one is the most similar node:

```sh
curl --unix-socket "$XDG_RUNTIME_DIR/aphelion/hub.sock" -d '{"folder": "/home/ana/code/shop-api", "agent": "claude-code", "session": "s-43", "source": "agent", "label": "decision", "title": "Card payments go through Adyen", "body": "Adyen takes over from Stripe on 1 March.", "tags": ["#payments"]}' http://hub/kb/write
```

```json
{
  "node": {"id": "dec-7", "label": "decision", "title": "Card payments go through Adyen",
           "body": "Adyen takes over from Stripe on 1 March.", "tags": ["#payments"], "repository": "shop-api", "status": "active"},
  "links": [],
  "closed": [],
  "similar": {
    "nodes": [
      {"id": "dec-1", "label": "decision", "title": "Card payments go through Stripe Checkout", "repository": "shop-api", "status": "active",
       "shared": ["Card", "payments", "go", "through", "Stripe"], "links": []},
      {"id": "note-4", "label": "note", "title": "The checkout page redirects to Stripe", "repository": "shop-web", "status": "active",
       "shared": ["payments", "Stripe"], "links": []}
    ],
    "names": [],
    "tags": []
  }
}
```

Then it supersedes the old one. The answer names the note that depends on the closed decision, so that the agent can check it:

```sh
curl --unix-socket "$XDG_RUNTIME_DIR/aphelion/hub.sock" -d '{"folder": "/home/ana/code/shop-api", "agent": "claude-code", "session": "s-43", "source": "agent", "old": "dec-1", "new": "dec-7"}' http://hub/kb/supersede
```

```json
{
  "node": {"id": "dec-1", "label": "decision", "title": "Card payments go through Stripe Checkout",
           "body": "We send the customer to Stripe Checkout and never see card numbers.",
           "tags": ["#payments", "#checkout"], "repository": "shop-api", "status": "superseded"},
  "link": {"from": "dec-7", "label": "replaces", "to": "dec-1"},
  "dependents": [
    {"id": "note-4", "label": "note", "title": "The checkout page redirects to Stripe", "repository": "shop-web", "status": "active"}
  ]
}
```

A write with a link `{"label": "replaces", "to": "dec-1"}` does both in one call. A search now leaves the old decision out of its results and lists it under `hidden`, with the reason `superseded`. The view `history` returns it, marked with what superseded it:

```sh
curl --unix-socket "$XDG_RUNTIME_DIR/aphelion/hub.sock" -G http://hub/kb/search --data-urlencode 'folder=/home/ana/code/shop-web' --data-urlencode 'q=card payments' --data-urlencode 'label=decision' --data-urlencode 'view=history'
```

```json
{
  "project": "shop",
  "matches": 2, "with_all_words": 2,
  "results": [
    {"id": "dec-1", "label": "decision", "tags": ["#payments", "#checkout"], "repository": "shop-api",
     "title": "Card payments go through Stripe Checkout", "body": "We send the customer to Stripe Checkout and never see card numbers.",
     "written_by": {"agent": "claude-code", "session": "s-41", "at": "2026-12-26T09:14:02Z"},
     "about": [{"id": "thing-2", "name": "src/payments/stripe.ts"}, {"id": "thing-3", "name": "Stripe"}],
     "missing": [], "contradicted_by": [],
     "superseded_by": {"node": {"id": "dec-7", "label": "decision", "title": "Card payments go through Adyen", "repository": "shop-api", "status": "active"},
                       "at": "2026-12-26T09:20:31Z"}},
    {"id": "dec-7", "label": "decision", "tags": ["#payments"], "repository": "shop-api",
     "title": "Card payments go through Adyen", "body": "Adyen takes over from Stripe on 1 March.",
     "written_by": {"agent": "claude-code", "session": "s-43", "at": "2026-12-26T09:19:48Z"},
     "about": [], "missing": [], "contradicted_by": []}
  ],
  "words": [
    {"q": "card payments", "words": [{"word": "card", "found": "whole"}, {"word": "payments", "found": "whole"}]}
  ],
  "hidden": {"matches": 0, "results": []},
  "next": ["The filter label decision left out 1 node that matches, in shop-web (1); the search covers it without the filter."]
}
```

The view `as_of` with `at`, a time in RFC 3339, shows what was valid then, as the hub knew it then.

When the new decision starts later, as Adyen would on 1 March if `dec-7` had `"valid_from": "2027-03-01T00:00:00Z"`, a search until then returns the old decision and lists the new one under `hidden` as `not yet valid`; from 1 March on it returns the new one and hides the old one as `superseded`. `as_of` does the same for the time you name. Until the start, both carry the plan, in every view and in `GET /kb/node`:

- The old decision has `replacement`: the node that replaces it, as `{"id", "label", "title", "repository", "status"}` under `node`, and `from`, when that node starts. If that node's repository has left the project, `replacement` holds only `from` and a `note` that the node is no longer in the project.
- The new decision has `replaces`: the same for each node it replaces from a later time.
- The answer starts with `notice`, one line for each such pair, written by the hub and never stored:

  `dec-1 "Card payments go through Stripe Checkout" is replaced by dec-7 "Card payments go through Adyen" on 2027-03-01. Until then dec-1 holds, so do not build dec-7 early. If what you make is still used on or after 2027-03-01, make it right for dec-7 as well, and tell your user about the change.`

  A title in it stands between quotes, with every quote, backslash, line break and character that a reader cannot see written as an escape such as `\"`, `\n` or `\u200b`, so a title can neither end the line nor hide text in it. Letters of any language and emoji stay as they are; a selector or joiner inside an emoji stands beside it as its escape, such as `\ufe0f`. The time is the date alone when it is midnight UTC.

After the start, and for a replacement whose `valid_from` was already past, none of the three is there. While the old decision waits for its replacement it is `superseded`, so it can be neither superseded again nor retracted: the 409 names the planned replacement and when it starts, and says to retract that one first. The planned replacement cannot be superseded before it starts: the 409 says to retract it, which leaves the old decision in force, and then to replace the old decision. A node that is not `active` cannot replace another one either.

### Retract

A note that was wrong is retracted. The answer records who retracted it:

```sh
curl --unix-socket "$XDG_RUNTIME_DIR/aphelion/hub.sock" -d '{"folder": "/home/ana/code/shop-web", "agent": "codex", "session": "s-8", "source": "agent", "node": "note-4"}' http://hub/kb/retract
```

```json
{
  "node": {"id": "note-4", "label": "note", "title": "The checkout page redirects to Stripe",
           "body": "After paying, the customer comes back to /checkout/done.", "tags": ["#checkout", "#payment"],
           "repository": "shop-web", "status": "retracted"},
  "retraction": {"recorded_at": "2026-12-26T09:22:05Z",
                 "provenance": {"agent": "codex", "session": "s-8", "machine": "ana-laptop", "repository": "shop-web",
                                "branch": "main", "commit": "9fceb02d0ae598e95dc970b74767f19372d61af8", "source": "agent"}},
  "dependents": []
}
```

A node that is retracted before its `valid_from` never held, so each node it was to replace is `active` again, and the answer lists them under `reopened`. Retracting a node after its start changes no other node: a wrong replacement is then fixed by a new decision.

### Errors

A refused call stores nothing and answers `{"error": "..."}` with a status:

| Status | When |
|---|---|
| 400 | invalid input, such as a body that is not JSON, a missing title, folder, agent or session, a label that is not on the list, or a name that is not valid UTF-8 |
| 404 | a node that does not exist, or is in another project |
| 409 | a conflict with what is stored, such as a link that exists already, a node that is closed already, a closed node as the replacement, a second replacement while one has not started, or the replacement of a node that has not started |
| 413 | a request of more than 10 MB |
| 503 | the daemon cannot use its database; the error is its message ([daemon.md](daemon.md#the-database)), which says that knowledge is off and what to do, followed by `Nothing was read or saved. Tell your user.` |

For example, 400:

```sh
curl --unix-socket "$XDG_RUNTIME_DIR/aphelion/hub.sock" -d '{"folder": "/home/ana/code/shop-web", "agent": "codex", "session": "s-8", "source": "agent", "body": "No title here."}' http://hub/kb/write
```

```json
{"error": "title is missing: give the node a title. Nothing was saved."}
```

404:

```sh
curl --unix-socket "$XDG_RUNTIME_DIR/aphelion/hub.sock" -G http://hub/kb/node --data-urlencode 'folder=/home/ana/code/shop-web' --data-urlencode 'id=note-99'
```

```json
{"error": "there is no node note-99."}
```

409:

```sh
curl --unix-socket "$XDG_RUNTIME_DIR/aphelion/hub.sock" -d '{"folder": "/home/ana/code/shop-web", "agent": "codex", "session": "s-8", "source": "agent", "node": "note-4"}' http://hub/kb/retract
```

```json
{"error": "note-4 is retracted already, so it cannot be retracted. Nothing was changed."}
```
