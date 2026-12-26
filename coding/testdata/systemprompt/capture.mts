// Captures what real pi's system-prompt.ts builds — the oracle behind
// coding/systemprompt_golden_test.go.
//
//   node capture.mts <pi-coding-agent package dir> <out.json> <version>
//   e.g. ... capture.mts <npm>/node_modules/@earendil-works/pi-coding-agent systemprompt-1.4.0.json 1.4.0
//
// The package dir is normally the published build (its
// dist/core/system-prompt.js and the @earendil-works/pi-ai it resolves), or a
// src shim exposing the same path (below). History: systemprompt-1.3.0.json
// (since replaced) came from the 1.3.0 build, the first that shipped the
// codemode docs line (upstream 6f1072cc0) and hiddenTools (c30840c2e); the
// goldens before it were src captures at e4c75a732/4259686d9, from before
// any build shipped the sectioned prompt.
//
// systemprompt-705d047cb.json (since replaced) was a src capture: upstream 705d047cb tightened
// the preamble, tools, docs and skills wording and the edit tool's guidelines
// after 1.4.0 shipped. The package dir was a shim whose
// dist/core/system-prompt.js re-exports
// packages/coding-agent/src/core/system-prompt.ts from
// `git archive 705d047cb packages/coding-agent/src`, run with
// --experimental-strip-types over the 1.4.0 build's node_modules. The same
// shim at 705d047cb^1 reproduces systemprompt-1.3.0.json byte for byte.
// Re-verify against the first build that ships 705d047cb (the BUILD wins).
//
// systemprompt-1.9.1.json is the npm 1.9.1 build's, the first that ships
// 705d047cb's wording and upstream 9a71cb569's model section: every case the
// 705d047cb src capture held came out byte for byte the same, and the model-*
// cases were added for 9a71cb569. systemprompt-1.10.0.json replaced it: the
// npm 1.10.0 build's, the same as 1.9.1's but for the version; and
// systemprompt-1.11.0.json and then systemprompt-1.12.0.json replaced that,
// each its npm build's and again the same but for the version.
//
// Each build case calls buildSystemPrompt, buildSystemPromptSections and
// buildSystemPromptState on its own, recording the value or the message it
// throws; a state keeps its `sections` key only when pi sets it.
//
// The inputs are the Go port's: toolSnippets is coding.ToolSnippets and
// toolGuidelines is what NewSession collects from the default tools'
// PromptGuidelines (the Go test checks the inputs against the Go values).
// PI_PACKAGE_DIR pins the documentation paths to /pkg, which the Go test
// passes as ReadmePath/DocsPath/ExamplesPath. JS objects whose key order
// matters (sections) are written as [name, value] pairs and built with
// Object.fromEntries.
import fs from "node:fs";
import path from "node:path";
import { pathToFileURL } from "node:url";

const [pkg, outFile, version] = process.argv.slice(2);
if (!pkg || !outFile || !version) {
	console.error("usage: node capture.mts <pi-coding-agent package dir> <out.json> <version>");
	process.exit(2);
}
process.env.PI_PACKAGE_DIR = "/pkg";
const { buildSystemPrompt, buildSystemPromptSections, buildSystemPromptState, diffSystemPromptSections } = await import(
	pathToFileURL(path.join(pkg, "dist/core/system-prompt.js")).href
);

const toolSnippets = {
	read: "Read file contents",
	bash: "Execute bash commands (ls, grep, find, etc.)",
	powershell: "Execute PowerShell commands",
	edit: "Make precise file edits with exact text replacement, including multiple disjoint edits in one call",
	write: "Create or overwrite files",
	grep: "Search file contents for patterns (respects .gitignore)",
	find: "Find files by glob pattern (respects .gitignore)",
	ls: "List directory contents",
	web_fetch: "Fetch a web URL and return readable text",
};
// The default tools' guidelines, keyed by name (agent-session.ts _rebuildSystemPrompt).
const defaultToolGuidelines = {
	read: ["Use read to examine files instead of cat or sed."],
	bash: ["You can inspect PI_* environment variables for current model and session details."],
	edit: [
		"Use edit for targeted changes. Batch changes to one file in a single call.",
		"Each edits[].oldText must exactly and uniquely match the original file. Keep matches short and non-overlapping; merge nearby changes without including large unchanged regions.",
	],
	write: ["Use write only for new files or complete rewrites."],
};
const demoSkill = { name: "demo", description: "d", filePath: "/proj/.pi/skills/demo/SKILL.md", disableModelInvocation: false };
const hiddenSkill = { name: "hidden", description: "no", filePath: "/proj/.pi/skills/hidden/SKILL.md", disableModelInvocation: true };
const agentsFile = { path: "/proj/AGENTS.md", content: "follow the rules" };

