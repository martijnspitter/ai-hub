import { type ChangeEvent, type FormEvent, useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import {
	useLoadStatusRepository,
	useRequestStatusRepository,
} from "@/core/repositories/use-request-status.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import {
	useOrgDraftRepository,
	useOrgSettingsRepository,
	useOrgStaleRepository,
} from "../repositories/use-org.repository";
import {
	addedChange,
	orgChange,
	pendingChange,
	removedChange,
	toOrgFailure,
	toOrgForm,
	toOrgSaveContext,
} from "../services/org.mapper";
import { OrgServiceToken } from "../services/org.service";
import type { OrgListId } from "../types/org.types";

/**
 * Settings → Hub → Org (ADR-0035, admins): the Org's name and who may join, each with where it comes from. The form keeps
 * what was typed over the settings until they say the same. Saving is `set_org` with the settings' version as `If-Match`;
 * nothing is predicted: the settings change when `org.named` and `org.allow_list_changed` arrive, and a new list's
 * count of people it no longer admits is read again then. A save the hub refuses shows its reason and hint in the form.
 */
export function useOrgSettings() {
	const service = useInjected(OrgServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const settings = useOrgSettingsRepository();
	const stale = useOrgStaleRepository();
	const draft = useOrgDraftRepository(scope);
	const load = useLoadStatusRepository(scope, "settings");
	const save = useRequestStatusRepository(scope, "save");
	const saving = save === "pending";

	useEffect(() => {
		void scopes.track(scope, "settings", () => service.loadSettings());
		return () => void scopes.end(scope);
	}, [scopes, scope, service]);
	useEffect(() => {
		if (stale) {
			void service.loadSettings();
		}
	}, [stale, service]);

	const submit = async () => {
		if (!settings || saving) {
			return;
		}
		// What is typed into a list's field and valid is added first, so it is saved and stays on screen if the hub refuses.
		const pending = pendingChange(settings, draft);
		const change = orgChange(settings, draft);
		if (Object.keys(change).length === 0) {
			return;
		}
		if (pending) {
			await service.changeDraft(scope, pending);
		}
		await scopes.track(scope, "save", async () => {
			const result = await actions.request(
				"org.save",
				contextOf(toOrgSaveContext(change, settings)),
			);
			if (!result.ok) {
				const { code, title, hint } = result.failure;
				await service.changeDraft(scope, { failure: toOrgFailure(code, title, hint) });
				if (code === "org_version_mismatch") {
					// Someone changed the settings since they were read: read them again, and say so.
					await service.loadSettings();
				}
			}
			return result;
		});
	};

	return {
		viewModel: {
			status: settings ? ("ready" as const) : load,
			form: settings ? toOrgForm(settings, draft, saving) : null,
		},
		handlers: {
			onRetry: () => void scopes.track(scope, "settings", () => service.loadSettings()),
			onNameChange: (event: ChangeEvent<HTMLInputElement>) =>
				void service.changeDraft(scope, { name: event.target.value }),
			onInputChange: (id: OrgListId, value: string) =>
				void service.changeDraft(
					scope,
					id === "domains" ? { domainInput: value } : { emailInput: value },
				),
			onAdd: (id: OrgListId) =>
				settings && void service.changeDraft(scope, addedChange(settings, draft, id)),
			onRemove: (id: OrgListId, value: string) =>
				settings && void service.changeDraft(scope, removedChange(settings, draft, id, value)),
			onSubmit: (event: FormEvent<HTMLFormElement>) => {
				event.preventDefault();
				void submit();
			},
		},
	};
}
