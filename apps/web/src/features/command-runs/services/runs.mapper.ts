import { translate } from "@/core/i18n/translate";
import type { Card, Message } from "@/features/channels";
import {
	type CommandResultViewModel,
	parseResultCard,
	type ResultCardViewModel,
	type ResultRun,
	resultRunOf,
	toPendingResult,
	toResultCard,
} from "@/features/command-results";
import { type CatalogCommand, type Invocation, runArgKey } from "@/features/extensions";
import type { PendingRunViewModel, ResultCardContext } from "../types/command-runs.types";

/** How many runs without their result a thread shows: the newest, so a long thread doesn't gather frames. */
const MAX_PENDING = 3;

const isResultCard = (card: Card) => card.type === "command_result" && card.version === 1;

/** The `command_result@1` card a message carries, checked; null when it has none (or one of a shape we don't know). */
function resultCardOf(message: Message) {
	const card = (message.cards ?? []).find(isResultCard);
	return card ? parseResultCard(card.data) : null;
}

/**
 * Every run in a thread the client knows of: the one each result card answers (the thread's history), and each invocation
 * the events told about (live, also the ones without a result yet).
 */
export function threadRuns(
	messages: readonly Message[],
	invocations: readonly Invocation[],
	threadId: string,
): ResultRun[] {
	const answered = messages.flatMap((m) => {
		const data = m.deleted ? null : resultCardOf(m);
		return data ? [resultRunOf(data)] : [];
	});
	const live = invocations
		.filter((i) => i.threadId === threadId)
		.map((i) => ({
			invocationId: i.id,
			extensionId: i.extensionId,
			commandId: i.commandId,
			args: i.args,
		}));
	return [...answered, ...live];
}

function sameArgs(a: Readonly<Record<string, string>>, b: Readonly<Record<string, string>>) {
	const keys = Object.keys(a);
	return keys.length === Object.keys(b).length && keys.every((k) => a[k] === b[k]);
}

/**
 * A run is superseded once the thread holds a newer run of the same command with the same arguments (Run again, ADR-0038
 * amendment 2, point 5). Invocation ids are time-ordered (prefixed UUIDv7, ADR-0016), so "newer" is the larger id.
 */
export function isSuperseded(run: ResultRun, runs: readonly ResultRun[]): boolean {
	return runs.some(
		(r) =>
			r.invocationId > run.invocationId &&
			r.extensionId === run.extensionId &&
			r.commandId === run.commandId &&
			sameArgs(r.args, run.args),
	);
}

/** Markdown as a quote that ends a draft (Reply to a finding or a hunk): each line behind `>`, a blank line after it. */
export function quoteOf(markdown: string): string {
	const lines = markdown.replace(/\n+$/, "").split("\n");
	return `${lines.map((line) => (line === "" ? ">" : `> ${line}`)).join("\n")}\n\n`;
}

/** What Run again's action needs: the command, the thread, and each argument as `arg.<id>` (strings only). */
export function runAgainData(run: ResultRun, threadId: string): Record<string, string> {
	return {
		extensionId: run.extensionId,
		commandId: run.commandId,
		threadId,
		...Object.fromEntries(Object.entries(run.args).map(([id, value]) => [runArgKey(id), value])),
	};
}

/**
 * The result card a message carries, in its thread (`ResultCardContext`): superseded once a newer run of the same command
 * and arguments is there, its sections stacked on a phone. Null when the card can't be drawn (its body, the headline,
 * stands for it).
 */
export function toResultCardOf(
	message: Message | null,
	context: ResultCardContext,
): ResultCardViewModel | null {
	const data = message && !message.deleted ? resultCardOf(message) : null;
	if (!message || !data) {
		return null;
	}
	const run = resultRunOf(data);
	return toResultCard(data, message.id, {
		superseded: isSuperseded(
			run,
			threadRuns(context.messages, context.invocations, message.threadId),
		),
		narrow: context.narrow,
	});
}

/**
 * A thread's runs of commands that declare an output (ADR-0038 amendment 2, point 5) and have no result yet, the newest
 * last: queued or running with the declared sections empty, failed with the reason and Run again. Where the invocation
 * line was; once the result is posted that message is the card. A run that a newer run of the same command and arguments
 * superseded leaves (the newer one is right there), and so does one that ended done (its result is the card).
 */
export function toPendingRuns(
	invocations: readonly Invocation[],
	messages: readonly Message[],
	threadId: string,
	myUserId: string | null,
	catalog: readonly CatalogCommand[],
): PendingRunViewModel[] {
	const runs = threadRuns(messages, invocations, threadId);
	return invocations
		.filter(
			(i): i is Invocation & { state: "queued" | "running" | "failed" } =>
				i.threadId === threadId &&
				i.output !== null &&
				i.resultMessageId === null &&
				i.state !== "done",
		)
		.map((i) => ({
			invocation: i,
			run: { invocationId: i.id, extensionId: i.extensionId, commandId: i.commandId, args: i.args },
		}))
		.filter(({ run }) => !isSuperseded(run, runs))
		.slice(-MAX_PENDING)
		.map(({ invocation: i, run }) => ({
			result: pendingResult(i, myUserId, catalog),
			runAgain: i.state === "failed" ? runAgainData(run, threadId) : null,
		}));
}

function pendingResult(
	i: Invocation & { state: "queued" | "running" | "failed" },
	myUserId: string | null,
	catalog: readonly CatalogCommand[],
): CommandResultViewModel {
	const agent = translate(
		i.userId === myUserId ? "commandRuns.agent.mine" : "commandRuns.agent.other",
	);
	const waiting = i.state === "queued" && i.runnerOffline;
	return toPendingResult({
		invocationId: i.id,
		commandId: i.commandId,
		commandTitle:
			catalog.find((c) => c.extensionId === i.extensionId && c.id === i.commandId)?.title ?? "",
		state: i.state,
		meta: translate(waiting ? "commandRuns.meta.waiting" : "commandRuns.meta.for", { agent }),
		reason: i.reason,
		references: i.references,
		sections: i.output?.sections ?? [],
	});
}
