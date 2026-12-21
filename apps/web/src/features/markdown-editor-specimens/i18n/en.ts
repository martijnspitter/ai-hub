// Copy of the workshop's specimens of the Markdown editor (ADR-0040). The `markdownEditorSpecimens.sample.*` keys are
// sample data; no copy is hardcoded (ADR-0019).
export const en = {
	"markdownEditorSpecimens.title": "Markdown editor (#820)",
	"markdownEditorSpecimens.description":
		"One field for every Markdown message: a textarea first, a rich editor once it has loaded (only while the field is empty or out of focus). The value is the Markdown, and what the editor reports is written out under each specimen. `↵` sends, `⇧↵` continues, an open code block takes `↵`.",
	"markdownEditorSpecimens.empty": "Empty, with the toolbar",
	"markdownEditorSpecimens.message": "A message, with the toolbar",
	"markdownEditorSpecimens.disabled": "Disabled",
	"markdownEditorSpecimens.textarea": "The textarea alone (the fallback, and what a phone may get)",
	"markdownEditorSpecimens.phone":
		"On a phone: the toolbar sits below the field, above the keyboard, with 44px buttons",
	"markdownEditorSpecimens.readout.markdown": "Markdown",
	"markdownEditorSpecimens.readout.sent": "Sent",
	"markdownEditorSpecimens.readout.caret": "Before the caret",
	"markdownEditorSpecimens.complete": "Complete @an as @anna",
	"markdownEditorSpecimens.bold": "Bold, through the handle",
	"markdownEditorSpecimens.sample.label": "Message",
	"markdownEditorSpecimens.sample.placeholder": "Message the thread",
	"markdownEditorSpecimens.sample.message":
		'## Plan for #812\n\n- [x] write the **parser**\n- [ ] check `snake_case_name` and https://example.com/a_b\n\n> keep the secret guard green\n\n```go\nfmt.Println("hi")\n```\n\nThanks @anna, Q&A at 3 * 4.',
} as const;
