# v1.12.40 poster brief (3 posters)

Context for all three: the app is an AI helper that talks to many AI
services. The gopher is the Go version of the app and the pi mascot is
the original app; the Go version copies what pi does. Each poster
explains one change in this release, framed as good manners: the gopher
or pi doing the right thing, sometimes shown next to the old wrong way.
Corner tag: "v1.12.40 · tracking pi 1.12.0".

## 1. Big files are saved whole or not at all
- The feature: the helper can work on a computer somewhere else. Before, if
  the connection dropped while it was sending a large file there, the other
  computer was left with half a file. Now the pieces wait to one side until
  every one has arrived, and only then is the file saved. If the line drops
  midway, any older copy is untouched. It is automatic, for files over half a
  megabyte.
- What to show: a parcel desk. Three of four numbered parcels are on the
  counter and the clerk holds the SAVED stamp in the air until the fourth is
  handed over. The older copy still hangs safely on the wall.
- Headline: "All here? Now save."

## 2. No more empty windows popping up
- The feature: on Windows, when the helper worked with another computer from
  the background, an empty black window could pop up on the screen. Now those
  background programs start without one. Only on Windows; automatic.
- What to show: someone reading in peace on their screen, while the gopher
  keeps the black window tucked against himself, off the screen.
- Headline: "Keep your windows to yourself."

## 3. The time limit starts when the command does
- The feature: a command can be given a time limit. Before, the time spent
  getting the command started was counted too, so a slow start could use up
  the limit. Now the clock starts once the command is running. Only matters
  for commands that have a time limit.
- What to show: a race start. The gopher starts the stopwatch when pi is at
  the start line, not while pi was getting ready.
- Headline: "Start the clock at the start."