type Pairs = Array<[string, string | null]>;
type Input = Record<string, unknown> & { sections?: Pairs };

const builds: Array<{ name: string; input: Input }> = [
	{
		name: "default-tools",
		input: {
			selectedTools: ["read", "bash", "edit", "write"],
			toolSnippets,
			toolGuidelines: defaultToolGuidelines,
			cwd: "/proj",
		},
	},
	{
		name: "custom-prompt-assembly",
		input: {
			customPrompt: "You are a custom agent.",
			appendSystemPrompt: "Appended instructions.",
			selectedTools: ["read", "bash"],
			toolSnippets,
			promptGuidelines: ["Use read to examine files instead of cat or sed."],
			cwd: "/proj",
			contextFiles: [agentsFile],
			skills: [demoSkill],
		},
	},
	{
		name: "bash-only-custom-prompt",
		input: {
			customPrompt: "You are a custom agent.",
			appendSystemPrompt: "Appended instructions.",
			selectedTools: ["bash"],
			toolSnippets,
			cwd: "/proj",
			contextFiles: [agentsFile],
			skills: [demoSkill],
		},
	},
	{
		name: "bash-only-default-prompt",
		input: {
			selectedTools: ["bash"],
			toolSnippets,
			appendSystemPrompt: "Appended instructions.",
			cwd: "/proj",
			contextFiles: [agentsFile],
			skills: [demoSkill],
		},
	},
	{
		name: "empty-tool-set",
		input: { selectedTools: [], toolSnippets, cwd: "/proj", skills: [demoSkill] },
	},
	{
		name: "rules-order-trim-dedupe",
		input: {
			selectedTools: ["edit", "read", "bash", "edit"],
			toolSnippets: { read: "Read file contents", edit: "Edit" },
			toolGuidelines: {
				read: ["  shared rule  ", "\ufeffbom rule\ufeff", ""],
				edit: ["edit rule", "shared rule"],
				bash: ["bash rule", "\u0085nel rule"],
				grep: ["unselected rule"],
			},
			promptGuidelines: ["prompt rule", "shared rule", "   ", "\u00a0nbsp rule\u2028", "Be concise in your responses"],
			cwd: "/proj",
		},
	},
	{
		name: "selected-tools-default",
		input: { toolSnippets, toolGuidelines: defaultToolGuidelines, cwd: "/proj", skills: [demoSkill, hiddenSkill] },
	},
	{
		name: "force-system-prompt",
		input: {
			forceSystemPrompt: "Exact prompt.",
			customPrompt: "ignored",
			selectedTools: ["read"],
			toolSnippets,
			sections: [["Bad Name", "never validated"]],
			cwd: "/tmp",
		},
	},
	{ name: "force-system-prompt-empty", input: { forceSystemPrompt: "", cwd: "/tmp" } },
	// system-prompt.test.ts 'preserves an exact forced prompt without sections'.
	{ name: "force-system-prompt-exact", input: { forceSystemPrompt: "exact", cwd: "/tmp" } },
	// A forced prompt is taken as given: never trimmed, and no other option adds to it.
	{
		name: "force-system-prompt-verbatim",
		input: {
			forceSystemPrompt: "  spaced\n\n",
			appendSystemPrompt: "Appended.",
			contextFiles: [agentsFile],
			skills: [demoSkill],
			sections: [["plan_mode", "Plan only."]],
			cwd: "/tmp",
		},
	},
	{
		name: "custom-sections-default-prompt",
		input: {
			selectedTools: ["read"],
			toolSnippets: { read: "Read file contents" },
			appendSystemPrompt: "Append.",
			contextFiles: [agentsFile],
			skills: [demoSkill],
			cwd: "/proj",
			sections: [
				["plan_mode", "Plan only."],
				["tools", "Overridden tools."],
				["empty", ""],
				["cwd", "custom cwd"],
				["skills", "Custom skills."],
				["z-9_x", "last"],
			],
		},
	},
	{
		name: "custom-sections-custom-prompt",
		input: {
			customPrompt: "You are Exact.",
			selectedTools: [],
			cwd: "/tmp",
			sections: [
				["tools", "T"],
				["rules", "R"],
				["docs", ""],
			],
		},
	},
	{ name: "invalid-section-uppercase", input: { cwd: "/tmp", sections: [["plan", "x"], ["Plan", "y"]] } },
	{ name: "invalid-section-preamble", input: { cwd: "/tmp", sections: [["preamble", "x"]] } },
	{ name: "invalid-section-js-key-order", input: { cwd: "/tmp", sections: [["bad name", "x"], ["7", "y"]] } },
	{ name: "invalid-section-empty-name", input: { cwd: "/tmp", sections: [["", "x"]] } },
	{ name: "invalid-section-empty-content", input: { cwd: "/tmp", sections: [["Bad", ""]] } },
	{ name: "skills-hidden-only", input: { selectedTools: ["read"], toolSnippets, cwd: "/proj", skills: [hiddenSkill] } },
	{ name: "empty-custom-prompt", input: { customPrompt: "", selectedTools: [], cwd: "/proj" } },
	// system-prompt.test.ts "hidden tools" (upstream c30840c2e): hidden tools leave the
	// tool list and the rules, and a hidden reader keeps skills with an indirect hint.
	...([
		["hidden-tools-readers", ["read", "bash"]],
		["hidden-tools-read", ["read"]],
		["hidden-tools-none", []],
		["hidden-tools-unselected", ["grep", "run-not-selected"]],
	] as const).map(([name, hiddenTools]) => ({
		name,
		input: {
			selectedTools: ["read", "bash", "run"],
			hiddenTools: [...hiddenTools],
			toolSnippets: { read: "Read files", bash: "Run commands", run: "Run a task" },
			toolGuidelines: { read: ["Use read for files."], run: ["Prefer run."] },
			skills: [demoSkill],
			cwd: "/proj",
		},
	})),
	{
		name: "hidden-bash-only-custom-prompt",
		input: {
			customPrompt: "You are a custom agent.",
			selectedTools: ["bash", "edit"],
			hiddenTools: ["bash"],
			toolSnippets,
			toolGuidelines: defaultToolGuidelines,
			cwd: "/proj",
			skills: [demoSkill],
		},
	},
	{
		name: "hidden-everything-default-prompt",
		input: {
			selectedTools: ["read", "bash", "edit", "write"],
			hiddenTools: ["read", "bash", "edit", "write"],
			toolSnippets,
			toolGuidelines: defaultToolGuidelines,
			cwd: "/proj",
			skills: [demoSkill, hiddenSkill],
		},
	},
	// system-prompt.test.ts 'names the model before the working directory, also with a
	// custom prompt' (upstream 9a71cb569): the model section sits before cwd and the
	// custom sections; a name equal to the id is not repeated.
	{
		name: "model-default-prompt",
		input: {
			selectedTools: [],
			cwd: "/tmp",
			contextFiles: [],
			skills: [],
			model: { id: "qwen/qwen4-35b-a3b", name: "Qwen4 35B A3B", provider: "openrouter" },
		},
	},
	{
		name: "model-custom-prompt-name-is-id",
		input: {
			customPrompt: "You are Exact.",
			cwd: "/tmp",
			model: { id: "qwen/qwen4-35b-a3b", name: "qwen/qwen4-35b-a3b", provider: "openrouter" },
		},
	},
	{
		name: "model-with-every-section",
		input: {
			selectedTools: ["read", "bash"],
			toolSnippets,
			toolGuidelines: defaultToolGuidelines,
			appendSystemPrompt: "Appended.",
			contextFiles: [agentsFile],
			skills: [demoSkill],
			sections: [
				["plan_mode", "Plan only."],
				["model", "Overridden model."],
			],
			cwd: "C:\\proj",
			model: { id: "faux-1", name: "One", provider: "faux" },
		},
	},
	{
		name: "model-forced-prompt",
		input: { forceSystemPrompt: "Exact.", cwd: "/tmp", model: { id: "m", name: "M", provider: "p" } },
	},
	{
		// An empty name renders as given (no truthiness check on the parts).
		name: "model-empty-strings",
		input: { selectedTools: [], cwd: "/tmp", model: { id: "", name: "", provider: "" } },
	},
	{
		name: "windows-cwd-and-context-files",
		input: {
			selectedTools: ["bash", "powershell"],
			toolSnippets,
			cwd: "C:\\Users\\me\\proj",
			contextFiles: [agentsFile, { path: "C:\\Users\\me\\proj\\sub\\AGENTS.md", content: "nested\n" }],
		},
	},
];

