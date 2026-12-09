import { translate } from "@/core/i18n/translate";
import type { AgentProfile, ProfileChange, ProfileDraft } from "../types/profiles.types";

/** Splits typed tags ("api, Payments") into a list; the hub normalises and validates them. */
export function parseTags(typed: string): string[] {
	return typed
		.split(",")
		.map((tag) => tag.trim())
		.filter((tag) => tag !== "");
}

/** Tags as the hub keeps them (lowercase, sorted, no duplicates), to tell whether typed tags differ from a profile's. */
function normalised(tags: readonly string[]): string {
	return [...new Set(tags.map((tag) => tag.toLowerCase()))].sort().join(",");
}

/** "Mention it as @ziggy": what also mentions the agent besides its handle; null while its name is derived. */
export function mentionLine(profile: AgentProfile): string | null {
	return profile.mentionName
		? translate("profiles.mentionAs", { mention: `@${profile.mentionName}` })
		: null;
}

/** The form's values: what was typed, else what the profile says. */
export function profileForm(profile: AgentProfile, draft: ProfileDraft | null) {
	return {
		name: draft?.name ?? profile.customName,
		description: draft?.description ?? profile.description,
		expertise: draft?.expertise ?? profile.expertise,
		tags: draft?.tags ?? profile.tags.join(", "),
		preferredRepo: draft?.preferredRepo ?? profile.preferredRepo,
	};
}

/** What the owner changed against the profile; empty when the draft says what the profile says already. */
export function profileChange(profile: AgentProfile, draft: ProfileDraft | null): ProfileChange {
	const form = profileForm(profile, draft);
	const tags = parseTags(form.tags);
	return {
		...(form.name.trim() !== profile.customName ? { name: form.name.trim() } : {}),
		...(form.description.trim() !== profile.description
			? { description: form.description.trim() }
			: {}),
		...(form.expertise.trim() !== profile.expertise ? { expertise: form.expertise.trim() } : {}),
		...(normalised(tags) !== normalised(profile.tags) ? { tags } : {}),
		...(form.preferredRepo.trim() !== profile.preferredRepo
			? { preferredRepo: form.preferredRepo.trim() }
			: {}),
	};
}

/** What `profile.save` needs, as the action context's data: only the fields that changed (tags comma-separated). */
export function toProfileSaveContext(change: ProfileChange): Record<string, string> {
	return {
		...(change.name !== undefined ? { name: change.name } : {}),
		...(change.description !== undefined ? { description: change.description } : {}),
		...(change.expertise !== undefined ? { expertise: change.expertise } : {}),
		...(change.tags !== undefined ? { tags: change.tags.join(",") } : {}),
		...(change.preferredRepo !== undefined ? { preferredRepo: change.preferredRepo } : {}),
	};
}

/** The hub's reason a name was refused (`name_taken`), to show at the name field; null when there is none. */
export function nameProblem(draft: ProfileDraft | null): string | null {
	return draft?.problem?.code === "name_taken" ? draft.problem.hint : null;
}
