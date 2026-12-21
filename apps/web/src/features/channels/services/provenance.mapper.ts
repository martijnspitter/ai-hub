import { translate } from "@/core/i18n/translate";
import { shortRepo } from "@/shared/lib/repos";
import type { Message } from "../types/channel.types";

/**
 * "pi · work mode · session 9x4k2p · acme/web-app · #94 agent tokens": the harness, the mode and the id of the session
 * (the hub's own record of it, #184, #276), the repo the session works in, and its label (#139).
 */
export function toProvenance({ via }: Message): string {
	const [first = "", ...rest] = [
		via?.harness,
		via?.mode && translate(`work.mode.${via.mode}`),
		via?.session_id && translate("message.session", { id: via.session_id.slice(-6) }),
		via?.repo && shortRepo(via.repo),
		via?.label,
	].filter((part): part is string => Boolean(part));
	return rest.reduce(
		(soFar, part) => translate("message.provenance", { provenance: soFar, part }),
		first,
	);
}
