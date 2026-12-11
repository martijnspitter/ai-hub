import type { CatalogArg, CatalogCommand } from "../types/extensions.types";

/** The parts of an argument, as `list_commands` and the `extension.registered` event both declare it. */
interface ArgDeclaration {
	readonly id: string;
	readonly title: string;
	readonly description?: string;
	readonly type: CatalogArg["type"];
	readonly required: boolean;
	readonly default?: string;
	readonly options?: readonly string[];
}

interface CommandDeclaration {
	readonly id: string;
	readonly title: string;
	readonly description: string;
	readonly effects: CatalogCommand["effects"];
	readonly args?: readonly ArgDeclaration[];
}

/** A command of an extension, as the catalog keeps it; the same from the read and from the event. */
export function toCatalogCommand(
	extension: { readonly id: string; readonly name: string },
	declaration: CommandDeclaration,
): CatalogCommand {
	return {
		extensionId: extension.id,
		extensionName: extension.name,
		id: declaration.id,
		title: declaration.title,
		description: declaration.description,
		effects: declaration.effects,
		args: (declaration.args ?? []).map((arg) => ({
			id: arg.id,
			title: arg.title,
			description: arg.description ?? "",
			type: arg.type,
			required: arg.required,
			default: arg.default ?? "",
			options: [...(arg.options ?? [])],
		})),
	};
}
