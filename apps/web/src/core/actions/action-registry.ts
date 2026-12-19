import { parseBinding } from "@/shared/lib/chord";
import { createToken } from "../di/container";
import { type ActionContext, type ActionDefinition, firesWhileTyping, isAvailable } from "./action";
import { excludes } from "./action-contexts";

export const ActionRegistryToken = createToken<ActionRegistry>("ActionRegistry");

/**
 * Two actions can fire on the same key press unless their contexts exclude each other (`action-contexts.ts`): contexts
 * are assumed to overlap until declared otherwise, so a new context can't silently share keys.
 */
function overlap(a: ActionDefinition, b: ActionDefinition): boolean {
	return a.where === "global" || b.where === "global" || !excludes(a.where, b.where);
}

function isPrefix(shorter: readonly string[], longer: readonly string[]): boolean {
	return shorter.length < longer.length && shorter.every((chord, i) => chord === longer[i]);
}

/**
 * Every action, registered once. It owns the keybindings too: the defaults the actions declare, which can be replaced
 * with `rebind` (people changing theirs is a later issue; the registry is built for it). Registering or rebinding
 * throws on a duplicate id or a conflict: the same keys for two actions that can be on screen together, or keys that
 * are the start of another action's keys.
 */
export class ActionRegistry {
	readonly #actions = new Map<string, ActionDefinition>();
	readonly #bindings = new Map<string, string[]>();

	register(...actions: readonly ActionDefinition[]): this {
		for (const action of actions) {
			if (this.#actions.has(action.id)) {
				throw new Error(`actions: ${action.id} is already registered`);
			}
			const sequence = action.keybinding === undefined ? null : parseBinding(action.keybinding);
			if (sequence) {
				this.#assertFree(action, sequence);
			}
			this.#actions.set(action.id, action);
			if (sequence) {
				this.#bindings.set(action.id, sequence);
			}
		}
		return this;
	}

	/** Replaces an action's keys (null removes them), checked like a registration. */
	rebind(id: string, binding: string | null): void {
		const action = this.#actions.get(id);
		if (!action) {
			throw new Error(`actions: ${id} is not registered`);
		}
		const sequence = binding === null ? null : parseBinding(binding);
		if (sequence) {
			this.#assertFree(action, sequence);
			this.#bindings.set(id, sequence);
		} else {
			this.#bindings.delete(id);
		}
	}

	#assertFree(action: ActionDefinition, sequence: readonly string[]): void {
		for (const other of this.#actions.values()) {
			const theirs = this.#bindings.get(other.id);
			if (
				other.id === action.id ||
				!theirs ||
				!overlap(action, other) ||
				action.overrides === other.id ||
				other.overrides === action.id
			) {
				continue;
			}
			if (
				(theirs.length === sequence.length && theirs.every((chord, i) => chord === sequence[i])) ||
				isPrefix(theirs, sequence) ||
				isPrefix(sequence, theirs)
			) {
				throw new Error(
					`actions: ${action.id} (${sequence.join(" ")}) conflicts with ${other.id} (${theirs.join(" ")})`,
				);
			}
		}
	}

	get(id: string): ActionDefinition | undefined {
		return this.#actions.get(id);
	}

	all(): readonly ActionDefinition[] {
		return [...this.#actions.values()];
	}

	/** The keys of an action as chords, or null when it has none. */
	sequenceOf(id: string): readonly string[] | null {
		return this.#bindings.get(id) ?? null;
	}

	/** The actions that apply and can run in `context`, in registration order. */
	available(context: ActionContext): readonly ActionDefinition[] {
		return this.all().filter((action) => isAvailable(action, context));
	}

	/**
	 * What `sequence` (the chords pressed so far) means in `context`: an action to run, the start of a longer binding,
	 * or nothing. While the person types, only actions that say so (`whileTyping`, here) fire, and only on a single chord.
	 */
	resolve(
		sequence: readonly string[],
		context: ActionContext,
		typing: boolean,
	):
		| { readonly kind: "none" | "prefix" }
		| { readonly kind: "match"; readonly action: ActionDefinition } {
		let prefix = false;
		const matches: ActionDefinition[] = [];
		for (const action of this.available(context)) {
			const keys = this.#bindings.get(action.id);
			if (!keys || (typing && !firesWhileTyping(action, context))) {
				continue;
			}
			if (keys.length === sequence.length && keys.every((chord, i) => chord === sequence[i])) {
				matches.push(action);
				continue;
			}
			if (isPrefix(sequence, keys) && !typing) {
				prefix = true;
			}
		}
		// Two actions on the same keys can only be both available when one overrides the other: that one wins.
		const action = matches.find((candidate) => candidate.overrides !== undefined) ?? matches[0];
		if (action) {
			return { kind: "match", action };
		}
		return { kind: prefix ? "prefix" : "none" };
	}
}
