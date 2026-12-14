import { useMemo } from "react";
import { useSelector } from "react-redux";
import type { OverviewReference } from "@/features/references";
import {
	type ExtensionsRootState,
	selectCommands,
	selectForm,
	selectInvocations,
	selectLoaded,
	selectMyUserId,
	selectReferences,
	selectStale,
} from "../store/extensions.slice";
import type { CatalogCommand, FormDraft, Invocation } from "../types/extensions.types";

const noDraft: FormDraft = { values: {}, refusal: null, tried: false };

/** Your linked extensions' commands. */
export function useCatalogRepository(): readonly CatalogCommand[] {
	return useSelector(selectCommands);
}

/** The catalog was read once. */
export function useCatalogLoadedRepository(): boolean {
	return useSelector(selectLoaded);
}

/** An admin changed the hub's commands since the catalog was read: read it again. */
export function useCatalogStaleRepository(): boolean {
	return useSelector(selectStale);
}

/** What is typed into the argument form of this view scope. */
export function useFormDraftRepository(scope: string): FormDraft {
	return useSelector((state: ExtensionsRootState) => selectForm(state, scope)) ?? noDraft;
}

/** The thread's pull requests and issues read for the argument form of this view scope; undefined before the read answered. */
export function useThreadReferencesRepository(
	scope: string,
): readonly OverviewReference[] | undefined {
	return useSelector((state: ExtensionsRootState) => selectReferences(state, scope));
}

/** Every invocation the events told about, oldest first. */
export function useInvocationsRepository(): readonly Invocation[] {
	const byId = useSelector(selectInvocations);
	return useMemo(() => Object.values(byId), [byId]);
}

/** Your user id; null before the bootstrap. */
export function useMyUserIdRepository(): string | null {
	return useSelector(selectMyUserId);
}
