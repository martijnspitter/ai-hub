// Saving a diagram or chart as a file (#551). Only this adapter makes files and clicks links to save them (ADR-0018).
// An SVG is saved as drawn; a PNG is that SVG painted on a canvas in the browser, on the colour behind it.
import { createToken } from "@/core/di/container";

/** What to save. Numbers are text because they travel in an action's context. */
export interface VisualizationFile {
	readonly format: "svg" | "png";
	/** The file's name without its extension. */
	readonly name: string;
	/** The standalone SVG. */
	readonly svg: string;
	readonly width: string;
	readonly height: string;
	/** The colour behind a PNG, as CSS. */
	readonly background: string;
}

export interface IDownloadAdapter {
	/** Saves the file; false when it couldn't be made. */
	save(file: VisualizationFile): Promise<boolean>;
}

export const DownloadAdapterToken = createToken<IDownloadAdapter>("DownloadAdapter");

/** A PNG is painted at twice the size (sharp on dense screens), but never beyond this many pixels a side. */
const pngScale = 2;
const maxPngSide = 8192;

function saveBlob(blob: Blob, filename: string): void {
	const url = URL.createObjectURL(blob);
	const link = document.createElement("a");
	link.href = url;
	link.download = filename;
	document.body.append(link);
	link.click();
	link.remove();
	setTimeout(() => URL.revokeObjectURL(url), 0);
}

function loadImage(svg: string): Promise<HTMLImageElement> {
	return new Promise((resolve, reject) => {
		const image = new Image();
		image.onload = () => resolve(image);
		image.onerror = () => reject(new Error("The SVG could not be painted."));
		image.src = `data:image/svg+xml;charset=utf-8,${encodeURIComponent(svg)}`;
	});
}

async function pngOf(file: VisualizationFile): Promise<Blob | null> {
	const width = Number.parseFloat(file.width);
	const height = Number.parseFloat(file.height);
	const scale = Math.min(pngScale, maxPngSide / Math.max(width, height, 1));
	const canvas = document.createElement("canvas");
	canvas.width = Math.max(1, Math.round(width * scale));
	canvas.height = Math.max(1, Math.round(height * scale));
	const context = canvas.getContext("2d");
	if (!context) {
		return null;
	}
	context.fillStyle = file.background;
	context.fillRect(0, 0, canvas.width, canvas.height);
	context.drawImage(await loadImage(file.svg), 0, 0, canvas.width, canvas.height);
	return new Promise((resolve) => canvas.toBlob(resolve, "image/png"));
}

export function createDownloadAdapter(): IDownloadAdapter {
	return {
		async save(file) {
			try {
				const blob =
					file.format === "svg"
						? new Blob([file.svg], { type: "image/svg+xml;charset=utf-8" })
						: await pngOf(file);
				if (!blob) {
					return false;
				}
				saveBlob(blob, `${file.name}.${file.format}`);
				return true;
			} catch {
				return false;
			}
		},
	};
}
