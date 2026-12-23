# Pi for Go release posters

One folder per release: the brief, the code that draws the posters and the
three SVGs. No images are kept. To redraw an edition's PNGs and ZIP, from a
checkout of `main`:

    git fetch origin release-posters && git worktree add ../release-posters origin/release-posters
    .claude/skills/pi-posters/setup.sh
    python3 .claude/skills/pi-posters/export.py ../release-posters/<version>

The Go Gopher is an adaptation of Renée French's character, used under
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
