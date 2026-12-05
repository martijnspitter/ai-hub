import { translate } from "@/core/i18n/translate";
import { useServerInfoRepository } from "../repositories/use-server-info.repository";

/** The dev badge in the main sidebar (#283): only when the hub says `dev: true`, for everyone. The version
 * notice (`useVersionNotice`) keeps the hub info loaded. */
export function useDevBadge() {
	const info = useServerInfoRepository();
	return { viewModel: { devMode: info?.dev === true, label: translate("serverInfo.devMode") } };
}
