import type { ReactNode } from "react";
import { translate } from "@/core/i18n/translate";
import { SplitButton, type SplitButtonMenu } from "@/shared/ui/split-button";

const nothing = () => undefined;

/** The variants of every specimen: one with its keys as key caps, one without. */
function menuOf(label: string, rest: Partial<SplitButtonMenu> = {}): SplitButtonMenu {
	return {
		label,
		items: [
			{
				id: "later",
				label: translate("splitButton.sample.later"),
				keys: ["⌘", "⇧", "↵"],
				onSelect: nothing,
			},
			{ id: "draft", label: translate("splitButton.sample.draft"), onSelect: nothing },
		],
		...rest,
	};
}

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
		<div data-state={state} className="flex flex-col gap-1.5">
			<p className="font-medium text-ink-muted text-xs">{label}</p>
			{children}
		</div>
	);
}

/**
 * The split button in each state (#787), outside the workshop's page frame like the other feature specimens: primary
 * and secondary, each part disabled alone and both, and the one whose menu is a sheet (it opens as one on any width).
 */
export function SplitButtonSpecimensView() {
	const publishMenu = menuOf(translate("splitButton.sample.publishOptions"));
	return (
		<section
			id="workshop-split-button"
			aria-labelledby="ws-split-button"
			data-specimen="ws-split-button"
			className="flex flex-col gap-3"
		>
			<header className="flex flex-col gap-0.5 border-line border-b pb-1">
				<h2 id="ws-split-button" className="font-semibold text-lg">
					{translate("splitButton.specimens.title")}
				</h2>
				<p className="max-w-3xl text-ink-muted text-sm">
					{translate("splitButton.specimens.description")}
				</p>
			</header>
			<div data-specimen-part="states" className="flex flex-wrap items-start gap-6 p-1">
				<Specimen state="primary" label={translate("splitButton.state.primary")}>
					<SplitButton menu={publishMenu}>{translate("splitButton.sample.publish")}</SplitButton>
				</Specimen>
				<Specimen state="secondary" label={translate("splitButton.state.secondary")}>
					<SplitButton
						variant="secondary"
						menu={menuOf(translate("splitButton.sample.saveOptions"))}
					>
						{translate("splitButton.sample.save")}
					</SplitButton>
				</Specimen>
				<Specimen state="chevron-disabled" label={translate("splitButton.state.chevronDisabled")}>
					<SplitButton menu={{ ...publishMenu, disabled: true }}>
						{translate("splitButton.sample.publish")}
					</SplitButton>
				</Specimen>
				<Specimen state="primary-disabled" label={translate("splitButton.state.primaryDisabled")}>
					<SplitButton disabled menu={publishMenu}>
						{translate("splitButton.sample.publish")}
					</SplitButton>
				</Specimen>
				<Specimen state="disabled" label={translate("splitButton.state.disabled")}>
					<SplitButton disabled menu={{ ...publishMenu, disabled: true }}>
						{translate("splitButton.sample.publish")}
					</SplitButton>
				</Specimen>
				<Specimen state="sheet" label={translate("splitButton.specimens.phone")}>
					<SplitButton
						menu={{
							...publishMenu,
							sheet: {
								title: publishMenu.label,
								closeLabel: translate("splitButton.sample.sheetClose"),
							},
						}}
					>
						{translate("splitButton.sample.publish")}
					</SplitButton>
				</Specimen>
			</div>
		</section>
	);
}
