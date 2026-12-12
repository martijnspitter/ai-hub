import {
	type ChangeEvent,
	type FormEvent,
	type KeyboardEvent,
	type SyntheticEvent,
	useEffect,
	useId,
} from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useSlashCommands } from "@/features/extensions";
import { useThreadTextAsksRepository, useUnreadRepository } from "@/features/inbox";
import { useMentionableAgents } from "@/features/profiles";
import { completeMention, mentionQueryAt, slashQueryAt } from "@/shared/lib/mentions";
import { useChatChannelsRepository } from "../repositories/use-chat-channels.repository";
import { useChatMeRepository } from "../repositories/use-chat-me.repository";
import { useDraftRepository } from "../repositories/use-draft.repository";
import { usePeopleRepository } from "../repositories/use-people.repository";
import { useThreadRepository } from "../repositories/use-thread.repository";
import { ChatServiceToken, type SendTarget } from "../services/chat.service";
import { draftKeyOf } from "../services/draft-key.mapper";
import { answersAskIdOf, toReplyAnswers } from "../services/reply-answers.mapper";
import { toSendContext } from "../services/send-context.mapper";
import { repoToSend } from "../services/send-repo.mapper";
import { suggest } from "../services/suggestions.mapper";
import type { Draft } from "../types/chat.types";

export interface ComposerProps {
	/** Where the message goes; null while the space is still loading. */
	readonly target: SendTarget | null;
	/** The space's id, to mark its inbox items done when you answer; null before it exists. */
	readonly spaceId: string | null;
	/** Reply in this thread; null starts a new one. */
	readonly threadId: string | null;
	readonly label: string;
}

/**
 * The always-visible composer: `enter` sends, `shift+enter` adds a line, `@` suggests people and agents. Sending
 * marks the space's inbox items done: you've answered.
 */
