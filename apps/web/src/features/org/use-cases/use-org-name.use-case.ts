import { useEffect } from "react";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useOrgNameRepository } from "../repositories/use-org.repository";
import { OrgServiceToken } from "../services/org.service";

/**
 * The name of this hub's Org (ADR-0035), for the login page, the sidebar and Settings: the Org's own once an admin named
 * it, the product's name until then (and while it is read, or when it can't be). The name is public, so the page reads it
 * before anyone signed in, once; `org.named` keeps it live.
 */
export function useOrgName() {
	const service = useInjected(OrgServiceToken);
	const name = useOrgNameRepository();
	const unread = name === null;
	useEffect(() => {
		if (unread) {
			void service.loadName();
		}
	}, [service, unread]);
	return { viewModel: { name: name || translate("app.name"), named: !!name } };
}
