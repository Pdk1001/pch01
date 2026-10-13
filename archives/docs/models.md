# Model Recommendations

Use this as a quick default when choosing a model in VS Code / OpenRouter.

| Task | Best default | Why |
|---|---|---|
| Coding | Claude Sonnet 5 | Strong balance of code quality, reasoning, and cost |
| Debugging | GPT-5.4 | Best choice when correctness matters more than spend |
| Planning | Claude Sonnet 5 | Good at structured thinking without GPT-5.4 cost |
| Fast chat | DeepSeek equivalent | Lower-cost option for quick questions and drafts |

## Practical rule of thumb

- Use Claude Sonnet 5 for most day-to-day coding and review work.
- Use GPT-5.4 when a task is tricky, ambiguous, or high impact.
- Use DeepSeek when you want speed and low cost over maximum polish.

## Two-phase workflow

- Planning phase: use Claude Sonnet 5 or GPT-5.4 to decide the approach, check edge cases, and define the implementation steps.
- Implementation phase: switch to a smaller model like DeepSeek for mechanical edits, boilerplate, and repetitive code changes.
- Review phase: switch back to Claude Sonnet 5 or GPT-5.4 to validate the result before you trust it.

This works well because the expensive reasoning happens once, while the repetitive work is done by a cheaper model.

## DeepSeek equivalents

Pick the closest available OpenRouter DeepSeek model, usually one of these:

- DeepSeek V3 for general purpose work
- DeepSeek R1 for heavier reasoning

## Short version

- Coding: Claude Sonnet 5
- Debugging: GPT-5.4
- Planning: Claude Sonnet 5
- Fast chat: DeepSeek