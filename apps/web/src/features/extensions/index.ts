// Public surface of the extensions feature (#668): the commands of your linked extensions, run from the command centre
// (a form for their arguments), the composer (`/id`) and shown in the thread they run in.

export { argumentsViewId, extensionsFeature } from "./extensions.feature";
export type { CatalogCommand } from "./types/extensions.types";
export { useExtensionCommands } from "./use-cases/use-extension-commands.use-case";
export { useHubCatalog } from "./use-cases/use-hub-catalog.use-case";
export { useSlashCommands } from "./use-cases/use-slash-commands.use-case";
export { ThreadInvocationsView } from "./views/thread-invocations.view";
