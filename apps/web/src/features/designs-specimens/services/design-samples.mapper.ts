import { translate } from "@/core/i18n/translate";
import {
	type Artifact,
	type DesignTileViewModel,
	type DesignViewerViewModel,
	designSamples,
	designSampleUrl,
	toDesignViewerViewModel,
} from "@/features/designs";
import { paths } from "@/shared/lib/paths";

const byId: Readonly<Record<string, Artifact>> = Object.fromEntries(
	designSamples.map((sample) => [sample.id, { ...sample, contentUrl: designSampleUrl(sample.id) }]),
);
const variants = ["art_sample_roomy", "art_sample_compact_2", "art_sample_tabs"] as const;

function artifactOf(id: string): Artifact {
	const found = byId[id];
	if (!found) {
		throw new Error(`no sample design ${id}`);
	}
	return found;
}

function tile(id: string, state: DesignTileViewModel["state"]): DesignTileViewModel {
	const artifact = artifactOf(id);
	return {
		id,
		name: artifact.name,
		rationale: artifact.rationale,
		href: paths.design(id, variants),
		state,
		failure: state === "failed" ? translate("designs.failed.other") : "",
		src: state === "ready" ? artifact.contentUrl : null,
		openLabel: translate("designs.tile.open", { name: artifact.name }),
	};
}

function viewer(
	id: string,
	choice: { width: "phone" | "tablet" | "desktop"; compare: boolean },
	only: readonly string[] = [],
): DesignViewerViewModel {
	return toDesignViewerViewModel({
		id,
		variantIds: only,
		artifacts: byId,
		failed: false,
		viewer: choice,
		mac: false,
	});
}

/** The workshop's specimens: sample designs, no reads. */
export function designSpecimens() {
	return {
		title: translate("designs.specimens.title"),
		description: translate("designs.specimens.description"),
		card: variants.map((id) => tile(id, "ready")),
		states: [
			{
				key: "loading",
				caption: translate("designs.specimens.loading"),
				tile: tile("art_sample_roomy", "loading"),
			},
			{
				key: "failed",
				caption: translate("designs.specimens.failed"),
				tile: tile("art_sample_roomy", "failed"),
			},
			{
				key: "withdrawn",
				caption: translate("designs.specimens.withdrawn"),
				tile: tile("art_sample_withdrawn", "withdrawn"),
			},
		],
		viewers: [
			{
				key: "desktop",
				caption: translate("designs.specimens.desktop"),
				viewModel: viewer("art_sample_roomy", { width: "desktop", compare: false }, variants),
			},
			{
				key: "phone",
				caption: translate("designs.specimens.phone"),
				viewModel: viewer("art_sample_tabs", { width: "phone", compare: false }, variants),
			},
			{
				key: "compare",
				caption: translate("designs.specimens.compare"),
				viewModel: viewer("art_sample_compact_2", { width: "tablet", compare: true }),
			},
			{
				key: "withdrawn",
				caption: translate("designs.specimens.viewerWithdrawn"),
				viewModel: viewer("art_sample_withdrawn", { width: "desktop", compare: false }),
			},
		],
	};
}
