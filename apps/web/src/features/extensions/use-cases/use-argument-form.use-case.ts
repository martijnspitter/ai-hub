import { type FormEvent, useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useActionContextRepository } from "@/core/repositories/use-action-context.repository";
import { useLoadStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import {
	useFormDraftRepository,
	useThreadReferencesRepository,
} from "../repositories/use-extensions.repository";
import { ExtensionsServiceToken } from "../services/extensions.service";
import {
	argsToSend,
	generalRefusal,
	hasReferenceArgument,
	hubPromptOf,
	isRunnable,
	picksAndRuns,
	refusalOf,
	refusalText,
	toFormFields,
	withValue,
} from "../services/form.mapper";
import { toRunContext } from "../services/run-context.mapper";
import type { CatalogCommand, FormDraft } from "../types/extensions.types";
import { useExtensionCommands } from "./use-extension-commands.use-case";

/**
 * The argument form of an extension's command (#668), the body of the command centre's form view: a field per declared
 * argument, the command running in the thread that is on screen behind the command centre. A refusal of the hub lands
 * here, on its field or above the buttons; the command centre closes when it ran. A `reference` argument (#732) offers the
 * thread's pull requests and issues, read when the form opens; picking one runs a command that has no other argument. A
 * hub command shows its prompt under "Show prompt" (#738), folded: what the person's agent will follow.
 */
export function useArgumentForm(param: string) {
	const service = useInjected(ExtensionsServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const draft = useFormDraftRepository(scope);
	const { commands } = useExtensionCommands().viewModel;
	const threadId = useActionContextRepository().data.threadId ?? "";
	const [extensionId = "", commandId = ""] = param.split("/");
	const command = commands.find((c) => c.extensionId === extensionId && c.id === commandId);
	const references = useThreadReferencesRepository(scope);
	const referencesRead = useLoadStatusRepository(scope, "references");
	const wantsReferences = hasReferenceArgument(command) && threadId !== "";

	useEffect(() => () => void scopes.end(scope), [scopes, scope]);
	useEffect(() => {
		if (wantsReferences) {
			void service.loadReferences(scope, threadId);
		}
	}, [service, scope, threadId, wantsReferences]);

	const refusal = command ? generalRefusal(command, draft) : null;

	const run = async (target: CatalogCommand, values: FormDraft) => {
		if (threadId === "") {
			return;
		}
		if (!isRunnable(target, values)) {
			void service.changeDraft(scope, { tried: true });
			return;
		}
		const result = await actions.request(
			"extensions.run",
			contextOf(
				toRunContext({
					extensionId,
					commandId,
					threadId,
					args: argsToSend(target, values),
					form: true,
				}),
			),
		);
		if (result.ok) {
			void actions.runById("commandCentre.close", contextOf({}));
		} else {
			void service.changeDraft(scope, { refusal: refusalOf(result.failure) });
		}
	};

	return {
		viewModel: {
			found: command !== undefined,
			title: command?.title ?? translate("extensions.form.gone"),
			description: command?.description ?? "",
			extension: command?.extensionName ?? "",
			/** A hub command's prompt, under "Show prompt" (#738); "" hides the disclosure. */
			prompt: hubPromptOf(command),
			needsThread: threadId === "",
			fields: command
				? toFormFields(command, draft, draft.tried, {
						items: references ?? [],
						loading: wantsReferences && references === undefined && referencesRead === "loading",
					})
				: [],
			refusal: refusal ? refusalText(refusal) : null,
			canRun: command !== undefined && threadId !== "",
		},
		handlers: {
			onChange: (id: string, value: string) =>
				void service.changeDraft(scope, {
					values: { ...draft.values, [id]: value },
					refusal: null,
				}),
			/** A reference picked from the thread's: it runs at once when it is the command's only argument. */
			onPick: (id: string, value: string) => {
				const next = withValue(draft, id, value);
				void service.changeDraft(scope, { values: next.values, refusal: null });
				if (command && picksAndRuns(command)) {
					void run(command, next);
				}
			},
			onSubmit: (event: FormEvent<HTMLFormElement>) => {
				event.preventDefault();
				if (command) {
					void run(command, draft);
				}
			},
			onCancel: () => void actions.runById("commandCentre.close", contextOf({})),
			onBack: () => void actions.runById("commandCentre.back", contextOf({})),
		},
	};
}
