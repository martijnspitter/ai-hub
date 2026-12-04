import { formatDateTime } from "@/core/i18n/format";
import { translate } from "@/core/i18n/translate";
import type { BadgeTone } from "@/shared/ui/badge";
import type {
	SubAgentState,
	SwarmChannel,
	SwarmSettings,
	SwarmSettingsChange,
	SwarmSettingsDraft,
	SwarmSubAgentViewModel,
} from "../types/swarms.types";

const tones: Record<SubAgentState, BadgeTone> = {
	requested: "neutral",
	running: "accent",
	stopping: "warning",
	done: "success",
	failed: "danger",
	stopped: "neutral",
};

const labels = {
	requested: "swarms.subAgent.requested",
	running: "swarms.subAgent.running",
	stopping: "swarms.subAgent.stopping",
	done: "swarms.subAgent.done",
	failed: "swarms.subAgent.failed",
	stopped: "swarms.subAgent.stopped",
} as const satisfies Record<SubAgentState, Parameters<typeof translate>[0]>;

/**
 * A sub-agent's thread starts with its whole brief, signed by the lead: folded to its first line (like `hub read`,
 * #219). Null when the brief is one line, so there is nothing to fold.
 */
export function foldedBrief(body: string): { firstLine: string } | null {
	const lines = body
		.trim()
		.split("\n")
		.map((line) => line.trim());
	const firstLine = lines[0]?.replace(/^#+\s*/, "") ?? "";
	return lines.length > 1 ? { firstLine } : null;
}

/** The sub-agents of a swarm channel with the messages of their threads, oldest first as the hub sends them. */
export function swarmSubAgentsViewModel(channel: SwarmChannel): SwarmSubAgentViewModel[] {
	return channel.swarm.subAgents.map((sub) => ({
		key: `${channel.swarm.id}/${sub.number}`,
		label: sub.label,
		brief: sub.brief,
		stateLabel: translate(labels[sub.state]),
		tone: tones[sub.state],
		reason: sub.reason,
		messages: (channel.threads[sub.threadId] ?? []).map((message) => ({
			id: message.id,
			author: message.authorName,
			when: formatDateTime(message.createdAt),
			body: message.deleted ? translate("swarms.messageDeleted") : message.body,
			brief: message.id === sub.threadId && !message.deleted ? foldedBrief(message.body) : null,
		})),
	}));
}

/** The form's values: what was typed, else what the settings say. */
export function swarmSettingsForm(settings: SwarmSettings, draft: SwarmSettingsDraft | null) {
	return {
		model: draft?.model ?? settings.model,
		subAgentModel: draft?.subAgentModel ?? settings.subAgentModel,
		maxSubAgents:
			draft?.maxSubAgents ?? (settings.maxSubAgents > 0 ? String(settings.maxSubAgents) : ""),
	};
}

/** The limit as typed: empty for the hub's limit (0); NaN when it isn't a whole number. */
export function parseMaxSubAgents(typed: string): number {
	const text = typed.trim();
	return text === "" ? 0 : /^\d+$/.test(text) ? Number(text) : Number.NaN;
}

/** Why the form can't be saved yet; null when it can. */
export function swarmSettingsProblem(
	settings: SwarmSettings,
	draft: SwarmSettingsDraft | null,
): string | null {
	const max = parseMaxSubAgents(swarmSettingsForm(settings, draft).maxSubAgents);
	return Number.isNaN(max) || max > settings.hubMaxSubAgents
		? translate("swarms.settings.maxInvalid", { max: settings.hubMaxSubAgents })
		: null;
}

/** What the owner changed against the settings; empty when the draft says what the settings say already. */
export function swarmSettingsChange(
	settings: SwarmSettings,
	draft: SwarmSettingsDraft | null,
): SwarmSettingsChange {
	const form = swarmSettingsForm(settings, draft);
	const max = parseMaxSubAgents(form.maxSubAgents);
	return {
		...(form.model.trim() !== settings.model ? { model: form.model.trim() } : {}),
		...(form.subAgentModel.trim() !== settings.subAgentModel
			? { subAgentModel: form.subAgentModel.trim() }
			: {}),
		...(!Number.isNaN(max) && max !== settings.maxSubAgents ? { maxSubAgents: max } : {}),
	};
}

/** What `swarmSettings.save` needs, as the action context's data: only the fields that changed. */
export function toSwarmSettingsSaveContext(change: SwarmSettingsChange): Record<string, string> {
	return {
		...(change.model !== undefined ? { model: change.model } : {}),
		...(change.subAgentModel !== undefined ? { subAgentModel: change.subAgentModel } : {}),
		...(change.maxSubAgents !== undefined ? { maxSubAgents: String(change.maxSubAgents) } : {}),
	};
}
