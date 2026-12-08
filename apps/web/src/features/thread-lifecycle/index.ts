// Public surface of the thread-lifecycle feature: closing and archiving a thread (#287, #545, #584), with the
// confirmation when questions for you are still open. The thread's state itself lives in the channels feature.

export { threadLifecycleFeature } from "./thread-lifecycle.feature";
export { ThreadCloseConfirmationView } from "./views/thread-close-confirmation.view";
export { ThreadLifecycleButtonsView } from "./views/thread-lifecycle-buttons.view";
