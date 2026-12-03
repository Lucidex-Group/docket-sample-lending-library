---
name: fpf-hotfix
description: "Changes how the agent branches, merges and releases in this project. Make a hotfix under Feature Promotion Flow. Use when a fix must reach production without waiting for the next release: cuts the hotfix from main, resets stage, and releases the fix alone through stage by pull request."
---

# Make a hotfix

This skill came with a build of Docket, which delivers the Feature Promotion Flow skills as the development standards it is built from write them; the file `.docket-skill` beside this one names the build. This skill describes the flow alone. A project on Docket reads it together with `/docket-flow`, which governs where the two differ: above all, where this skill cuts a branch from `main` or has a feature pull `main`, a project on Docket uses `docket-record`.

The method these steps belong to is in `/feature-promotion-flow`; load it first if it is not loaded. In a project on Docket, `/docket-flow` says what changes in these steps. A hotfix takes the same road as a release, alone: it is its own release list of one, and it does not go into `development` before `stage`. It never goes straight to `main`.

1. **Confirm with the maintainer that this is a hotfix** and not a fix for the next release. If it is to correct a bad release already on `main`, production is put back first by deploying the previous release's tag again, on the maintainer's word; that changes nothing in Git, and the hotfix then corrects the release, where the fix may do no more than undo the bad change.
2. **Write down the fault:** what is wrong in production, and the scenario the fix restores or adds.
3. **Cut the hotfix from `main` as it is on GitHub, in a folder of its own:**
   ```
   git fetch origin
   git worktree add -b hotfix/<id>-<name> ../hotfix-<id>-<name> origin/main
   ```
   In a project on Docket this command is not the one to run: the hotfix is cut from `docket-record`, with the command in `/docket-flow`.
4. **Reset `stage` to `main`,** on the maintainer's word, since it is a push:
   ```
   git fetch origin
   git push --force-with-lease origin origin/main:stage
   ```
   If a release was being assembled on `stage`, tell the user it is set aside by this and that its release list is merged into `stage` again after the hotfix.
5. **Make the fix, test-first:** write the failing test, then the change. Run the fix's own tests in the hotfix's folder; the whole suite is run on `stage`. Commit on the hotfix branch as often as needed.
6. **Have the fix's code reviewed** by an agent that did not write it, before it goes anywhere near `stage`, as in "Step 3: the code review, before the first merge" in `/fpf-build-to-development`. Afterwards, say how much churn the code review caused and discuss it with the user. A hotfix is held to the same bar for `stage` as any feature.
7. **Open the pull request into `stage`,** on the maintainer's word, and merge it as a real merge with both branch names in the title:
   ```
   git push -u origin hotfix/<id>-<name>
   gh pr create --base stage --head hotfix/<id>-<name> --title "Merge branch 'hotfix/<id>-<name>' into stage" --body "<the fix>"
   gh pr merge <number> --merge --subject "Merge branch 'hotfix/<id>-<name>' into stage" --body "Pull-request: <the pull request's URL>"
   ```
   A conflict is yours to resolve, by the `merge/…` branch in `/feature-promotion-flow`, and still by pull request.
8. **Run the suite on `stage`, then have it checked by a fresh QA agent,** as steps 7 and 8 in `/fpf-release`: the whole suite on the named commit of `stage`, then an agent started for this hotfix, that has built nothing in the project, with the brief at the end of that skill. The release is the one fix. If either fails, the fix is corrected on the hotfix branch, its own tests are run again, and it is code reviewed again where the correction is to a defect or a risk; `stage` is reset to `main` again, or the correction merged on top, as "Resetting `development` and `stage`" in `/feature-promotion-flow` guides; then the suite is run again, and QA checks again what changed.
9. **Promote and tag,** on the maintainer's word, as step 12 in `/fpf-release`.
10. **`main` goes into `development` by pull request,** as the end of that step. That pull request is how `development` gets the fix; the features on it stay where they are, and a conflict with one of them shows in that pull request and is yours to resolve.
