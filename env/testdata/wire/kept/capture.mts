// Captures the frames upstream's TypeScript client sends for
// TestKeptTerminalsSendUpstreamsFrames (kept_terminal_test.go): the
// scenario's openTerminal (with keep), attachTerminal, listTerminals and
// closeTerminal calls, in the same order, against a daemon whose input is
// recorded by a tee in front of it.
//
// Copy this file into upstream's packages/env at c4f758c56 (it needs no
// node_modules) and run, from there,
//
//	node --experimental-strip-types capture.mts <daemon> <record file> > <path of testdata/wire/kept>/frames.json
//
// with a daemon that keeps terminals (the recorded frames are the client's).
import { createHash } from "node:crypto";
import { mkdtempSync, readFileSync, realpathSync, rmSync } from "node:fs";
import { join } from "node:path";
import { Connection } from "./src/connection.ts";
import { attachTerminal, closeTerminal, listTerminals, openTerminal } from "./src/terminal.ts";

const [daemon, record] = process.argv.slice(2) as [string, string];
// Short: kept terminals' sockets live under the daemon's TMPDIR.
const root = realpathSync(mkdtempSync("/tmp/pi-env-wire-"));
const connection = new Connection({
	command: ["/usr/bin/env", `TMPDIR=${root}`, "sh", "-c", 'r=$0 d=$1; shift; tee "$r" | exec "$d" "$@"', record, daemon],
});

await connection.info();
const terminal = await openTerminal(connection, {
	cwd: root,
	argv: ["sh", "-c", "read x; exit 0"],
	env: { TERM: "xterm" },
	inheritEnv: true,
	cols: 80,
	rows: 24,
	keep: { scope: "w", tag: { n: 1 } },
	onData: () => {},
});
terminal.resize(100, 30);
await terminal.foreground();
terminal.write("ok\n");
await terminal.exited;
await listTerminals(connection, "w");
const attached = await attachTerminal(connection, { scope: "w", id: terminal.kept!, from: 1, onData: () => {} });
await attached.exited;
const closed = await openTerminal(connection, { cwd: root, argv: ["sleep", "5"], cols: 80, rows: 24, keep: { scope: "w" }, onData: () => {} });
closed.close();
await closed.exited;
const detached = await openTerminal(connection, { cwd: root, argv: ["sleep", "5"], cols: 80, rows: 24, keep: { scope: "w" }, onData: () => {} });
detached.detach();
await detached.exited.catch(() => {});
await closeTerminal(connection, "w", detached.kept!);
await closeTerminal(connection, "w", terminal.kept!);
await connection.close();

// The recorded stream: frames after nothing (the client writes no sync line).
const stream = readFileSync(record);
const frames: unknown[] = [];
for (let offset = 0; offset + 4 <= stream.length; ) {
	const length = stream.readUInt32BE(offset);
	const type = stream.readUInt8(offset + 4);
	const id = stream.readUInt32BE(offset + 5);
	const jsonLength = stream.readUInt32BE(offset + 9);
	const json = stream.subarray(offset + 13, offset + 13 + jsonLength).toString("utf8");
	const payload = stream.subarray(offset + 13 + jsonLength, offset + 4 + length);
	offset += 4 + length;
	if (type === 6) continue;
	frames.push({
		type,
		id,
		json: json.replaceAll(JSON.stringify(root).slice(1, -1), "<root>").replace(/"id":"[a-z2-7]{12}"/g, '"id":"<kept>"'),
		payload: createHash("sha256").update(payload).digest("hex"),
	});
}

rmSync(root, { recursive: true, force: true });
process.stdout.write(`${JSON.stringify({ frames }, null, "\t")}\n`);
process.exit(0);
