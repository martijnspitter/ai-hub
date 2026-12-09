import type { CommandViewData } from "@/core/actions/command-view";
import { translate } from "@/core/i18n/translate";

const keyPattern = /^[A-Za-z][A-Za-z0-9]{1,9}-[1-9][0-9]{0,8}$/;

/**
 * The key (`ENG-1234`) of the Linear issue a person pasted: the key itself, in any case, or the issue's Linear URL
 * (`https://linear.app/acme/issue/ENG-1234/fix-the-login`). Null for anything else. Whether the hub's connection covers
 * the issue's team is the server's to say (ADR-0018: the server decides).
 */
export function linearIssueOf(input: string): string | null {
	const text = input.trim();
	if (keyPattern.test(text)) {
		return text.toUpperCase();
	}
	try {
		const url = new URL(text);
		const [, , kind, key] = url.pathname.split("/");
		const onLinear = url.hostname === "linear.app" || url.hostname.endsWith(".linear.app");
		if (url.protocol === "https:" && onLinear && kind === "issue" && key && keyPattern.test(key)) {
			return key.toUpperCase();
		}
	} catch {
		// Not a URL: not an issue either.
	}
	return null;
}

/** What a pasted issue is for: linking the open thread, or starting a thread in the open channel. */
export type LinearIntent = "link" | "create";

const intents = {
	link: {
		actionId: "references.link",
		label: "linear.link.row",
		hint: "linear.link.row.hint",
		context: ["threadId", "linearConnected"],
	},
	create: {
		actionId: "references.createThread",
		label: "linear.create.row",
		hint: "linear.create.row.hint",
		context: ["channelId", "channelName", "linearConnected"],
	},
} as const;

/**
 * The command centre's rows for what was typed into a Linear view (#643): one row for the issue the text names, run
 * with `↵`; none when it names no issue; the idle help while nothing is typed. `published` is what the view behind the
 * command centre published (the thread's id, the channel's id and name, and `linearConnected`): the action works on those.
 */
export function toLinearIssueViewData(
	query: string,
	intent: LinearIntent,
	published: Readonly<Record<string, string>>,
): CommandViewData {
	if (query.trim() === "") {
		return { state: "idle", items: [] };
	}
	const issue = linearIssueOf(query);
	const row = intents[intent];
	const context = Object.fromEntries(row.context.map((key) => [key, published[key] ?? ""]));
	if (!issue || Object.values(context).some((value) => value === "")) {
		return { state: "ready", items: [] };
	}
	return {
		state: "ready",
		items: [
			{
				id: issue,
				label: translate(row.label, { issue }),
				hint: translate(row.hint),
				actions: {
					primary: {
						actionId: row.actionId,
						data: { ...context, issue },
						label: row.label,
					},
				},
			},
		],
	};
}
