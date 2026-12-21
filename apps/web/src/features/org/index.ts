// Public surface of the org feature (ADR-0035): the Org's name where the app says which hub this is, and Settings → Hub → Org.

export { orgFeature } from "./org.feature";
export { toOrgFailure, toOrgForm } from "./services/org.mapper";
export type { OrgFormViewModel, OrgSettings } from "./types/org.types";
export { OrgFormView } from "./views/org-form.view";
export { OrgLogoView } from "./views/org-logo.view";
export { OrgNameView } from "./views/org-name.view";
export { OrgSettingsView } from "./views/org-settings.view";
