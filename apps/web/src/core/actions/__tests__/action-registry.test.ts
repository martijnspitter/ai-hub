import { describe, expect, it } from "vitest";
import { defineCommand } from "@/core/commands/command";
import { type ActionDefinition, defineAction } from "../action";
import { ActionRegistry } from "../action-registry";

const Ping = defineCommand<void, void>("ping", "local");

const action = (id: string, extra: Partial<ActionDefinition> = {}) =>
	defineAction({
		id,
		group: "app",
		label: "nav.work",
		where: "global",
		command: () => Ping(),
		...extra,
	});

const none = { contexts: [], data: {} };
const inThread = { contexts: ["thread"], data: { closePath: "/me" } };

describe("ActionRegistry registration", () => {
	it("throws on a duplicate id", () => {
		const registry = new ActionRegistry().register(action("nav.work"));
		expect(() => registry.register(action("nav.work"))).toThrow(/already registered/);
	});

	it("throws when two global actions share keys", () => {
		const registry = new ActionRegistry().register(action("a", { keybinding: "g i" }));
		expect(() => registry.register(action("b", { keybinding: "G I" }))).toThrow(/conflicts with a/);
	});

	it("throws when a global action shares keys with a context's action", () => {
		const registry = new ActionRegistry().register(action("a", { keybinding: "x" }));
		expect(() => registry.register(action("b", { where: "ask", keybinding: "x" }))).toThrow(
			/conflicts/,
		);
	});

	it("throws when the same keys are in two contexts nobody declared exclusive", () => {
		const registry = new ActionRegistry().register(action("a", { where: "ask", keybinding: "x" }));
		expect(() => registry.register(action("b", { where: "sub-agent", keybinding: "x" }))).toThrow(
			/conflicts/,
		);
	});

	it("allows the same keys in contexts declared to exclude each other (action-contexts.ts)", () => {
		const registry = new ActionRegistry().register(
			action("a", { where: "grant", keybinding: "x" }),
		);
		expect(() =>
			registry.register(action("b", { where: "sub-agent", keybinding: "x" })),
		).not.toThrow();
	});

	it("throws when keys are the start of another action's keys", () => {
		const registry = new ActionRegistry().register(action("a", { keybinding: "g" }));
		expect(() => registry.register(action("b", { keybinding: "g i" }))).toThrow(/conflicts/);
	});

	it("takes actions without keys", () => {
		expect(() => new ActionRegistry().register(action("a"), action("b"))).not.toThrow();
	});
});

describe("ActionRegistry rebind", () => {
	it("moves an action's keys and frees the old ones", () => {
		const registry = new ActionRegistry().register(
			action("a", { keybinding: "x" }),
			action("b", { keybinding: "y" }),
		);
		expect(() => registry.rebind("b", "x")).toThrow(/conflicts/);
		registry.rebind("a", "z");
		registry.rebind("b", "x");
		expect(registry.sequenceOf("a")).toEqual(["z"]);
		expect(registry.sequenceOf("b")).toEqual(["x"]);
		registry.rebind("b", null);
		expect(registry.sequenceOf("b")).toBeNull();
	});
});

describe("ActionRegistry available", () => {
	it("offers global actions everywhere and a context's actions only there", () => {
		const registry = new ActionRegistry().register(action("g"), action("t", { where: "thread" }));
		expect(registry.available(none).map((a) => a.id)).toEqual(["g"]);
		expect(registry.available(inThread).map((a) => a.id)).toEqual(["g", "t"]);
	});

	it("leaves out an action whose command the context can't create", () => {
		const registry = new ActionRegistry().register(
			action("t", {
				where: "thread",
				command: (context) => (context.data.closePath ? Ping() : null),
			}),
		);
		expect(registry.available({ contexts: ["thread"], data: {} })).toEqual([]);
		expect(registry.available(inThread)).toHaveLength(1);
	});
});

describe("ActionRegistry resolve", () => {
	const registry = new ActionRegistry().register(
		action("inbox", { keybinding: "g i" }),
		action("work", { keybinding: "g w" }),
		action("close", { where: "thread", keybinding: "escape" }),
		action("palette", { keybinding: "mod+k", whileTyping: true }),
		action("help", { keybinding: "?" }),
	);

	it("matches a chord and a sequence", () => {
		expect(registry.resolve(["g"], none, false)).toEqual({ kind: "prefix" });
		const result = registry.resolve(["g", "i"], none, false);
		expect(result.kind === "match" && result.action.id).toBe("inbox");
		expect(registry.resolve(["g", "x"], none, false)).toEqual({ kind: "none" });
	});

	it("matches a context's action only while the context is on screen", () => {
		expect(registry.resolve(["escape"], none, false)).toEqual({ kind: "none" });
		expect(registry.resolve(["escape"], inThread, false).kind).toBe("match");
	});

	it("never fires while typing unless the action says so", () => {
		expect(registry.resolve(["?"], none, true)).toEqual({ kind: "none" });
		expect(registry.resolve(["g"], none, true)).toEqual({ kind: "none" });
		expect(registry.resolve(["mod+k"], none, true).kind).toBe("match");
	});
});

describe("ActionRegistry whileTyping", () => {
	it("limits an action to the field of the context it names, and lets the overridden action run elsewhere", () => {
		const send = action("message.send", { keybinding: "mod+enter", whileTyping: true });
		const ask = action("diff.askAgent", {
			where: "diff",
			keybinding: "mod+enter",
			whileTyping: "diff-comment-box",
			overrides: "message.send",
		});
		const registry = new ActionRegistry().register(send, ask);
		const id = (contexts: readonly string[], typing: boolean) => {
			const found = registry.resolve(["mod+enter"], { contexts, data: {} }, typing);
			return found.kind === "match" ? found.action.id : found.kind;
		};
		expect(id(["diff", "diff-comment-box"], true)).toBe("diff.askAgent");
		expect(id(["diff"], true)).toBe("message.send");
		expect(id(["diff"], false)).toBe("diff.askAgent");
	});

	it("runs the overridden action when the overrider's command can't be made", () => {
		const send = action("message.send", { keybinding: "mod+enter", whileTyping: true });
		const ask = action("diff.askAgent", {
			where: "diff",
			keybinding: "mod+enter",
			whileTyping: true,
			overrides: "message.send",
			command: () => null,
		});
		const registry = new ActionRegistry().register(send, ask);
		const found = registry.resolve(["mod+enter"], { contexts: ["diff"], data: {} }, true);
		expect(found.kind === "match" && found.action.id).toBe("message.send");
	});
});

describe("ActionRegistry overrides", () => {
	const send = action("message.send", { keybinding: "mod+enter", whileTyping: true });
	const ask = action("diff.askAgent", {
		where: "diff",
		keybinding: "mod+enter",
		whileTyping: true,
		overrides: "message.send",
	});
	const registry = new ActionRegistry().register(send, ask);

	it("lets an action share the keys of the one it overrides", () => {
		expect(() =>
			new ActionRegistry().register(send, action("other", { keybinding: "mod+enter" })),
		).toThrow(/conflicts/);
		expect(registry.sequenceOf("diff.askAgent")).toEqual(registry.sequenceOf("message.send"));
	});

	it("runs the overrider where both apply, and the other where only it does", () => {
		const both = registry.resolve(["mod+enter"], { contexts: ["diff"], data: {} }, true);
		expect(both.kind === "match" && both.action.id).toBe("diff.askAgent");
		const only = registry.resolve(["mod+enter"], none, true);
		expect(only.kind === "match" && only.action.id).toBe("message.send");
	});
});
