// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/web/static/reader.js

'use strict';
(() => {
	const controls = document.getElementById('local-reading-controls');
	if (!controls) return;
	const key = 'shiapedia-reading-v1';
	const referencesKey = 'shiapedia-references-v1';
	const status = document.getElementById('reading-status');
	const list = document.getElementById('saved-references');
	const choices = {theme: ['light', 'dark'], size: ['normal', 'large', 'extra'], width: ['normal', 'wide']};
	const safeReference = value => {
		if (!value || typeof value.path !== 'string' || typeof value.label !== 'string' || value.path.length > 2048 || value.label.length > 160) return false;
		try {
			const url = new URL(value.path, location.origin);
			return url.origin === location.origin && value.path.startsWith('/') && !value.path.startsWith('//') &&
				(/^\/citations\/[a-zA-Z0-9-]+$/.test(url.pathname) || /^\/documents\/[a-zA-Z0-9-]+\/versions\/[a-zA-Z0-9-]+$/.test(url.pathname) ||
					(/^\/(books|duas)\//.test(url.pathname) && /^[a-zA-Z0-9-]+$/.test(url.searchParams.get('version') || '')));
		} catch { return false; }
	};
	let references = [];
	try {
		const raw = localStorage.getItem(referencesKey);
		if (raw && raw.length <= 120000) {
			const parsed = JSON.parse(raw);
			if (Array.isArray(parsed)) references = parsed.filter(safeReference).slice(0, 50);
		}
		const rawPreferences = localStorage.getItem(key);
		if (rawPreferences && rawPreferences.length < 1000) {
			const preferences = JSON.parse(rawPreferences);
			for (const name of Object.keys(choices)) {
				if (choices[name].includes(preferences?.[name])) document.getElementById(`reading-${name}`).value = preferences[name];
			}
		}
	} catch { status.textContent = 'Browser storage is unavailable. Reading still works.'; }
	const apply = () => {
		const preferences = {};
		for (const name of Object.keys(choices)) {
			const value = document.getElementById(`reading-${name}`).value;
			preferences[name] = choices[name].includes(value) ? value : choices[name][0];
			document.documentElement.dataset[`reading${name[0].toUpperCase()}${name.slice(1)}`] = preferences[name];
		}
		try { localStorage.setItem(key, JSON.stringify(preferences)); } catch { status.textContent = 'Preferences apply for this page; browser storage is unavailable.'; }
	};
	const render = () => {
		list.replaceChildren();
		for (const reference of references) {
			const item = document.createElement('li');
			const link = document.createElement('a');
			link.href = reference.path;
			link.textContent = reference.label;
			const remove = document.createElement('button');
			remove.type = 'button';
			remove.textContent = 'Remove';
			remove.setAttribute('aria-label', `Remove ${reference.label}`);
			remove.addEventListener('click', () => { references = references.filter(v => v.path !== reference.path); save(); });
			item.append(link, ' ', remove);
			list.append(item);
		}
	};
	const save = () => {
		try { localStorage.setItem(referencesKey, JSON.stringify(references)); status.textContent = 'Saved locally. Only references and labels are stored; text is checked again when opened.'; }
		catch { status.textContent = 'Browser storage is unavailable.'; }
		render();
	};
	for (const name of Object.keys(choices)) document.getElementById(`reading-${name}`).addEventListener('change', apply);
	for (const button of document.querySelectorAll('[data-save-reference]')) {
		button.hidden = false;
		button.addEventListener('click', () => {
			const reference = {path: button.dataset.saveReference, label: button.dataset.referenceLabel.slice(0, 160)};
			if (!safeReference(reference)) return;
			references = [reference, ...references.filter(v => v.path !== reference.path)].slice(0, 50);
			save();
		});
	}
	document.getElementById('clear-references').addEventListener('click', () => { references = []; save(); });
	controls.hidden = false;
	apply();
	render();
})();
