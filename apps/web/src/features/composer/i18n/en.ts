// English copy of the composer feature. Merged into the app bundle in app/i18n.ts. The keys keep the names they had
// in the chat feature (the move changed no copy).
export const en = {
	"chat.send": "Send",
	"chat.answers": "Your reply answers {name}'s question.",
	"chat.answers.someone": "Your reply answers a question for you.",
	"chat.answers.off": "This reply won't answer {name}'s question.",
	"chat.answers.offSomeone": "This reply won't answer the question for you.",
	"chat.answers.skip": "Reply without answering",
	"chat.answers.restore": "Answer with this reply",
	"chat.tooLong":
		"Too long to send: a message holds up to {limit} characters. Shorten it, or send it in parts.",
	"chat.tooLong.answer":
		"Too long for an answer, which holds up to {limit} characters. Shorten it, or reply without answering.",
	"chat.tooLong.over": "{count} over",
	"chat.suggestions": "People and agents",
	"actions.composer.mention": "Mention someone in the reply",
	"actions.composer.quote": "Quote in the reply",
	"actions.composer.bold": "Bold",
	"actions.composer.italic": "Italic",
	"actions.composer.code": "Inline code",
	"actions.composer.strike": "Strikethrough",
	"actions.composer.link": "Link",
	"actions.composer.bulletList": "Bulleted list",
	"actions.composer.orderedList": "Numbered list",
	"actions.composer.blockquote": "Block quote",
	"actions.composer.codeBlock": "Code block",
	"actions.message.toggleAnswer": "Answer the ask with this reply, or reply without answering",
} as const;
