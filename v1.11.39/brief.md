# v1.11.39 poster brief (3 posters)

Context for all three: the app is an AI helper that talks to many AI
services. The gopher is the Go version of the app and the pi mascot is
the original app; the Go version copies what pi does. Each poster
explains one change in this release, framed as good manners: the gopher
or pi doing the right thing, sometimes shown next to the old wrong way.
Corner tag: "v1.11.39 · tracking pi 1.11.0".

## 1. When the newest Claude says no, ask again plainly
- The feature: the newest Claude models are strict about how the helper
  describes its tools. Before, if they disliked a description, the whole
  request simply failed. Now the helper quietly asks again with a plainer
  description, and the work carries on.
- What to show: a ticket gate. Wrong way: a gopher with a fancy, over-stamped
  ticket is stopped and stands there stuck. Right way: the gopher swaps it for
  a plain ticket and walks through.
- Headline: "Refused? Ask again, plainly."

## 2. Pictures come with their names
- The feature: when the helper looks at several pictures, the AI used to get
  them with no labels and couldn't tell which was which. Now every picture
  arrives with its file name.
- What to show: a coat check counter. Wrong way: a pile of identical unlabeled
  coats. Right way: the gopher hands each coat over with a numbered tag.
- Headline: "Please label your pictures."

## 3. The right file, even with a tricky name
- The feature: screenshot names on Macs hide special characters, such as an
  invisible narrow space before "PM". Before, the helper said "file not found"
  even though the file was right there. Now it checks the look-alike spellings
  until it finds it.
- What to show: a mail carrier with a letter whose name is spelled slightly
  differently from the door plate. Wrong way: the letter is returned to sender.
  Right way: the gopher compares the plate and delivers it to the right door.
- Headline: "Same name? Find the file."
