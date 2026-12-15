# Agent instructions

- Follow [CONTRIBUTING.md](CONTRIBUTING.md), especially the release rules.
- Write commit messages as Conventional Commits.
- Never delete, move or recreate a published tag.

## Review before every push or merge

Never push or merge changes without an independent review that meets the
applicable threshold below. One reviewer is enough. The agent that wrote the
change must start a fresh reviewer (a subagent or a new session) with only the
diff, the relevant repository material and this brief.

1. **Scope.** Provide `git diff <base>...HEAD`, any uncommitted changes
   intended for the branch, and the relevant docs, plans and `LAWS.md`
   files. Review the proposed change and the code it touches.
2. **Rubric.** Apply the [review rubric](REVIEW_RUBRIC.md), including its
   dimension weights, score anchors, caps and performance evidence rules.
3. **Report.** Give an overall score out of 10 and a score per applicable
   dimension with a one-line reason citing a location. Number the findings
   and include `file:line`, quoted code, the problem, why it matters, a
   concrete fix, severity (high, medium, low) and confidence (confirmed,
   likely, possible). Identify what works well and should stay.

Verify each high or medium finding against the code before editing. Fix
findings that hold, rerun the repository's applicable checks (including its
law checks where configured), and have a fresh reviewer assess the updated
change. Give follow-up reviewers the previous scores and what changed.
Repeat until the applicable verdict is reached. The review must cover the
changes actually being pushed or merged. Review any changes made after
the review before pushing or merging them.

- **Ready to push** requires an overall score of at least 8 and no open
  confirmed high finding.
- **Ready to merge** requires an overall score of at least 9 on the whole
  branch and no open confirmed high or medium finding.

Record the scores in the pull or merge request and the reviewer model in
the review report.
