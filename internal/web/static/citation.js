// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/web/static/citation.js

'use strict';
const citationButton = document.getElementById('copy-citation');
const citationText = document.getElementById('citation-text');
const citationStatus = document.getElementById('copy-status');
if (citationButton && citationText && citationStatus) {
	citationButton.hidden = false;
	citationButton.addEventListener('click', async () => {
		try {
			if (!navigator.clipboard) throw new Error('Clipboard unavailable');
			await navigator.clipboard.writeText(citationText.value);
			citationStatus.textContent = 'Citation copied.';
		} catch {
			citationText.focus();
			citationText.select();
			citationStatus.textContent = 'Citation selected. Use your copy shortcut.';
		}
	});
}
