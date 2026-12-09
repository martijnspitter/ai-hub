import { CommandLink } from "@/shared/ui/command-link";

/**
 * An old `status@1` card (retired, #548): one quiet line that leads to the thread's Overview, where what it said now
 * lives. Never a card again.
 */
export function StatusNoteView({ href, label }: { href: string | null; label: string }) {
	return (
		<p className="text-ink-muted text-xs" data-card="status@1">
			{href ? (
				<CommandLink href={href} className="underline hover:text-ink">
					{label}
				</CommandLink>
			) : (
				label
			)}
		</p>
	);
}
