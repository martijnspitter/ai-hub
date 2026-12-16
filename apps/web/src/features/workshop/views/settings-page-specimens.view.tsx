import type { ReactNode } from "react";
import { translate } from "@/core/i18n/translate";
import { Avatar } from "@/shared/ui/avatar";
import { Button } from "@/shared/ui/button";
import { SettingsCard } from "@/shared/ui/settings-card";
import { SettingsPage } from "@/shared/ui/settings-page";

const people = [
	{
		initials: "A",
		unit: "1",
		name: "workshop.settingsPage.rowAnna",
		meta: "workshop.settingsPage.rowAnnaMeta",
	},
	{
		initials: "B",
		unit: "2",
		name: "workshop.settingsPage.rowBob",
		meta: "workshop.settingsPage.rowBobMeta",
	},
] as const;

/** One page of cards: two small ones that pair up, a wide one with a list, a last small one. */
function SamplePage() {
	return (
		<SettingsPage
			title={translate("workshop.settingsPage.pageTitle")}
			description={translate("workshop.settingsPage.pageDescription")}
		>
			<SettingsCard
				title={translate("workshop.settingsPage.cardOne")}
				description={translate("workshop.settingsPage.cardOneDescription")}
				actions={<Button>{translate("workshop.settingsPage.turnOff")}</Button>}
			/>
			<SettingsCard
				title={translate("workshop.settingsPage.cardTwo")}
				description={translate("workshop.settingsPage.cardTwoDescription")}
				actions={<Button>{translate("workshop.settingsPage.turnOn")}</Button>}
			/>
			<SettingsCard
				wide
				title={translate("workshop.settingsPage.cardWide")}
				description={translate("workshop.settingsPage.cardWideDescription")}
			>
				<ul className="flex flex-col gap-2">
					{people.map((person) => (
						<li
							key={person.initials}
							data-unit={person.unit}
							className="flex items-center gap-3 rounded-control border border-line p-3"
						>
							<Avatar shape="round" initials={person.initials} className="size-8 text-xs" />
							<span className="font-medium">{translate(person.name)}</span>
							<span className="text-ink-muted text-sm">{translate(person.meta)}</span>
						</li>
					))}
				</ul>
			</SettingsCard>
			<SettingsCard title={translate("workshop.settingsPage.cardLast")}>
				<p className="text-ink-muted text-sm">{translate("workshop.settingsPage.cardLastBody")}</p>
			</SettingsCard>
		</SettingsPage>
	);
}

function Frame({
	part,
	caption,
	className,
	children,
}: {
	part: string;
	caption: string;
	className: string;
	children: ReactNode;
}) {
	return (
		<div data-frame={part} className="flex min-w-0 flex-col gap-1.5">
			<p className="font-medium text-ink-muted text-xs">{caption}</p>
			<div className={className}>{children}</div>
		</div>
	);
}

/** `SettingsPage` and `SettingsCard` (#802) on a desktop-wide page and on a phone, beside each other in the workshop. */
export function SettingsPageSpecimensView() {
	return (
		<section
			id="workshop-settings-page"
			aria-labelledby="ws-settings-page"
			data-specimen="ws-settings-page"
			className="flex flex-col gap-3"
		>
			<header className="flex flex-col gap-0.5 border-line border-b pb-1">
				<h2 id="ws-settings-page" className="font-semibold text-lg">
					{translate("workshop.settingsPage")}
				</h2>
				<p className="max-w-5xl text-ink-muted text-sm">
					{translate("workshop.settingsPage.description")}
				</p>
			</header>
			<Frame
				part="desktop"
				caption={translate("workshop.settingsPage.desktop")}
				className="max-w-5xl rounded-panel border border-line bg-surface p-6"
			>
				<SamplePage />
			</Frame>
			<Frame
				part="phone"
				caption={translate("workshop.settingsPage.phone")}
				className="w-[24.375rem] rounded-panel border border-line bg-surface p-4"
			>
				<SamplePage />
			</Frame>
		</section>
	);
}
