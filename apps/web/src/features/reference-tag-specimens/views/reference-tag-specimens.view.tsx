import type { ReactNode } from "react";
import { translate } from "@/core/i18n/translate";
import { PullRequestDiffActionBodyView } from "@/features/pull-request-diffs";
import { cx } from "@/shared/lib/cx";
import { LinkedReferenceTag } from "@/shared/ui/reference-link";
import { ReferenceTagActionProvider } from "@/shared/ui/reference-tag";
import type {
	ReferenceTagProse,
	ReferenceTagSample,
	ReferenceTagSampleGroup,
} from "../types/reference-tag-samples.types";
import { useReferenceTagSpecimens } from "../use-cases/use-reference-tag-specimens.use-case";

function Tag({ sample }: { sample: ReferenceTagSample }) {
	return <LinkedReferenceTag tag={sample.tag} reference={sample.reference} />;
}

/** What a thread's tags end in (#445): "View diff", the one whose key is `pendingKey` with its read on its way. */
function WithDiffAction({ pendingKey, children }: { pendingKey: string; children: ReactNode }) {
	return (
		<ReferenceTagActionProvider
			actions={{
				render: ({ link }) => (
					<PullRequestDiffActionBodyView
						viewModel={{
							label: translate("referenceTag.specimens.diff.label"),
							pending: link === pendingKey,
						}}
						handlers={{ onView: () => undefined }}
					/>
				),
				select: () => undefined,
			}}
		>
			{children}
		</ReferenceTagActionProvider>
	);
}

/** A sentence with a tag of each kind in it, then each group on lines of its own: what a message has. */
function MessageSamples({
	prose,
	groups,
	className,
}: {
	prose: ReferenceTagProse;
	groups: readonly ReferenceTagSampleGroup[];
	className?: string;
}) {
	return (
		<div
			className={cx(
				"flex flex-col gap-2 rounded-panel border border-line bg-surface p-3 text-ink text-sm leading-6",
				className,
			)}
		>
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
				<div key={group.key} data-reference-tag-group={group.key} className="flex flex-col gap-1">
					<span className="text-ink-muted text-xs">{group.label}</span>
					<p className="flex flex-wrap items-center gap-x-2 gap-y-1">
						{group.samples.map((sample) => (
							<Tag key={sample.key} sample={sample} />
						))}
					</p>
				</div>
			))}
		</div>
	);
}

/** The Overview's "Pull requests and issues": one row per item, in the side panel's width. */
function OverviewSamples({ groups }: { groups: readonly ReferenceTagSampleGroup[] }) {
	return (
		<div data-reference-tag-overview="" className="flex w-(--size-side-panel) flex-col gap-1.5">
			<span className="text-ink-muted text-xs">
				{translate("referenceTag.specimens.inOverview")}
			</span>
			<div className="flex flex-col gap-2 rounded-panel border border-line bg-panel p-3">
				<h3 className="font-medium text-ink-muted text-xs">{translate("overview.references")}</h3>
				<ul className="flex flex-col gap-2">
					{groups
						.flatMap((group) => group.samples)
						.map((sample) => (
							<li key={sample.key} className="flex flex-col items-start text-sm">
								<Tag sample={sample} />
								<span className="text-ink-muted text-xs">{sample.subtitle}</span>
							</li>
						))}
				</ul>
			</div>
		</div>
	);
}

/**
 * The reference tag (#729): a pull request split, an issue a rail, in a message (a sentence, then every state with
 * every CI result, one line per state) and in the Overview's "Pull requests and issues" (one row per item); then its
 * title (#835), cut at a max width, in each case, and the same in a phone's width. One part each (`data-specimen-part`),
 * so each has its own shots.
 */
