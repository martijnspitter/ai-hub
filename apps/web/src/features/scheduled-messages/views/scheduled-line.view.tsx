import { paths } from "@/shared/lib/paths";
import { CommandLink } from "@/shared/ui/command-link";
import { Icon } from "@/shared/ui/icon";
import {
	type ScheduledLineProps,
	useScheduledLine,
} from "../use-cases/use-scheduled-line.use-case";

/** The line itself, as words: how many, when the next goes out, and the way to the list. */
export function ScheduledLineBodyView({
	label,
	next,
	linkLabel,
	href = paths.scheduled,
}: {
	label: string;
	next: string;
	linkLabel: string;
	href?: string;
}) {
	return (
		<p
			data-testid="scheduled-line"
			className="flex basis-full flex-wrap items-center gap-x-2 text-ink-muted text-xs"
		>
			<Icon name="waiting" />
			<span className="font-medium text-ink">{label}</span>
			<span>{next}</span>
			<CommandLink href={href} className="text-accent-strong underline">
				{linkLabel}
			</CommandLink>
		</p>
	);
}

/** "Scheduled (2) · Next: Today at 15:02 · View" under a composer, while something of yours is scheduled for it (#309). */
export function ScheduledLineView(props: ScheduledLineProps) {
	const { viewModel } = useScheduledLine(props);
	if (!viewModel.visible) {
		return null;
	}
	return (
		<ScheduledLineBodyView
			label={viewModel.label}
			next={viewModel.next}
			linkLabel={viewModel.linkLabel}
			href={viewModel.href}
		/>
	);
}
