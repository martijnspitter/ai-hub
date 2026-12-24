import type { ReactNode } from "react";
import { translate } from "@/core/i18n/translate";
import { ActivityLineView } from "@/features/activity";
import { AddressedSpecimensView } from "@/features/addressed-specimens";
import { AnswerLineView } from "@/features/asks";
import { CommandResultSpecimensView } from "@/features/command-results";
import { DesignsSpecimensView } from "@/features/designs-specimens";
import { DiffsSpecimensView } from "@/features/diffs-specimens";
import { MachinesSpecimensView } from "@/features/machines-specimens";
import { MarkdownEditorSpecimensView } from "@/features/markdown-editor-specimens";
import { NewThreadSpecimensView } from "@/features/new-thread-specimens";
import { OnboardingSpecimensView } from "@/features/onboarding-specimens";
import { OrgSpecimensView } from "@/features/org-specimens";
import { ReferenceTagSpecimensView } from "@/features/reference-tag-specimens";
import { ScheduledMessagesSpecimensView } from "@/features/scheduled-messages-specimens";
import { SplitButtonSpecimensView } from "@/features/split-button-specimens";
import { ThreadOverviewBodyView } from "@/features/thread-overview";
import { visualizationViewerLabels } from "@/features/visualization";
import { Avatar } from "@/shared/ui/avatar";
import { AvatarRow } from "@/shared/ui/avatar-row";
import { Badge, type BadgeTone } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";
import { Checkbox } from "@/shared/ui/checkbox";
import { Combobox } from "@/shared/ui/combobox";
import { CopyField } from "@/shared/ui/copy-field";
import { Dialog, DialogClose } from "@/shared/ui/dialog";
import { fieldClass } from "@/shared/ui/field-styles";
import { FilePickButton } from "@/shared/ui/file-pick-button";
import { Icon } from "@/shared/ui/icon";
import { IconButton } from "@/shared/ui/icon-button";
import { Input } from "@/shared/ui/input";
import { KeyCaps } from "@/shared/ui/key-caps";
import { List, ListHeading, ListRow, ListRowContent } from "@/shared/ui/list";
import { Logo } from "@/shared/ui/logo";
import { LongContent } from "@/shared/ui/long-content";
import { Menu } from "@/shared/ui/menu";
import { NavRow, navRowControl } from "@/shared/ui/nav-row";
import { NavSection } from "@/shared/ui/nav-section";
import { Popover } from "@/shared/ui/popover";
import { ScrollArea } from "@/shared/ui/scroll-area";
import { Select } from "@/shared/ui/select";
import { SidePanel } from "@/shared/ui/side-panel";
import { Switch } from "@/shared/ui/switch";
import { Tabs } from "@/shared/ui/tabs";
import { Textarea } from "@/shared/ui/textarea";
import { Toast } from "@/shared/ui/toast";
import { Tooltip, TooltipProvider } from "@/shared/ui/tooltip";
import { VisualizationViewer } from "@/shared/ui/visualization-viewer";
import { useWorkshop } from "../use-cases/use-workshop.use-case";
import { SettingsPageSpecimensView } from "./settings-page-specimens.view";

const noOverviewHandlers = {
	onToggleFold: () => undefined,
	onCopyTail: () => undefined,
	onRetry: () => undefined,
	onJump: () => undefined,
	onAddSomeone: () => undefined,
};

/** A diagram and a chart for the viewer's specimens. */
const sampleDiagram = [
	"flowchart LR",
	'  A["Anna\'s agent"] -- "ask for scope" --> H["Hub"]',
	'  H -- "approval card" --> B["Bob"]',
	'  B -- "approve" --> H',
	'  H -. "scope granted" .-> A',
].join("\n");
const sampleChart = JSON.stringify({
	title: "PRs per lane",
	data: {
		values: [
			{ lane: "daily", prs: 3 },
			{ lane: "cards", prs: 5 },
		],
	},
	mark: "bar",
	encoding: {
		x: { field: "lane", type: "nominal" },
		y: { field: "prs", type: "quantitative" },
	},
});
const copyNothing = () => Promise.resolve(true);

const tones: readonly BadgeTone[] = ["neutral", "accent", "success", "warning", "danger"];

function Section({ id, title, children }: { id: string; title: string; children: ReactNode }) {
	return (
		<section aria-labelledby={id} data-specimen={id} className="flex flex-col gap-3">
			<h2 id={id} className="border-line border-b pb-1 font-semibold text-lg">
				{title}
			</h2>
			<div className="flex flex-wrap items-start gap-6">{children}</div>
		</section>
	);
}

