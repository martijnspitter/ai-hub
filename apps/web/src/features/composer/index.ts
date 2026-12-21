// Public surface of the composer feature: writing a message (the text and its draft, @ and / suggestions, send, Send
// later, who a reply answers). The chat draws it under a conversation or a thread; the app lists the feature.

export { ListUsersCommand } from "./commands/list-users.command";
export { composerFeature } from "./composer.feature";
export { usePeopleRepository } from "./repositories/use-people.repository";
export { toSendContext } from "./services/send-context.mapper";
export type { Person, SendTarget } from "./types/composer.types";
export type { ComposerProps } from "./use-cases/use-composer.use-case";
export { ComposerView } from "./views/composer.view";
