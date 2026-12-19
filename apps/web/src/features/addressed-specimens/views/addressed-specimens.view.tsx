import type { ReactNode } from "react";
import { translate } from "@/core/i18n/translate";
import { AddressedChipsView } from "@/features/addressed";
import { Textarea } from "@/shared/ui/textarea";

const nothing = () => undefined;

const anna = {
	handle: "anna/agent",
	label: translate("addressed.sample.annaChip"),
	removeLabel: translate("addressed.sample.annaRemove"),
};
const bob = {
	handle: "bob/agent",
	label: translate("addressed.sample.bobChip"),
	removeLabel: translate("addressed.sample.bobRemove"),
};
const carol = {
	handle: "carol/agent",
	label: translate("addressed.sample.carolChip"),
	removeLabel: translate("addressed.sample.carolRemove"),
};

function Specimen({
	state,
	label,
	children,
}: {
	state: string;
	label: string;
	children: ReactNode;
}) {
	return (
		<div data-state={state} className="flex w-96 max-w-full flex-col gap-1.5">
			<p className="font-medium text-ink-muted text-xs">{label}</p>
			<div className="flex flex-wrap items-end gap-2">{children}</div>
		</div>
	);
}

/**
 * The chip as the composer draws it (#833): above the input, one per agent the messages are for. Outside the workshop's
 * page frame like the other feature specimens.
 */
export function AddressedSpecimensView() {
	const placeholder = translate("addressed.sample.placeholder");
	const input = (
		<Textarea
			aria-label={placeholder}
			placeholder={placeholder}
			rows={2}
			className="min-h-12 flex-1 resize-none rounded-control border border-line bg-surface px-3 py-2 text-sm"
		/>
	);
	return (
		<section
			id="workshop-addressed"
			aria-labelledby="ws-addressed"
			data-specimen="ws-addressed"
			className="flex flex-col gap-3"
		>
			<header className="flex flex-col gap-0.5 border-line border-b pb-1">
				<h2 id="ws-addressed" className="font-semibold text-lg">
					{translate("addressed.specimens.title")}
				</h2>
				<p className="max-w-3xl text-ink-muted text-sm">
					{translate("addressed.specimens.description")}
				</p>
			</header>
			<div data-specimen-part="states" className="flex flex-wrap items-start gap-6 p-1">
				<Specimen state="one" label={translate("addressed.specimens.one")}>
					<AddressedChipsView viewModel={{ chips: [anna] }} onRemove={nothing} />
					{input}
				</Specimen>
				<Specimen state="several" label={translate("addressed.specimens.several")}>
					<AddressedChipsView viewModel={{ chips: [anna, bob, carol] }} onRemove={nothing} />
					{input}
				</Specimen>
			</div>
		</section>
	);
}
