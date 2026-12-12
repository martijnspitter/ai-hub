// English copy of the connections feature (Settings → Hub → Connections, #650). Merged into the app bundle in app/i18n.ts.
export const en = {
	"connections.list": "Connections",
	"connections.loading": "Reading the connections…",
	"connections.failed": "Couldn't read the connections.",
	"connections.blocked.title": "This hub has no master key yet",
	"connections.blocked.body":
		"It can't keep a connection's secrets, so Connect is off until the person who runs the hub sets one.",
	"connections.badge.connected": "Connected",
	"connections.badge.none": "Not connected",
	"connections.connect": "Connect…",
	"connections.connectLabel": "Connect {service}…",
	"connections.revoke": "Revoke…",
	"connections.revokeLabel": "Revoke the {service} connection…",
	"connections.connectedBy": "Connected by {who} on {when}",
	"connections.connectedOn": "Connected on {when}",
	"connections.revokedBy": "Revoked by {who} on {when}",
	"connections.revokedOn": "Revoked on {when}",
	"connections.history": "Revoked connections ({count})",
	"connections.github.title": "GitHub",
	"connections.github.gives":
		"Pull requests and issues in threads show their live state, with CI, and the thread gets an event line when one changes.",
	"connections.github.appId": "App id",
	"connections.github.installationId": "Installation id",
	"connections.linear.title": "Linear",
	"connections.linear.gives":
		"Issue keys in threads become pills with status and assignee, status changes show as event lines, and Linear comments appear in the thread.",
	"connections.linear.workspace": "Address",
	"connections.linear.teams": "Teams",
	"connections.linear.noTeams": "none",
	"connections.linear.teamsNote": "Only these teams' issues are linked.",
	"connections.health.live": "Live events",
	"connections.health.noneYet": "No live events yet",
	"connections.health.noneYet.hint":
		"{service} sends one when something changes. If nothing comes, check the webhook URL and secret in {service}.",
	"connections.health.quiet": "No live events since {when}",
	"connections.health.quiet.hint":
		"The hub fetches every few minutes instead. Check that the webhook in {service} is still active, with this hub's URL.",
	"connections.health.refused": "Deliveries refused",
	"connections.health.refused.hint":
		"The hub refused the last delivery from {service}. Check the webhook URL and secret in {service}.",
	"connections.health.refused.wrongSignature": "Deliveries refused: wrong signature",
	"connections.health.refused.wrongSignature.hint":
		"The webhook secret in {service} must be the one the hub holds. Set it again in {service}, or revoke this connection and connect again with the right one.",
	"connections.health.refused.staleDelivery": "Deliveries refused: the time is off",
	"connections.health.refused.staleDelivery.hint":
		"{service} stamps every delivery with its time, and the hub refuses one more than a minute from its own clock. Check the hub's clock.",
	"connections.health.stray":
		"A delivery was refused on {when}. Verified deliveries still arrive: the webhook URL is public, so anyone can send to it.",
	"connections.health.stray.wrongSignature":
		"A delivery with a wrong signature was refused on {when}. Verified deliveries still arrive: the webhook URL is public, so anyone can send to it.",
	"connections.health.stray.staleDelivery":
		"A delivery stamped with the wrong time was refused on {when}. Verified deliveries still arrive: the webhook URL is public, so anyone can send to it.",
	"connections.dialog.githubTitle": "Connect GitHub",
	"connections.dialog.githubDescription":
		"The hub reads GitHub as a GitHub App your organisation owns. Create it, install it, then paste its ids, key and secret here.",
	"connections.dialog.linearTitle": "Connect Linear",
	"connections.dialog.linearDescription":
		"The hub reads Linear with a read-only API key and listens to a webhook. Create both in Linear, then paste them here.",
	"connections.dialog.step.github.1":
		"In GitHub open Settings → Developer settings → GitHub Apps → New GitHub App.",
	"connections.dialog.step.github.2":
		"Make the webhook active and paste the webhook URL and secret below into it.",
	"connections.dialog.step.github.3":
		"Give the App the read-only permissions and turn on the events listed below.",
	"connections.dialog.step.github.4":
		"Generate a private key (a .pem file) and install the App on your organisation.",
	"connections.dialog.step.github.5":
		"Copy the App id and the installation id (the number in the installation's URL) into the fields.",
	"connections.dialog.step.linear.1":
		"In Linear create a read-only API key: Settings → Account → Security & access → Personal API keys, permission Read.",
	"connections.dialog.step.linear.2":
		"Add a webhook: Settings → API → Webhooks → New webhook. Paste the webhook URL below into it and choose the data change types listed.",
	"connections.dialog.step.linear.3":
		"Copy the webhook's signing secret, then paste it and the key below.",
	"connections.dialog.webhookUrl": "Webhook URL",
	"connections.dialog.webhookNote":
		"This must be the hub's public HTTPS address, one {service} can reach. From a private or local address, put the public address in its place.",
	"connections.dialog.permissions": "Repository permissions (all read-only)",
	"connections.dialog.githubEvents": "Events to turn on",
	"connections.dialog.linearEvents": "Data change types",
	"connections.dialog.permission.pulls": "Pull requests",
	"connections.dialog.permission.issues": "Issues",
	"connections.dialog.permission.checks": "Checks",
	"connections.dialog.permission.metadata": "Metadata",
	"connections.dialog.event.pullRequest": "Pull request",
	"connections.dialog.event.issues": "Issues",
	"connections.dialog.event.checkSuite": "Check suite",
	"connections.dialog.event.checkRun": "Check run",
	"connections.dialog.event.comments": "Comments",
	"connections.dialog.copy": "Copy",
	"connections.dialog.copied": "Copied",
	"connections.dialog.copyLabel": "Copy {what}",
	"connections.dialog.generate": "Generate",
	"connections.dialog.pickFile": "Pick the .pem file",
	"connections.dialog.keyLoaded":
		"Private key ready ({lines} lines). It stays in this dialog until you connect.",
	"connections.dialog.keyRemove": "Remove the key",
	"connections.dialog.keyPaste": "Or paste it here",
	"connections.dialog.cancel": "Cancel",
	"connections.dialog.connect": "Connect",
	"connections.dialog.connecting": "Connecting…",
	"connections.field.appId": "App id",
	"connections.field.appId.hint": "On the App's settings page.",
	"connections.field.installationId": "Installation id",
	"connections.field.installationId.hint": "The number in the installation's URL.",
	"connections.field.privateKey": "Private key",
	"connections.field.privateKey.hint":
		"The .pem file GitHub made for the App. The hub seals it; nobody can read it again.",
	"connections.field.apiKey": "API key",
	"connections.field.apiKey.hint": "A read-only key of your Linear account.",
	"connections.field.webhookSecret": "Webhook secret",
	"connections.field.webhookSecret.githubHint":
		"A long random string. Generate one, and paste the same into the GitHub App.",
	"connections.field.webhookSecret.linearHint": "The signing secret Linear shows for the webhook.",
	"connections.revokeDialog.title": "Revoke the {service} connection?",
	"connections.revokeDialog.github":
		"The hub stops reading GitHub, erases the stored key and secret, and threads show no live state. Revoke the App's key on GitHub too if it may have leaked.",
	"connections.revokeDialog.linear":
		"The hub stops reading Linear, erases the stored key and secret, and threads show no live state. Revoke the API key in Linear too if it may have leaked.",
	"connections.revokeDialog.cancel": "Cancel",
	"connections.revokeDialog.confirm": "Revoke",
	"problem.invalid_private_key":
		"That isn't a private key the hub can read. Use the App's .pem file.",
	"problem.invalid_github_app":
		"GitHub doesn't accept this App id, installation id and key together.",
	"problem.invalid_api_key": "Linear doesn't accept this API key.",
	"problem.invalid_webhook_secret": "The webhook secret must be 16 to 256 characters.",
	"problem.connection_unverified": "The hub couldn't check these values with the service.",
	"problem.connection_exists": "This service is already connected.",
	"problem.master_key_missing": "This hub has no master key yet, so it can't keep the secrets.",
	"actions.connections.compose": "Connect a service…",
	"actions.connections.cancelCompose": "Close the connect dialog and forget what was typed",
	"actions.connections.generateSecret": "Generate a webhook secret",
	"actions.connections.create": "Connect the org to a service",
	"actions.connections.askRevoke": "Revoke a connection…",
	"actions.connections.cancelRevoke": "Keep the connection",
	"actions.connections.revoke": "Revoke the connection",
} as const;
