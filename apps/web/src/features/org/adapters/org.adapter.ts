import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import type { components } from "@/shared/api/schema.gen";
import type { OrgChange, OrgSettings } from "../types/org.types";

type ApiSettings = components["schemas"]["OrgSettings"];

export interface IOrgAdapter {
	/** The Org's name (`get_org`, public: no sign-in needed); empty until an admin names it. */
	getOrgName(): Promise<string>;
	/** The Org's settings (`get_org_settings`, admins only, person token). */
	getSettings(): Promise<OrgSettings>;
	/** Changes them (`set_org`); `version` is the settings' version you read, sent as `If-Match`. */
	setOrg(change: OrgChange, version: number, key: string): Promise<void>;
}

export const OrgAdapterToken = createToken<IOrgAdapter>("OrgAdapter");

/** The settings of the API as the app holds them: lists sorted, as the hub keeps them. */
function toSettings(settings: ApiSettings): OrgSettings {
	return {
		name: settings.name,
		nameSource: settings.name_source,
		domains: [...settings.domains],
		emails: [...settings.emails],
		allowListSource: settings.allow_list_source,
		unmatchedPeople: settings.unmatched_people,
		version: settings.version,
	};
}

/** The request body: only what changes. */
function toBody(change: OrgChange): components["schemas"]["SetOrgRequest"] {
	return {
		...(change.name !== undefined ? { name: change.name } : {}),
		...(change.domains !== undefined ? { domains: [...change.domains] } : {}),
		...(change.emails !== undefined ? { emails: [...change.emails] } : {}),
	};
}

export function createOrgAdapter(client: HubApiClient): IOrgAdapter {
	return {
		async getOrgName() {
			return (await unwrap(client.GET("/org"))).name;
		},
		async getSettings() {
			return toSettings(await unwrap(client.GET("/admin/org")));
		},
		async setOrg(change, version, key) {
			await unwrap(
				client.PATCH("/admin/org", {
					params: { header: { "If-Match": `"${version}"`, "Idempotency-Key": key } },
					body: toBody(change),
				}),
			);
		},
	};
}
