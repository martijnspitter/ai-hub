import { translate } from "@/core/i18n/translate";
import { ReferenceLink } from "@/shared/ui/reference-link";
import { ReferenceTag } from "@/shared/ui/reference-tag";
import type {
	ReferenceTagSample,
	ReferenceTagSpecimens,
} from "../types/reference-tag-samples.types";

function Tag({ sample }: { sample: ReferenceTagSample }) {
	return (
		<ReferenceTag tag={sample.tag} itemKey={sample.reference.key}>
			<ReferenceLink reference={sample.reference} className="hover:underline" />
		</ReferenceTag>
	);
}

/**
 * The reference tag (#729): a pull request split, an issue a rail, in a message (a sentence, then every state with
 * every CI result, one line per state) and in the Overview's "Pull requests and issues" (one row per item).
 */
export function WorkshopReferenceTagsView({ specimens }: { specimens: ReferenceTagSpecimens }) {
	const { description, groups, prose } = specimens;
	const samples = groups.flatMap((group) => group.samples);
	return (
		<section
			aria-labelledby="ws-reference-tag"
			data-specimen="ws-reference-tag"
			className="flex flex-col gap-3"
		>
			<header className="flex flex-col gap-0.5 border-line border-b pb-1">
				<h2 id="ws-reference-tag" className="font-semibold text-lg">
					{translate("workshop.referenceTag")}
				</h2>
				<p className="text-ink-muted text-sm">{description}</p>
			</header>
			<div className="flex flex-wrap items-start gap-6">
				<div className="flex w-full max-w-xl flex-col gap-1.5">
					<span className="text-ink-muted text-xs">
						{translate("workshop.referenceTag.inMessage")}
					</span>
					<div className="flex flex-col gap-2 rounded-panel border border-line bg-surface p-3 text-ink text-sm leading-6">
						<p data-reference-tag-prose="">
							{prose.parts[0]}
							<Tag sample={prose.tags[0]} />
							{prose.parts[1]}
							<Tag sample={prose.tags[1]} />
							{prose.parts[2]}
							<Tag sample={prose.tags[2]} />
							{prose.parts[3]}
						</p>
						{groups.map((group) => (
							<div key={group.key} className="flex flex-col gap-1">
								<span className="text-ink-muted text-xs">{group.label}</span>
								<p className="flex flex-wrap items-center gap-x-2 gap-y-1">
									{group.samples.map((sample) => (
										<Tag key={sample.key} sample={sample} />
									))}
								</p>
							</div>
						))}
					</div>
				</div>
				<div data-reference-tag-overview="" className="flex w-(--size-side-panel) flex-col gap-1.5">
					<span className="text-ink-muted text-xs">
						{translate("workshop.referenceTag.inOverview")}
					</span>
					<div className="flex flex-col gap-2 rounded-panel border border-line bg-panel p-3">
						<h3 className="font-medium text-ink-muted text-xs">
							{translate("overview.references")}
						</h3>
						<ul className="flex flex-col gap-2">
							{samples.map((sample) => (
								<li key={sample.key} className="flex flex-col items-start text-sm">
									<Tag sample={sample} />
									<span className="text-ink-muted text-xs">{sample.subtitle}</span>
								</li>
							))}
						</ul>
					</div>
				</div>
			</div>
		</section>
	);
}