function Specimen({
	label,
	wide,
	panel,
	children,
}: {
	label: string;
	wide?: boolean;
	/** As wide as the side panel. */
	panel?: boolean;
	children: ReactNode;
}) {
	return (
		<div
			className={`flex flex-col gap-1.5 ${panel ? "w-(--size-side-panel)" : wide ? "w-full max-w-xl" : "w-56"}`}
		>
			<span className="text-ink-muted text-xs">{label}</span>
			{children}
		</div>
	);
}

const nothing = () => undefined;

/** A long menu (#673): more items than the phone's sheet holds, so they scroll under its title. */
const manyItems = () =>
	Array.from({ length: 16 }, (_, index) => ({
		id: `many-${index + 1}`,
		label: translate("workshop.sample.menuNumbered", { n: index + 1 }),
		onSelect: nothing,
	}));

/** The scroll area's rows (#754): enough that a 10rem box scrolls. */
const scrollRows = (count: number) =>
	Array.from({ length: count }, (_, index) => index + 1).map((n) => (
		<p key={n} className="border-line border-b py-1.5 text-sm">
			{translate("workshop.sample.menuNumbered", { n })}
		</p>
	));

const scrollBox = "h-40 rounded-panel border border-line";

/** Content that folds when it is very tall (#886), and content too short for it. */
function LongContentSpecimens() {
	const labels = {
		showMore: translate("message.showMore"),
		showLess: translate("message.showLess"),
	};
	return (
		<Section id="ws-long-content" title={translate("workshop.longContent")}>
			<p className="w-full text-ink-muted text-sm">
				{translate("workshop.longContent.description")}
			</p>
			<Specimen label={translate("workshop.longContent.long")}>
				<div data-specimen-part="long" className="w-96">
					<LongContent labels={labels}>{scrollRows(60)}</LongContent>
				</div>
			</Specimen>
			<Specimen label={translate("workshop.longContent.short")}>
				<div data-specimen-part="short" className="w-96">
					<LongContent labels={labels}>{scrollRows(3)}</LongContent>
				</div>
			</Specimen>
		</Section>
	);
}

/** The scroll area (#754) at the top, scrolled, at the end, sideways and with nothing to scroll. The spec scrolls "middle". */
function ScrollAreaSpecimens() {
	return (
		<Section id="ws-scroll-area" title={translate("workshop.scrollArea")}>
			<p className="w-full text-ink-muted text-sm">
				{translate("workshop.scrollArea.description")}
			</p>
			<Specimen label={translate("workshop.scrollArea.top")}>
				<ScrollArea data-specimen-part="top" className={scrollBox} viewportClassName="px-3">
					{scrollRows(24)}
				</ScrollArea>
			</Specimen>
			<Specimen label={translate("workshop.scrollArea.middle")}>
				<ScrollArea data-specimen-part="middle" className={scrollBox} viewportClassName="px-3">
					{scrollRows(24)}
				</ScrollArea>
			</Specimen>
			<Specimen label={translate("workshop.scrollArea.end")}>
				{/* A reversed column opens at its end, like a channel's messages. */}
				<ScrollArea
					data-specimen-part="end"
					className={scrollBox}
					viewportClassName="flex flex-col-reverse px-3"
				>
					<div>{scrollRows(24)}</div>
				</ScrollArea>
			</Specimen>
			<Specimen label={translate("workshop.scrollArea.sideways")}>
				<ScrollArea
					axis="x"
					data-specimen-part="sideways"
					className="rounded-panel border border-line"
				>
					<p className="w-max px-3 py-2 font-mono text-sm">
						{translate("workshop.scrollArea.wide")}
					</p>
				</ScrollArea>
			</Specimen>
			<Specimen label={translate("workshop.scrollArea.short")}>
				<ScrollArea data-specimen-part="short" className={scrollBox} viewportClassName="px-3">
					{scrollRows(3)}
				</ScrollArea>
			</Specimen>
		</Section>
	);
}

/**
 * The style that hides every part but `part` (a `data-specimen-part`) and the group's heading, so the part sits at the top of
 * the page, on whole pixels, whatever the heading's copy or the other parts look like. The shape of the name is checked
 * before it is a selector.
 */
