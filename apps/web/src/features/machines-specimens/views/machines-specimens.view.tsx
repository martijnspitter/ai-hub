import type { ReactNode } from "react";
import { CommandView, MachineListView } from "@/features/machines";
import { cx } from "@/shared/lib/cx";
import { useMachinesSpecimens } from "../use-cases/use-machines-specimens.use-case";

/** What the specimens' controls do: nothing. */
const handlers = { onRetry: () => undefined, onKeepAwake: () => undefined };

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
 * A machine's row (#813) in the workshop: online, offline, an outdated version with its fix, a failing check, no
 * machine, and a phone's width. Drawn from the live row with sample data.
 */
export function MachinesSpecimensView() {
	const { viewModel } = useMachinesSpecimens();
	const empty = (
		<div className="flex flex-col gap-2">
			<p className="text-ink-muted">{viewModel.none.text}</p>
			<CommandView label={viewModel.none.label} command={viewModel.none.command} />
		</div>
	);
	return (
		<section
			id="workshop-machines"
			aria-labelledby="ws-machines"
			data-specimen="ws-machines"
			className="flex flex-col gap-8"
		>
			<header className="flex flex-col gap-0.5 border-line border-b pb-1">
				<h2 id="ws-machines" className="font-semibold text-lg">
					{viewModel.title}
				</h2>
				<p className="max-w-5xl text-ink-muted text-sm">{viewModel.description}</p>
			</header>
			<div data-specimen-part="rows" className="grid max-w-5xl items-start gap-4 lg:grid-cols-2">
				{viewModel.specimens.map((specimen) => (
					<Frame key={specimen.key} caption={specimen.caption} part={specimen.key}>
						<MachineListView
							status="ready"
							machines={specimen.machines}
							keepAwakePending={false}
							handlers={handlers}
							empty={empty}
						/>
					</Frame>
				))}
			</div>
			<div data-specimen-part="phone" className="flex max-w-5xl flex-col gap-4">
				<Frame
					caption={viewModel.phone.caption}
					part={viewModel.phone.key}
					className="w-[22rem] max-w-full"
				>
					<MachineListView
						status="ready"
						machines={viewModel.phone.machines}
						keepAwakePending={false}
						handlers={handlers}
						empty={empty}
					/>
				</Frame>
			</div>
		</section>
	);
}
