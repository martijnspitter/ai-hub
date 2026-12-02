/**
 * How a repo shows next to a message or session: its normalised remote without the host
 * (`github.com/acme/web-app` → `acme/web-app`), as in "Anna's agent · acme/web-app".
 */
export function shortRepo(repo: string): string {
	const slash = repo.indexOf("/");
	return slash < 0 ? repo : repo.slice(slash + 1);
}
