/// <reference types="vite/client" />
// A slice reducer that handles an event type missing from its feature's `eventTypes` passes every unit test and never
// fires in a browser: the SSE adapter subscribes only to the listed (named) event types (see `apps/web/AGENTS.md`).
// This reads the source of each feature's `store/` (and `core/store/`) for the event types it handles, by literal or by
// the constant that holds it, and asserts each one is listed by the feature (core: by any feature).
import { readdirSync, readFileSync, statSync } from "node:fs";
import { basename, dirname, join, relative } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";
import { features } from "@/app/features";

const src = join(dirname(fileURLToPath(import.meta.url)), "..", "src");

function files(dir: string): string[] {
	return readdirSync(dir).flatMap((name) => {
		const path = join(dir, name);
		return statSync(path).isDirectory() ? files(path) : [path];
	});
}

const sources = files(src)
	.map((path) => relative(src, path))
	.filter((file) => /\.tsx?$/.test(file) && !file.split("/").includes("__tests__"))
	.filter(
		(file) => !/\.(test|gen|generated)\./.test(basename(file)) && !file.startsWith("shared/api/"),
	);
const read = (file: string) => readFileSync(join(src, file), "utf8");

const eventType = /^[a-z][a-z0-9_]*\.[a-z][a-z0-9_]*$/;

/** `export const MESSAGE_POSTED = "message.posted"` anywhere in src: constant name → event type. */
const constants = new Map<string, string>();
for (const file of sources) {
	for (const m of read(file).matchAll(/\bconst\s+([A-Za-z_]\w*)\s*(?::[^=]+)?=\s*"([^"]+)"/g)) {
		if (eventType.test(m[2] ?? "")) constants.set(m[1] ?? "", m[2] ?? "");
	}
}

/** The event types a source file names: a literal in quotes, or a constant that holds one. */
function typesNamedIn(text: string): Set<string> {
	const types = new Set<string>();
	// Drop the constant definitions themselves so a `*-events.ts` file doesn't count as a handler.
	const body = text.replace(/\bconst\s+[A-Za-z_]\w*\s*(?::[^=]+)?=\s*"[^"]+"/g, "");
	for (const m of body.matchAll(/"([^"\n]+)"/g))
		if (eventType.test(m[1] ?? "")) types.add(m[1] ?? "");
	for (const m of body.matchAll(/\b[A-Z][A-Z0-9_]+\b/g)) {
		const type = constants.get(m[0]);
		if (type) types.add(type);
	}
	return types;
}

/** Store files that handle events: they react to `eventsReceived`. The `*-events.ts` files only list types. */
const handlers = (prefix: string) =>
	sources.filter(
		(file) =>
			file.startsWith(prefix) &&
			!/-events\.ts$/.test(file) &&
			/\beventsReceived\b/.test(read(file)),
	);

const handledBy = (prefix: string) =>
	new Map(handlers(prefix).map((file) => [file, typesNamedIn(read(file))] as const));

describe("every handled event type is subscribed", () => {
	const nameToFolder = (name: string) => name;

	for (const feature of features) {
		const listed = new Set<string>(feature.eventTypes ?? []);
		const handled = handledBy(`features/${nameToFolder(feature.name)}/store/`);
		it(`${feature.name}: reducers handle only types its eventTypes lists`, () => {
			const gaps = [...handled].flatMap(([file, types]) =>
				[...types].filter((type) => !listed.has(type)).map((type) => `${file}: ${type}`),
			);
			expect(
				gaps,
				`feature "${feature.name}" handles event types it does not subscribe to`,
			).toEqual([]);
		});
	}

	it("core slices handle only types some feature subscribes to", () => {
		const listed = new Set<string>(features.flatMap((feature) => feature.eventTypes ?? []));
		const gaps = [...handledBy("core/store/")].flatMap(([file, types]) =>
			[...types].filter((type) => !listed.has(type)).map((type) => `${file}: ${type}`),
		);
		expect(gaps).toEqual([]);
	});

	it("finds the handlers it checks (the probe is not vacuous)", () => {
		const total = features.reduce((n, f) => n + handlers(`features/${f.name}/store/`).length, 0);
		expect(total).toBeGreaterThan(10);
	});
});
