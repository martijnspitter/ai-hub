import type { ReactNode } from "react";
import { MentionIdProvider, MentionProvider } from "@/shared/ui/mention-context";
import { useMentionDirectory } from "../use-cases/use-mention-directory.use-case";

/**
 * Lets every mention chip below know whose agent it names (#626): the hexagon, the owner and the hover text, whether the
 * text says the handle or the mention name.
 */
export function MentionDirectoryView({ children }: { children: ReactNode }) {
	const { viewModel } = useMentionDirectory();
	return (
		<MentionProvider value={viewModel.resolve}>
			<MentionIdProvider value={viewModel.resolveId}>{children}</MentionIdProvider>
		</MentionProvider>
	);
}
