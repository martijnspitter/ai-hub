import { useEffect } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import {
	useLongAbsencesRepository,
	useReconnectsRepository,
} from "@/core/repositories/use-refresh-signals.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import {
	useLoadedServerInfoRepository,
	useServerInfoRepository,
} from "../repositories/use-server-info.repository";
import { ServerInfoServiceToken } from "../services/server-info.service";
import { toVersionNoticeViewModel } from "../services/version-notice.mapper";

/**
 * Notices a new hub version without being asked (#284): reads `get_server_info` when the page opens, when the event
 * stream comes back after a drop (a restart always causes one) and when the person returns after a long absence, and
 * compares it with what the page loaded with. Never reloads by itself: a draft isn't lost.
 */
export function useVersionNotice() {
	const service = useInjected(ServerInfoServiceToken);
	const actions = useInjected(ActionServiceToken);
	const loaded = useLoadedServerInfoRepository();
	const current = useServerInfoRepository();
	const reconnects = useReconnectsRepository();
	const longAbsences = useLongAbsencesRepository();

	// biome-ignore lint/correctness/useExhaustiveDependencies: a reconnect or a long absence reads it again
	useEffect(() => {
		void service.loadQuietly();
	}, [service, reconnects, longAbsences]);

	return {
		viewModel: toVersionNoticeViewModel(loaded, current),
		handlers: { onReload: () => void actions.runById("app.reload", contextOf({})) },
	};
}
