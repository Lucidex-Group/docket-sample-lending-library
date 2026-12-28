# Lending Library: a sample project on Docket

**Everything here is made up.** The library, its team, its requests, its decisions and its whole history were invented to show [Docket](https://lucidex-group.github.io/feature-promotion-flow/#a-overview) at work on a project that runs [Feature Promotion Flow](https://lucidex-group.github.io/feature-promotion-flow/). The people (Sam Rivera, Jo Marlow, Ari Bennett, Casey Lindqvist and Robin Hale) are fictitious, and their addresses are at `example.com`. The agents (wren, kit, fern and moss) are names given to the agents that did the work; each is recorded with the model it ran on. Pull requests are recorded at `git.example.com`, a host that does not exist: the merges they made are in this repository's history, and nothing on GitHub stands for them.

The screenshots in the guide's Docket tab are taken from this project. It is kept by Lucidex Group and grows when a Docket release brings something worth showing: a stretch of the library's work that uses it. Its history only grows and is never rewritten.

**Served with Docket v0.59.5.** Use that release: a later Docket may not read this record until the project has been brought up to it here.

## What it is

A small web app for a neighborhood library: members borrow, return and reserve books, renew loans, pay or are waived fines, and use a self-service kiosk. The code is a little Go library with its tests.

Its record holds 10 use cases, 27 stories, 42 work items in every state, 9 numbered decisions and 11 requests. Four releases are on `main` (v0.1.0 to v0.4.0), and two more are planned, 0.5.0 and 0.6.0. Its loop is stopped, so nothing is put to the project's owner; the Loop page shows the step where each piece of work and each request stands.

## Try it

1. Get Docket v0.59.5 for your system from [Get Docket](https://lucidex-group.github.io/feature-promotion-flow/#a-get), check it and put it on your path, as that page says.
2. Clone this repository. The branch it opens on, `docket-record`, is the one Docket serves:
   ```
   git clone https://github.com/Lucidex-Group/docket-sample-lending-library
   cd docket-sample-lending-library
   git fetch origin 'refs/heads/*:refs/heads/*' --update-head-ok
   ```
   The last line makes a local branch of every branch, since Docket reads where work stands from the merges on `development`, `stage` and `main`.
3. Serve it: `docket serve`. Open http://127.0.0.1:8602, the project's own port.

**Leave the loop off.** The Loop page shows the whole process with the loop stopped, as it is here. Starting the loop starts agents, with the `claude` program on your machine, or Codex's for a step set to it, under your own login. Docket's committing of the record is off too; turned on, it would commit and push for you.

The Setup page will show the commit hook and Git's reuse of recorded resolutions as not in place: both belong to a clone, and a fresh clone has neither. Nothing else depends on them while you only look.

## Licence

See [LICENSE.md](LICENSE.md). Docket itself is a separate program, under its own MIT licence.
