import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { artifactReadFailed } from "../store/designs.slice";
import type { ArtifactReadFailure } from "../types/design.types";

/** Local command: the hub refused a read of an artifact; its problem code is what a tile or the viewer explains it with. */
export const RecordArtifactFailureCommand = defineCommand<ArtifactReadFailure, void>(
	"record_artifact_failure",
	"local",
);

export const recordArtifactFailureHandler: CommandHandler<
	ReturnType<typeof RecordArtifactFailureCommand>
> = (command, { dispatch }) => {
	dispatch(artifactReadFailed(command.payload));
};