export function ReferenceTagSpecimensView() {
	const { viewModel } = useReferenceTagSpecimens();
	const { description, groups, prose, titles, diffAction, commits } = viewModel;
	return (
		<section
			aria-labelledby="ws-reference-tag"
			data-specimen="ws-reference-tag"
			className="flex flex-col gap-8"
		>
			<header className="flex flex-col gap-0.5 border-line border-b pb-1">
				<h2 id="ws-reference-tag" className="font-semibold text-lg">
					{translate("referenceTag.specimens")}
				</h2>
				<p className="text-ink-muted text-sm">{description}</p>
			</header>
			<div data-specimen-part="states" className="flex flex-col gap-3">
				<h3 className="font-medium text-base">{translate("referenceTag.specimens.states")}</h3>
				<div className="flex flex-wrap items-start gap-6">
					<div className="flex w-full max-w-xl flex-col gap-1.5">
						<span className="text-ink-muted text-xs">
							{translate("referenceTag.specimens.inMessage")}
						</span>
						<MessageSamples prose={prose} groups={groups} />
					</div>
					<OverviewSamples groups={groups} />
				</div>
			</div>
			<div data-specimen-part="titles" className="flex flex-col gap-3">
				<h3 className="font-medium text-base">{translate("referenceTag.specimens.titles")}</h3>
				<p className="max-w-3xl text-ink-muted text-sm">{titles.description}</p>
				<div className="flex flex-wrap items-start gap-6">
					<div className="flex w-full max-w-xl flex-col gap-1.5">
						<span className="text-ink-muted text-xs">
							{translate("referenceTag.specimens.inMessage")}
						</span>
						<MessageSamples prose={titles.prose} groups={titles.groups} />
					</div>
					<OverviewSamples groups={titles.groups} />
				</div>
			</div>
			<div data-specimen-part="diff" className="flex flex-col gap-3">
				<h3 className="font-medium text-base">{translate("referenceTag.specimens.diff")}</h3>
				<p className="max-w-3xl text-ink-muted text-sm">{diffAction.description}</p>
				<WithDiffAction pendingKey={diffAction.pendingKey}>
					<div className="flex flex-wrap items-start gap-6">
						<div className="flex w-full max-w-xl flex-col gap-1.5">
							<span className="text-ink-muted text-xs">
								{translate("referenceTag.specimens.inMessage")}
							</span>
							<MessageSamples prose={diffAction.prose} groups={diffAction.groups} />
						</div>
						<OverviewSamples groups={diffAction.groups} />
					</div>
				</WithDiffAction>
			</div>
			<div data-specimen-part="commit" className="flex flex-col gap-3">
				<h3 className="font-medium text-base">{translate("referenceTag.specimens.commits")}</h3>
				<p className="max-w-3xl text-ink-muted text-sm">{commits.description}</p>
				<WithDiffAction pendingKey={commits.pendingKey}>
					<div className="flex flex-wrap items-start gap-6">
						<div className="flex w-full max-w-xl flex-col gap-1.5">
							<span className="text-ink-muted text-xs">
								{translate("referenceTag.specimens.inMessage")}
							</span>
							<MessageSamples prose={commits.prose} groups={commits.groups} />
						</div>
						<OverviewSamples groups={commits.groups} />
					</div>
				</WithDiffAction>
			</div>
			<div data-specimen-part="commit-phone" className="flex w-[22rem] max-w-full flex-col gap-1.5">
				<span className="font-medium text-ink-muted text-xs">
					{translate("referenceTag.specimens.commits.phone")}
				</span>
				<WithDiffAction pendingKey={commits.pendingKey}>
					<MessageSamples prose={commits.prose} groups={commits.groups} />
				</WithDiffAction>
			</div>
			<div data-specimen-part="diff-phone" className="flex w-[22rem] max-w-full flex-col gap-1.5">
				<span className="font-medium text-ink-muted text-xs">
					{translate("referenceTag.specimens.diff.phone")}
				</span>
				<WithDiffAction pendingKey={diffAction.pendingKey}>
					<MessageSamples prose={diffAction.prose} groups={diffAction.groups} />
				</WithDiffAction>
			</div>
			<div data-specimen-part="phone" className="flex w-[22rem] max-w-full flex-col gap-1.5">
				<span className="font-medium text-ink-muted text-xs">
					{translate("referenceTag.specimens.phone")}
				</span>
				<MessageSamples prose={titles.prose} groups={titles.groups} />
			</div>
		</section>
	);
}
