# ADR-0281: Every dialog opens and closes alike

- **Status:** Accepted
- **Implementation:** Partial
- **Date:** 2026-11-29
- **Deciders:** Project initiators. The review of release v0.21.6 counted 34 dialogs that each open, close and clean up with code of their own; asked on 2026-11-29, the maintainer decided to bring them to one building block. Accepted on 2026-12-10 at the requester's request, together with every other record still proposed then. The open questions below were not settled with the acceptance.
- **Open question:** whether the building block should also give every dialog one frame — a heading, a close button, a row of actions — which would change how the dialogs look and is left out here; and whether a click beside a dialog should close it everywhere or nowhere, which today differs from dialog to dialog.
- **Question checked:** 2026-11

## Context and problem statement

The app's questions — a confirmation, a line to type, a notice — come from one module since ADR-0031, with one look and one behaviour. Every other dialog — a form, a picker, a viewer — was written where it is used: it put itself on the page, opened itself, listened for Escape, closed and removed itself. Thirty-three places did this, each a little differently. Some returned the focus to where it was, most did not: after closing, a keyboard user was at the top of the page. Some freed what they held only on one of their ways out.

The question: what is shared between dialogs whose content has nothing in common?

## Decision drivers

- A person who closes a dialog is where they were before: the focus returns (WCAG 2.4.3).
- Whatever way a dialog closes — its own buttons, Escape, a form — it is taken off the page and what it held is freed, once.
- The dialogs keep their content, their look and their own rules, such as asking before unsaved work is dropped.
- A change that can be made module by module, each step small enough to review and to test.

## Considered options

1. Leave each dialog as it is and fix the focus where someone notices.
2. One function that shows a dialog and returns the way to leave it; the content stays the caller's.
3. One component that builds the whole dialog from a description: heading, body, actions.

## Decision outcome

Chosen option: **2, one function**, `showDialog` in `dialogs.js`, beside the questions.

- `showDialog(dialog, { onClose, focus })` puts the dialog on the page and opens it modally, gives the focus to `focus` where one is named, and returns `leave`.
- The dialog closes by `leave(value)`, by Escape, or by a form with method `dialog`. However it closes, it is removed from the page, the focus returns to the element that had it before — if that is still on the page — and `onClose` runs once, with the value `leave` was given. `leave` does this at once, not in a later task, so what the caller does next finds the page as it will stay.
- A dialog that must not close on Escape without a question keeps its own `cancel` listener, as before.
- The modules are moved over in groups, each a pull request of its own; when the last is moved, a test keeps `showModal` to this one module.

ADR-0031 stays as it is; its questions and this function live in the same module.

### Consequences

- Good: closing any dialog returns the focus; cleaning up happens on every way out.
- Good: a new dialog needs one call, and cannot forget either.
- Bad: the dialogs still look and are laid out differently; this record does not make them one design.
- Neutral: where a caller moves the focus itself after closing — the editor returns it to the text — the caller's move comes last and wins.

## Pros and cons of the options

### 1. Leave them

Its strongest form: thirty-three working dialogs are thirty-three chances to break one; the focus can be fixed in the few that matter.

- Good: no risk now.
- Bad: the next dialog is written the old way again, and "the few that matter" are not the same for a keyboard user.

### 2. One function

- Good: small, mechanical to adopt, testable by the browser test that already opens most dialogs.
- Bad: only behaviour is shared.

### 3. One component

Its strongest form: one frame gives one look, one place for the heading and the close button, and nothing left to forget; it is what a design system would do.

- Good: uniform to the eye as well.
- Bad: the dialogs range from a three-line form to a full-screen modeller; a description that fits all is either too weak for the large ones or as large as they are, and adopting it means redesigning each dialog, not moving it.
