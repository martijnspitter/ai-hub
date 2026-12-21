import type { KeyboardEvent } from "react";
import { Badge } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";
import { Input } from "@/shared/ui/input";
import { RemovableChip } from "@/shared/ui/removable-chip";
import type { OrgListViewModel } from "../types/org.types";
import { OrgSourceView } from "./org-source.view";

/**
 * One list of the allow-list: its chips (each removable, or plain while the environment sets the list), the field that
 * adds one (`Enter` or the button; `Enter` never submits the form) and where the list comes from.
 */
export function ChipListView({
	list,
	onInputChange,
	onAdd,
	onRemove,
}: {
	list: OrgListViewModel;
	onInputChange: (value: string) => void;
	onAdd: () => void;
	onRemove: (value: string) => void;
}) {
	const onKeyDown = (event: KeyboardEvent<HTMLInputElement>) => {
		if (event.key === "Enter") {
			event.preventDefault();
			if (list.canAdd) {
				onAdd();
			}
		}
	};
	return (
		<section data-list={list.id} aria-label={list.label} className="flex min-w-0 flex-col gap-2">
			<div className="flex flex-wrap items-center justify-between gap-x-3 gap-y-1">
				<h3 className="font-medium text-sm">{list.label}</h3>
				<OrgSourceView source={list.source} />
			</div>
			<p className="text-ink-muted text-xs">{list.hint}</p>
			{list.chips.length === 0 ? (
				<p className="text-ink-muted text-sm">{list.emptyText}</p>
			) : (
				<ul aria-label={list.label} className="flex flex-wrap gap-1.5">
					{list.chips.map((chip) => (
						<li key={chip.value}>
							{list.locked ? (
								<Badge>{chip.value}</Badge>
							) : (
								<RemovableChip
									label={chip.value}
									removeLabel={chip.removeLabel}
									onRemove={() => onRemove(chip.value)}
								/>
							)}
						</li>
					))}
				</ul>
			)}
			{list.locked ? (
				list.lockedNote && <p className="text-ink-muted text-xs">{list.lockedNote}</p>
			) : (
				<div className="flex gap-2">
					<Input
						type="text"
						aria-label={list.inputLabel}
						placeholder={list.placeholder}
						autoComplete="off"
						autoCapitalize="off"
						spellCheck={false}
						aria-invalid={list.inputProblem !== null}
						value={list.input}
						onChange={(event) => onInputChange(event.target.value)}
						onKeyDown={onKeyDown}
					/>
					<Button
						type="button"
						className="shrink-0 whitespace-nowrap"
						disabled={!list.canAdd}
						onClick={onAdd}
					>
						{list.addLabel}
					</Button>
				</div>
			)}
			{list.inputProblem && <p className="text-danger text-xs">{list.inputProblem}</p>}
		</section>
	);
}
