// A composer's unsent text survives a reload (#284): kept per browser tab in session storage, under the place it is
// written for. Only this adapter touches storage for drafts (ADR-0018).
import { createStorageAdapter, type IStorageAdapter } from "@/core/adapters/storage.adapter";
import { createToken } from "@/core/di/container";

export interface IDraftStorageAdapter {
	/** The text saved for a composer's key; "" when none. */
	load(key: string): string;
	/** Saves the text; an empty text forgets it. */
	save(key: string, text: string): void;
}

export const DraftStorageAdapterToken = createToken<IDraftStorageAdapter>("DraftStorageAdapter");

const prefix = "draft:";

export function createDraftStorageAdapter(
	storage: IStorageAdapter = createStorageAdapter(sessionStorageOrNull()),
): IDraftStorageAdapter {
	return {
		load: (key) => storage.get(prefix + key) ?? "",
		save(key, text) {
			if (text === "") {
				storage.remove(prefix + key);
			} else {
				storage.set(prefix + key, text);
			}
		},
	};
}

function sessionStorageOrNull(): Storage | null {
	try {
		return globalThis.sessionStorage ?? null;
	} catch {
		return null;
	}
}
