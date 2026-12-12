import { type FormEvent, useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useActionContextRepository } from "@/core/repositories/use-action-context.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useFormDraftRepository } from "../repositories/use-extensions.repository";
import { ExtensionsServiceToken } from "../services/extensions.service";
import {
	argsToSend,
	generalRefusal,
	isRunnable,
	refusalText,
	toFormFields,
} from "../services/form.mapper";
import { toRunContext } from "../services/run-context.mapper";
import { useExtensionCommands } from "./use-extension-commands.use-case";

/**
 * The argument form of an extension's command (#668), the body of the command centre's form view: a field per declared
 * argument, the command running in the thread that is on screen behind the command centre. A refusal of the hub lands
 * here, on its field or above the buttons; the command centre closes when it ran.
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

	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	const refusal = command ? generalRefusal(command, draft) : null;

	const run = async () => {
		if (!command || threadId === "") {
			return;
		}
		if (!isRunnable(command, draft)) {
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
					args: argsToSend(command, draft),
					form: true,
				}),
			),
		);
		if (result.ok) {
			void actions.runById("commandCentre.close", contextOf({}));
		} else {
			const { code, title, hint = "" } = result.failure;
			void service.changeDraft(scope, { refusal: { code, title, hint } });
		}
	};

	return {
		viewModel: {
			found: command !== undefined,
			title: command?.title ?? translate("extensions.form.gone"),
			description: command?.description ?? "",
			extension: command?.extensionName ?? "",
			needsThread: threadId === "",
			fields: command ? toFormFields(command, draft, draft.tried) : [],
			refusal: refusal ? refusalText(refusal) : null,
			canRun: command !== undefined && threadId !== "",
		},
		handlers: {
			onChange: (id: string, value: string) =>
				void service.changeDraft(scope, {
					values: { ...draft.values, [id]: value },
					refusal: null,
				}),
			onSubmit: (event: FormEvent<HTMLFormElement>) => {
				event.preventDefault();
				void run();
			},
			onCancel: () => void actions.runById("commandCentre.close", contextOf({})),
			onBack: () => void actions.runById("commandCentre.back", contextOf({})),
		},
	};
}
