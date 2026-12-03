---
name: docket-flow
description: "Changes how the agent branches, merges and releases in this project. What Docket adds to Feature Promotion Flow in a project that keeps its record with Docket: the docket-record branch between main and a feature, where the record is written, and what is recorded at each step. Load together with /feature-promotion-flow and any fpf- skill, in a project on Docket (it has a `.docket/` folder), before any Git command that changes anything."
---

# Feature Promotion Flow in a project on Docket

This skill came with a build of Docket, which delivers the Feature Promotion Flow skills as the development standards it is built from write them; the file `.docket-skill` beside this one names the build.

This skill describes Docket v0.30.0.

Docket is the program that keeps a project's record: its use cases, stories, scenarios, work items and decisions, with the attempts, test runs and code reviews made on them. The record is files in the repository. This skill says what that changes in Feature Promotion Flow. Everything in `/feature-promotion-flow` and its procedures holds unless this skill says otherwise; where it does, this skill governs. The reasons are in Docket's guide (`docket guide`, or the Guide page).

## The one structural change: `docket-record`

The record is kept on a permanent branch of its own, `docket-record`, which is `main` plus everything recorded since. It sits between `main` and a feature.

- **Wherever the flow says work is cut from `main`, here it is cut from `docket-record`,** a hotfix and a coordination branch included. One thing still uses `main` itself: a reset of `development` or `stage` is to `main`.
- **Wherever the flow says a feature pulls `main`, here it pulls `docket-record`** (`git merge docket-record`, in the feature): before it is first tested (step 1), as part of its merge into `development` (step 4), and whenever, while it is being built, it needs something recorded or released. As in the flow, a pull starts no test and no code review unless there is an issue, and a release made after a feature was tested does not send it back. Pulling writes only to the feature. `docket-record` pulls `main`; a feature never pulls `main` directly.
- **Before a feature is merged into `development`, and before a hotfix is merged into `stage`, after its pull, check that it holds the record as it now stands:** in the feature, `git merge-base --is-ancestor docket-record HEAD`. It fails for a feature that was cut from `main` by mistake, for one that pulled `main` and not the record, and for one that has only fallen behind. The cure is the same for all three, and nothing is lost: `git merge docket-record`, then check again. `docket-record` already holds `main`, so a feature that took `main` by mistake holds nothing wrong; it is only missing the record.
- **Bring your copy of `docket-record` up to GitHub's before cutting or pulling from it:** in the record's folder, `git fetch origin`, then `git merge origin/docket-record`.
- **Wherever the flow says `main` is merged into `development` after a release, here `docket-record` is,** after it has pulled `main`. `main` is never merged into `development` or `stage`.
- **Only the record, and the workspace, are committed on `docket-record`:** `.docket/`, `features/`, `docs/`, the Markdown files at the top of the project, and `workspace/`. No product code. It is created from `main` when the project starts. The only branch ever merged into it is `main`. It is never reset. On GitHub it cannot be force-pushed or deleted, and it accepts commits directly.

**Ask Docket for what the work needs, not for everything.** `get_session_start` gives in one answer, and writes nothing, what a session needs at its start: the principles by title, the decisions in force and proposed, the open work in the order of work, and what waits on a person, each with where it is read in full, and says whether Docket commits the record in this project. `get_loop` gives where every piece of open work stands in the loop, lane by lane, and, in `now`, whether the loop is running and what it has paused, blocked or held for a person; it writes nothing. `get_order` lists the open work items, each with its place in the whole order, and counts the done and cancelled ones it leaves out (`finished` lists them too); `get_work` leaves finished work out the same way unless you give a status or `finished`. Start with `count_only`, or a `limit` with the `next` it gives passed back as `after`, and narrow by status, type, story, use case or assignee. `get_work` and the brief give the decisions about the whole project as a count, with where to read them and the proposed ones the work rests on (`rests_on`); a work item's test runs come in short. Ask for the scenarios' text (`with_scenarios`), a work item's whole history (`history`), every decision about the whole project as rows (`decisions: "full"`) or every test run as recorded (`full_runs`) only when the work needs it. To add to a work item's scope, such as what a person said about it, use `add_scope_note`, which stamps the day and who added it; `revise_work_item` replaces the title or the whole scope. What a person asks for in conversation, before it is a work item, can be filed with `file_request`, in their words exactly as they said them, never reworded; your own remarks go in its `note`. `record_request_outcome` says what became of it. A work item or story is sized XS to XL with `set_size`, and the reading calls give its `size`. Planned releases are read with `get_release_plan` and changed with `put_on_release`, `take_off_release` and `choose_release`. A judgment on one of the project's questions is recorded with `answer_question` and read with `get_judgments`; it advises and starts nothing. **After Docket is upgraded, reconnect before calling it again:** a build can change the shape of its answers, and a client that checks them against what it read when it connected refuses the new ones.

