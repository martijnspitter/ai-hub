import type { BadgeTone } from "./badge";

const segmentTones: Record<BadgeTone, string> = {
	neutral: "bg-ink-muted",
	accent: "bg-accent",
	success: "bg-success",
	warning: "bg-warning",
	danger: "bg-danger",
};

/** A bar split in segments by their counts: decoration, the counts written beside it are the content. */
export function SegmentedBar({
	segments,
}: {
	segments: readonly {
		readonly bucket: string;
		readonly count: number;
		readonly tone: BadgeTone;
	}[];
}) {
	return (
		<div aria-hidden="true" className="flex h-2 w-full gap-0.5 overflow-hidden rounded-full">
			{segments.map((s) => (
				<span
					key={s.bucket}
					data-bucket={s.bucket}
					className={segmentTones[s.tone]}
					style={{ flexGrow: s.count, flexBasis: 0 }}
				/>
			))}
		</div>
	);
}
