// The harness that wrote chars.txt: Rust's char properties that the Go port
// of the daemon's search reads, for every character. Built and run with the
// daemon's pinned toolchain (packages/env/daemon/rust-toolchain.toml):
//
//	rustc +1.100.1 -O chars.rs -o /tmp/chars && /tmp/chars > chars.txt
//
// Each property is a line per range of characters that have it ("lowercase
// 61 7a"), and "lower" lines give char::to_lowercase where it is not the
// character itself ("lower 130 69 307"). str::to_lowercase's Final_Sigma
// context reads two more properties core does not export; they are probed:
// "caseignorable" is Case_Ignorable, and "cased" is Cased of the characters
// that are not case-ignorable (the only ones the context reads it of).

fn lower(s: &str) -> Vec<char> {
    s.to_lowercase().chars().collect()
}

fn main() {
    let props: [(&str, fn(char) -> bool); 6] = [
        ("lowercase", char::is_lowercase),
        ("alphabetic", char::is_alphabetic),
        ("numeric", char::is_numeric),
        ("whitespace", char::is_whitespace),
        // "AΣcB": σ unless both sides of Σ end the word, so σ when c is
        // case-ignorable (B is cased) or cased.
        ("caseignorable", |c| {
            let after_b = lower(&format!("AΣ{c}B"))[1] == 'σ';
            // "AΣc": ς when c is case-ignorable (the word ends) or not cased.
            let after = lower(&format!("AΣ{c}"))[1] == 'ς';
            after_b && after
        }),
        // "cΣ": ς when c is cased and not case-ignorable.
        ("cased", |c| *lower(&format!("{c}Σ")).last().unwrap() == 'ς'),
    ];
    println!(
        "# Rust 1.100.1's char properties, Unicode {}.{}.{}: written by chars.rs, never edited.",
        char::UNICODE_VERSION.0,
        char::UNICODE_VERSION.1,
        char::UNICODE_VERSION.2
    );
    for (name, prop) in props {
        let mut start: Option<u32> = None;
        for c in 0..=0x110000u32 {
            let has = char::from_u32(c).is_some_and(prop);
            match (has, start) {
                (true, None) => start = Some(c),
                (false, Some(s)) => {
                    println!("{name} {s:x} {:x}", c - 1);
                    start = None;
                }
                _ => {}
            }
        }
    }
    for c in (0..=0x10ffffu32).filter_map(char::from_u32) {
        let l: Vec<char> = c.to_lowercase().collect();
        if l != [c] {
            let l: Vec<String> = l.iter().map(|l| format!("{:x}", *l as u32)).collect();
            println!("lower {:x} {}", c as u32, l.join(" "));
        }
    }
}
