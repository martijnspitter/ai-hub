import { markdownLabels } from "@/core/i18n/markdown-labels";
import { CodeBlock } from "@/shared/ui/code-block";

/** A command to run, copyable, under the words that say what it is for. */
export function ProofCommandView({ label, command }: { label: string; command: string }) {
	return (
		<div className="flex min-w-0 flex-col gap-1">
			<span className="text-ink-muted text-xs">{label}</span>
			<CodeBlock code={command} language="sh" labels={markdownLabels()} />
		</div>
	);
}
