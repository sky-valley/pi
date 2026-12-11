// Captures the frames upstream's TypeScript client sends for file searches
// (wire_test.go's TestSendsUpstreamsSearchFrames), against a daemon whose
// input is recorded by a tee in front of it.
//
// Run from a directory whose node_modules hold @earendil-works/pi-env 1.9.1
// (npm), as
//
//	node search.mts <daemon> <record file> > <path of testdata/wire>/search.json
//
// with a daemon that has feature search (the recorded frames are the client's).
import { createHash } from "node:crypto";
import { mkdirSync, mkdtempSync, readFileSync, realpathSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { BACKGROUND_CONTEXT } from "@earendil-works/chord/context";
import { getOrThrow } from "@earendil-works/pi-durable/env";
import { Connection, RemoteExecutionEnv } from "@earendil-works/pi-env";

const [daemon, record] = process.argv.slice(2) as [string, string];
const context = BACKGROUND_CONTEXT;
const root = realpathSync(mkdtempSync(join(tmpdir(), "pi-env-wire-")));
mkdirSync(join(root, "src"));
writeFileSync(join(root, "src", "main.go"), "");
const connection = new Connection({ command: ["sh", "-c", 'r=$0 d=$1; shift; tee "$r" | exec "$d" "$@"', record, daemon] });
const env = new RemoteExecutionEnv({ connection, id: "pi-env:wire", cwd: root });

await connection.info();
const search = getOrThrow(
	await env.openFileSearch(
		".",
		{ gitignore: false, exclude: ["out"], defer: ["node_modules", "*.app"], maxEntries: 1000 },
		context,
	),
);
getOrThrow(await search.query("dev", { limit: 5 }, context));
getOrThrow(await search.query("src/", undefined, context));
await search.close(context);
const below = getOrThrow(await env.openFileSearch("src", undefined, context));
getOrThrow(await below.query("ma", { limit: 0 }, context));
await below.close(context);
// Refused before anything is sent.
if ((await env.openFileSearch(".", { maxEntries: 0 }, context)).ok) throw new Error("maxEntries 0 was accepted");
connection.close();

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
		json: json.replaceAll(JSON.stringify(root).slice(1, -1), "<root>"),
		payload: createHash("sha256").update(payload).digest("hex"),
	});
}
console.log(JSON.stringify({ frames }, null, "\t"));
