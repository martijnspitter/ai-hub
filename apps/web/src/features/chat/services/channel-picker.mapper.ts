import { translate } from "@/core/i18n/translate";
import type { Channel } from "@/features/channels";

/** A row of the "+" picker: a channel you are not in (join it) or the channel the search text would create. */
export interface ChannelPickerRow {
	readonly id: string;
	readonly kind: "join" | "create";
	/** The channel's name (`dev`), as the hub knows it or as it would normalise the typed text. */
	readonly name: string;
	readonly label: string;
	readonly detail: string;
}

/** What the hub makes of a typed name: lowercase letters, digits and dashes (it normalises too; this is the preview). */
export function channelNameFrom(text: string): string {
	return text
		.trim()
		.replace(/^#/, "")
		.toLowerCase()
		.replace(/[\s_]+/g, "-")
		.replace(/[^a-z0-9-]/g, "")
		.replace(/-+/g, "-")
		.replace(/^-|-$/g, "");
}

/**
 * The channels you can still join that match the query (name or topic), then, when the text names a channel that does
 * not exist yet, the row that creates it. An empty query lists every channel you are not in.
 */
export function channelPickerRows(channels: readonly Channel[], query: string): ChannelPickerRow[] {
	const needle = query.trim().replace(/^#/, "").toLowerCase();
	const rows: ChannelPickerRow[] = channels
		.filter((channel) => !channel.isMember)
		.filter(
			(channel) =>
				needle === "" ||
				channel.name.toLowerCase().includes(needle) ||
				channel.topic.toLowerCase().includes(needle),
		)
		.map((channel) => ({
			id: `join:${channel.name}`,
			kind: "join" as const,
			name: channel.name,
			label: translate("channels.name", { name: channel.name }),
			detail:
				channel.topic === ""
					? translate(
							channel.memberCount === 1 ? "channels.members.one" : "channels.members.other",
							{ count: channel.memberCount },
						)
					: channel.topic,
		}));
	const name = channelNameFrom(query);
	if (name !== "" && !channels.some((channel) => channel.name === name)) {
		rows.push({
			id: "create",
			kind: "create",
			name,
			label: translate("channels.create", { name }),
			detail: translate("channels.create.detail"),
		});
	}
	return rows;
}
