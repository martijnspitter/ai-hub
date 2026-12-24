import { type FormEvent, useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useAddressed } from "@/features/addressed";
import { useSlashCommands } from "@/features/extensions";
import { useThreadTextAsksRepository, useUnreadRepository } from "@/features/inbox";
import { useMentionableAgents } from "@/features/profiles";
import { useSendLaterMenu } from "@/features/scheduled-messages";
import { completionOf, mentionQueryAt, slashQueryAt } from "@/shared/lib/mentions";
import { useComposerMeRepository } from "../repositories/use-composer-me.repository";
import { useDraftRepository } from "../repositories/use-draft.repository";
import { usePeopleRepository } from "../repositories/use-people.repository";
import { useThreadMessagesRepository } from "../repositories/use-thread-messages.repository";
import { ComposerServiceToken } from "../services/composer.service";
import { draftKeyOf } from "../services/draft-key.mapper";
import { answersAskIdOf, toReplyAnswers } from "../services/reply-answers.mapper";
import { knownSpaceIdOf, toSendContext } from "../services/send-context.mapper";
import { toTooLong } from "../services/send-limit.mapper";
import { suggest } from "../services/suggestions.mapper";
import type { Draft, SendTarget } from "../types/composer.types";
import { useComposerEditor } from "./use-composer-editor.use-case";

export interface ComposerProps {
	/** Where the message goes; null while the space is still loading. */
	readonly target: SendTarget | null;
	/** The space's id, to mark its inbox items done when you answer; null before it exists. */
	readonly spaceId: string | null;
	/** Reply in this thread; null starts a new one. */
	readonly threadId: string | null;
	readonly label: string;
	/** Where the message goes, as a list says it (`#dev`, `Anna`): what Send later names (#309). */
	readonly where: string;
	/**
	 * Starts the direct conversation with your own agent, which its first message needs, and resolves to its id (null
	 * when it could not start). The chat owns conversations, so it says how.
	 */
	readonly startConversation: (partnerHandle: string) => Promise<string | null>;
}

/** The draft once its text is gone: the caret is in the first block of nothing. */
const emptied = { text: "", before: "", atStart: true } as const;

/**
 * The always-visible composer: `enter` sends, `shift+enter` adds a line, `@` suggests people and agents. Sending
 * marks the space's inbox items done: you've answered.
 */