**Fetch before asking Docket where anything stands.** Docket fetches only to push the record it commits, where it commits it. It reads `development`, `stage` and `main` from the Git host's copy as last fetched wherever that is further on than the clone's own or the two have parted, as after a reset on the host; it reads `docket-record` from the clone's own copy, since it is written there. So `git fetch origin` first. The top of every page shows where the four branches stand and when the host was last fetched; after a fetch that failed, that time reads as more recent than it is.

So a feature is `docket-record` as it was when the feature was cut, plus the feature's code, plus whatever record it has pulled since. `development` and `stage` receive code and record together, and a build carries its own work items. The backlog is part of the codebase: it is the ledger of past, present and future work, bringing it forward to `main` with every release is the goal, and record of work not yet built reaching `main` is as intended. Do not raise it as a concern.

Every step is plain Git: the project can be worked on without Docket, and nothing here may make that impossible.

A project on Docket has a `docket-record` branch. If you do not find one, fetch first (`git fetch origin`), since it may only be missing from this copy. If it is not on GitHub either, the project's adoption of Docket is unfinished, or the `.docket/` folder is a leftover: say so and stop before writing any record. Creating the branch is part of adopting Docket, not something to do in passing.

## Where things are written

- **What everyone must see at once is written on `docket-record`:** stories, the wording of scenarios, work items, decisions, attempts, test runs, code reviews and documentation. It is written through Docket, in the folder where `docket-record` is checked out (a folder of its own, beside the project's), and reaches a feature when the feature pulls. Never edit files under `.docket/` by hand, except where Docket says a file is kept by hand, as a new version of the judgment questions in `.docket/questions.yaml` is.
- **Assets for the work go in the workspace, `workspace/`, on `docket-record`.** Material that is shared, or that work is to start from, such as a schema, a data set or a design to build from, is not the record and not yet the product. Copy it into `workspace/` in the record's folder, commit it and push `docket-record`, as for the record. A feature cut from `docket-record` afterwards has it at once, and one already cut has it when it next pulls the record. Never put such material through a feature into `development` to share it: nothing is cut from `development`, so no work could start from it there.
- **What is true only where the code is travels with the code.** A scenario not yet built carries the tag `@wip`; the feature that builds it removes the tag with the code, on its own branch. Nothing else under `.docket/`, `features/`, `docs/` or the top-level Markdown files is changed on a feature.
- **There is no `docs` kind of branch.** Documentation is changed on `docket-record`. How documentation pages are kept and marked is not yet decided; ask before inventing a convention.
- **Who commits the record depends on the project.** Docket says which when you connect, in `get_session_start` and in every answer that writes.
  - **Where Docket commits the record** (the project has turned it on): Docket commits and pushes what each call writes, and only that, and each answer's `record_commit` names the commit or says why none was made. Commit nothing that Docket wrote. What Docket did not write is still committed by whoever wrote it: an asset copied into `workspace/`, a merge of `main` into `docket-record` (Docket makes none), and a file it held back, which its answer lists with the reason. Where the host rejects its push, Docket merges `origin/docket-record` itself and pushes again; only where that merge meets a conflict, merge it in the record's folder and push it. A write that waited two minutes for another to finish is refused and wrote nothing; make it again.
  - **Where it does not** (as it is unless turned on): commit what Docket writes, in the record's folder, whenever the record has changed, and push `docket-record`. This needs no asking. Commit everything there that makes sense to commit, whoever wrote it, since Docket stamps who wrote each record, and flag anything that is not record.

  Wherever this skill says below to commit the record in the record's folder, that is Docket's where it commits the record.
- **Give your name and your model on every call that writes the record,** as `agent` and `model`. Docket remembers nothing from one call to the next, and refuses a write that leaves either out. It stamps the time; never supply one, with one exception: where a test command wrote no report that gives its time, say when it began and ended (`began`, `ended`), and on which `machine`.
- **The project's setup for Docket is kept in its setup file, `.docket/setup.yaml`, and never as work items.** Adopting Docket, or bringing a project up to a later build, is not the project's work: write no work item for a step of it, such as the connection, the skills, the hook or branch protection. Read the file with `get_setup`, then report each step with `record_setup`, passing the version `get_setup` gave, and commit the file with the rest of the record. Whether Docket commits the record is part of the setup: the switch on the Setup page, or `record_setup` with `record_commits` "on" or "off", on the maintainer's word. Turning it on is Docket's first commit; files already uncommitted in the record's folder are listed and left for whoever wrote them. Where `docket-record` has no upstream on the Git host, Docket commits and says it cannot push. Turning it off takes effect at once, and whoever writes the record commits and pushes it again. The Setup page, under Project, checks the project against the build serving it, its skills included, and gives the step that puts each right; it writes nothing. The skills a build carries are read with `get_skills`, or `docket skills` from a terminal.

## The loop

Docket can run the work itself, as a loop over the project's open work, starting the agent each state calls for. It runs only where the project has Docket commit the record.

- **Starting, stopping and resuming it, and its settings, are the owner's** (`start_loop`, `stop_loop`, `resume_loop`, `set_loop_setting`). An agent calls them only on his word; one the loop started is refused. Anyone may read them (`get_loop`, `get_loop_settings`).
- **While it runs, `docket-record` moves under you** with Docket's commits, one to each write. Fetch and merge `origin/docket-record` in the record's folder before reading it with Git.
- **Leave alone what the loop has claimed:** a request or work held by one of its agents (named `loop-<step>-<id>`).
- What it has paused, blocked or held for a person, and any write it could not make, come first in `get_loop`'s `now`.

## Starting a feature (`/fpf-start-feature`)

- **The work is placed first:** before a work item or a story is created through Docket, its use cases and stories are read, and the work is placed under the story and use case it belongs to, or says which is missing.
- **Ready means recorded:** the work item, and its story and scenarios where it is new behavior, are written through Docket and committed on `docket-record` before the branch is cut. The work item names its scenarios or says why it has none.
- **Take the work by assignment in Docket, by name and model.** An assignment there is a standing word to work the item. Read the work item's brief, size it with `set_size` if refinement has not, and start an attempt with an estimate before changing anything; Docket counts finished work under the size it had when work on it started. Commit that in the record's folder and push it.
- **Cut from `docket-record`, named from the work item's id:**
  ```
  git worktree add -b feature/<id>-<name> ../feature-<id>-<name> docket-record
  ```
- **A setup branch carries the project's setup for Docket, and no work of the project's:** `setup/<a few words>`, such as `setup/docket-skills`. It names no work item and needs none. It holds only the files of Docket's setup that are not record, such as the connection, the skills a build of Docket carries, a mailmap, or the test runner's leaving out of `@wip`. It is cut from `docket-record` in a folder of its own, pulls `docket-record` and passes the same check before its merge into `development`, and goes through `development` and `stage` like a feature, with the release the maintainer chooses it for. Docket lists its merge as setup, apart from the work items. Report the steps it carries with `record_setup`.
  ```
  git worktree add -b setup/<a few words> ../setup-<a few words> docket-record
  ```
- A story an agent wrote is marked in Docket as written by an agent and not yet seen.
- **Running the feature's build for a person, on Docket's own project:** the Docket being built is not the Docket being used. Run the feature's build on a port of its own, serving a copy of the project and never the real one; that leaves the project's entry in the machine's list of projects as it was.
- **A coordination is a work item of the coordination kind,** naming its members; each member's work item names the members it requires.

## Building to `development` (`/fpf-build-to-development`)

- **Record the code review** beside the work item: the decision, and each finding with its kind and how it ended, a wrong finding's tie-break and the maintainer's answer included. The reviewer reads the project's decisions and earlier code review records first, and reads the feature's own code and tests, not the record files the feature pulled.
- **A finding of untrue wording in a document that is part of the record** is fixed on `docket-record`, not on the feature.
- **Step 2, the test run, is recorded** through Docket against the commit it was run on.
- **Step 4 begins by recording the work and pulling the record:** end the attempt in Docket with the test run, commit that and the code review in the record's folder and push it, then `git merge docket-record` in the feature, so that the feature carries its own attempt, test run and code review into `development`. This pull normally brings record files only, and it starts no test or code review unless there is an issue.
- **Rework is recorded:** where the feature's attempt has already ended, the work item goes back to active and gets a new attempt, with an estimate, that says it follows the code review and names the findings. Any agent may take it, by assignment; the record says who wrote the feature and who reworked it.
- **A failure is recorded** against its work item, wherever it is caught, with the step that caught it and its kind.
- **Eligible for `stage`, in Docket's terms:** the passing run is recorded on the work item from the feature's own folder; a pull of `docket-record` after the run does not make it out of date, even where it brought in a release, unless the pull changed a file the feature itself changed, so a feature is not tested again after a clean pull; no open defect is recorded against it; every decision it rests on is recorded as accepted. A coordination member's run from the coordination branch's folder is recorded on the member's own work item.
- **After the merge, record the status the work is left in,** and commit that in the record's folder.

## A release (`/fpf-release`)

- **The release list is kept in Docket,** as a planned release (`put_on_release`, or the Release planning page). The plan binds nothing: work on no list can still be released. Step 5 checks the list against the record; Docket's own checks do not read the plan yet. Eligibility is read from the record, and the check that a feature stands alone names `docket-record` in place of `main`, since every feature holds the record it was cut from: `git rev-list $(git merge-base --all feature/<a> feature/<b>) --not docket-record` prints nothing. A feature included below the bar is recorded as the maintainer's decision, in his words, with what it lacked.
- **Before the suite's run and before QA, read what waits on `stage`** with `get_qa_set`: the work items merged there, each with the scenarios it names and their words, those that name no scenario, and any merge it could not tie to a work item. It is read from the merges each time; nobody states it.
- **Step 7, the suite's run on `stage`, is recorded** through Docket against the commit of `stage`, with each command and its result: `report_together_run`, given the environment `stage`. Docket's pages still show it under an older name; it is the same run. It gives no scenario a result; QA does.
- **Docket makes the regression count; an agent never states it.** Give each command the report file it wrote (a JUnit XML report, a Cucumber JSON report, or the output of `go test` saved to a file), and Docket counts, for every scenario built at that commit, whether the tests that name it passed, were skipped or failed, or whether no test names it. For a test to count:
  - the report file is inside the folder that was checked;
  - the test is in a tracked file with `test` or `spec` in its name;
  - a comment naming the scenario's id stands directly above the line that declares the test, with no blank line between them; a test that names its scenario only inside its body is not tied;
  - a `go test` result is matched by the function's name, a JUnit result by the test's name or its quoted title on the declaring line; a scenario in a Cucumber report is tied by its own tag.

  A scenario with any skipped test is counted skipped, and with any failed test failed. Scenarios marked `@wip`, or withdrawn, are not counted. Where no command names a report file, the count is recorded as not made, with the reason. The one place an agent states counts is beside the output of `go test` run without `-v`, which gives only each package's time; Docket records them as stated.

  Docket times each run from its report file and keeps a compressed copy of the file beside the run, committed with it; one over 2 MB compressed is not kept, and the run says so.
- **A work item's own test run is tied the same way.** Give `report_test_run` the report file, and Docket ties each test to its scenario by the comment above it; do not list the scenarios as well.
- **The QA brief, on Docket.** Fill `<where to read them>` with: "the record as it now stands, in `.docket/` and `features/` in the record's folder, <the folder where docket-record is checked out>; stage holds an older copy until the record is brought into it". Add one line before "Fix nothing", and nothing else: "Record your run yourself, as QA, through Docket, against the commit you tested, naming the suite's run you started from (<its id>) as `suite_run`, so that the record says who ran it." The agent that started QA commits what that wrote, in the record's folder.
- **Step 11, on his word to promote: record the acceptance,** in the maintainer's words, as a decision, **and bring the record into `stage` before promoting,** so that the release carries the suite's run, QA's run and the acceptance to `main`. His word to promote covers it. Commit the record in the record's folder first, then:
  ```
  git push origin docket-record
  gh pr create --base stage --head docket-record --title "Merge branch 'docket-record' into stage" --body "The record for <release>: QA's result and the acceptance"
  gh pr merge <number> --merge --subject "Merge branch 'docket-record' into stage" --body "Pull-request: <the pull request's URL>"
  git fetch origin
  git diff --name-only <commit the suite ran on> origin/stage -- . ':(exclude).docket' ':(exclude)features' ':(exclude)docs' ':(exclude,glob)*.md'
  ```
  The last command prints nothing when only the record changed on `stage` since the commit the suite ran on. Nothing is run then: no code changed. If it prints a file, stop and tell the user.  It is the one merge into `stage` that is not a feature.
- **The plan to rebuild `development` comes from Docket:** `get_rebuild_plan`, given the environment `development`, in place of the release skill's own listing. It names the work items still to be released in the order they first went in, each with the commands that merge it again; those already released; and what on the branch is no work item's merge. It gives the reset as a command that pushes nothing if either branch has moved, and runs none of it.
- **Step 12, after the promotion: `docket-record` pulls `main`,** in the record's folder, and is pushed. Where `development` is rebuilt, that is all: it is reset to `main`, which holds the record as released, and each feature merged again carries what it has pulled. The release skill's list of what is still unreleased on `development` may name `docket-record` itself, from an earlier merge of the record; it is not a feature and is not merged again. Where `development` is left running, `docket-record` goes into it by pull request, in place of `main` going there. His word to promote covers it:
  ```
  git fetch origin
  git merge --no-ff origin/main  # in the record's folder
  git push origin docket-record
  # only where development is left running:
  gh pr create --base development --head docket-record --title "Merge branch 'docket-record' into development" --body "The record after <release>"
  gh pr merge <number> --merge --subject "Merge branch 'docket-record' into development" --body "Pull-request: <the pull request's URL>"
  ```
  Then set the released work items done. A feature already tested is not sent back by the release; one still being built may pull `docket-record`.
- **Nothing is entered for the history of releases.** Docket reads it from the tags, the work items, QA's run and the acceptance.

## A hotfix (`/fpf-hotfix`)

- Once the maintainer has confirmed it is a hotfix, `docket-record` pulls `main` as it is on GitHub, in the record's folder: `git fetch origin`, then `git merge --no-ff origin/main`.
- The fault is recorded through Docket, on `docket-record`, as a work item of the incident kind, with an attempt and an estimate. Commit that in the record's folder.
- The hotfix is cut from `docket-record`, named from the incident's id. Nothing reaches `main` without its record:
  ```
  git worktree add -b hotfix/<id>-<name> ../hotfix-<id>-<name> docket-record
  ```
- The attempt's end, the test run and the code review are recorded, and the hotfix pulls `docket-record`, before the pull request into `stage`.
- The suite's run, QA, the acceptance, the record into `stage`, and `docket-record` into `development` afterwards are as for a release.

## Reading the history

"Merge branch 'docket-record' into feature/w-t3xa8-x" is the record arriving in the feature, and says nothing about where the feature is. A merge of `docket-record` into `stage` or into `development` is as intended.
