/// <reference types="vite/client" />
// docs/design/actions.md is generated from the registry. `make gen-actions` sets UPDATE_ACTIONS_DOC and rewrites it.
import { readFileSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";
import type { ActionDefinition } from "@/core/actions/action";
import { actionsInventory } from "./actions-inventory";

const doc = join(
	dirname(fileURLToPath(import.meta.url)),
	"..",
	"..",
	"..",
	"docs",
	"design",
	"actions.md",
);

const modules = import.meta.glob<Record<string, unknown>>("../src/features/*/actions/*.action.ts", {
	eager: true,
});
const actions = Object.values(modules).flatMap((module) =>
	Object.values(module).flatMap((value) =>
		Array.isArray(value) ? (value as ActionDefinition[]) : [],
	),
);

describe("the actions inventory", () => {
	it("is docs/design/actions.md, as the registry generates it (run make gen-actions)", () => {
		const generated = actionsInventory(actions);
		if (process.env.UPDATE_ACTIONS_DOC) {
			writeFileSync(doc, generated);
		}
		expect(readFileSync(doc, "utf8")).toBe(generated);
	});

	it("names every action with its keys and its command", () => {
		const generated = actionsInventory(actions);
		expect(generated).toContain(
			"| `nav.inbox` | Go to the inbox | Everywhere | `g i` | `navigate` |",
		);
		expect(generated).toContain("| `message.send` | Send the message | Everywhere | `mod+enter` |");
	});
});
