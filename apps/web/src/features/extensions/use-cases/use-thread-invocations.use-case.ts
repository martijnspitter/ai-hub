import {
	useInvocationsRepository,
	useMyUserIdRepository,
} from "../repositories/use-extensions.repository";
import { toInvocationLines } from "../services/invocation.mapper";

/** What commands run in this thread are doing: queued, waiting for a runner, running, done, failed (#668). */
export function useThreadInvocations(threadId: string) {
	const invocations = useInvocationsRepository();
	const me = useMyUserIdRepository();
	return { viewModel: { lines: toInvocationLines(invocations, threadId, me) }, handlers: {} };
}
