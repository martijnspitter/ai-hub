import { useCallback, useEffect, useRef, useState } from "react";
import type { CommandResult } from "@/core/commands/command";

export type LoadStatus = "loading" | "ready" | "failed";

/**
 * Runs a read on mount and whenever `load` changes (another route param), ignoring the answer to an older run.
 * Reads are safe to repeat, so StrictMode's double effect is harmless.
 */
export function useLoad(load: () => Promise<CommandResult<unknown>>) {
	const [status, setStatus] = useState<LoadStatus>("loading");
	const latest = useRef(0);

	const run = useCallback(async () => {
		const run = ++latest.current;
		setStatus("loading");
		const result = await load();
		if (run === latest.current) {
			setStatus(result.ok ? "ready" : "failed");
		}
	}, [load]);

	useEffect(() => {
		void run();
	}, [run]);

	return { status, retry: run };
}
