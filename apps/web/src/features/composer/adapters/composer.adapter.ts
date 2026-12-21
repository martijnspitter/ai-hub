import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import type { Person } from "../types/composer.types";

export interface IComposerAdapter {
	/** Everyone in the org (`list_users`, all pages), for @ autocomplete. */
	listUsers(): Promise<Person[]>;
}

export const ComposerAdapterToken = createToken<IComposerAdapter>("ComposerAdapter");

/** The API's page size limit. */
const PAGE = 200;

export function createComposerAdapter(client: HubApiClient): IComposerAdapter {
	return {
		async listUsers() {
			const out: Person[] = [];
			let after: string | undefined;
			do {
				const page = await unwrap(
					client.GET("/users", { params: { query: { limit: PAGE, ...(after ? { after } : {}) } } }),
				);
				out.push(
					...page.data.map((user) => ({
						id: user.id,
						handle: user.handle,
						displayName: user.display_name,
					})),
				);
				after = page.next_cursor ?? undefined;
			} while (after);
			return out;
		},
	};
}
