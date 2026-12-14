import { translate } from "@/core/i18n/translate";
import { ReferenceLink } from "@/shared/ui/reference-link";
import { ReferenceTag, type ReferenceTagVariant } from "@/shared/ui/reference-tag";
import type {
	ReferenceTagSample,
	ReferenceTagSpecimens,
} from "../types/reference-tag-samples.types";

function Tag({ variant, sample }: { variant: ReferenceTagVariant; sample: ReferenceTagSample }) {
	return (
		<ReferenceTag
			variant={variant}
			kind={sample.kind}
			kindLabel={sample.kindLabel}
			state={sample.state}
			ci={sample.ci}
		>
			<ReferenceLink reference={sample.reference} className="hover:underline" />
		</ReferenceTag>
	);
}

/**
 * The reference tag's variants (#729), for the owner to pick one: each in a message (a sentence, then every state with
 * every CI result, one line per state) and in the Overview's "Pull requests and issues" (one row per item).
 */
export function WorkshopReferenceTagsView({ specimens }: { specimens: ReferenceTagSpecimens }) {
	const { variants, groups, prose } = specimens;
	const samples = groups.flatMap((group) => group.samples);
	return (
		<section
			aria-labelledby="ws-reference-tag"
			data-specimen="ws-reference-tag"
			className="flex flex-col gap-6"
		>
			<h2 id="ws-reference-tag" className="border-line border-b pb-1 font-semibold text-lg">
				{translate("workshop.referenceTag")}
			</h2>
			{variants.map(({ variant, name, description }) => (
				<section
					key={variant}
					aria-label={name}
					data-reference-tag-variant={variant}
					className="flex flex-col gap-3"
				>
					<header className="flex flex-col gap-0.5">
						<h3 className="font-semibold text-base">{name}</h3>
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
									<Tag variant={variant} sample={prose.tags[0]} />
									{prose.parts[1]}
									<Tag variant={variant} sample={prose.tags[1]} />
									{prose.parts[2]}
									<Tag variant={variant} sample={prose.tags[2]} />
									{prose.parts[3]}
								</p>
								{groups.map((group) => (
									<div key={group.key} className="flex flex-col gap-1">
										<span className="text-ink-muted text-xs">{group.label}</span>
										<p className="flex flex-wrap items-center gap-x-2 gap-y-1">
											{group.samples.map((sample) => (
												<Tag key={sample.key} variant={variant} sample={sample} />
											))}
										</p>
									</div>
								))}
							</div>
						</div>
						<div className="flex w-(--size-side-panel) flex-col gap-1.5">
							<span className="text-ink-muted text-xs">
								{translate("workshop.referenceTag.inOverview")}
							</span>
							<div className="flex flex-col gap-2 rounded-panel border border-line bg-panel p-3">
								<h4 className="font-medium text-ink-muted text-xs">
									{translate("overview.references")}
								</h4>
								<ul className="flex flex-col gap-2">
									{samples.map((sample) => (
										<li key={sample.key} className="flex flex-col items-start text-sm">
											<Tag variant={variant} sample={sample} />
											<span className="text-ink-muted text-xs">{sample.subtitle}</span>
										</li>
									))}
								</ul>
							</div>
						</div>
					</div>
				</section>
			))}
		</section>
	);
}
