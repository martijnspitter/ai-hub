import { formatDateTime } from "@/core/i18n/format";
import { translate } from "@/core/i18n/translate";
import { formatBinding } from "@/shared/lib/chord";
import { paths } from "@/shared/lib/paths";
import type {
	Artifact,
	DesignFrameViewModel,
	DesignLinkViewModel,
	DesignViewerState,
	DesignViewerViewModel,
	DesignWidth,
	DesignWidthViewModel,
} from "../types/design.types";
import { isWithdrawnCode, toDesignFailure } from "./design-card.mapper";

/** The width presets, in the order they are offered: label key, hint key, pixels (null: the whole page) and key. */
const presets: readonly {
	readonly id: DesignWidth;
	readonly label: "designs.width.phone" | "designs.width.tablet" | "designs.width.desktop";
	readonly px: number | null;
	readonly key: string;
}[] = [
	{ id: "phone", label: "designs.width.phone", px: 390, key: "1" },
	{ id: "tablet", label: "designs.width.tablet", px: 820, key: "2" },
	{ id: "desktop", label: "designs.width.desktop", px: null, key: "3" },
];

/** What the mapper reads: the artifact opened, the card's other designs, everything loaded so far, and the choices made. */
interface ViewerInput {
	readonly id: string;
	/** The ids of the card's designs (`?variants=`); empty when opened on its own. */
	readonly variantIds: readonly string[];
	readonly artifacts: Readonly<Record<string, Artifact>>;
	readonly failed: boolean;
	/** The problem code the hub refused the artifact's read with, when it did. */
	readonly failureCode?: string | undefined;
	readonly viewer: DesignViewerState;
	readonly mac: boolean;
}

function toWidths(chosen: DesignWidth, mac: boolean): readonly DesignWidthViewModel[] {
	return presets.map((preset) => ({
		id: preset.id,
		label: translate(preset.label),
		hint: translate("designs.width.hint", {
			name: translate(preset.label),
			size: preset.px === null ? translate("designs.width.full") : `${preset.px} px`,
			keys: formatBinding(preset.key, mac).join(" "),
		}),
		pressed: preset.id === chosen,
	}));
}

function versionLabel(index: number): string {
	return translate("designs.version", { number: String(index + 1) });
}

/** The version before this one, or the one after when it is the first: what "compare" shows it beside. */
function neighbour(versions: readonly string[], index: number): number | null {
	if (versions.length < 2) {
		return null;
	}
	return index > 0 ? index - 1 : 1;
}

function frameOf(artifact: Artifact, index: number, caption: boolean): DesignFrameViewModel {
	return {
		key: artifact.id,
		caption: caption ? versionLabel(index) : "",
		title: caption ? `${artifact.name} · ${versionLabel(index)}` : artifact.name,
		src: artifact.contentUrl,
	};
}

/** The full-size view of one design (ADR-0039): its frames, the width presets, its variants and its versions. */
export function toDesignViewerViewModel(input: ViewerInput): DesignViewerViewModel {
	const { id, variantIds, artifacts, viewer } = input;
	const artifact = artifacts[id];
	const preset = presets.find((p) => p.id === viewer.width);
	const base = {
		widths: toWidths(viewer.width, input.mac),
		frameWidth: preset?.px ?? null,
		variants: [] as readonly DesignLinkViewModel[],
		versions: [] as readonly DesignLinkViewModel[],
		versionLabel: "",
		compare: { available: false, on: false },
		frames: [] as readonly DesignFrameViewModel[],
		threadHref: null as string | null,
		rationale: null as string | null,
		meta: "",
	};
	if (!artifact) {
		if (input.failed && isWithdrawnCode(input.failureCode)) {
			return { ...base, state: "withdrawn", failure: "", title: "" };
		}
		return {
			...base,
			state: input.failed ? "failed" : "loading",
			failure: input.failed ? toDesignFailure(input.failureCode) : "",
			title: "",
		};
	}

	const index = Math.max(0, artifact.versions.indexOf(id));
	const links = (
		ids: readonly string[],
		label: (a: Artifact, i: number) => string,
		current: (a: Artifact) => boolean,
	) =>
		ids.flatMap((linked, i) => {
			const found = artifacts[linked];
			return found
				? [
						{
							id: linked,
							label: label(found, i),
							href: paths.design(linked, variantIds),
							current: current(found),
						},
					]
				: [];
		});
	const variants =
		variantIds.length > 1
			? links(
					variantIds,
					(a) => a.name,
					(a) => a.versions.includes(id),
				)
			: [];
	const versions =
		artifact.versions.length > 1
			? links(
					artifact.versions,
					(_, i) => versionLabel(i),
					(a) => a.id === id,
				)
			: [];

	const otherIndex = neighbour(artifact.versions, index);
	const otherId = otherIndex === null ? undefined : artifact.versions[otherIndex];
	const other = otherId === undefined ? undefined : artifacts[otherId];
	const comparable =
		other !== undefined && other.withdrawnAt === null && artifact.withdrawnAt === null;
	const comparing = viewer.compare && comparable && otherIndex !== null;

	let frames: readonly DesignFrameViewModel[] = [];
	if (artifact.withdrawnAt === null) {
		if (comparing && other && otherIndex !== null) {
			const pair = [
				{ artifact, index },
				{ artifact: other, index: otherIndex },
			].sort((a, b) => a.index - b.index);
			frames = pair.map((p) => frameOf(p.artifact, p.index, true));
		} else {
			frames = [frameOf(artifact, index, false)];
		}
	}

	return {
		...base,
		state: artifact.withdrawnAt === null ? "ready" : "withdrawn",
		failure: "",
		title: artifact.name,
		rationale: artifact.rationale,
		meta: translate("designs.viewer.meta", {
			author: artifact.author.displayName,
			time: formatDateTime(artifact.createdAt),
		}),
		threadHref: paths.thread(artifact.threadId),
		variants,
		versions,
		versionLabel:
			artifact.versions.length > 1
				? translate("designs.versionOf", {
						number: String(index + 1),
						count: String(artifact.versions.length),
					})
				: "",
		compare: { available: comparable, on: comparing },
		frames,
	};
}

/** The link next to the current one in `links` (`step` 1 or -1); "" at either end or without a current one. */
function stepped(links: readonly DesignLinkViewModel[], step: 1 | -1): string {
	const at = links.findIndex((link) => link.current);
	return at < 0 ? "" : (links[at + step]?.href ?? "");
}

/**
 * What the full-size view publishes to the action system (strings only): its scope, the thread, the neighbouring
 * variants and versions, and whether it can compare, and does.
 */
export function toViewerActionData(
	viewModel: DesignViewerViewModel,
	scope: string,
): Readonly<Record<string, string>> {
	return {
		scope,
		threadHref: viewModel.threadHref ?? "",
		previousVariantHref: stepped(viewModel.variants, -1),
		nextVariantHref: stepped(viewModel.variants, 1),
		olderVersionHref: stepped(viewModel.versions, -1),
		newerVersionHref: stepped(viewModel.versions, 1),
		canCompare: String(viewModel.compare.available),
		comparing: String(viewModel.compare.on),
	};
}
