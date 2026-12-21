import { useEffect, useRef, useState } from "react";
import { Button } from "../button";
import { Input } from "../input";
import { linkTarget } from "./link-target";
import type { MarkdownEditorLabels } from "./types";

export interface LinkBarProps {
	readonly labels: MarkdownEditorLabels;
	/** The address the selection links to now ("" for none). */
	readonly initial: string;
	readonly isLink: boolean;
	/** Applies an address (a link or null to remove it); false if it is not one. */
	readonly onApply: (address: string | null) => boolean;
	readonly onClose: () => void;
}

/**
 * The address of a link, asked for over the selection (`⌘⇧K`, ADR-0040 decision 6): a small bar docked on the field, so
 * it needs no positioning against a caret and works the same with a phone's keyboard. `↵` applies, `Esc` cancels, and
 * the field takes the focus (and the selection it had) back either way.
 */
export function LinkBar({ labels, initial, isLink, onApply, onClose }: LinkBarProps) {
	const [address, setAddress] = useState(initial);
	const [invalid, setInvalid] = useState(false);
	const input = useRef<HTMLInputElement>(null);
	useEffect(() => input.current?.select(), []);

	const apply = () => {
		if (onApply(address)) {
			onClose();
		} else {
			setInvalid(true);
		}
	};

	return (
		<fieldset
			className="m-0 flex min-w-0 flex-wrap items-center gap-2 border-line border-b px-2 py-1.5"
			onKeyDown={(event) => {
				if (event.key === "Escape") {
					event.preventDefault();
					event.stopPropagation();
					onClose();
				}
			}}
		>
			<legend className="sr-only">{labels.link}</legend>
			<Input
				ref={input}
				type="url"
				inputMode="url"
				autoComplete="off"
				aria-label={labels.linkAddress}
				{...(invalid ? { "aria-invalid": true } : {})}
				value={address}
				onChange={(event) => {
					setAddress(event.target.value);
					setInvalid(false);
				}}
				onKeyDown={(event) => {
					if (event.key === "Enter" && !event.nativeEvent.isComposing) {
						event.preventDefault();
						apply();
					}
				}}
				className="min-w-40 flex-1"
			/>
			{invalid && (
				<p role="alert" className="basis-full text-danger text-xs">
					{labels.linkInvalid}
				</p>
			)}
			<Button
				type="button"
				variant="primary"
				disabled={linkTarget(address) === null}
				onClick={apply}
			>
				{labels.linkApply}
			</Button>
			{isLink && (
				<Button
					type="button"
					variant="ghost"
					onClick={() => {
						onApply(null);
						onClose();
					}}
				>
					{labels.linkRemove}
				</Button>
			)}
			<Button type="button" variant="ghost" onClick={onClose}>
				{labels.linkCancel}
			</Button>
		</fieldset>
	);
}