const objectPrototypeNames = Object.getOwnPropertyNames(Object.prototype);
const diffs: Array<{ name: string; previous: Pairs; current: Pairs }> = [
	{ name: "patch-in-js-key-order", previous: [["b", "1"], ["10", "x"], ["a", "2"]], current: [["a", "2"], ["c", "3"]] },
	{ name: "unchanged", previous: [["a", "1"]], current: [["a", "1"]] },
	{ name: "previous-null-values", previous: [["a", null], ["b", null]], current: [["a", "x"]] },
	{ name: "current-null-value", previous: [["a", "1"]], current: [["a", null], ["b", null]] },
	{
		name: "object-prototype-names-are-never-removed",
		previous: [["constructor", "c"], ["toString", "t"], ["__proto__", "p"], ["hasOwnProperty", "h"], ["kept", "k"]],
		current: [],
	},
	{
		// Every name Object.prototype carries, as this node reports them.
		name: "every-object-prototype-name-is-never-removed",
		previous: [...objectPrototypeNames.map((name): [string, string] => [name, name]), ["plain", "x"]],
		current: [],
	},
	{ name: "object-prototype-name-added", previous: [], current: [["constructor", "c"], ["valueOf", "v"]] },
	{ name: "proto-key-never-patched", previous: [], current: [["__proto__", "p"], ["a", "1"]] },
];

