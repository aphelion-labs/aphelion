# Projects

A project is the repositories that belong together, such as a shop's frontend and its backend. What aphelion keeps for a project, such as the knowledge that agents will share (not built yet), is shared by its repositories and by nothing else (draft ADR 0029).

Every folder belongs to one project. A repository, or a folder without git, is a project of its own until it joins another: that project is named by the full path of its folder, and the repository by the folder's name. Nothing has to be set up.

## Joining and leaving

Run `aphelion project join <project>` once in each repository. It creates the project when there is none.

```
$ cd ~/code/shop-web && aphelion project join shop
Created project shop. It holds 1 repository:
  shop-web   /home/ana/code/shop-web

$ cd ~/code/shop-api && aphelion project join shop
Joined project shop. It now holds 2 repositories:
  shop-api   /home/ana/code/shop-api
  shop-web   /home/ana/code/shop-web
```

Any folder of a repository will do: a subfolder or a worktree puts the whole repository into the project. The one exception is a repository whose git directory is kept elsewhere (`git init --separate-git-dir`): git does not record which folder uses it, so its worktrees are a repository of their own and join separately. A folder without git joins alone, without the folders below it, so that a project of your home folder does not take in everything below it.

A project that holds a `/` is a folder, and means the project of that folder: `aphelion project join ../shop-web` joins the project that `shop-web` is in. The hub has to know that folder, because it joined or left a project before; otherwise the command fails and changes nothing.

`aphelion project leave` makes the repository a project of its own again, to undo a wrong join:

```
$ cd ~/code/shop-api && aphelion project leave
Left project shop. It now holds 1 repository:
  shop-web   /home/ana/code/shop-web
```

After that the repository is alone in its project. If others had joined the project that is named by its folder, they stay together, and their project is then named by the folder of one of them.

Both commands need a running daemon ([daemon.md](daemon.md)). Without one they fail with `aphelion: no aphelion daemon is running: aphelion daemon has to run (...)`. While the daemon cannot use its database they fail with its message, which says what to do ([daemon.md](daemon.md#the-database)).

## A second clone, a moved folder: `--as`

A repository is known by the folder it is in on this machine, not by its remote address. A second clone, or a folder that you moved, is therefore a new repository until it joins. In a project a name belongs to one repository; when the name is taken, `join` changes nothing and explains `--as`:

- `--as <new name>` for a different repository whose folder has the same name, for example two folders called `app`.
- `--as <its name>` for another copy of a repository in the project, such as a second clone or a folder that was moved. The project then holds both folders as copies of that repository:

```
$ cd ~/code/shop-api-2 && aphelion project join shop --as shop-api
Joined project shop. It now holds 3 repositories:
  shop-api   /home/ana/code/shop-api
  shop-api   /home/ana/code/shop-api-2
  shop-web   /home/ana/code/shop-web
```

## Only the hub knows the grouping

Which repositories form a project is kept only in the hub's database. aphelion writes nothing into a repository or its git directory, and reads no grouping from one, so a downloaded repository cannot claim to belong to your project. aphelion does not go by the folder's git configuration either: a folder belongs to another folder's repository only if it lies below it, or if that repository lists it as its worktree. Otherwise it stands for itself, whatever its `.git` says. aphelion never looks above the first folder that has a `.git` or is a bare repository. If that `.git` belongs to another account of the machine, the folder you are in stands for itself alone.

Two things to know:

- **Keep downloads outside your repositories.** A downloaded folder without a `.git` of its own that lies inside one of your repositories counts as a part of it, as it does for git.
- **Run `aphelion project leave` before you move or delete a repository.** A folder that is later put in exactly the same place takes over its place in the project.

Which repositories share a project is your decision. Any program of your account can call the hub, so an agent could run `aphelion project join` too: its permission prompt is where you see that.

## The calls

The commands talk to the hub over its socket ([daemon.md](daemon.md#the-hub)), and other programs can make the same calls. Each takes a JSON object with `folder`, the absolute path of a folder. `POST /projects/join` also takes `project` and, if you like, `as`; `POST /projects/leave` reads only `folder`. The examples run one after the other.

`POST /projects/join` answers with the project, whether the call created it, and its repositories sorted by name:

```sh
curl --unix-socket "$XDG_RUNTIME_DIR/aphelion/hub.sock" -d '{"folder": "/home/ana/code/shop-web", "project": "shop"}' http://hub/projects/join
```

```json
{"project": "shop", "created": true, "repositories": [{"name": "shop-web", "folder": "/home/ana/code/shop-web"}]}
```

```sh
curl --unix-socket "$XDG_RUNTIME_DIR/aphelion/hub.sock" -d '{"folder": "/home/ana/code/shop-api", "project": "shop"}' http://hub/projects/join
```

```json
{"project": "shop", "created": false, "repositories": [{"name": "shop-api", "folder": "/home/ana/code/shop-api"}, {"name": "shop-web", "folder": "/home/ana/code/shop-web"}]}
```

`POST /projects/leave` answers with the project that the repository left and the repositories it still holds. When the repository was a project of its own already, `left` is false, nothing changes, and `project` is that project of its own.

```sh
curl --unix-socket "$XDG_RUNTIME_DIR/aphelion/hub.sock" -d '{"folder": "/home/ana/code/shop-api"}' http://hub/projects/leave
```

```json
{"project": "shop", "left": true, "repositories": [{"name": "shop-web", "folder": "/home/ana/code/shop-web"}]}
```

An error changes nothing and answers `{"error": "..."}`: 400 for invalid input, such as a body that is not JSON, a folder that is not an absolute path or does not exist, a path or name that is not valid UTF-8 or holds the character U+FFFD, or no project; 404 for a project with a `/` that names a folder the hub does not know; 409 for a name that is taken, with the uses of `as`; and 503 while the daemon cannot use its database, with its message. For example, 404:

```sh
curl --unix-socket "$XDG_RUNTIME_DIR/aphelion/hub.sock" -d '{"folder": "/home/ana/code/shop-api", "project": "/home/ana/shpo"}' http://hub/projects/join
```

```json
{"error": "The hub knows no repository at /home/ana/shpo, so it cannot tell which project you mean. Nothing was changed. Check the folder, or give the name of the project."}
```