function onlyPartStyle(part: string | undefined) {
	if (part === undefined || !/^[a-z0-9-]+$/.test(part)) return null;
	return `[data-specimen] > header, [data-specimen-part]:not([data-specimen-part="${part}"]) { display: none; }`;
}

/** A group of specimens: drawn when the page shows everything or this group (`?only=`). */
function Group({
	name,
	only,
	children,
}: {
	name: string;
	only: string | undefined;
	children: ReactNode;
}) {
	return only === undefined || only === name ? children : null;
}

/**
 * The component workshop (dev only, #214): every shared component in every state it has, on one page. The theme
 * picker in the sidebar switches it between light, dark and high contrast; the Playwright tests screenshot all three.
 *
 * `?only=<group>` draws one group alone (`components`, `reference-tags`, `scroll-area`, `command-results`, `new-thread`,
 * `scheduled`, `split-button`, `addressed`, `designs`, `diffs`, `onboarding`, `settings-page`, `machines`, `org`,
 * `markdown-editor`, `drilldown`) and
 * `&part=<part>` hides the group's other `data-specimen-part`s (#831): a shot never depends on what is drawn above it, so a
 * specimen that grows moves only its own shots, and a test loads one group instead of the whole page.
 */
export function WorkshopView({
	only,
	part,
}: {
	only?: string | undefined;
	part?: string | undefined;
}) {
	const { viewModel, handlers } = useWorkshop();
	const partStyle = onlyPartStyle(part);
	return (
		<TooltipProvider>
			{partStyle !== null && <style>{partStyle}</style>}
			<Group name="components" only={only}>
				<div id="workshop" className="flex max-w-6xl flex-col gap-8 p-6 lg:p-8">
					<header className="flex flex-col gap-1">
						<h1 className="font-semibold text-2xl">{translate("workshop.title")}</h1>
						<p className="text-ink-muted text-sm">{translate("workshop.description")}</p>
					</header>

					<Section id="ws-button" title={translate("workshop.button")}>
						<Specimen label={translate("workshop.state.default")}>
							<div className="flex gap-2">
								<Button variant="primary">{translate("workshop.sample.primary")}</Button>
								<Button>{translate("workshop.sample.secondary")}</Button>
								<Button variant="ghost">{translate("workshop.sample.ghost")}</Button>
							</div>
						</Specimen>
						<Specimen label={translate("workshop.state.disabled")}>
							<div className="flex gap-2">
								<Button variant="primary" disabled>
									{translate("workshop.sample.primary")}
								</Button>
								<Button disabled>{translate("workshop.sample.secondary")}</Button>
								<Button variant="ghost" disabled>
									{translate("workshop.sample.ghost")}
								</Button>
							</div>
						</Specimen>
						<Specimen label={translate("workshop.state.withIcon")}>
							<Button>
								<Icon name="search" />
								{translate("workshop.sample.search")}
							</Button>
						</Specimen>
					</Section>

					<Section id="ws-icon-button" title={translate("workshop.iconButton")}>
						<Specimen label={translate("workshop.state.default")}>
							<IconButton
								icon="panelRightClose"
								label={translate("workshop.sample.iconButton")}
								hint={translate("workshop.sample.iconButtonHint")}
							/>
						</Specimen>
						<Specimen label={translate("workshop.state.pressed")}>
							<IconButton
								icon="panelLeftClose"
								label={translate("workshop.sample.iconButtonPressed")}
								pressed
							/>
						</Specimen>
						<Specimen label={translate("workshop.state.expanded")}>
							<IconButton
								icon="panelRightOpen"
								label={translate("workshop.sample.iconButtonExpanded")}
								expanded
							/>
						</Specimen>
						<Specimen label={translate("workshop.state.focus")}>
							<IconButton
								icon="panelRightClose"
								label={translate("workshop.sample.iconButtonFocus")}
								className="outline-2 outline-focus outline-offset-2"
							/>
						</Specimen>
					</Section>

					<Section id="ws-fields" title={translate("workshop.fields")}>
						<Specimen label={translate("workshop.state.default")}>
							<Input
								aria-label={translate("workshop.input")}
								placeholder={translate("workshop.sample.placeholder")}
							/>
						</Specimen>
						<Specimen label={translate("workshop.state.filled")}>
							<Input
								aria-label={translate("workshop.input")}
								defaultValue={translate("workshop.sample.value")}
							/>
						</Specimen>
						<Specimen label={translate("workshop.state.disabled")}>
							<Input
								aria-label={translate("workshop.input")}
								disabled
								defaultValue={translate("workshop.sample.value")}
							/>
						</Specimen>
						<Specimen label={translate("workshop.state.invalid")}>
							<Input
								aria-label={translate("workshop.input")}
								aria-invalid
								defaultValue={translate("workshop.sample.value")}
							/>
						</Specimen>
						<Specimen label={translate("workshop.textarea")}>
							<Textarea
								aria-label={translate("workshop.textarea")}
								rows={3}
								className={fieldClass}
								placeholder={translate("workshop.sample.placeholder")}
							/>
						</Specimen>
						<Specimen label={translate("workshop.state.disabled")}>
							<Textarea
								aria-label={translate("workshop.textarea")}
								rows={3}
								disabled
								className={fieldClass}
								defaultValue={translate("workshop.sample.value")}
							/>
						</Specimen>
						<Specimen label={translate("workshop.copyField")}>
							<CopyField
								id="workshop-copy-field"
								fieldLabel={translate("workshop.sample.copyFieldLabel")}
								value={translate("workshop.sample.copyFieldValue")}
								label={translate("workshop.sample.copy")}
								copiedLabel={translate("workshop.sample.copied")}
								copyAriaLabel={translate("workshop.sample.copyAria")}
								onCopy={copyNothing}
							/>
						</Specimen>
						<Specimen label={translate("workshop.filePick")}>
							<div>
								<FilePickButton accept=".pem" onPick={nothing}>
									{translate("workshop.sample.pickFile")}
								</FilePickButton>
							</div>
						</Specimen>
					</Section>

					<Section id="ws-choice" title={translate("workshop.choice")}>
						<Specimen label={translate("workshop.select")}>
							<Select
								aria-label={translate("workshop.select")}
								placeholder={translate("workshop.sample.choose")}
								options={viewModel.options}
							/>
						</Specimen>
						<Specimen label={translate("workshop.state.selected")}>
							<Select
								aria-label={translate("workshop.select")}
								placeholder={translate("workshop.sample.choose")}
								options={viewModel.options}
								defaultValue="fuji"
							/>
						</Specimen>
						<Specimen label={translate("workshop.state.disabled")}>
							<Select
								aria-label={translate("workshop.select")}
								placeholder={translate("workshop.sample.choose")}
								options={viewModel.options}
								disabled
							/>
						</Specimen>
						<Specimen label={translate("workshop.combobox")}>
							<Combobox
								aria-label={translate("workshop.combobox")}
								placeholder={translate("workshop.sample.typeToFilter")}
								empty={translate("workshop.sample.noMatch")}
								options={viewModel.options}
							/>
						</Specimen>
						<Specimen label={translate("workshop.checkbox")}>
							<div className="flex flex-col gap-1.5 text-sm">
								<label className="flex items-center gap-2">
									<Checkbox />
									{translate("workshop.state.unchecked")}
								</label>
								<label className="flex items-center gap-2">
									<Checkbox defaultChecked />
									{translate("workshop.state.checked")}
								</label>
								<label className="flex items-center gap-2">
									<Checkbox indeterminate />
									{translate("workshop.state.indeterminate")}
								</label>
								<label className="flex items-center gap-2">
									<Checkbox disabled />
									{translate("workshop.state.disabled")}
								</label>
							</div>
						</Specimen>
						<Specimen label={translate("workshop.switch")}>
							<div className="flex flex-col gap-1.5 text-sm">
								<label className="flex items-center gap-2">
									<Switch />
									{translate("workshop.state.off")}
								</label>
								<label className="flex items-center gap-2">
									<Switch defaultChecked />
									{translate("workshop.state.on")}
								</label>
								<label className="flex items-center gap-2">
									<Switch disabled />
									{translate("workshop.state.disabled")}
								</label>
							</div>
						</Specimen>
					</Section>

					<Section id="ws-overlays" title={translate("workshop.overlays")}>
						<Specimen label={translate("workshop.dialog")}>
							<Dialog
								trigger={<Button>{translate("workshop.open.dialog")}</Button>}
								title={translate("workshop.sample.dialogTitle")}
								description={translate("workshop.sample.dialogDescription")}
								footer={
									<>
										<DialogClose render={<Button>{translate("workshop.sample.cancel")}</Button>} />
										<DialogClose
											render={
												<Button variant="primary">{translate("workshop.sample.confirm")}</Button>
											}
										/>
									</>
								}
							/>
						</Specimen>
						<Specimen label={translate("workshop.formDialog")}>
							<Dialog
								trigger={<Button>{translate("workshop.open.formDialog")}</Button>}
								title={translate("workshop.sample.formDialogTitle")}
								description={translate("workshop.sample.formDialogDescription")}
								size="wide"
								footer={
									<>
										<DialogClose render={<Button>{translate("workshop.sample.cancel")}</Button>} />
										<DialogClose
											render={
												<Button variant="primary">{translate("workshop.sample.confirm")}</Button>
											}
										/>
									</>
								}
							>
								<CopyField
									id="workshop-form-copy-field"
									fieldLabel={translate("workshop.sample.copyFieldLabel")}
									value={translate("workshop.sample.copyFieldValue")}
									label={translate("workshop.sample.copy")}
									copiedLabel={translate("workshop.sample.copied")}
									copyAriaLabel={translate("workshop.sample.copyAria")}
									onCopy={copyNothing}
								/>
								<div>
									<FilePickButton accept=".pem" onPick={nothing}>
										{translate("workshop.sample.pickFile")}
									</FilePickButton>
								</div>
							</Dialog>
						</Specimen>
						<Specimen label={translate("workshop.popover")}>
							<Popover
								trigger={<Button>{translate("workshop.open.popover")}</Button>}
								title={translate("workshop.sample.popoverTitle")}
							>
								<p className="text-ink-muted text-sm">{translate("workshop.sample.popoverBody")}</p>
							</Popover>
						</Specimen>
						<Specimen label={translate("workshop.menu")}>
							<Menu
								trigger={
									<Button aria-label={translate("workshop.open.menu")}>
										<Icon name="more" />
									</Button>
								}
								items={[
									{
										id: "open",
										label: translate("workshop.sample.menuOpen"),
										keys: ["Enter"],
										onSelect: nothing,
									},
									{
										id: "done",
										label: translate("workshop.sample.menuDone"),
										keys: ["E"],
										onSelect: nothing,
									},
									{
										id: "stop",
										label: translate("workshop.sample.menuStop"),
										keys: ["Shift X"],
										tone: "danger",
										onSelect: nothing,
									},
									{
										id: "off",
										label: translate("workshop.sample.menuDisabled"),
										disabled: true,
										onSelect: nothing,
									},
								]}
							/>
						</Specimen>
						<Specimen label={translate("workshop.menuSheet")}>
							<Menu
								aria-label={translate("workshop.open.menuSheet")}
								sheet={{
									title: translate("workshop.open.menuSheet"),
									closeLabel: translate("workshop.sample.sheetClose"),
								}}
								trigger={
									<Button aria-label={translate("workshop.open.menuSheet")}>
										<Icon name="more" />
									</Button>
								}
								items={[
									{ id: "open", label: translate("workshop.sample.menuOpen"), onSelect: nothing },
									{
										id: "stop",
										label: translate("workshop.sample.menuStop"),
										tone: "danger",
										onSelect: nothing,
									},
								]}
							/>
							<Menu
								aria-label={translate("workshop.open.menuSheetLong")}
								sheet={{
									title: translate("workshop.open.menuSheetLong"),
									closeLabel: translate("workshop.sample.sheetClose"),
								}}
								trigger={
									<Button aria-label={translate("workshop.open.menuSheetLong")}>
										<Icon name="more" />
									</Button>
								}
								items={manyItems()}
							/>
						</Specimen>
						<Specimen label={translate("workshop.tooltip")}>
							<Tooltip label={translate("workshop.sample.tooltip")}>
								<Button>{translate("workshop.open.tooltip")}</Button>
							</Tooltip>
						</Specimen>
						<Specimen label={translate("workshop.visualizationViewer")}>
							<VisualizationViewer
								trigger={<Button>{translate("workshop.open.diagramViewer")}</Button>}
								kind="mermaid"
								source={sampleDiagram}
								labels={visualizationViewerLabels()}
								onCopy={copyNothing}
								onDownload={nothing}
							/>
							<VisualizationViewer
								trigger={<Button>{translate("workshop.open.chartViewer")}</Button>}
								kind="vega-lite"
								source={sampleChart}
								labels={visualizationViewerLabels()}
								onCopy={copyNothing}
								onDownload={nothing}
							/>
						</Specimen>
					</Section>

					<Section id="ws-toast" title={translate("workshop.toast")}>
						<Specimen label={translate("workshop.state.neutral")}>
							<Toast
								title={translate("workshop.sample.toastNeutral")}
								dismissLabel={translate("workshop.sample.dismiss")}
								onDismiss={nothing}
							/>
						</Specimen>
						<Specimen label={translate("workshop.state.success")}>
							<Toast
								tone="success"
								title={translate("workshop.sample.toastSuccess")}
								dismissLabel={translate("workshop.sample.dismiss")}
								onDismiss={nothing}
							/>
						</Specimen>
						<Specimen label={translate("workshop.state.danger")}>
							<Toast
								tone="danger"
								title={translate("workshop.sample.toastDanger")}
								hint={translate("workshop.sample.toastHint")}
								dismissLabel={translate("workshop.sample.dismiss")}
								onDismiss={nothing}
							/>
						</Specimen>
					</Section>

					<Section id="ws-tabs" title={translate("workshop.tabs")}>
						<div className="w-96">
							<Tabs
								aria-label={translate("workshop.tabs")}
								tabs={[
									{
										value: "a",
										label: translate("workshop.sample.tabOne"),
										content: <p>{translate("workshop.sample.tabBodyOne")}</p>,
									},
									{
										value: "b",
										label: translate("workshop.sample.tabTwo"),
										content: <p>{translate("workshop.sample.tabBodyTwo")}</p>,
									},
								]}
							/>
						</div>
					</Section>

					<Section id="ws-marks" title={translate("workshop.marks")}>
						<Specimen label={translate("workshop.logo")}>
							<div className="flex items-center gap-6" data-specimen="logo">
								<Logo name={translate("app.name")} variant="mark" className="size-4" />
								<Logo name={translate("app.name")} variant="mark" className="size-8" />
								<Logo name={translate("app.name")} variant="mark" className="size-[4.5rem]" />
								<Logo name={translate("app.name")} />
							</div>
						</Specimen>
						<Specimen label={translate("workshop.avatar")}>
							<div className="flex items-center gap-3" data-unit="5">
								<Avatar shape="round" initials={translate("workshop.sample.initials")} />
								<Avatar shape="hexagon" />
								<Avatar shape="square" />
							</div>
						</Specimen>
						<Specimen label={translate("workshop.avatarRow")}>
							<div className="flex w-72 flex-col gap-3" data-specimen="avatar-row">
								<AvatarRow {...viewModel.panel.people} />
								<AvatarRow {...viewModel.panel.fewPeople} />
							</div>
						</Specimen>
						<Specimen label={translate("workshop.units")}>
							<div className="flex flex-wrap gap-2">
								{viewModel.units.map((unit) => (
									<span key={unit} data-unit={unit} className="flex items-center gap-1">
										<Avatar shape="round" initials={unit} />
										<Avatar shape="hexagon" />
									</span>
								))}
							</div>
						</Specimen>
						<Specimen label={translate("workshop.badge")}>
							<div className="flex flex-wrap gap-2">
								{tones.map((tone) => (
									<Badge key={tone} tone={tone}>
										{translate(`workshop.tone.${tone}`)}
									</Badge>
								))}
							</div>
							<div data-sample="badge-narrow" className="flex w-48 items-start gap-2 text-sm">
								<Badge tone="accent">{translate("workshop.sample.badgeLong")}</Badge>
								<span className="min-w-0 break-words">
									{translate("workshop.sample.badgeTitle")}
								</span>
							</div>
						</Specimen>
						<Specimen label={translate("workshop.keys")}>
							<KeyCaps keys={["G", "I"]} />
						</Specimen>
					</Section>

					<Section id="ws-list" title={translate("workshop.list")}>
						<div className="w-[28rem]">
							<ListHeading>{translate("workshop.sample.group")}</ListHeading>
							<List aria-label={translate("workshop.list")}>
								{viewModel.rows.map((row, index) => (
									<ListRow
										key={row.id}
										data-unit="5"
										selected={index === 1}
										follow={false}
										onSelect={nothing}
									>
										<ListRowContent
											leading={
												<Avatar
													shape={index === 0 ? "hexagon" : "round"}
													initials={index === 0 ? null : translate("workshop.sample.initials")}
												/>
											}
											title={row.title}
											subtitle={row.subtitle}
											meta={
												index === 2 ? (
													<Badge tone="accent">{translate("workshop.sample.new")}</Badge>
												) : (
													translate("workshop.sample.time")
												)
											}
										/>
									</ListRow>
								))}
							</List>
						</div>
					</Section>

					<Section id="ws-nav-section" title={translate("workshop.navSection")}>
						<Specimen label={translate("workshop.navRow.levels")}>
							<div
								className="flex w-60 flex-col gap-0.5 rounded-panel border border-line bg-panel p-2"
								data-specimen="nav-levels"
							>
								<NavRow
									level={0}
									lead={<Icon name="inbox" />}
									trail={<Badge tone="accent">{3}</Badge>}
								>
									<a href="#ws-nav-section" className={navRowControl}>
										{translate("workshop.sample.navLevel0")}
									</a>
								</NavRow>
								<NavSection
									title={translate("workshop.sample.navTitle")}
									foldLabel={translate("workshop.sample.navFold")}
									folded={false}
									onToggle={nothing}
									action={
										<Button variant="ghost" className="px-1.5 py-0.5 text-xs" onClick={nothing}>
											{translate("workshop.sample.navAction")}
										</Button>
									}
								>
									<NavRow level={1} lead={<Icon name="chevronDown" className="size-3" />}>
										<a href="#ws-nav-section" className={navRowControl}>
											{translate("workshop.sample.navRowOne")}
										</a>
									</NavRow>
									<NavRow level={2} trail={<Badge tone="accent">{2}</Badge>}>
										<a href="#ws-nav-section" className={navRowControl}>
											{translate("workshop.sample.navLevel2")}
										</a>
									</NavRow>
									<NavRow level={2} className="text-xs">
										<a href="#ws-nav-section" className={navRowControl}>
											{translate("workshop.sample.navMore")}
										</a>
									</NavRow>
								</NavSection>
							</div>
						</Specimen>
						<Specimen label={translate("workshop.navRow.selected")}>
							<div className="flex w-60 flex-col gap-0.5 rounded-panel border border-line bg-panel p-2">
								<NavRow level={0} lead={<Icon name="inbox" />}>
									<a href="#ws-nav-section" aria-current="page" className={navRowControl}>
										{translate("workshop.sample.navLevel0")}
									</a>
								</NavRow>
								<NavRow level={1} lead={<Icon name="chevronRight" className="size-3" />}>
									<a href="#ws-nav-section" aria-current="page" className={navRowControl}>
										{translate("workshop.sample.navRowTwo")}
									</a>
								</NavRow>
								<NavRow level={2} trail={<Badge tone="accent">{9}</Badge>}>
									<a href="#ws-nav-section" aria-current="page" className={navRowControl}>
										{translate("workshop.sample.navLevel2")}
									</a>
								</NavRow>
							</div>
						</Specimen>
						<Specimen label={translate("workshop.state.folded")}>
							<div className="w-60 rounded-panel border border-line bg-panel p-2">
								<NavSection
									title={translate("workshop.sample.navTitleFolded")}
									foldLabel={translate("workshop.sample.navFoldFolded")}
									folded
									onToggle={nothing}
								>
									<NavRow level={1}>
										<span className="py-1">{translate("workshop.sample.navRowOne")}</span>
									</NavRow>
								</NavSection>
							</div>
						</Specimen>
					</Section>

					<Section id="ws-activity" title={translate("workshop.activity")}>
						<Specimen wide label={translate("workshop.activity.states")}>
							<ul className="flex flex-col gap-2" data-specimen="activity-states">
								{viewModel.activity.lines.map((line) => (
									<ActivityLineView
										key={`${line.kind}-${line.text}-${line.note}`}
										line={line}
										onTryAgain={() => undefined}
									/>
								))}
							</ul>
						</Specimen>
						<Specimen wide label={translate("workshop.activity.more")}>
							<ul className="flex flex-col gap-2">
								{viewModel.activity.more.lines.map((line) => (
									<ActivityLineView key={line.id} line={line} onTryAgain={() => undefined} />
								))}
								<li className="text-ink-muted text-sm">{viewModel.activity.more.more}</li>
							</ul>
						</Specimen>
					</Section>

					<Section id="ws-panel" title={translate("workshop.panel")}>
						{viewModel.panel.states.map((state) => (
							<Specimen key={state.key} label={state.label} panel>
								<SidePanel
									aria-label={`${translate("workshop.panel")} ${state.label}`}
									className="h-[36rem] border border-line"
									contained
								>
									<ThreadOverviewBodyView
										viewModel={state.viewModel}
										handlers={noOverviewHandlers}
										layout="sections"
									/>
								</SidePanel>
							</Specimen>
						))}
						<Specimen label={translate("workshop.panel.segments")} panel>
							<SidePanel
								aria-label={translate("workshop.panel.segments")}
								className="h-[36rem] border border-line"
								contained
							>
								<ThreadOverviewBodyView
									viewModel={viewModel.panel.segments}
									handlers={noOverviewHandlers}
									layout="segments"
								/>
							</SidePanel>
						</Specimen>
					</Section>

					<Section id="ws-answer" title={translate("workshop.answer")}>
						<Specimen wide label={translate("workshop.answer.states")}>
							<div className="flex flex-col gap-2" data-specimen="answer-line">
								{viewModel.answers.map((answer) => (
									<AnswerLineView key={`${answer.mode}-${answer.question}`} answer={answer} />
								))}
							</div>
						</Specimen>
					</Section>
				</div>
			</Group>
			{/* Outside #workshop, with its own screenshots (#729), so the page's baselines stay as they are. */}
			<Group name="reference-tags" only={only}>
				<div
					id="workshop-reference-tags"
					className="flex max-w-6xl flex-col p-6 pt-0 lg:p-8 lg:pt-0"
				>
					<ReferenceTagSpecimensView />
				</div>
			</Group>
			{/* Outside #workshop too, with their own screenshots (#752, #769). */}
			<div className="flex max-w-6xl flex-col gap-8 p-6 pt-0 lg:p-8 lg:pt-0">
				<Group name="command-results" only={only}>
					<CommandResultSpecimensView />
				</Group>
				<Group name="new-thread" only={only}>
					<NewThreadSpecimensView />
				</Group>
				<Group name="scheduled" only={only}>
					<ScheduledMessagesSpecimensView />
				</Group>
				<Group name="split-button" only={only}>
					<SplitButtonSpecimensView />
				</Group>
				<Group name="addressed" only={only}>
					<AddressedSpecimensView />
				</Group>
				<Group name="designs" only={only}>
					<DesignsSpecimensView />
				</Group>
				<Group name="diffs" only={only}>
					<DiffsSpecimensView />
				</Group>
				<Group name="onboarding" only={only}>
					<OnboardingSpecimensView />
				</Group>
				<Group name="settings-page" only={only}>
					<SettingsPageSpecimensView />
				</Group>
				<Group name="machines" only={only}>
					<MachinesSpecimensView />
				</Group>
				<Group name="org" only={only}>
					<OrgSpecimensView />
				</Group>
				<Group name="markdown-editor" only={only}>
					<MarkdownEditorSpecimensView />
				</Group>
				<Group name="scroll-area" only={only}>
					<div id="workshop-scroll-area">
						<ScrollAreaSpecimens />
					</div>
				</Group>
			</div>
			{/* Outside #workshop: that element's screenshot baselines are per platform, and this section is looked at open. */}
			<Group name="long-content" only={only}>
				<div id="workshop-long-content" className="flex max-w-6xl flex-col p-6 lg:p-8">
					<LongContentSpecimens />
				</div>
			</Group>
			<Group name="drilldown" only={only}>
				<div
					id="workshop-drilldown"
					className="flex max-w-6xl flex-col gap-8 p-6 pt-0 lg:p-8 lg:pt-0"
				>
					<Section id="ws-fold-stack" title={translate("workshop.foldStack")}>
						{viewModel.panel.foldStack.map((state) => (
							<Specimen key={state.key} label={state.label} panel>
								<SidePanel
									aria-label={`${translate("workshop.foldStack")} ${state.label}`}
									className="h-[36rem] border border-line"
									contained
								>
									<ThreadOverviewBodyView
										viewModel={state.viewModel}
										handlers={noOverviewHandlers}
										layout="sections"
									/>
								</SidePanel>
							</Specimen>
						))}
					</Section>

					<Section id="ws-command-view" title={translate("workshop.commandView")}>
						<Specimen wide label={translate("workshop.commandView.states")}>
							<p className="text-ink-muted text-sm">
								{translate("workshop.commandView.description")}
							</p>
							<div className="flex gap-2">
								<Button onClick={() => handlers.onOpenCommandView("workshop.local")}>
									{translate("workshop.commandView.openLocal")}
								</Button>
								<Button onClick={() => handlers.onOpenCommandView("workshop.server")}>
									{translate("workshop.commandView.openServer")}
								</Button>
							</div>
						</Specimen>
					</Section>
				</div>
			</Group>
		</TooltipProvider>
	);
}