const entries = (object: Record<string, string | null> | undefined) => (object ? Object.entries(object) : null);
const toOptions = (input: Input) => {
	const { sections, ...rest } = input;
	return sections ? { ...rest, sections: Object.fromEntries(sections) } : rest;
};

// attempt returns { [key]: value } or { [key + "Error"]: message }.
const attempt = (key: string, build: () => unknown) => {
	try {
		return { [key]: build() };
	} catch (error) {
		return { [`${key}Error`]: (error as Error).message };
	}
};

const out = {
	version,
	objectPrototypeNames,
	builds: builds.map(({ name, input }) => ({
		name,
		input,
		...attempt("prompt", () => buildSystemPrompt(toOptions(input))),
		...attempt("sections", () => entries(buildSystemPromptSections(toOptions(input)))),
		...attempt("state", () => {
			const { content, sections, ...rest } = buildSystemPromptState(toOptions(input));
			if (Object.keys(rest).length > 0) throw new Error(`unexpected state keys ${Object.keys(rest)}`);
			return { content, ...(sections === undefined ? {} : { sections: entries(sections) }) };
		}),
	})),
	diffs: diffs.map(({ name, previous, current }) => ({
		name,
		previous,
		current,
		patch: entries(diffSystemPromptSections(Object.fromEntries(previous), Object.fromEntries(current))),
	})),
};
fs.writeFileSync(outFile, `${JSON.stringify(out, null, "\t")}\n`);
