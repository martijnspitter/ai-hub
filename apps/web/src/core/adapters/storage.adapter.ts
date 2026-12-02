// Browser storage (drafts, UI preferences). Only middleware persists through it (ADR-0018), never handlers or reducers.
import { createToken } from "../di/container";

export interface IStorageAdapter {
	get(key: string): string | null;
	set(key: string, value: string): void;
	remove(key: string): void;
}

export const StorageAdapterToken = createToken<IStorageAdapter>("StorageAdapter");

/** The part of the Web Storage API the adapter uses. */
export type StorageLike = Pick<Storage, "getItem" | "setItem" | "removeItem">;

const prefix = "ai-hub:";

/**
 * Namespaced storage that never throws: storage can be disabled or full (private windows, quotas), and losing a
 * preference or draft must not break the app.
 */
export function createStorageAdapter(
	storage: StorageLike | null = defaultStorage(),
): IStorageAdapter {
	return {
		get(key) {
			try {
				return storage?.getItem(prefix + key) ?? null;
			} catch {
				return null;
			}
		},
		set(key, value) {
			try {
				storage?.setItem(prefix + key, value);
			} catch {
				// Storage full or disabled: keep the in-memory state only.
			}
		},
		remove(key) {
			try {
				storage?.removeItem(prefix + key);
			} catch {
				// Same as set: nothing to recover.
			}
		},
	};
}

function defaultStorage(): StorageLike | null {
	try {
		return globalThis.localStorage ?? null;
	} catch {
		return null;
	}
}
