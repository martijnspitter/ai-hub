import { useNewThread } from "../use-cases/use-new-thread.use-case";
import { NewThreadFormView } from "./new-thread-form.view";

/** The New thread form of a channel, live (#769): what is typed is the channel's draft, and starting it posts or runs. */
export function NewThreadLiveFormView({ channel, narrow }: { channel: string; narrow: boolean }) {
	const { viewModel, handlers } = useNewThread(channel);
	return (
		<NewThreadFormView
			form={viewModel.form}
			channel={viewModel.channel}
			idPrefix="new-thread"
			handlers={handlers}
			narrow={narrow}
		/>
	);
}
