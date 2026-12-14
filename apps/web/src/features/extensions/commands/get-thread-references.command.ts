import { defineReadCommand } from "@/core/commands/read-command";
import type { IExtensionsAdapter } from "../adapters/extensions.adapter";
import { referencesLoaded } from "../store/extensions.slice";

/**
 * operationId `get_thread_overview`, read for its `references` only (#732): the thread's pull requests and issues a reference
 * argument offers, kept by the form's view scope. Its own type, since the thread overview's read already has the plain one.
 */
export const GetThreadReferencesCommand = defineReadCommand({
	type: "get_thread_overview:references",
	read: (a: IExtensionsAdapter, { threadId }: { scope: string; threadId: string }) =>
		a.threadReferences(threadId),
	store: (items, { scope }) => referencesLoaded({ scope, items }),
});
