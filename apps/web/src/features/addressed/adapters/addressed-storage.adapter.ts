// Who a conversation's messages are for (#833) survives a reload like a draft does (#284): kept per browser tab in
// session storage, under the conversation. Only this adapter touches storage for it (ADR-0018).
import { createStorageAdapter, type IStorageAdapter } from "@/core/adapters/storage.adapter";
import { createToken } from "@/core/di/container";

export interface IAddressedStorageAdapter {
	/** The handles kept for a conversation; empty when none. */
	load(conversationId: string): readonly string[];
	/** Keeps the handles; an empty list forgets them. */
	save(conversationId: string, handles: readonly string[]): void;
}

export const AddressedStorageAdapterToken =
	createToken<IAddressedStorageAdapter>("AddressedStorageAdapter");

const prefix = "addressed:";

export function createAddressedStorageAdapter(
	storage: IStorageAdapter = createStorageAdapter(sessionStorageOrNull()),
): IAddressedStorageAdapter {
	return {
		load: (conversationId) =>
			(storage.get(prefix + conversationId) ?? "").split(",").filter(Boolean),
		save(conversationId, handles) {
			if (handles.length === 0) {
				storage.remove(prefix + conversationId);
			} else {
				storage.set(prefix + conversationId, handles.join(","));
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
