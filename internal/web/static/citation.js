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
for (const button of document.querySelectorAll('.copy-field')) {
	const text = document.getElementById(button.dataset.copy);
	const status = button.nextElementSibling;
	if (!text || !status) continue;
	button.hidden = false;
	button.addEventListener('click', async () => {
		try {
			if (!navigator.clipboard) throw new Error('Clipboard unavailable');
			await navigator.clipboard.writeText(text.value);
			status.textContent = 'Copied.';
		} catch {
			text.focus();
			text.select();
			status.textContent = 'Selected. Use your copy shortcut.';
		}
	});
}
for (const counter of document.querySelectorAll('.dua-counter')) {
	const output = counter.querySelector('output');
	counter.hidden = false;
	counter.querySelector('[data-increment]').addEventListener('click', () => {
		output.value = String(Number(output.value) + 1);
	});
	counter.querySelector('[data-reset]').addEventListener('click', () => { output.value = '0'; });
}
