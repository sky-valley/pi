# The cases of oracle.jsonl.gz (see harness.rs): pattern and haystack pairs, one JSON
# object per line, from fixed lists and a seeded generator.
import json, random
r = random.Random(20261211)
paths = ["src/ChatViewModel.kt", "Development/pi/README.md", "Development/pi/DEVELOPMENT.md", "Documents/devel.txt",
  "feature/src/ChatViewModel.kt", "viewmodel/build.gradle", "Photos/database/DataModelVersion.plist", "Development/pi/x",
  "p2/docs/plugin-hooks.md", "p2/plugins/x/worker.ts", "node_modules/left-pad/index.js", "a b/c d", "foo/bar", "bar/foo",
  "foobar", ".cache/x/development.log", "Développement/pi/x.md", "a😀b/y.md", "docs/a/notes.md", "src/index.ts", "src/indexer.ts",
  "Café/menu.txt", "éx", "naïve/ÜBER.txt", "STRASSE/straße", "İstanbul/ıi", "ΣΟΦΙΑ/σοφίας", "你好/世界.txt",
  "👨‍👩‍👧/family", "🇩🇪🇫🇷/flags", "क्षत्रिय/हिन्दी", "한국어/ᄀᄀ각", "ſtar/long s", "Ⲽxx/ⲽxx", "tab\there", "vt\x0bhere",
  "  leading/space", "trailing/space  ", "x/y/z/w", "a/b/c.txt", "README", "readme.md", "deep/x/y/README", "Makefile", "ABC123def",
  "camelCaseWord", "snake_case_word", "kebab-case-word", "dots.in.name.tar.gz", "UPPER/lower/MiXeD", "İ̇dotted", "ﬁle/ligature",
  "Ⅻ/roman", "１２３/fullwidth", "x̀́̂y", "ᴀʙᴄ/smallcaps", "ⁱⁿ/sup", "ᴀᴃ/data2", "ⁱↄ/data3"]
alpha = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789/._- "
uni = ["é", "É", "ß", "ſ", "İ", "Σ", "ς", "你", "Ⲽ", "́", "😀", "‍", "🇩", "क", "्", "ᄀ", "ä", "Ä", "ø", "ł", "ᴀ", "ₘ", "\u0085", " ", "　"]
def rand_text(n, unip=0.1):
    return "".join(r.choice(uni) if r.random() < unip else r.choice(alpha) for _ in range(n))
words = ["dev", "Dev", "readme", "vm", "VM", "ViewModel", "devpi", "plug", "p2/plug", "index", "node", "x.js", "log", "dpx", "by", "docs/nts",
  "foo bar", "^foo", "bar$", "^foo$", "'oo", "!bar", "!^foo", "!bar$", "\\!foo", "\\^foo", "\\'foo", "foo\\$", "foo\\ bar", "a\\ b",
  "é", "e", "cafe", "café", "über", "uber", "strasse", "ß", "σοφ", "ΣΟΦ", "你", "family", "flags", "क्ष", "한", "star", "ⲽ", "Ⲽ",
  "  ", "", "$", "^", "!", "'", "x y z", "abc", "123", "camel", "cw", "kcw", "tgz", "mixed", "i", "İ", "ı", "ﬁ", "fi", "Ⅻ", "xii", "１", "1",
  "xy", "ᴀ", "a", "readme.md", "README", "make", "deep", "dots name", "'dots", "'a.t", "^.cache", "^ ", "\t", "md$", "'.md", "'md$", "!md", "^d !md"]
cases = []
for p in words:
    for h in paths:
        cases.append({"pattern": p, "haystack": h})
for _ in range(2500):
    h = rand_text(r.randint(1, 40), 0.15)
    if r.random() < 0.5:
        k = r.randint(1, len(h))
        i = r.randint(0, len(h) - 1)
        p = "".join(c for c in h[i:i+k] if r.random() < 0.6)
        if r.random() < 0.3: p = p.upper()
        if r.random() < 0.2: p = r.choice(["'", "^", "!", ""]) + p + r.choice(["", "$", " " + rand_text(2, 0)])
    else:
        p = rand_text(r.randint(1, 6), 0.1)
    cases.append({"pattern": p, "haystack": h})
# long haystacks: the greedy fallback
for n in (300, 2100, 6000):
    for p in ("abc", "xyzzy", "a/b", "q"):
        h = rand_text(n, 0.02)
        cases.append({"pattern": p, "haystack": h})
        cases.append({"pattern": p, "haystack": h + "/abc/xyzzy"})
for c in cases:
    print(json.dumps(c, ensure_ascii=False))
