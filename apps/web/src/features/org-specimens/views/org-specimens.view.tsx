import type { ReactNode } from "react";
import { OrgFormView } from "@/features/org";
import { cx } from "@/shared/lib/cx";
import { useOrgSpecimens } from "../use-cases/use-org-specimens.use-case";

/** What the specimens' controls do: nothing. */
const handlers = {
	onNameChange: () => undefined,
	onInputChange: () => undefined,
	onAdd: () => undefined,
	onRemove: () => undefined,
	onSubmit: () => undefined,
};

/** A specimen with its caption. */
function Frame({
	caption,
	part,
	className,
	children,
}: {
	caption: string;
	part: string;
	className?: string;
	children: ReactNode;
}) {
	return (
		<div data-frame={part} className={cx("flex min-w-0 flex-col gap-1.5", className)}>
			<p className="font-medium text-ink-muted text-xs">{caption}</p>
			{children}
		</div>
	);
}

/**
 * The form of Settings → Hub → Org (ADR-0035) in the workshop: named, people who no longer match, the lists set by the
 * environment, no name and no list, a refused save, and a phone's width. Drawn from the live form with sample data.
 */
export function OrgSpecimensView() {
	const { viewModel } = useOrgSpecimens();
	return (
		<section
			id="workshop-org"
			aria-labelledby="ws-org"
			data-specimen="ws-org"
			className="flex flex-col gap-8"
		>
			<header className="flex flex-col gap-0.5 border-line border-b pb-1">
				<h2 id="ws-org" className="font-semibold text-lg">
					{viewModel.title}
				</h2>
				<p className="max-w-5xl text-ink-muted text-sm">{viewModel.description}</p>
			</header>
			<div data-specimen-part="forms" className="grid max-w-5xl items-start gap-4 lg:grid-cols-2">
				{viewModel.specimens.map((specimen) => (
					<Frame key={specimen.key} caption={specimen.caption} part={specimen.key}>
						<OrgFormView form={specimen.form} handlers={handlers} idPrefix={specimen.key} />
					</Frame>
				))}
			</div>
			<div data-specimen-part="phone" className="flex max-w-5xl flex-col gap-4">
				<Frame
					caption={viewModel.phone.caption}
					part={viewModel.phone.key}
					className="w-[22rem] max-w-full"
				>
					<OrgFormView
						form={viewModel.phone.form}
						handlers={handlers}
						idPrefix={viewModel.phone.key}
					/>
				</Frame>
			</div>
		</section>
	);
}
