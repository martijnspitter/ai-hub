import { translate } from "@/core/i18n/translate";
import { type OrgFormViewModel, type OrgSettings, toOrgFailure, toOrgForm } from "@/features/org";

// Sample settings for the workshop: neutral names (acme.test, carol@partner.test).

const named: OrgSettings = {
	name: "Acme",
	nameSource: "database",
	domains: ["acme.test"],
	emails: ["carol@partner.test", "dan@partner.test"],
	allowListSource: "database",
	unmatchedPeople: 0,
	version: 4,
};

const empty = { domainInput: "", emailInput: "", failure: null } as const;

interface OrgSpecimen {
	readonly key: string;
	readonly caption: string;
	readonly form: OrgFormViewModel;
}

/** The workshop's specimens: each state of the form, and the form as a phone shows it. */
export function orgSpecimens(): { specimens: OrgSpecimen[]; phone: OrgSpecimen } {
	const specimens: OrgSpecimen[] = [
		{
			key: "named",
			caption: translate("org.specimens.named"),
			form: toOrgForm(named, null, false),
		},
		{
			key: "unmatched",
			caption: translate("org.specimens.unmatched"),
			form: toOrgForm({ ...named, unmatchedPeople: 3 }, null, false),
		},
		{
			key: "locked",
			caption: translate("org.specimens.locked"),
			form: toOrgForm({ ...named, allowListSource: "env" }, { ...empty, name: "Acme Inc" }, false),
		},
		{
			key: "open",
			caption: translate("org.specimens.open"),
			form: toOrgForm(
				{
					...named,
					name: "",
					nameSource: "default",
					domains: [],
					emails: [],
					allowListSource: "default",
					version: 0,
				},
				null,
				false,
			),
		},
		{
			key: "refused",
			caption: translate("org.specimens.refused"),
			form: toOrgForm(
				named,
				{
					...empty,
					emails: [],
					domainInput: "acme",
					failure: toOrgFailure(
						"allow_list_locks_you_out",
						"Locks you out",
						translate("org.specimens.refusedHint"),
					),
				},
				false,
			),
		},
	];
	return {
		specimens,
		phone: {
			key: "phone",
			caption: translate("org.specimens.phone"),
			form: toOrgForm({ ...named, unmatchedPeople: 1 }, null, false),
		},
	};
}
