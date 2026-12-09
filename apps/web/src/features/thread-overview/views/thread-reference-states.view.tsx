import type { ReactNode } from "react";
import { ReferenceStatesProvider } from "@/shared/ui/reference-link";
import { useThreadReferenceStates } from "../use-cases/use-thread-reference-states.use-case";

/** Shows what the hub knows of the thread's pull requests and issues as pills beside their links below it (#636). */
export function ThreadReferenceStatesView({
	threadId,
	children,
}: {
	threadId: string;
	children: ReactNode;
}) {
	return (
		<ReferenceStatesProvider states={useThreadReferenceStates(threadId)}>
			{children}
		</ReferenceStatesProvider>
	);
}
