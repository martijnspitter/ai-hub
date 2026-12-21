import { useId } from "react";
import { contextOf } from "@/core/actions/action";
import type { CommandFailure, CommandResult } from "@/core/commands/command";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useRequestStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useExtensionCommands } from "@/features/extensions";
import { paths } from "@/shared/lib/paths";
import {
	useNewThreadChannelRepository,
	useNewThreadDraftRepository,
	useNewThreadMeRepository,
} from "../repositories/use-new-thread.repository";
import {
	commandOfDraft,
	refusalOfFailure,
	titleAsCommand,
	toFormViewModel,
	toRequest,
} from "../services/new-thread.mapper";
import { NewThreadServiceToken } from "../services/new-thread.service";
import { emptyDraft, type NewThreadDraft, type NewThreadHandlers } from "../types/new-thread.types";

/**
 * The New thread form of a channel (#769), the body of its dialog: a title (the first line of the thread), a first
 * message or a command, the repo and "Ask my agent". Starting it posts the message (`message.send`) or runs the command
 * in a new thread of the channel (`extensions.run` with the channel); either way the thread opens. A refusal of the hub
 * stays here, on its field or above the buttons. A title that is a command line (`/standup`) turns the form into that
 * command instead of starting a thread.
 */
export function useNewThread(channel: string) {
	const service = useInjected(NewThreadServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const draft = useNewThreadDraftRepository(channel);
	const me = useNewThreadMeRepository();
	const record = useNewThreadChannelRepository(channel);
	const { commands } = useExtensionCommands().viewModel;
	const sending = useRequestStatusRepository(scope, "start") === "pending";
	const command = commandOfDraft(commands, draft);
	const channelRepo = record?.repo ?? "";
	const agentHandle = me?.agentHandle ?? "";

	// What the person typed clears the hub's last refusal: it was about what they had typed before.
	const change = (typed: Partial<NewThreadDraft>) =>
		void service.changeDraft(channel, { refusal: null, ...typed });

	const start = async (): Promise<CommandResult<unknown>> => {
		const request = toRequest(draft, command, { channelRepo, agentHandle });
		if (request === null || record === null || me === null) {
			change({ tried: true });
			return { ok: false, failure: { code: "form_incomplete", title: "" } };
		}
		const clientId = crypto.randomUUID();
		const result =
			request.kind === "message"
				? await actions.request(
						"message.send",
						contextOf({
							kind: "channel",
							spaceId: record.id,
							threadId: "",
							body: request.body,
							authorType: me.actor.type,
							authorId: me.actor.id,
							authorHandle: me.actor.handle,
							authorName: me.actor.display_name,
							...(request.repo ? { repo: request.repo } : {}),
							clientId,
							form: "true",
						}),
					)
				: await actions.request(
						"extensions.run",
						contextOf({
							extensionId: request.extensionId,
							commandId: request.commandId,
							threadId: "",
							spaceId: record.id,
							...(request.title === "" ? {} : { title: request.title }),
							...(request.repo ? { repo: request.repo } : {}),
							...Object.fromEntries(
								Object.entries(request.args).map(([id, value]) => [`arg.${id}`, value]),
							),
							form: "true",
						}),
					);
		if (result.ok) {
			await service.changeDraft(channel, emptyDraft);
			// The thread the hub made: its root's id (a message's) or the thread the command runs in.
			await actions.runById(
				"nav.open",
				contextOf({ path: paths.channelThread(channel, String(result.value)) }),
			);
		} else {
			refuse(result.failure, request.kind === "message" ? clientId : null);
		}
		return result;
	};

	// The form says why, so the message that was shown on its way is not also left in the channel's list.
	const refuse = (failure: CommandFailure, clientId: string | null) => {
		if (clientId !== null) {
			void actions.runById("message.discard", contextOf({ clientId }));
		}
		void service.changeDraft(channel, { refusal: refusalOfFailure(failure) });
	};

	const submit = () => {
		if (sending) {
			return;
		}
		const slash = draft.mode === "message" ? titleAsCommand(draft.title, commands) : null;
		if (slash) {
			change({
				mode: "command",
				extensionId: slash.command.extensionId,
				commandId: slash.command.id,
				values: slash.values,
				title: "",
				tried: false,
			});
			return;
		}
		void scopes.track(scope, "start", start);
	};

	const handlers: NewThreadHandlers = {
		onTitleChange: (title) => change({ title }),
		onMessageChange: (message) => change({ message }),
		onModeChange: (mode) => change({ mode: mode === "command" ? "command" : "message" }),
		onCommandChange: (id) => {
			const [extensionId = "", commandId = ""] = id.split("/");
			change({ extensionId, commandId, values: {}, tried: false });
		},
		onArgumentChange: (id, value) => change({ values: { ...draft.values, [id]: value } }),
		onChooseRepo: () =>
			void actions.runById("newThread.chooseRepo", contextOf({ newThreadChannel: channel })),
		onResetRepo: () => change({ repo: "" }),
		onToggleAgent: (askAgent) => change({ askAgent }),
		onSubmit: (event) => {
			event.preventDefault();
			submit();
		},
		onSend: submit,
		onKeyDown: (event) => {
			// The Markdown editor handles its own `⌘↵` (onSend) and says so with preventDefault.
			if (
				!event.defaultPrevented &&
				event.key === "Enter" &&
				(event.metaKey || event.ctrlKey) &&
				!event.nativeEvent.isComposing
			) {
				event.preventDefault();
				submit();
			}
		},
		onCancel: () => void service.changeDraft(channel, { open: false }),
	};

	return {
		viewModel: {
			channel: translate("channels.name", { name: channel }),
			form: toFormViewModel({
				draft,
				commands,
				channelRepo,
				agentName: me?.agentName ?? "",
				agentHandle,
				sending,
			}),
		},
		handlers,
	};
}
