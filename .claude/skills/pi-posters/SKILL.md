---
name: pi-posters
description: Draw the three release-note posters for a Pi for Go release from its poster brief (the Go Gopher and the pi mascot in subway-etiquette scenes). Use after a release's poster brief is written, or when asked to redraw a poster.
---

# Pi for Go release posters

Three finished static posters, attached to the GitHub Release and an X post.
Each explains one change in the release through an amusing station-etiquette
scene with the Go Gopher and pi's eyed Greek π. You draw them as SVG, in
Python, with the helpers in `series.py`. No image model is involved.

The input is the release's poster brief. Keep its facts, qualifiers, headlines
and exact corner tag. KIT below is this folder.

## 1. Look first
1. Run `KIT/setup.sh` (fonts and librsvg), then
   `python3 KIT/references.py REFS`, with REFS a new folder in your scratch
   space. The repo keeps no pictures, so this draws the approved editions.
2. VIEW these with the Read tool, before planning anything:
   - `REFS/v1.10.38/contact-sheet.png` and `REFS/v1.9.37/contact-sheet.png`:
     the standard. Your set should look like the next page of this series.
   - `REFS/v1.10.38/01-original-names-review.png` and
     `03-one-ticket-review.png`: drawing and lettering up close.
   - `REFS/v1.10.38/02-really-ready-phone.png`: how small it is really seen.

   The owner has rejected Gophers as "goofy" and "proportions are weird". Those
   had a shortened torso, resized eyes and an altered muzzle, to make him crouch.
3. Read `series.py` in full and `examples/v1.10.38/draw.py`, the code behind
   the v1.10.38 set.

## 2. Plan three scenes, in writing
Write `art-direction.md` in the edition folder: for each poster, one paragraph
on the scene, who does what, which hand touches which prop, and how the
software shows. Then check the plan:
- **The software is visible.** A metaphor alone has been sent back as too
  vague. Name the real thing on a sign, screen or label (KEPT TERMINAL, REMOTE
  FILES, a filename), as the references do.
- **The right way is the scene.** Show the old wrong way only as a small,
  crossed-out aside, or leave it out. One Gopher per poster. The brief's "wrong
  way / right way" explains the idea; it is not a request for two panels.
- **Three different stagings.** Vary who is left and right, scale, cropping
  (behind a counter, inside a screen) and action. Not one standing pair with
  the props swapped.
- **It reads in two seconds at phone size.** One action, few props. Leave the
  yellow empty where nothing is needed.

## 3. Draw
Editions live on the `release-posters` branch, never on `main`. **Only text is
saved there**: the SVGs, code and notes. PNGs and the ZIP last as long as the
session; the branch's `.gitignore` keeps them out, so never force-add one.
Work in a separate checkout, outside the repo:

    git fetch origin release-posters
    git worktree add -B release-posters ~/release-posters origin/release-posters
    mkdir ~/release-posters/<version>

EDITION below is `~/release-posters/<version>`. Keep the code repo's own
checkout on `main` and clean. Put `brief.md`, `edition.json` (format: the top
of `export.py`) and your `draw.py` in EDITION. `draw.py` starts with
`from series import *` and writes beside itself. Then:

    PYTHONPATH=KIT python3 EDITION/draw.py
    python3 KIT/export.py EDITION

The characters:
- The Gopher's head and body are fixed: `Gopher(...).core('gopher-core-N')`,
  uniform scale, mirror, and a tilt of at most about 8 degrees. Usual scale is
  .75 to .95. Never redraw, squash or cover his face. Hats sit on `head_top`.
- He is attentive and capable, looking at what he is doing. Never distressed,
  sleepy or goofy. He stands, or is cropped by a counter or frame; no
  crouching, sitting or running.
- `Gopher.at()` gives the shoulders and hips, `reach()` draws an arm from a
  shoulder to a hand, `legs()` stands him on the floor. The floor band starts
  at y=916; feet and shadows belong around y=960 to 985.
- pi is `pi_body(...)`: copy the numbers of a pose in the example and shift
  them. Warm white, two legs, two eyes, thin black arms (`path(..., sw=6)`)
  with `hand(x, y, 11, PAPER)`. pi stands about as tall as the Gopher.

The rest:
- Layer order: back scenery, legs, body, arms, prop, then the hands that hold
  it. A hand must overlap its prop's edge; nothing floats unless it hangs from
  something.
- Every scene element is a named `<g id="...">`.
- Scene area: y 380 to 1000, x 40 to 860. Colours only from `series.py`, plus a
  darker tone for folds. Outlines 5 to 7 px, small details 2 to 4.
- Signs: `label()`. Filenames and tool names: `mono()`. Nothing under size 13;
  whatever carries the point is 20 or more.
- Captions: one lead line and one or two more, plain words, each a fact from
  the brief. Keep what is automatic, optional or limited. Invent no numbers,
  model names or guarantees. Example filenames are fine.
- Treat every WARNING from the script as something to fix.

## 4. Review, with your eyes
The checks in `export.py` can't judge a drawing. After every render, VIEW each
`-review.png` and each `-phone.png`, then `contact-sheet.png` beside
`REFS/v1.10.38/contact-sheet.png`. For each poster, answer:
1. Is every hand attached to an arm and touching its prop?
2. Does any line, limb or prop cross a face, a word or another prop by accident?
3. Do both feet stand on the floor, and does each prop have a support?
4. Is he looking at the action?
5. Is all text inside its box, inside the margins, and readable on the phone?
6. Covering the caption: could someone say what software thing this is about?
7. Would it pass unnoticed among the reference editions?

Fix and render again until all are yes. Then give the renders, the references
and the brief, but not your code or your reasoning, to a fresh subagent. Ask it
to list what is wrong with each poster against the seven questions and the
brief, worst first. Fix what is real and look again. Stop after three such
rounds and say what is left.

## 5. Deliver
Saved on the branch (text): `brief.md`, `edition.json`, `draw.py`, the three
SVGs, `alt-text.md` (one short paragraph a poster), `art-direction.md`, and a
`README.md` that lists the posters in order and carries this credit:

> The Go Gopher is an adaptation of Renée French's character, used under
> [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)
> ([provenance](https://go.dev/blog/gopher)). The eyed π comes from the
> [Pi custom-header example](https://github.com/earendil-works/pi/blob/main/packages/coding-agent/examples/extensions/custom-header.ts).

Commit EDITION on `release-posters`, check that no image is in it, and push that
branch and nothing else from that checkout:

    git -C ~/release-posters add <version>
    git -C ~/release-posters commit -m "posters: <version>"
    git -C ~/release-posters show --stat --format= HEAD
    git -C ~/release-posters push origin release-posters

If the kit itself needed a fix, commit that to `main` separately and say so in
the report.

**Hand over the images in the session.** Send `contact-sheet.png`, the three
full-size PNGs and the ZIP with SendUserFile (load it with ToolSearch if it is
deferred). It is the only way the owner gets them, so say plainly in the report
whether it worked. If it did not, give the owner these commands, which redraw
them from the saved text on any machine with the repo:

    git fetch origin release-posters && git worktree add ../release-posters origin/release-posters
    .claude/skills/pi-posters/setup.sh
    python3 .claude/skills/pi-posters/export.py ../release-posters/<version>

Never post them, and never attach them to a Release, unless the owner asks.
