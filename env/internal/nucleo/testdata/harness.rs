// The harness that captured oracle.jsonl.gz: src/bin/nucleo.rs of a cargo
// crate depending on nucleo-matcher = "=0.3.1" and serde_json, built in
// release mode on Linux and run as
//
//	python3 cases.py | nucleo > golden.jsonl
//
// (the oracle is that output behind a comment line, gzipped).
use nucleo_matcher::pattern::{AtomKind, CaseMatching, Normalization, Pattern};
use nucleo_matcher::{Config, Matcher, Utf32Str};
use serde_json::{Value, json};
use std::io::BufRead;

fn kind(k: AtomKind) -> &'static str {
    match k { AtomKind::Fuzzy => "fuzzy", AtomKind::Substring => "substring", AtomKind::Prefix => "prefix", AtomKind::Postfix => "postfix", AtomKind::Exact => "exact", _ => "?" }
}

fn main() {
    let mut matcher = Matcher::new(Config::DEFAULT.match_paths());
    for line in std::io::stdin().lock().lines() {
        let case: Value = serde_json::from_str(&line.unwrap()).unwrap();
        let pattern_text = case["pattern"].as_str().unwrap();
        let haystack = case["haystack"].as_str().unwrap();
        let pattern = Pattern::parse(pattern_text, CaseMatching::Ignore, Normalization::Smart);
        let mut buf = Vec::new();
        let h = Utf32Str::new(haystack, &mut buf);
        let hchars: Vec<u32> = h.chars().map(|c| c as u32).collect();
        let hascii = h.is_ascii();
        let atoms: Vec<Value> = pattern.atoms.iter().map(|a| {
            let n = a.needle_text();
            let mut idx = Vec::new();
            let mut buf2 = Vec::new();
            let h2 = Utf32Str::new(haystack, &mut buf2);
            let s = a.score(h2, &mut matcher);
            let si = a.indices(h2, &mut matcher, &mut idx);
            json!({"negative": a.negative, "kind": kind(a.kind), "needle": n.chars().map(|c| c as u32).collect::<Vec<_>>(), "ascii": n.is_ascii(), "score": s, "indicesScore": si, "indices": idx})
        }).collect();
        let score = pattern.score(h, &mut matcher);
        let mut indices = Vec::new();
        let iscore = pattern.indices(h, &mut matcher, &mut indices);
        let chars: Vec<char> = haystack.chars().collect();
        let mut uindices = Vec::new();
        let uscore = pattern.indices(Utf32Str::Unicode(&chars), &mut matcher, &mut uindices);
        println!("{}", json!({"pattern": pattern_text, "haystack": haystack, "ascii": hascii, "chars": hchars, "atoms": atoms, "score": score, "indicesScore": iscore, "indices": indices, "unicodeScore": uscore, "unicodeIndices": uindices}));
    }
}
