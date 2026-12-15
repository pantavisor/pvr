# Agent instructions

- Follow [CONTRIBUTING.md](CONTRIBUTING.md), especially the release rules.
- For a release, create the commit and tag locally with `ci/release.sh NNN`
  before publication. Review that commit and tag, then publish those same
  objects with the push commands printed by the script.
- Write commit messages as Conventional Commits.
- Never delete, move or recreate a published tag.

## Plan and review every feature before implementation

Write a plan for every feature before starting implementation. Use the
repository's existing planning location or the feature's issue. Describe the
goal, scope, proposed approach, affected components, relevant risks and how
the feature will be verified.

Have an independent reviewer assess the plan against the relevant code,
docs and laws. Review whether it meets the goal, fits the repository's
architecture, covers dependencies and failure cases, and gives a concrete
way to verify the intended outcome. Revise the plan and have material
changes reviewed until verified blockers are resolved. Start implementation
only after the plan passes review. Review any material change to the plan
before implementing it.

## Choose reviewers for plans and code

Use a council of independent reviewers on different models whenever T3 Code
or other provider CLIs can run it. Check T3 Code's available providers and
models first when T3 Code is present. If it cannot run a council, check
provider CLIs for working access to distinct models before falling back to
one reviewer. Follow the code-review-council skill when it is available.
Give each reviewer the same brief and collect
independent reports before reconciling the findings.

If neither route can run a council, use one independent model in a fresh
subagent or session. For every plan or code review, give reviewers only the
review material, the relevant repository context and the brief. Keep the
author's working context out of the review.

## Review before every push or merge

Never push or merge changes without an independent review that meets the
applicable threshold below. Use the reviewer selection rules above and give
every reviewer this brief.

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
verified findings that block the applicable verdict and record any verified
findings carried forward. After fixes, rerun the repository's applicable
checks (including its law checks where configured) and start a fresh review
of the updated change. Give follow-up reviewers the previous scores and what changed.
Repeat until the applicable verdict is reached. The review must cover the
changes actually being pushed or merged. Review any changes made after
the review before pushing or merging them.

- **Ready to push** requires an overall score of at least 8 and no open
  confirmed high finding.
- **Ready to merge** requires an overall score of at least 9 on the whole
  branch and no open confirmed high or medium finding.

For a council review, each reviewer must reach the applicable score and
the combined verified findings must meet the applicable severity rule.
Record the scores and reviewer models in the review report. Include the
scores in the pull or merge request when there is one.