export function useComposer({ target, spaceId, threadId, label }: ComposerProps) {
	const service = useInjected(ChatServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const me = useChatMeRepository();
	const people = usePeopleRepository();
	const agents = useMentionableAgents();
	const unread = useUnreadRepository();
	// A reply to the thread of an open text ask for you answers the newest one (#271), unless you say it doesn't.
	const asksHere = useThreadTextAsksRepository(threadId);
	const { messages: threadMessages } = useThreadRepository(threadId);
	// The composer's view scope, which keeps its draft, doubles as the id of its suggestions.
	const listboxId = useId();
	const { text, caret, active, dismissedAt, caretAfterRender, withoutAnswer, repo } =
		useDraftRepository(listboxId);
	// A new thread in a channel can start in another repo than the channel's (#522); a reply or a direct message can't.
	const channels = useChatChannelsRepository();
	const startsChannelThread = target?.kind === "channel" && threadId === null;
	const channelRepo =
		(startsChannelThread && channels.find((channel) => channel.id === target.channelId)?.repo) ||
		"";
	// The repo this thread would work in: the one chosen for it, else the channel's; null where a repo can't be chosen.
	const currentRepo = startsChannelThread ? repo || channelRepo : null;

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
	// The action system knows the composer while it is on screen (`composer.mention`, "Add someone" in the thread
	// panel), and while a reply could answer an ask also its toggle (`message.toggleAnswer`).
	useEffect(() => {
		const contexts = [
			"composer",
			...(openAsk ? ["composer-ask"] : []),
			...(currentRepo === null ? [] : ["composer-repo"]),
		];
		void actions.publish(listboxId, contexts, {
			scope: listboxId,
			withoutAnswer: String(withoutAnswer),
			...(currentRepo === null ? {} : { composerScope: listboxId, composerRepo: currentRepo }),
		});
	}, [actions, listboxId, openAsk, withoutAnswer, currentRepo]);

	const change = (draft: Partial<Draft>) =>
		void service.changeDraft(listboxId, draft, draftKey ?? undefined);
	// `/` at the start offers your extensions' commands, and `/gate 430` runs one instead of posting (#668).
	const slash = useSlashCommands(threadId, () => change({ text: "", caret: 0 })).handlers;
	const query = mentionQueryAt(text, caret) ?? slashQueryAt(text, caret);
	const options =
		query?.trigger === "/" ? slash.suggest : (prefix: string) => suggest(people, prefix, agents);
	const suggestions = query && query.start !== dismissedAt ? options(query.prefix) : [];
	const activeIndex = Math.min(active, Math.max(suggestions.length - 1, 0));

	const pick = (handle: string) => {
		if (!query) {
			return;
		}
		const next = completeMention(text, query, caret, handle);
		change({ text: next.text, caret: next.caret, active: 0, caretAfterRender: next.caret });
	};

	const send = async () => {
		const body = text;
		if (!target || !me || body.trim() === "" || slash.run(body)) {
			return;
		}
		const sendRepo = startsChannelThread ? repoToSend(repo, channelRepo) : undefined;
		change({ text: "", caret: 0, withoutAnswer: false, repo: "" });
		for (const itemId of spaceId ? (unread[spaceId] ?? []) : []) {
			void actions.runById("inbox.done", contextOf({ itemId }));
		}
		let spaceTarget = target.kind === "channel" ? target.channelId : "";
		if (target.kind === "direct") {
			spaceTarget = target.conversationId;
		} else if (target.kind === "self") {
			spaceTarget = target.conversationId ?? "";
			if (spaceTarget === "") {
				// The first message to your own agent starts the conversation; the chat finds it once the list has it.
				const started = await actions.runById(
					"conversation.start",
					contextOf({ handles: target.partnerHandle }),
				);
				if (!started?.ok) {
					return;
				}
				spaceTarget = started.value as string;
				await service.loadConversations();
			}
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
					...(threadId && answersAskId ? { answersAskId } : {}),
					...(sendRepo ? { repo: sendRepo } : {}),
				}),
			),
		);
	};

	const onKeyDown = (event: KeyboardEvent<HTMLTextAreaElement>) => {
		if (event.nativeEvent.isComposing) {
			return;
		}
		if (suggestions.length > 0) {
			switch (event.key) {
				case "ArrowDown":
					change({ active: (activeIndex + 1) % suggestions.length });
					break;
				case "ArrowUp":
					change({ active: (activeIndex + suggestions.length - 1) % suggestions.length });
					break;
				case "Enter":
				case "Tab":
					pick(suggestions[activeIndex]?.handle ?? "");
					break;
				case "Escape":
					change({ dismissedAt: query?.start ?? null });
					break;
				default:
					return;
			}
			event.preventDefault();
			return;
		}
		if (event.key === "Enter" && !event.shiftKey) {
			event.preventDefault();
			void send();
		}
	};

	return {
		viewModel: {
			text,
			label,
			disabled: target === null,
			canSend: target !== null && text.trim() !== "",
			caretAfterRender,
			listboxId,
			suggestions: suggestions.map((suggestion, index) => ({
				id: `${listboxId}-${index}`,
				trigger: query?.trigger ?? "@",
				handle: suggestion.handle,
				label: suggestion.label,
				active: index === activeIndex,
			})),
			activeId: suggestions.length > 0 ? `${listboxId}-${activeIndex}` : undefined,
			repo: currentRepo === null ? null : { chosen: repo, current: currentRepo },
			answers: toReplyAnswers(asksHere, asker?.display_name ?? null, withoutAnswer),
		},
		handlers: {
			onToggleAnswer: () =>
				void actions.runById(
					"message.toggleAnswer",
					contextOf({ scope: listboxId, withoutAnswer: String(withoutAnswer) }),
				),
			onChange: (event: ChangeEvent<HTMLTextAreaElement>) =>
				change({ text: event.target.value, caret: event.target.selectionStart, active: 0 }),
			onSelect: (event: SyntheticEvent<HTMLTextAreaElement>) =>
				change({ caret: event.currentTarget.selectionStart }),
			onKeyDown,
			onPick: pick,
			onSubmit: (event: FormEvent<HTMLFormElement>) => {
				event.preventDefault();
				void send();
			},
		},
	};
}
