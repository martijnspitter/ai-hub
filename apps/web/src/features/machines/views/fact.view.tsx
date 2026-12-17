import type { ReactNode } from "react";
import { cx } from "@/shared/lib/cx";
import { Icon } from "@/shared/ui/icon";
import type { FactViewModel } from "../types/machines.types";

/** A ✓ or ✗ with its words; the status is also said to screen readers. */
export function FactView({ fact, children }: { fact: FactViewModel; children?: ReactNode }) {
	return (
		<li data-fact={fact.key} data-ok={fact.ok} className="flex flex-col gap-1.5">
			<div className="flex items-start gap-2 text-sm">
				<Icon
					name={fact.ok ? "check" : "close"}
					className={cx("mt-0.5", fact.ok ? "text-success" : "text-danger")}
				/>
				<span className={fact.ok ? "text-ink" : "font-medium text-ink"}>
					<span aria-hidden="true">{fact.label}</span>
					<span className="sr-only">{fact.srLabel}</span>
				</span>
			</div>
			{children}
		</li>
	);
}
