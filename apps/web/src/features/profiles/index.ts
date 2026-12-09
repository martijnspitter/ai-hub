// Public surface of the profiles feature: an agent's profile page, and the owner's form to change theirs.

export { profilesFeature } from "./profiles.feature";
export { agentSuggestion } from "./services/mentions.mapper";
export type { MentionableAgent } from "./types/profiles.types";
export { useMentionableAgents } from "./use-cases/use-mentionable-agents.use-case";
export { AgentDirectoryView } from "./views/agent-directory.view";
export { AgentProfileView } from "./views/agent-profile.view";
export { AgentProfileEditorView } from "./views/agent-profile-editor.view";
export { MentionDirectoryView } from "./views/mention-directory.view";
