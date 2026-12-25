# Design

## Context

See proposal.md for why. The hub (#2) runs inside `aphelion daemon`, keeps session state in memory, and serves plain HTTP on `$XDG_RUNTIME_DIR/aphelion/hub.sock`, which only the user's own account can open (ADR 0017, ADR 0018). Without `XDG_RUNTIME_DIR` the hub is off. There is no database yet: ADR 0018 says it arrives with the first feature that must keep data, and that is this one.

ADR 0006 fixes the shape: one SQLite database owned by the hub through `modernc.org/sqlite`, nodes and links written by agents, provenance on every row, two time axes with nothing deleted, and a duplicate report on write instead of a merge. PoC 03 (`~/DEV/aphelion-poc/03-knowledge-graph/`) built it as a command-line tool. This change ports its write path and its views. Labels, projects and search are new.

The owner decided every open question of the first version on 2026-12-25 (issue #3, comments of that day). ADR 0033, general purpose, applies: no git, git host, ticket system or naming rule is assumed.

Words used here: a **node** is a decision, a note or a thing. A **link** is what ADR 0006 calls an edge.

## Goals / Non-Goals

**Goals:**

- An agent finds a note although it does not know how the note is worded, and always learns how good the match is.
- Repositories that belong together share their knowledge, and nothing else does.
- Every acceptance criterion of issue #3 testable through the hub's socket.
- No tuned number in the search (see "Numbers").

**Non-Goals:**

- Search by meaning, vectors, fusion with other lists, and walking along links: #4. "Room for later tickets" says what this change leaves open for it.
- Agent tools and the size of their answers (#7), hook delivery into sessions, GitHub import, and the harness of ADR 0006 that compares ways to search.
- Sharing the knowledge base between machines (#55).
- Editing a node's text. A fact that changes is superseded by a new node (ADR 0006).

## Owner decisions

All answered on 2026-12-25 (issue #3).

| # | Decision | Options | Owner's answer |
|---|---|---|---|
| 1 | Where the database file is | (a) `$XDG_DATA_HOME/aphelion/hub.db`, else `~/.local/share/aphelion/hub.db`; (b) the same under `$XDG_STATE_HOME`; (c) a file in each repository; (d) a required flag | **(a)** |
| 2 | Who may read it | (a) the user's own account only: directory 0700, file 0600; (b) the umask's defaults; (c) a group | **(a)** |
| 3 | How the schema changes | (a) numbered SQL files in the binary, tracked by `PRAGMA user_version`; (b) a migration library; (c) `CREATE … IF NOT EXISTS` only | **(a)** |
| 4 | What one knowledge base covers | (a) one repository; (b) everything on the hub; (c) a project of one or more repositories | **(c)**, grouped with one command in each repository, kept by the hub and never by a file in a repository. A repository that is in no project is a project of its own. Links carry their repository by themselves |
| 5 | Names in links | (a) drop a leading `./` and `#`; (b) a rule for each sort of name, with issues as numbers; (c) tidy file paths only | **(c)**. Every other name is accepted as it is. No ticket field |
| 6 | Who may supersede or retract | (a) any agent, recorded; (b) only the writer; (c) only a person | **(a)** |
| 7 | Labels | (a) PoC 03's eight kinds and ten edge types; (b) the longer list of the research sketch; (c) a short fixed list beside free tags | **(c)**. Nodes: *decision*, *thing*, *note*. Links: *replaces*, *contradicts*, *about*, *depends on*, *related to*. Tags are a field of their own and are shown with `#` |
| 8 | Number of results | (a) 10 for a search and 5 similar nodes on a write unless the call asks; (b) one number for both; (c) no default | **(a)**, with any number on request, no maximum in the hub, and pages. The size limit belongs to the agent's tool (#7) |
| 9 | Common words | (a) keep them in the query; (b) leave out a list of English words; (c) a minimum score | **(b)** |
| 10 | How words are matched | (a) whole words only, any of them counts (first version); (b) trigrams, or letters in order as in a fuzzy finder; (c) each word in steps, notes with all words first; (d) (c) and search by meaning at once | **(c)** in this ticket, search by meaning on the user's own machine in #4 right after |
| 11 | A broken or newer database | (a) the daemon refuses to start; (b) only knowledge is off, with a strong message | **(b)** |

## Decisions

### D1. The hub's database (draft ADR 0028)

One SQLite file holds the data of every feature that stores data. The daemon opens it once the hub's socket is up. It applies the missing migrations before the hub serves the first call that needs the data.

One connection does all reads and writes. Only the hub opens the file, so no busy timeout is needed, and each write's ids and things are free of races without extra locking. The connection turns on foreign keys and the WAL journal.

**When the file cannot be used**, the daemon keeps a "knowledge is off" state with the reason instead of a database, and every handler that needs data answers 503 from it. The reasons: the place cannot be opened or created, `PRAGMA quick_check` finds damage, `user_version` is newer than the binary knows, a migration fails, or a later call gets SQLite's "malformed" or "not a database" error. The damage check and the version check come before anything is written, the journal mode included. Knowledge stays off until the daemon starts again. The message, on standard error and in every answer:

```
KNOWLEDGE IS OFF. The database /home/ana/.local/share/aphelion/hub.db was written by a newer
aphelion (schema 3, this one knows up to 2). Notes can neither be saved nor searched. Update
aphelion, or move the file away to start with an empty one, then restart the daemon. The notes
in the file were not changed.
```

An answer to a call ends with: `Nothing was read or saved. Tell your user.` Checked on 2026-12-25 with `modernc.org/sqlite` v1.60.1: `quick_check` reports overwritten pages, and a text file fails with "file is not a database (26)".

`modernc.org/sqlite` needs the exact `modernc.org/libc` version that it names, or it can fail at run time. Dependabot already moves the two together; `make check` fails when they differ.

### D2. Projects and repositories (draft ADR 0029)

One table is enough: each row is a folder that the hub knows, with its project and its repository name. A project exists as long as a row names it. Every node carries the row it was written from. So joining or leaving a project changes one field of one row, no node changes, and the notes come along.

**How a folder is recognised.** The hub follows symbolic links, then asks git with the variables `GIT_DIR` and `GIT_WORK_TREE` removed, as argument lists without a shell:

1. `git -C <folder> rev-parse --show-toplevel` gives the top. No git, or no git program: the folder stands for itself.
2. The call's folder must be the top or below it. If not, the folder stands for itself.
3. `git -C <folder> worktree list --porcelain`: if the top is on the list, the repository is the first entry, its main working folder. If not, the top stands for itself.

Steps 2 and 3 are there because git believes what a folder says. Tried on 2026-12-25 with git 2.53: a folder with a hand-written `.git` file that points at another repository, and one whose git config sets `core.worktree` to it, are both reported as part of that repository. Step 3 stops the first and step 2 the second. A submodule, or a repository whose git directory is kept elsewhere, is not on its own list and is recognised by its own top, which is right.

The remote address is not used. It is missing in many repositories, differs between forks and clones of one project, and is a line in a file of the folder. The price: a second clone and a moved folder have to be joined by the command. `--as <name>` covers both, and also two different folders with the same name.

```
$ cd ~/code/shop-web && aphelion project join shop
Created project shop. It holds 1 repository:
  shop-web   /home/ana/code/shop-web

$ cd ~/code/shop-api && aphelion project join shop
Joined project shop. It now holds 2 repositories:
  shop-api   /home/ana/code/shop-api
  shop-web   /home/ana/code/shop-web
Agents in these folders now share their notes.
```

Two rows may have the same project and name: then they are copies of one repository. When the hub looks for a thing it looks in all of them and takes the oldest, so nothing is merged when a copy joins.

A folder without git stands only for itself, not for its subfolders. Otherwise one session in the home folder would give every folder below it, downloads included, the same knowledge.

### D3. Names in links

A write takes `files` and `about` as two lists, so the hub never has to guess whether `GET /users` is a path. Both make *about* links to things.

For a file, the hub joins a relative path to the call's folder, cleans it, and then takes the first that fits:

1. The nearest folder of the path that exists is recognised as in D2 and is in a repository of the project: the thing belongs to that repository, and its name is the path from the top. This covers worktrees and repositories inside others.
2. The path lies below the folder of a repository of the project, the longest such folder first: the same. This covers the subfolders of a folder without git, and folders that are gone.
3. Otherwise the name is the full path and the thing belongs to the call's repository, so that a note about `/etc/nginx/nginx.conf` works.

Everything carries its repository, not only files: `issue 7` means something else in each repository. A name that is meant for the whole project, such as `JIRA-123`, therefore becomes one thing in each repository that uses it. The similar names in the answer show the other one, and a search finds the notes of both.

### D4. Labels and tags (draft ADR 0030)

A label is on the fixed list only if aphelion does something with it:

| Label | What aphelion does with it |
|---|---|
| *decision* | search can be narrowed to it; later, decisions are what a session gets at its start (ADR 0006) |
| *note* | the default; also stands for "no special behaviour" |
| *thing* | created by a link, met by several notes, never a result unless asked for |
| *replaces* | closes the older node |
| *contradicts* | shown with both nodes in every search |
| *about* | ties to a thing; its name becomes searchable; search can be narrowed to it |
| *depends on* | named when the node it rests on is closed |
| *related to* | the default for links |

The hub checks the lists, not a SQL `CHECK`, which SQLite cannot change without rebuilding the table. The list is one place in the code and points to ADR 0030.

**Is the list complete?** It was tried on 101 notes: the 41 of the search experiment and 60 new ones about a website, a game, a sleep study, the servers of an office and a street festival without any software (`~/DEV/aphelion-poc/08-knowledge-search/label_notes.txt`, 2026-12-25). One agent wrote and labelled them, so this is a hint and not proof.

| Notes (101) | | Links (158) | |
|---|---|---|---|
| *decision* | 31 | *about* | 125 |
| *note* | 70 | *depends on* | 14 |
| | | *related to* | 12 |
| | | *contradicts* | 5 |
| | | *replaces* | 2 |

The *about* links lead to 93 things, of which 45 are files. The other 48 are people, places, routes, tickets, topics and machines, so free names are needed.

What only fits the defaults:

| Only *note* (70) | | Only *related to* (12) | |
|---|---|---|---|
| how something works | 24 | same subject | 4 |
| something found out | 19 | answers a question | 3 |
| a trap and how to avoid it | 16 | asks about it | 2 |
| steps to follow | 4 | an exception to it | 1 |
| an open question | 4 | a problem with it | 1 |
| something to do | 3 | confirms it | 1 |

- The three large groups are read and searched in the same way, so a label would change nothing. They stay *note*.
- "To do" would make aphelion a task list, which it is not (ADR 0033).
- **One candidate: the open question** (4 notes, and 5 of the 12 *related to* links). aphelion could show which questions nobody has answered. It has no such feature, so by the rule above there is no label. Until then, `#question` does it.
- Every label on the list was used. The festival, with no software in it, needed all of them but *replaces*.

Result: the list stays as the owner gave it. A ticket that builds such a behaviour adds the label to the list in the code and to ADR 0030; the database needs no migration for it.

**Tags.** Each tag is a row with its own provenance. `tag` adds tags to a node that exists. Without it, "each tag records who added it" would always name the writer, and an agent that is shown `#auth` after it wrote `#authentication` could not act on it.

### D5. Search (draft ADR 0030)

**What is indexed.** One FTS5 table, tokenizer `porter unicode61 remove_diacritics 2`, with the columns title, body, tags and one hidden column. The tokenizer already splits at `_`, `/`, `.` and `-`, removes accents and removes English endings. The hidden column adds what it misses:

- the names of the things the node is about;
- the parts of names in camel case (`getUserById` → `get User By Id`), from the title, body, tags and things;
- for scripts without spaces, every pair of neighbouring characters and the last character of each run (`检索结果` → `检索 索结 结果 果`), so that one character is found as the beginning of a pair. The scripts are Han, Hiragana, Katakana, Thai, Lao, Khmer and Myanmar: those that UAX #29, section 4, and UAX #14, class SA, name as scripts without spaces and that Go's `unicode` package has as tables. A change between such a script and another one also separates words, so `API` is found in `APIの設計`.

Beside it, a plain table `words` holds every different word of a repository's nodes, folded but with its ending. Nothing is ever deleted, so it only grows. The endings matter: the index holds `connect` for `connection`, and a slip or a beginning has to be compared with the word itself. Words are folded by SQLite's own tokenizer, by way of a temporary FTS5 table and `fts5vocab`, so that the query and the notes are always treated alike and no Unicode library is added. Checked in `modernc.org/sqlite` v1.60.1 on 2026-12-25.

The write transaction fills the index and `words`, and so do `link` and `tag` when they add a name or a tag. PoC 03 used triggers, but SQL cannot build the hidden column.

**How a query runs,** for each phrasing:

1. Split at white space, trim punctuation, drop repeated words. Drop common words; for this comparison an ending with an apostrophe is cut off (`what's`, `doesn't`).
2. For each word, take the first step that finds something in the project:
   - *whole*: the word as a quoted FTS5 phrase, or its camel-case parts as a phrase, or its pairs of characters as a phrase.
   - *beginning*: the words in `words` that begin with it. In a name of several parts only the last part may be unfinished (`clean_resp`).
   - *slip*: the words in `words` that are one insertion, omission, substitution or swap of neighbours away (Damerau 1964).
   - *parts*: its parts take its place as words of the query, each looked up by the steps above.
   The words found by a looser step are looked up as whole words, so everything ends in one FTS5 query.
3. All words joined with AND give the nodes that hold all of them, all words joined with OR the rest. Both are ordered by `bm25()` with the default weight of 1 for every column, then by id.
4. View and filters are applied, and matches that only one of them left out are counted for the suggestions.

**Several phrasings** are merged by a node's best place in any of the lists, then its next best, and so on. The usual formula (reciprocal rank fusion) needs a constant, k = 60, and did no better in the experiment.

**Similar nodes on a write** use the same query from the new node's title, body, tags and names, with any word counting.

**One slip and short words.** The rule is derived, not chosen: in a word of two characters one slip is half of the word, so what is left does not say which word was meant. From three characters on, more of the word is right than wrong. As a check, unrelated dictionary words were compared with the 772 different words of the experiment's notes. Of those with two letters 96% were one slip away from some word, with three 78%, four 41%, five 16%, six 5%. So a slip on a word of three or four letters is often a different word, and that is why the answer always names it. Elasticsearch's default, `AUTO`, also allows no slip below three characters.

**Numbers.** `8081` is not a typo for `8080`, and `1.2` is not the beginning of `1.27`. A looser step never touches digits.

**What it finds.** The rules were tried as a script on the experiment's 41 notes and 43 questions (`steps.py`, `run_steps.py` and `check_scenarios.py` in `~/DEV/aphelion-poc/08-knowledge-search/`, 2026-12-25):

| | Right note among the first 3 |
|---|---|
| Whole words only (first version of this change) | 30 of 43 |
| These rules | 38 of 43 |
| The 8 questions worded differently from the note, asked once | 3 of 8 |
| The same 8, in three wordings each | 8 of 8 |

For 32 questions some note held all the words, and a right note was among those every time. That is why an answer without an asked-for number stops after the notes with all the words. Notes, questions and wordings come from one agent, so this is a hint and not proof. On 300 public programmer questions the experiment found the right post in 44% of cases with either word search; that gap is what #4 is for.

**Common words** (65, the list of PoC 03): a an and are as at be but by can do does for from has have how if in into is it its may no not of on only or so than that the their then there these this to was we were what when where which while who why will with without you your our any all also use used using via vs per. PoC 03 also dropped every word of one letter. That is not taken over, because `R` and `C` are names and one Chinese character is a word.

### D6. Time

Times are stored as UTC RFC 3339 text to the second, as in PoC 03, so that text order is time order. The API accepts RFC 3339 with any offset and converts it. The hub's clock sets `recorded_at` and `expired_at`; a caller may set only `valid_from`. Tests inject the clock, which is how the PoC 03 demo data, written over September and October 2026, is replayed.

Supersede sets the old node's `valid_to` to the new node's `valid_from`, or to the time of the call when that is not later than the old node's `valid_from`, so an interval never ends before it starts. No call in this change closes a link, so a link's `valid_to` and `expired_at` stay empty; its `valid_from` is its `recorded_at`.

### D7. API

JSON over the existing socket in the hub's style: plain HTTP, the standard library, no new listener (ADR 0017). Every call takes `folder`. Calls that store something also take `agent`, `session` and `source`. Requests have no size limit, because only the user's own account can connect.

| Call | Takes | Answers |
|---|---|---|
| `POST /kb/write` | `label` (else *note*), `title`, `body`, `tags`, `files`, `about`, `links` (`label`, `to`), `valid_from`, `similar` | the node; its links, each with whether the thing is new; similar nodes, names and tags; for *replaces*, the closed node and what depends on it |
| `POST /kb/link` | `from`, `label`, and `to`, `file` or `name` | the link; for *replaces*, as supersede; for a new thing, similar names |
| `POST /kb/tag` | `node`, `tags` | the node's tags; similar tags for new ones |
| `POST /kb/supersede` | `old`, `new` | the closed node, the link, and what depends on the closed node |
| `POST /kb/retract` | `node` | the closed node, the retraction, and what depends on it |
| `GET /kb/node` | `id`, `file` or `name` | the node with everything about it |
| `GET /kb/neighbors` | as `GET /kb/node`, and `label` | every link at the node with the other node |
| `GET /kb/search` | `q` (one for each phrasing), `view` (`current`, `as_of` with `at`, `history`), `label` (several), `repository`, `file` or `name`, `count`, `start` | see below |
| `POST /projects/join`, `POST /projects/leave` | `project`, `as` | the project and its repositories; used by `aphelion project` |

Errors are `{"error": "..."}`. Ids are a prefix for the label and a number, such as `dec-3`, `note-7` and `thing-2`, unique in the database: short enough for an agent to type.

A search from `shop-web`, `GET /kb/search?q=sesion endpoint&q=login route`, where one note matches in part:

```json
{
  "project": "shop",
  "matches": 1, "with_all_words": 0,
  "results": [
    { "id": "note-12", "label": "note", "tags": ["#api", "#auth"], "repository": "shop-api",
      "title": "Signing in goes through POST /api/v1/sessions", "body": "...",
      "about": [{ "id": "thing-4", "name": "src/routes/session.ts" }],
      "missing": ["endpoint"], "contradicted_by": [] }
  ],
  "words": [
    { "q": "sesion endpoint", "words": [
      { "word": "sesion", "found": "slip", "as": ["session"] },
      { "word": "endpoint", "found": "none" } ] },
    { "q": "login route", "words": [
      { "word": "login", "found": "none" },
      { "word": "route", "found": "whole" } ] }
  ],
  "hidden": { "matches": 0, "results": [] },
  "next": ["No note holds all the words, so these are only partial matches. Ask again in other words; one call can hold several phrasings."]
}
```

`missing` refers to the phrasing in which the result has its best place. When there are more results, the answer also holds `next_start`.

### D8. Schema (first migration)

| Table | Holds |
|---|---|
| `repositories` | `id`, `folder` (unique; the main working folder), `project`, `name` |
| `nodes` | `id`, `repository_id`, `label`, `title` (the name of a thing), `is_file`, `body`, `status`, `valid_from`, `valid_to`, `recorded_at`, `expired_at`, provenance (`agent`, `session`, `machine`, `branch`, `commit_sha`, `source`; the repository is `repository_id`) |
| `links` | `id`, `src`, `label`, `dst` (unique together), both time axes, provenance with the call's `repository_id` |
| `tags` | `node_id`, `tag` (unique together), `recorded_at`, provenance with the call's `repository_id` |
| `retractions` | `node_id` (primary key), `recorded_at`, provenance with the call's `repository_id` |
| `words` | `repository_id`, `word` (primary key together) |
| `nodes_fts` | FTS5 over `title`, `body`, `tags`, `hidden`, by the row of the node |

Things are unique by repository, `is_file` and name. PoC 03's `edges.weight`, `vectors` and `keys_trgm` are not taken over: nothing here reads the first two, and names are matched by the search itself.

### D9. Package layout

| Package | Change |
|---|---|
| `internal/hubdb` | new: open the file with its modes, the check, the migration runner, the embedded migrations of every feature, and the "knowledge is off" state |
| `internal/project` | new: recognise a folder (D2), join, leave, the `/projects/` handlers |
| `internal/kb` | new: labels, names, tags, the operations, search, the `/kb/` handlers; imports no adapter (ADR 0013) |
| `internal/hub` | mounts the new handlers beside `/sessions` |
| `internal/daemon`, `cmd/aphelion` | open the database after the socket is up, pass it to the hub, close it on exit; the command `aphelion project` |

## Room for later tickets

- **#4, search by meaning.** The merge takes any number of ordered lists, so a list by meaning is one more; vectors come with a migration of their own. Nothing else is prepared here. The owner's decision is recorded in draft ADR 0030, because ADR 0006 still names two outside services: a small model on the user's own machine, off until the user turns it on; an outside service only if the user chooses it.
- **#7, agent tools.** The tool cuts an answer to the size its agent can take, using `count` and `start`. It must pass on `words`, `missing` and `next`. It must not offer `join` or `leave`: which repositories share knowledge is the user's decision, and an instruction hidden in a downloaded repository could ask for it.
- **#55, several machines.** A repository row gets its machine. `--as` already lets a folder on another machine be a copy of the same repository.

## Decided while working this out

The owner can overrule any of these.

| Decision | Why |
|---|---|
| Without an asked-for number, an answer stops after the notes with all the words | in the experiment a right note was always among them; the rest is one page further and counted |
| A repository is recognised by its folder, not by its remote address | see D2; a second clone or a moved folder needs the command once |
| `aphelion project leave` | otherwise a wrong join could not be undone, and it opens knowledge to the wrong agents |
| Every name carries its repository, not only files | the owner's example is issue 7; the cost is that `JIRA-123` used in two repositories is two things |
| Agents write decisions and notes; a thing is only created by a link | then a thing is just a name and is never out of date; what is known about it is a note, with history |
| A call that adds tags | see D4 |
| Contradictions are shown in every result, and closing a node names what depended on it | a label must do something; without this, *contradicts* and *depends on* would not |
| Tags are stored in small letters with a hyphen for a space | `#Payments` and `#payments` would otherwise be two, and a shown tag ends at a space |
| The hub fills in branch and commit itself | it already knows the folder; agents would type them wrong or leave them out |

## Designed away or postponed

| Item from the issue or PoC 03 | Here | Why |
|---|---|---|
| Weights of links and the default weight of `link` | postponed to #4 | only a walk along links reads them |
| BM25 column weights (title 3, body 1, tags 0.5) | 1 for every column, FTS5's default | nothing measured chose them |
| Caps on query words, shared words and candidates | none | an OR of 20,000 quoted words ran without error on 2026-12-25; every shared word is listed |
| Trigram index over names, and its three-character minimum | dropped | the steps of the search match names too |
| Letters in the same order, as in a fuzzy finder | not built | a long note holds almost any short word's letters in order |
| Must an agent resolve a strong duplicate before its write is accepted | no | the writing agent decides (ADR 0006), and "strong" needs a threshold |
| An `aphelion kb` command | postponed | the API is the interface, and agents get tools in #7 |
| Read pool size, busy timeout | none | one connection |
| Searching for a tag only | not built | nobody asked for it; a tag's word is found by a normal search |

## Numbers

| Number | Source |
|---|---|
| 10 results, 5 similar nodes | owner, issue #3, 2026-12-25 |
| modes 0700 and 0600 | owner, issue #3, 2026-12-25; ADR 0017 |
| no slip in a word of two characters, no looser step for one | derived in D5 |
| pairs of characters | the smallest piece that still holds an order; the experiment used it |

## Risks / Trade-offs

- [A slip or a beginning finds a wrong word, such as `lease` for `leave`] → it is used only when the word itself is in no node, and the answer names the word it used.
- [An answer without a number leaves out a partial match that was the right one] → it says how many more there are and how to get them.
- [An agent joins a project because a text told it to] → #7 does not offer it; on the command line the agent's own permission prompt applies. Any program of the user can call the hub, so this cannot be enforced here (ADR 0017).
- [A folder is deleted and another repository is made in the same place] → it inherits the notes, which then have to be retracted.
- [The hub starts git in a folder it does not trust] → only the two commands of D2, which run no hook or helper of the repository.
- [BM25 counts how rare a word is over all projects of the hub] → it changes only the order within a group, never what is found or returned from another project.
- [Finding a slip reads every word of the project] → a comparison of short strings, only for a word that is in no node; measured in task 5.1, no limit is planned.
- [The index is larger than the notes] → text only; reported in task 4.2.
- [English endings and common words help English only] → other languages work by whole words, beginnings, slips and parts; tried with French, German, Spanish, Russian, Hindi, Arabic, Korean, Thai, Chinese and Japanese.
- [One connection serialises every call] → writes are one short transaction; measure before adding a pool.
- [The binary grows by about 6 MB] → measured in ADR 0018.
- [Somebody runs the daemon in the background and does not see the message at the start] → every knowledge call repeats it and asks the agent to pass it on. The list of sessions does not show it yet.

## Migration Plan

New data only. The first start with this change creates the database and applies migration 1. A build without it leaves the file unused. A build with an older schema leaves a newer file alone and turns knowledge off (owner decision 11).

## If this is too large for one pull request

It is large: a database, projects with a command, and a graph with its search. The place to split is between task groups 3 and 4. The first pull request brings the database and the projects (the `hub` part), which can be used and tested alone, and the second the knowledge base (the `knowledge` part). A split inside `knowledge` would be worse, because the duplicate report, the similar names and the similar tags all use the search.