export function useComposer({
	target,
	spaceId,
	threadId,
	label,
	where,
	startConversation,
}: ComposerProps) {
	const service = useInjected(ComposerServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const me = useComposerMeRepository();
	const people = usePeopleRepository();
	const agents = useMentionableAgents();
	const conversationId =
		target?.kind === "direct" && threadId === null ? target.conversationId : null;
	const addressed = useAddressed({ conversationId, people, ownAgent: me?.agentHandle ?? null });
	const unread = useUnreadRepository();
	// A reply to the thread of an open text ask for you answers the newest one (#271), unless you say it doesn't.
	const asksHere = useThreadTextAsksRepository(threadId);
	const threadMessages = useThreadMessagesRepository(threadId);
	// The composer's view scope, which keeps its draft, doubles as the id of its suggestions.
	const listboxId = useId();
	const { onEditor } = useComposerEditor(listboxId).handlers;
	const { text, before, atStart, active, dismissedAt, withoutAnswer } =
		useDraftRepository(listboxId);

	useEffect(() => {
		void service.loadPeople();
		return () => void scopes.end(listboxId);
	}, [service, scopes, listboxId]);

	// The text typed here is kept for the tab, so a reload (a new hub version, #284) brings it back.
	const draftKey = draftKeyOf(target, threadId);
	useEffect(() => {
		if (draftKey) {
			void service.loadSavedDraft(listboxId, draftKey);
		}
	}, [service, listboxId, draftKey]);

	const openAsk = asksHere[0] ?? null;
	const asker = threadMessages.find((message) => message.id === openAsk?.messageId)?.author;
	const answersAskId = answersAskIdOf(asksHere, withoutAnswer);
	// Said before you send it, and the text stays: the hub refuses a longer one (#885).
	const tooLong = toTooLong(text, answersAskId !== undefined);
	// The action system knows the composer while it is on screen (`composer.mention`, "Add someone" in the thread
	// panel), and while a reply could answer an ask also its toggle (`message.toggleAnswer`).
	useEffect(() => {
		const contexts = ["composer", ...(openAsk ? ["composer-ask"] : [])];
		void actions.publish(listboxId, contexts, {
			scope: listboxId,
			withoutAnswer: String(withoutAnswer),
		});
	}, [actions, listboxId, openAsk, withoutAnswer]);

	const change = (draft: Partial<Draft>) =>
		void service.changeDraft(listboxId, draft, draftKey ?? undefined);
	// `/` at the start offers your extensions' commands, and `/gate 430` runs one instead of posting (#668).
	const slash = useSlashCommands(threadId, () => change(emptied)).handlers;
	// What the editor says of the caret is the text before it in its block: `/` only in the first one.
	const query =
		mentionQueryAt(before, before.length) ?? (atStart ? slashQueryAt(before, before.length) : null);
	const options =
		query?.trigger === "/" ? slash.suggest : (prefix: string) => suggest(people, prefix, agents);
	const suggestions = query && query.start !== dismissedAt ? options(query.prefix) : [];
	const activeIndex = Math.min(active, Math.max(suggestions.length - 1, 0));

	// The editor does the replacing and reports the new text, which is what changes the draft.
	const pick = (handle: string) => {
		if (!query) {
			return;
		}
		const completion = completionOf(query, handle);
		void service.changeMention(listboxId, completion.length, completion.text);
	};

	// The first message to your own agent starts the conversation (the chat's `startConversation`); a message scheduled
	// for later needs it as much as one sent now.
	const send = async () => {
		const body = text;
		if (!target || !me || body.trim() === "" || tooLong || slash.run(body)) {
			return;
		}
		change({ ...emptied, withoutAnswer: false });
		for (const itemId of spaceId ? (unread[spaceId] ?? []) : []) {
			void actions.runById("inbox.done", contextOf({ itemId }));
		}
		const spaceTarget =
			knownSpaceIdOf(target) ??
			(target.kind === "self" ? await startConversation(target.partnerHandle) : null);
		if (spaceTarget === null) {
			return;
		}
		void actions.runById(
			"message.send",
			contextOf(
				toSendContext({
					kind: target.kind === "channel" ? "channel" : "direct",
					spaceId: spaceTarget,
					threadId,
					body,
					author: me.actor,
					addressed: addressed.handles,
					...(threadId && answersAskId ? { answersAskId } : {}),
				}),
			),
		);
	};

	// Send later (#309): the same message, held by the hub until the time the picker chose. The draft goes only once the
	// hub accepted it, so a refusal (too many scheduled, a secret) leaves the text where it is.
	const schedule = async (input: { sendAt: string }) => {
		const body = text;
		if (!target || !me || body.trim() === "") {
			return null;
		}
		const spaceTarget =
			knownSpaceIdOf(target) ??
			(target.kind === "self" ? await startConversation(target.partnerHandle) : null);
		if (spaceTarget === null) {
			return null;
		}
		const result = await actions.runById(
			"message.send",
			contextOf({
				...toSendContext({
					kind: target.kind === "channel" ? "channel" : "direct",
					spaceId: spaceTarget,
					threadId,
					body,
					author: me.actor,
					addressed: addressed.handles,
					sendAt: input.sendAt,
				}),
				// The picker shows a refusal itself.
				form: "true",
			}),
		);
		if (result?.ok) {
			change({ ...emptied, withoutAnswer: false });
		}
		return result;
	};

	// What Send later (#309) needs of this composer: its picker's scope, where the message goes, and the place its
	// "Scheduled (n)" line is about. The send button's menu offers it (#787).
	const later = {
		scope: listboxId,
		where,
		canSchedule:
			target !== null && me !== null && text.trim() !== "" && toTooLong(text, false) === null,
		spaceId,
		threadId,
	};
	const sendMenu = useSendLaterMenu(later);

	// The editor asks first on every key: the open suggestions take the arrows, `↵`, `Tab` and `Esc`. `↵` itself sends
	// (`onSend`); the editor knows when it is a new line or a composition instead.
	const onKeyDownCapture = (event: KeyboardEvent): boolean => {
		if (event.isComposing || event.keyCode === 229) {
			return false;
		}
		// `⌘⇧↵` is Send later (`composer.sendLater`). The editor keeps every `↵` from the page (a ProseMirror view stops the
		// key as it handles it, so the app's key listener never sees it), so the composer runs the action itself.
		if (
			event.key === "Enter" &&
			event.shiftKey &&
			(event.metaKey || event.ctrlKey) &&
			!event.altKey
		) {
			void actions.runById(
				"composer.sendLater",
				contextOf({
					scheduleScope: later.scope,
					scheduleWhere: later.where,
					canSchedule: String(later.canSchedule),
				}),
			);
			return true;
		}
		if (suggestions.length === 0) {
			return false;
		}
		switch (event.key) {
			case "ArrowDown":
				change({ active: (activeIndex + 1) % suggestions.length });
				return true;
			case "ArrowUp":
				change({ active: (activeIndex + suggestions.length - 1) % suggestions.length });
				return true;
			case "Enter":
			case "Tab":
				pick(suggestions[activeIndex]?.handle ?? "");
				return true;
			case "Escape":
				change({ dismissedAt: query?.start ?? null });
				return true;
			default:
				return false;
		}
	};

	return {
		viewModel: {
			text,
			label,
			disabled: target === null,
			canSend: target !== null && text.trim() !== "" && tooLong === null,
			tooLong,
			tooLongId: tooLong ? `${listboxId}-too-long` : undefined,
			listboxId,
			expanded: suggestions.length > 0,
			suggestions: suggestions.map((suggestion, index) => ({
				id: `${listboxId}-${index}`,
				trigger: query?.trigger ?? "@",
				handle: suggestion.handle,
				label: suggestion.label,
				active: index === activeIndex,
			})),
			activeId: suggestions.length > 0 ? `${listboxId}-${activeIndex}` : undefined,
			answers: toReplyAnswers(asksHere, asker?.display_name ?? null, withoutAnswer),
			later,
			sendMenu,
			addressed: addressed.viewModel,
		},
		handlers: {
			onRemoveAddressed: (handle: string) => addressed.change(handle),
			onSchedule: schedule,
			onToggleAnswer: () =>
				void actions.runById(
					"message.toggleAnswer",
					contextOf({ scope: listboxId, withoutAnswer: String(withoutAnswer) }),
				),
			onChange: (markdown: string) => change({ text: markdown, active: 0 }),
			onCaretText: (caret: { text: string; atStart: boolean }) =>
				change({ before: caret.text, atStart: caret.atStart }),
			onKeyDownCapture,
			onEditor,
			onSend: () => void send(),
			onPick: pick,
			onSubmit: (event: FormEvent<HTMLFormElement>) => {
				event.preventDefault();
				void send();
			},
		},
	};
}
