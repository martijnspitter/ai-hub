import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { eventsReceived, isEventOfType } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import { viewScopeEnded } from "@/core/store/view-scope";
import type { OrgDraft, OrgDraftChange, OrgSettings } from "../types/org.types";
import { ORG_ALLOW_LIST_CHANGED, ORG_NAMED } from "./org-events";

/** The form of a view changed: `change` is merged into its draft; `null` drops it. */
export interface OrgDraftUpdate {
	readonly scope: string;
	readonly change: OrgDraftChange | null;
}

interface OrgState {
	/** The Org's public name (`get_org`; empty: not named); null before the first read. */
	readonly name: string | null;
	/** The settings an admin reads; null before the first read. */
	readonly settings: OrgSettings | null;
	/** The allow-list changed after the settings were read: what the events don't carry (who no longer matches) is read again. */
	readonly stale: boolean;
	/** The forms by view scope. */
	readonly drafts: Record<string, OrgDraft>;
}

const initialState: OrgState = { name: null, settings: null, stale: false, drafts: {} };

const emptyDraft: OrgDraft = { domainInput: "", emailInput: "", failure: null };

// The name is read once (it is public, the login page needs it) and the settings by an admin on the page. `org.named`
// and `org.allow_list_changed` keep both live, in any tab and for a change made with the CLI. An event applies what it
// says and counts the version; the number of people a new list no longer admits it can't say, so that one is read again.
const orgSlice = createSlice({
	name: "org",
	initialState,
	reducers: {
		orgNameLoaded(state, action: PayloadAction<string>) {
			state.name = action.payload;
		},
		orgSettingsLoaded(state, action: PayloadAction<OrgSettings>) {
			state.settings = action.payload;
			state.name = action.payload.name;
			state.stale = false;
		},
		orgDraftChanged(state, action: PayloadAction<OrgDraftUpdate>) {
			const { scope, change } = action.payload;
			if (change === null) {
				delete state.drafts[scope];
				return;
			}
			const { failure, ...fields } = change;
			const known = state.drafts[scope] ?? emptyDraft;
			// Typing again answers the hub's last complaint; only a new answer replaces it.
			state.drafts[scope] = {
				...known,
				...fields,
				failure:
					failure !== undefined ? failure : Object.keys(fields).length > 0 ? null : known.failure,
			};
		},
	},
	extraReducers: (builder) => {
		builder
			.addCase(eventsReceived, (state, action) => {
				for (const event of action.payload) {
					if (isEventOfType(event, ORG_NAMED)) {
						const { name } = event.payload;
						state.name = name;
						if (state.settings) {
							state.settings = {
								...state.settings,
								name,
								nameSource: name === "" ? "default" : "database",
								version: state.settings.version + 1,
							};
						}
					} else if (isEventOfType(event, ORG_ALLOW_LIST_CHANGED) && state.settings) {
						const settings = state.settings;
						state.stale = true;
						// While the environment sets the list, what the database holds is not what is in effect.
						state.settings =
							settings.allowListSource === "env"
								? { ...settings, version: settings.version + 1 }
								: toListed(settings, event.payload.domains ?? [], event.payload.emails ?? []);
					}
				}
			})
			.addCase(viewScopeEnded, (state, action) => {
				delete state.drafts[action.payload];
			})
			.addCase(signedOut, () => initialState);
	},
});

function toListed(settings: OrgSettings, domains: string[], emails: string[]): OrgSettings {
	return {
		...settings,
		domains: [...domains].sort(),
		emails: [...emails].sort(),
		allowListSource: domains.length > 0 || emails.length > 0 ? "database" : "default",
		version: settings.version + 1,
	};
}

export const { orgNameLoaded, orgSettingsLoaded, orgDraftChanged } = orgSlice.actions;
export const orgReducer = orgSlice.reducer;

export interface OrgRootState {
	readonly org: ReturnType<typeof orgReducer>;
}

export const selectOrgName = (state: OrgRootState) => state.org.name;
export const selectOrgSettings = (state: OrgRootState) => state.org.settings;
export const selectOrgStale = (state: OrgRootState) => state.org.stale;
export const selectOrgDraft = (state: OrgRootState, scope: string) =>
	state.org.drafts[scope] ?? null;
