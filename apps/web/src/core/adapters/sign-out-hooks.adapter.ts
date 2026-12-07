// What a feature must undo on this browser before the person signs out (while the session can still authorize it):
// the push subscription (#427). Features add a hook; the session's sign-out runs them. Core owns this so features
// need not know each other.
import { createToken } from "../di/container";

export interface ISignOutHooks {
	/** Adds something to undo before signing out. A hook that fails never blocks signing out. */
	add(hook: () => Promise<void>): void;
	/** Runs every hook, one after the other. Never throws. */
	run(): Promise<void>;
}

export const SignOutHooksToken = createToken<ISignOutHooks>("SignOutHooks");

export function createSignOutHooks(): ISignOutHooks {
	const hooks: (() => Promise<void>)[] = [];
	return {
		add: (hook) => void hooks.push(hook),
		async run() {
			for (const hook of hooks) {
				try {
					await hook();
				} catch {
					// Signing out matters more than cleaning up: whatever stays is harmless without a session.
				}
			}
		},
	};
}
