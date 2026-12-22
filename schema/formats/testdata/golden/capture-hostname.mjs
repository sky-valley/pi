// Captures Node's `new URL(value).hostname` — the oracle behind
// TestWHATWGHostnameGolden.
//
//   node --no-opt --no-maglev capture-hostname.mjs <capture.json> <out.json>
//
// <capture.json> is the format golden (capture-6536f8012.json): every value
// it fed the url format is parsed again with new URL, with the extra values
// below, and a row records [value, hostname] or [value, null] where new URL
// throws. A value holding a lone surrogate is parsed as value.toWellFormed(),
// the string a JSON decoder hands Go. The flags are capture.mjs's, for the
// same reason.
//
// hostname-v22.24.0.json is a capture under Node v22.24.0 (Ada 2.9.2, ICU
// 78.3, Unicode 17.0).
import fs from "node:fs";

const [captureFile, outFile] = process.argv.slice(2);
if (!captureFile || !outFile) {
	console.error("usage: node --no-opt --no-maglev capture-hostname.mjs <capture.json> <out.json>");
	process.exit(2);
}
if (!process.execArgv.includes("--no-opt") || !process.execArgv.includes("--no-maglev")) {
	console.error("run with node --no-opt --no-maglev (see capture.mjs)");
	process.exit(2);
}

const capture = JSON.parse(fs.readFileSync(captureFile, "utf8"));
const values = new Set();
for (const [value, results] of capture.rows) if ("url" in results) values.add(value.toWellFormed());

// Hosts the format corpus does not spell: percent-encoded and Unicode full
// stops, ignored code points, a missing "//", serialized IPv4 and IPv6
// forms, opaque hosts that are percent-encoded, file's localhost, and ports
// and hosts that make new URL throw.
for (const value of [
	"https://pi%2Edev/x",
	"https://pi\uff0edev/x",
	"https://pi\u3002dev/x",
	"https://pi\u00ad.dev/x",
	"https:pi.dev",
	"http://pi.dev/%zz",
	"https://pi.dev:99999/",
	"https://evil.com%2Fpi.dev/",
	"HTTPS://RADIUS.PI%2EDEV/v1",
	"https://\uff30\uff29.dev/x",
	"https://user:pass@pi.dev:8443/x",
	"http://0x7f.1/",
	"http://0177.0.0.1./",
	"http://4294967295/",
	"http://4294967296/",
	"http://1.2.3.4.5/",
	"http://[::1]:9/",
	"http://[0:0:0:0:0:0:0:1]/",
	"http://[1:0:0:2:0:0:0:3]/",
	"http://[1:0:2:0:3:0:4:0]/",
	"http://[0:0:1:0:0:0:0:0]/",
	"http://[ABCD:0:0::1]/",
	"http://[::ffff:1.2.3.4]/",
	"http://[1:2:3:4:5:6:7::]/",
	"http://[::1:2:3:4:5:6:7]/",
	"foo://PI.DEV/x",
	"foo://h\u00e9llo/",
	"foo://a%2eb/",
	"foo://a\u0001b/",
	"foo:/x",
	"foo:x",
	"foo://",
	"file:///x",
	"file://localhost/x",
	"file://LOCALHOST/x",
	"file://pi.dev/x",
	"file://C:/x",
	"mailto:a@pi.dev",
	"pi.dev",
	"",
]) values.add(value);

const rows = [];
for (const value of values) {
	let hostname = null;
	try {
		hostname = new URL(value).hostname;
	} catch {}
	rows.push([value, hostname]);
}
const head = { node: process.version, versions: { icu: process.versions.icu, unicode: process.versions.unicode, ada: process.versions.ada } };
// One row per line, so a recapture diffs by value.
const body = rows.map((r) => JSON.stringify(r)).join(",\n");
fs.writeFileSync(outFile, `${JSON.stringify(head).slice(0, -1)},"rows":[\n${body}\n]}\n`);
console.error(`${rows.length} values -> ${outFile}`);
