# Design

## Context

See proposal.md for why. This is the second part of what was proposed for #3; the owner split it on 2026-12-25. The first part, #98, is merged (3d4795b, 2026-12-26): the hub has a database, and it knows which repositories form a project. This change was brought in line with what was built. "#98, D2" means section D2 of `openspec/changes/archive/2026-12-26-98-hub-a-database-and-projects/design.md`; the requirements are in the living `hub` spec. The sections here keep the numbers they had in the first proposal, so they start at D3.

ADR 0006 fixes the shape: nodes and links in the hub's one SQLite database, written by agents, provenance on every row, two time axes with nothing deleted, and a duplicate report on write instead of a merge. PoC 03 (`~/DEV/aphelion-poc/03-knowledge-graph/`) built it as a command-line tool. This change ports its write path and its views. Labels and search are new.

The owner decided every open question of the first version on 2026-12-25 (issue #3, comments of that day), and the last one on 2026-12-26. ADR 0033, general purpose, applies: no git, git host, ticket system or naming rule is assumed.

Words used here: a **node** is a decision, a note or a thing. A **link** is what ADR 0006 calls an edge.

## Goals / Non-Goals

**Goals:**

- An agent finds a note although it does not know how the note is worded, and always learns how good the match is.
- Repositories of one project share their knowledge, and nothing else does.
- Every acceptance criterion of issue #3 testable through the hub's socket.
- No tuned number in the search (see "Numbers").

**Non-Goals:**

- The database itself and how folders form a project: #98.
- Search by meaning, vectors, fusion with other lists, and walking along links: #4. "Room for later tickets" says what this change leaves open for it.
- Agent tools and the size of their answers (#7), hook delivery into sessions, GitHub import, and the harness of ADR 0006 that compares ways to search.
- Sharing the knowledge base between machines (#55).
- Editing a node's text. A fact that changes is superseded by a new node (ADR 0006).

## Owner decisions

Answered on 2026-12-25 (issue #3), number 12 on 2026-12-26. Numbers 1 to 3, 11 and the rest of 4 are in the design of #98.

| # | Decision | Options | Owner's answer |
|---|---|---|---|
| 4 | What one knowledge base covers | see #98 | a project, see #98. Links carry their repository by themselves |
| 5 | Names in links | (a) drop a leading `./` and `#`; (b) a rule for each sort of name, with issues as numbers; (c) tidy file paths only | **(c)**. Every other name is accepted as it is. No ticket field |
| 6 | Who may supersede or retract | (a) any agent, recorded; (b) only the writer; (c) only a person | **(a)** |
| 7 | Labels | (a) PoC 03's eight kinds and ten edge types; (b) the longer list of the research sketch; (c) a short fixed list beside free tags | **(c)**. Nodes: *decision*, *thing*, *note*. Links: *replaces*, *contradicts*, *about*, *depends on*, *related to*. Tags are a field of their own and are shown with `#` |
| 8 | Number of results | (a) 10 for a search and 5 similar nodes on a write unless the call asks; (b) one number for both; (c) no default | **(a)**, with any number on request, no maximum in the hub, and pages. The size limit belongs to the agent's tool (#7) |
| 9 | Common words | (a) keep them in the query; (b) leave out a list of English words; (c) a minimum score | **(b)** |
| 10 | How words are matched | (a) whole words only, any of them counts (first version); (b) trigrams, or letters in order as in a fuzzy finder; (c) each word in steps, notes with all words first; (d) (c) and search by meaning at once | **(c)** in this ticket, search by meaning on the user's own machine in #4 right after |
| 12 | A name that is not a file, such as `JIRA-123`, used in two repositories of a project | (a) one thing for each repository; (b) one thing for the whole project | **(a)**. When names are kept apart wrongly, a search still finds the notes of both repositories, and a write shows the similar name. When they are joined wrongly, an agent gets false information |

## Decisions

### D3. Names in links (draft ADR 0034)

A write takes `files` and `about` as two lists, so the hub never has to guess whether `GET /users` is a path. Both make *about* links to things.

For a file, the hub starts a relative path at the call's folder, with its links followed, and cleans it. It follows the links of the nearest folder of the path that exists, and takes the first that fits for the path it then has:

1. That nearest folder is recognised, and is in a repository of the project: the thing belongs to that repository, and its name is the path from the folder where the search for the repository stopped. So the main folder and every worktree give one name. This also covers repositories inside others.
2. The path lies below the folder where the call's own search stopped, or below the folder of a repository of the project, the longest such folder first: the same. This covers the subfolders of a folder without git, a repository inside the call's that is not in the project, and folders that are gone.
3. Otherwise the name is the full path and the thing belongs to the call's repository, so that a note about `/etc/nginx/nginx.conf` works.

**One function recognises both** the call's folder and the nearest folder of a file: `project.Recognise` (#98, D2; draft ADR 0029). It reads the folders and starts no git, follows links, and stops at the first `.git` of any kind. Today it returns only the main working folder; it then also returns the folder where its search stopped, and nothing else about it changes. A worktree of a repository with a separate git directory is the one exception there and so also here: it is a repository of its own, and meets the main folder's things only when the user joins both as copies with `--as`.

A folder, file path, name, tag or repository that is not valid UTF-8 or holds U+FFFD is refused with 400, as `join` does: JSON puts U+FFFD in place of a bad byte, so it could stand for another one. A title or body is text and is stored as it arrives.

Everything carries its repository, not only files: `issue 7` means something else in each repository. A name that is meant for the whole project, such as `JIRA-123`, therefore becomes one thing in each repository that uses it. The similar names in the answer show the other one, and a search finds the notes of both. The owner decided this on 2026-12-26 (decision 12).

Several rows of `repositories` may be copies of one repository (#98, D2). When the hub looks for a thing it looks in all of them and takes the oldest, so nothing is merged when a copy joins.

**What happens on `join` and `leave`.** Every node carries the `id` of the row in `repositories` that it was written from. The first write from a repository without a row adds one, with the values that `leave` gives it: `project` is the folder's path and `name` the folder's name. Reading adds nothing. `join` and `leave` change only `project` and `name` of that row and keep its `id`, so no node changes and the notes come along.

A link, or a mark such as "replaced by", can then lead to a node of another project. It stays stored and is left out of every answer; a superseded node stays superseded and says only that the node that replaced it is no longer in the project. When the repository joins again, everything is shown as before. A copy that leaves takes its own notes with it, but not the things that the other copy made first; the next note about that file makes a thing of its own.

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

Beside it, a plain table `words` holds every different word of a repository's nodes, folded but with its ending. Nothing is ever deleted, so it only grows. The endings matter: the index holds `connect` for `connection`, and a slip or a beginning has to be compared with the word itself. Words are folded by SQLite's own tokenizer, by way of a temporary FTS5 table and `fts5vocab`, so that the query and the notes are always treated alike and no Unicode library is added. Checked in `modernc.org/sqlite` v1.60.1 on 2026-12-25, and in v1.64.0, which the hub now uses, on 2026-12-26.

The write transaction fills the index and `words`, and so do `link` and `tag` when they add a name or a tag. PoC 03 used triggers, but SQL cannot build the hidden column.

**Names of another repository's things.** A note can be about a thing of another repository of its project. Its name is in the note's hidden column, but its words go only into the `words` of the thing's own repository, so that they count exactly while both are in one project. `join` and `leave` index the notes again, in their own transaction, whose *about* links cross between the repository that moves and another one: the names come out of the index when it leaves and are back when it returns. Without this, a note was still found by the name of a thing that no answer showed any more, and the answer named words of it (review of #87, 2026-12-26). `internal/project` does not know the knowledge base, so the hub gives `join` and `leave` the function to call.

**Any text.** A NUL ends an FTS5 expression, also inside quotes, so a phrase holds a space in its place; to the tokenizer both only separate words. On 2026-12-26 every control and format character, all punctuation and white space, a fifth of the marks and the noncharacters, 1,870 characters in all, were tried inside, before and after a word and alone, in every field and query: only NUL made a call fail.

**How a query runs,** for each phrasing:

1. Split at white space, trim punctuation, drop repeated words. Drop common words; for this comparison an ending with an apostrophe is cut off (`what's`, `doesn't`).
2. For each word, take the first step that finds something in the project:
   - *whole*: the word as a quoted FTS5 phrase, or its camel-case parts as a phrase, or its pairs of characters as a phrase.
   - *beginning*: the words in `words` that begin with it. In a name of several parts only the last part may be unfinished (`clean_resp`).
   - *slip*: the words in `words` that are one insertion, omission, substitution or swap of neighbours away (Damerau 1964), also between two forms of a word, see below.
   - *parts*: its parts take its place as words of the query, each looked up by the steps above.
   The words found by a looser step are looked up as whole words, so everything ends in one FTS5 query.
3. All words joined with AND give the nodes that hold all of them, all words joined with OR the rest. Both are ordered by `bm25()` with the default weight of 1 for every column, then by id.
4. View and filters are applied, and matches that only one of them left out are counted for the suggestions.

**Several phrasings** are merged by a node's best place in any of the lists, then its next best, and so on. The usual formula (reciprocal rank fusion) needs a constant, k = 60, and did no better in the experiment.

**Similar nodes on a write** use the query of the new node's title, body, tags and names, with any word counting, nodes with all its words first. Each word is looked up whole only, by the first step: the beginning, the slip and the parts are not used here. Those steps run for every word that no other node holds, so for a long note they read the words of the project again and again; a note of 1,000 words in a project of 104,000 different words took far too long to write (task 4.6, 2026-12-26). They also find wrong words, such as `events` for `even` and `post` for `host`, which make unrelated nodes look similar. A word of the new node that no other node holds therefore matches nothing. Similar names and similar tags still use every step: a name is short, and a typo in it is what they are for. Of many new names or tags, only as many are looked for as the answer can list, the first ones (D11).

**A slip in another form of a word.** A note says `sessions`, and `sesion` found nothing, although it finds `session`. So the forms of a word count too: a word of a note also without its plural, *-ing* or *-ed* ending, spelled as English does it (`queries` → `query`, `stopped` → `stop`, `migrated` → `migrate`), and the typed word without a plural *s*. A form is used only where the project does not hold the word itself, which finds its forms anyway, so that no answer that a slip gave before changes.

Which endings may go was measured on 2026-12-26 with random slips in 1,500 words that have all three forms, and with words of the dictionary that have nothing to do with the 738 words of the experiment's notes:

| | slips found between two forms | wrong word for an unrelated word of 5, 6, 7, 8 letters |
|---|---|---|
| words as they stand only | 26% | 14%, 5%, 2%, 1% |
| the note's word without its ending | 47% | 16%, 6%, 2%, 1% |
| and the typed word without a plural *s* (**chosen**) | 52% | 24%, 8%, 3%, 1% |
| and the typed word without *-ing* and *-ed* too | 62% | 29%, 18%, 10%, 3% |
| both words as SQLite's stemmer cuts them | 83% | 29%, 18%, 10%, 5% |

A typed word that loses more is too short to tell what was meant: `greed` would find `are`, `boring` `bot`, and `soundness` `found`. The word typed most often, without an ending, now finds every form (99 to 100%). The stemmer finds the most, but it cuts far more than the three endings. The experiment gives the same results, in the same order and with the same words, before and after. A slip in a project of 104,000 different words takes 24 ms instead of 14, because longer words are read too.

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

JSON over the existing socket in the hub's style: plain HTTP, the standard library, no new listener (ADR 0017). Every call takes `folder`. Calls that store something also take `agent`, `session` and `source`. A request may have 10 MB, 10,485,760 bytes, the limit that the owner chose for hook bodies (issue #45, 2026-12-24): only the user's own account can connect, but an agent in a downloaded folder runs as that account too. The hub sets it for all its calls, also `/projects/`. The hub answers names and text as they are stored; whoever prints them cleans them first, as the command and the TUI do (draft ADR 0029).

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

The statuses are 400 for invalid input, 404 for a node that does not exist or is in another project, 409 for a conflict with what is stored, 413 for a request over the limit, and 503 when the database cannot be used, with the message of `internal/hubdb/off.go`. That message names every feature that needs the database, so it now starts with knowledge (one line, wrapped here):

```
KNOWLEDGE AND PROJECTS ARE OFF. The database /home/ana/.local/share/aphelion/hub.db was written
by a newer aphelion (schema 3, this one knows up to 2). Notes can neither be saved nor searched,
and repositories can neither join nor leave a project. Update aphelion, or move the file away to
start with an empty one, then restart the daemon. The data in the file was not changed.
```

An answer to a call ends with `Nothing was read or saved. Tell your user.`, as today. A reason that SQLite reports during a call goes through `DB.Check`, as in the project calls.

**Without `HOME`** the daemon does not start today, although only the place of the database may need it (last review of #99). It then starts, as the hub requirement "A database that cannot be used turns off only what needs it" says: with an absolute `XDG_DATA_HOME` everything works, and without one only what needs the database is off, and the message says to set `HOME` or `XDG_DATA_HOME`. Where the Claude Code directory needs `HOME` too, because `CLAUDE_CONFIG_DIR` is not set, the daemon still refuses to start.

`aphelion project join` (#98, D2) now ends with one more line when the project holds several repositories:

```
Agents in these folders now share their notes.
```

### D8. Schema (second migration, `0002_knowledge.sql`)

| Table | Holds |
|---|---|
| `nodes` | `id`, `repository_id`, `label`, `title` (the name of a thing), `is_file`, `body`, `status`, `valid_from`, `valid_to`, `recorded_at`, `expired_at`, provenance (`agent`, `session`, `machine`, `branch`, `commit_sha`, `source`; the repository is `repository_id`) |
| `links` | `id`, `src`, `label`, `dst` (unique together), both time axes, provenance with the call's `repository_id` |
| `tags` | `node_id`, `tag` (unique together), `recorded_at`, provenance with the call's `repository_id` |
| `retractions` | `node_id` (primary key), `recorded_at`, provenance with the call's `repository_id` |
| `words` | `repository_id`, `word` (primary key together) |
| `nodes_fts` | FTS5 over `title`, `body`, `tags`, `hidden`, by the row of the node |

`repository_id` refers to `repositories.id`; that table (`id`, `folder`, `project`, `name`) comes from the first migration and does not change. A node's repository is shown by the name it has now. Things are unique by repository, `is_file` and name. The one connection that writes (#98, D1; D11) keeps ids and things free of races. PoC 03's `edges.weight`, `vectors` and `keys_trgm` are not taken over: nothing here reads the first two, and names are matched by the search itself.

### D9. Package layout

| Package | Change |
|---|---|
| `internal/hubdb` | the second migration, the message of D7, and connections that only read (D11) |
| `internal/project` | `Recognise` also returns the folder where its search stopped; the project and the row of a folder; branch and commit (D10); `join` and `leave` say which repository moved (D5) |
| `internal/kb` | new: labels, names, tags, the operations, search, the `/kb/` handlers; imports no adapter (ADR 0013) |
| `internal/hub` | mounts the new handlers beside `/sessions`, `/tickets` and `/projects/`, and limits the size of a request (D7) |
| `cmd/aphelion` | the new line of `aphelion project join`; the daemon starts without `HOME` (D7) |

### D10. What a downloaded folder can reach (draft ADRs 0029 and 0034)

The attacker is the one of #98: a downloaded folder. Its files, its `.git` and what an agent in it was told to do can all be made to reach the user's knowledge. It reaches one project, its own. `Recognise` lets it stand for nothing but itself, and nobody can join a project that is named by a folder. Every call finds its project first, and every statement that reads or changes a node asks for that project.

| A call from it names | It gets |
|---|---|
| the id of a node of another project, to read, link, tag, supersede or retract it | 404, in the words for an id that does not exist |
| a file of another project, by its path or through a symbolic link | when it writes, a thing of its own that is named by the full path; when it asks, 404 or no result |
| a name, tag or repository of another project | nothing: similar names and tags, numbers and suggestions come from its own project |
| with its `.git` or a setting, another repository | its own project, and no branch or commit of the other |

**Branch and commit.** The hub reads them itself, with the file reader of `internal/project`, and starts no git. Git believes the folder here too: in a folder whose `.git` file names another repository, `git rev-parse` gives that repository's branch and commit (tried on 2026-12-26 with git 2.53). They are read only from a git directory that is the folder's own: the folder `.git` in it, a bare repository itself, or a git directory elsewhere that names the folder back, as those of a worktree and a submodule do. `HEAD` gives the branch. The commit is in `HEAD`, in the branch's file or in `packed-refs`; that file must lie in the repository's git directory after links are followed, and the value counts only if it is a full object name. Otherwise a download could have the hub store a line of any file of the user. What cannot be read this way stays empty: with a separate git directory, and with git's `reftable` format, whose `HEAD` holds only a placeholder.

What this rests on, and what stays:

- `folder` is what the caller says, and the hub cannot check it (ADR 0017). The agent tools (#7) therefore give the folder of the session and do not let the agent choose it.
- The limits that draft ADR 0029 accepts hold here too. A download without a `.git` of its own, inside a repository of the user, is a part of that repository, and whoever works in another repository by way of a link is in that one.
- Once the user puts a downloaded repository into a project, its agents read and close notes there like any other. `leave` takes it out again; what it closed stays closed, on the record.
- Ids are numbered over all projects, so a gap shows that others wrote something, and nothing about what.
- The boundary protects against what a folder contains and against what an agent asks the hub. It cannot stop an agent that may run any command as the user: that agent could also read the database file, or run `aphelion project join` itself.

### D11. No call holds up the others (draft ADR 0028)

The first version did everything on the hub's one connection, and looked for similar names inside the transaction of a write: a full search for each new name, among words that grew with each of them. A write about 3,000 files took 14 s, and every other call waited for it, in every project (review of #87, 2026-12-26). An agent in a downloaded folder could have stopped the knowledge of all projects with one request.

- **Reading has connections of its own** (`hubdb.DB.Read`). In WAL mode readers and the one writer do not wait for each other. They are opened with `mode=ro`, so that they cannot write, except for the temporary tables that fold words. Their number is not limited, which is the default of `database/sql`: a limit would be a new number, and would let slow reads hold up the others again.
- **A write runs in three parts.** It finds its folder and its files on the disk. Then it finds the nodes it links to and what is similar, in a transaction that reads. Only then it stores, in the transaction of the writing connection, where the folder's project, the links and the things are looked up again, because they may have changed.
- **Looking first** has three more advantages over looking afterwards: a write that is refused is refused without waiting, a failure while looking stores nothing, and a new note is never compared with itself, which alone took 17 s for 180 KB of Chinese text. The price is that two writes at the same moment do not name each other.
- **The work grows in step with the size of a call.** Similar names and tags are looked for as often as the answer can list them, 5 times by default. Similar nodes are found with one query for each word, whose `bm25()` is added up, instead of one query that compares every note with every word. The words of all new things are folded in one go. A long list of `OR` is written in halves, because FTS5's parser copies the list for each one in a row. A file is recognised from the top of its path down. A large text is folded in a temporary table of its own, because the hash table of an FTS5 table never shrinks and is walked for each small text after it: one large name would have slowed down every later search on its connection.
- **A caller that leaves** ends the context of its call, which SQLite checks every 1,000 steps and the loops over files at each file. The server notices that a client left only after it has read the whole body, so the calls read it to the end.

Measured with a write about new files in a project of its own, while another project is searched and written to again and again (Ryzen 9 7900X, without the race detector):

| Files | | Write alone | With the others | Longest search elsewhere | Longest write elsewhere |
|---|---|---|---|---|---|
| 1,000 | before | 2.2 s | 1.9 s | 1.9 s | 1.9 s |
| | after | 0.11 s | 0.12 s | 2 ms | 0.08 s |
| 3,000 | before | 14.2 s | 13.7 s | 13.7 s | 13.7 s |
| | after | 0.32 s | 0.44 s | 2 ms | 0.23 s |
| 10,000 | before | 142 s | 144 s | 144 s | 144 s |
| | after | 1.0 s | 1.1 s | 2 ms | 0.72 s |

Writes still wait for each other, and so do `join` and `leave`: about 0.07 ms for each file that a write names. The most names that a request of 10 MB can hold, 1,054,000 short ones, held up other writes for 67 s, and a search for 2 ms. If that is too long, a write would have to be split or a request limited to a number of names, which is a decision for the owner.

## Room for later tickets

- **#4, search by meaning.** The merge takes any number of ordered lists, so a list by meaning is one more; vectors come with a migration of their own. Nothing else is prepared here. The owner's decision is recorded in draft ADR 0030, because ADR 0006 still names two outside services: a small model on the user's own machine, off until the user turns it on; an outside service only if the user chooses it.
- **#7, agent tools.** The tool cuts an answer to the size its agent can take, using `count` and `start`. It must pass on `words`, `missing` and `next`. It gives the folder of the session itself and takes none from the agent (D10).

## Decided while working this out

The owner can overrule any of these.

| Decision | Why |
|---|---|
| Without an asked-for number, an answer stops after the notes with all the words | in the experiment a right note was always among them; the rest is one page further and counted |
| Agents write decisions and notes; a thing is only created by a link | then a thing is just a name and is never out of date; what is known about it is a note, with history |
| A call that adds tags | see D4 |
| Contradictions are shown in every result, and closing a node names what depended on it | a label must do something; without this, *contradicts* and *depends on* would not |
| Tags are stored in small letters with a hyphen for a space | `#Payments` and `#payments` would otherwise be two, and a shown tag ends at a space |
| The hub fills in branch and commit itself | it already knows the folder; agents would type them wrong or leave them out |
| It reads them and starts no git | see D10; the cost is that both stay empty with a separate git directory and with the `reftable` format |
| A write looks for what is similar before it stores anything, and looks up only as many new names and tags as its answer can list | then it holds up no other call, and its work grows in step with its size; see D11 (review of #87, 2026-12-26) |
| A slip counts between the forms of a word, and the typed word loses only a plural *s* | measured; see D5 (review of #87, 2026-12-26) |
| Similar nodes on a write look each word up whole only; similar names and tags use every step | the looser steps made the write of a long note in a large project take far too long, and matched wrong words such as `events` for `even`; see D5 (task 4.6, 2026-12-26) |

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
| Searching for a tag only | not built | nobody asked for it; a tag's word is found by a normal search |

## Numbers

| Number | Source |
|---|---|
| 10 results, 5 similar nodes | owner, issue #3, 2026-12-25 |
| no slip in a word of two characters, no looser step for one, and neither where an ending leaves as little | derived in D5 |
| at most 10 MB, 10,485,760 bytes, for a request | owner, for hook bodies, issue #45, 2026-12-24 and 2026-12-25; taken over for the same reason |
| 1,024 bytes, from which a text is folded in a temporary table of its own | the first size of the hash table of FTS5, `fts5_hash.c` (D11) |
| 40 or 64 hexadecimal digits of a commit | git's object names, SHA-1 and SHA-256 (gitrepository-layout, `extensions.objectFormat`) |
| at most 1 MiB of a file in a git directory | draft ADR 0029 |
| pairs of characters | the smallest piece that still holds an order; the experiment used it |

## Risks / Trade-offs

- [A slip or a beginning finds a wrong word, such as `lease` for `leave`] → it is used only when the word itself is in no node, and the answer names the word it used.
- [An answer without a number leaves out a partial match that was the right one] → it says how many more there are and how to get them.
- [A folder is deleted and another repository is made in the same place] → with the row of the old one it takes over the notes, which then have to be retracted. `docs/projects.md` says to run `leave` before moving or deleting a repository.
- [BM25 counts how rare a word is over all projects of the hub] → it changes only the order within a group, never what is found or returned from another project. An agent could tell from the order of its own notes that a word is common elsewhere, and nothing more.
- [Finding a slip reads every word of the project] → a comparison of short strings, only for a word that is in no node; measured in task 4.1, no limit is planned.
- [One word that repeats a part very often, such as `ab/ab/ab/…`, looked up in a note that repeats it as often, takes the square of its length inside a single step of SQLite, which does not end when the caller leaves: 60 KB take 2 to 4 s] → it holds up no other call (D11). A longest phrase would end it, but that is a new number, which the owner would have to choose.
- [Two writes at the same moment do not name each other as similar] → they look before they store. Nothing is merged on the strength of that list, and the next write or search shows both.
- [The index is larger than the notes] → text only; reported in task 3.2.
- [English endings and common words help English only] → other languages work by whole words, beginnings, slips and parts; tried with French, German, Spanish, Russian, Hindi, Arabic, Korean, Thai, Chinese and Japanese.

## Migration Plan

New data only. The first start with this change applies migration 2 to the database of #98 and keeps its projects. A build with only #98 finds a newer file, leaves it alone and turns the project commands off (#98, D1).
