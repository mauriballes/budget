#!/usr/bin/env node
import { execFileSync } from 'node:child_process';
import { existsSync, readFileSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import ts from 'typescript';
import { parse } from 'svelte/compiler';

const here = dirname(fileURLToPath(import.meta.url));
const root = join(here, '..', '..');
const baselinePath = join(here, 'comment-baseline.json');

const ignored = [/^internal\/static\/dist\//, /^web\/src\/lib\/components\/ui\//, /(^|\/)node_modules\//];
const directive = /^(\/\/go:|\/\/\/\s*<reference|\/\/\s*@ts-(expect-error|ignore|nocheck)|<!--\s*svelte-ignore)/;

function sourceFiles() {
	const out = execFileSync('git', ['ls-files', '--cached', '--others', '--exclude-standard'], { cwd: root, encoding: 'utf8' });
	return out
		.split('\n')
		.filter((f) => /\.(go|ts|js|mjs|svelte|css)$/.test(f))
		.filter((f) => !ignored.some((re) => re.test(f)));
}

function goComments(src) {
	const found = [];
	let i = 0;
	while (i < src.length) {
		const c = src[i];
		if (c === '/' && src[i + 1] === '/') {
			const end = src.indexOf('\n', i);
			const stop = end === -1 ? src.length : end;
			found.push([i, stop]);
			i = stop;
		} else if (c === '/' && src[i + 1] === '*') {
			const stop = src.indexOf('*/', i + 2) + 2;
			found.push([i, stop]);
			i = stop;
		} else if (c === '`') {
			i = src.indexOf('`', i + 1) + 1;
		} else if (c === '"' || c === "'") {
			i++;
			while (i < src.length && src[i] !== c && src[i] !== '\n') i += src[i] === '\\' ? 2 : 1;
			i++;
		} else {
			i++;
		}
	}
	return found;
}

function cssComments(src) {
	const found = [];
	let i = 0;
	while (i < src.length) {
		const c = src[i];
		if (c === '/' && src[i + 1] === '*') {
			const stop = src.indexOf('*/', i + 2) + 2;
			found.push([i, stop]);
			i = stop;
		} else if (c === '"' || c === "'") {
			i++;
			while (i < src.length && src[i] !== c) i += src[i] === '\\' ? 2 : 1;
			i++;
		} else {
			i++;
		}
	}
	return found;
}

function tsComments(src, offset = 0) {
	const file = ts.createSourceFile('x.ts', src, ts.ScriptTarget.Latest, true, ts.ScriptKind.TS);
	const seen = new Map();
	const add = (ranges) => ranges?.forEach((r) => seen.set(r.pos, [r.pos + offset, r.end + offset]));
	const visit = (node) => {
		add(ts.getLeadingCommentRanges(src, node.getFullStart()));
		add(ts.getTrailingCommentRanges(src, node.getEnd()));
		node.getChildren(file).forEach(visit);
	};
	visit(file);
	return [...seen.values()];
}

function svelteComments(src) {
	const ast = parse(src, { modern: true });
	const found = [];
	for (const script of [ast.module, ast.instance].filter(Boolean)) {
		const open = src.indexOf('>', script.start) + 1;
		const close = src.lastIndexOf('</script', script.end);
		found.push(...tsComments(src.slice(open, close), open));
	}
	if (ast.css) {
		const { start, end } = ast.css.content;
		found.push(...cssComments(src.slice(start, end)).map(([s, e]) => [s + start, e + start]));
	}
	const walk = (node) => {
		if (!node || typeof node !== 'object') return;
		if (Array.isArray(node)) return node.forEach(walk);
		if (node.type === 'Comment' && typeof node.start === 'number') found.push([node.start, node.end]);
		for (const key of ['fragment', 'nodes', 'consequent', 'alternate', 'body', 'pending', 'then', 'catch', 'fallback']) walk(node[key]);
	};
	walk(ast.fragment);
	return found;
}

function commentsIn(path, src) {
	if (path.endsWith('.go')) return goComments(src);
	if (path.endsWith('.css')) return cssComments(src);
	if (path.endsWith('.svelte')) return svelteComments(src);
	return tsComments(src);
}

function mergeLineRuns(src, ranges) {
	const merged = [];
	for (const range of ranges.sort((a, b) => a[0] - b[0])) {
		const last = merged.at(-1);
		const between = last && src.slice(last[1], range[0]);
		const lineComments = last && src.startsWith('//', last[0]) && src.startsWith('//', range[0]);
		if (lineComments && /^[ \t]*\n[ \t]*$/.test(between)) last[1] = range[1];
		else merged.push([...range]);
	}
	return merged;
}

function lineOf(src, pos) {
	let line = 1;
	for (let i = 0; i < pos; i++) if (src[i] === '\n') line++;
	return line;
}

function scan() {
	const results = [];
	for (const path of sourceFiles()) {
		const src = readFileSync(join(root, path), 'utf8');
		const ranges = commentsIn(path, src).filter(([s, e]) => !directive.test(src.slice(s, e)));
		for (const [start, end] of mergeLineRuns(src, ranges)) {
			const text = src.slice(start, end);
			const lineStart = src.lastIndexOf('\n', start - 1) + 1;
			const lineEndIdx = src.indexOf('\n', end);
			const lineEnd = lineEndIdx === -1 ? src.length : lineEndIdx;
			const ownLine = src.slice(lineStart, start).trim() === '' && src.slice(end, lineEnd).trim() === '';
			const line = lineOf(src, start);
			const lines = text.split('\n').length;
			results.push({ path, line, text, ownLine, linesShed: ownLine ? lines : Math.max(0, lines - 1) });
		}
	}
	return results;
}

function readBaseline() {
	return existsSync(baselinePath) ? JSON.parse(readFileSync(baselinePath, 'utf8')) : null;
}

function counts(results) {
	const byFile = {};
	for (const r of results) byFile[r.path] = (byFile[r.path] ?? 0) + 1;
	return Object.fromEntries(Object.entries(byFile).sort(([a], [b]) => a.localeCompare(b)));
}

const [cmd = 'check'] = process.argv.slice(2);
const results = scan();
const current = counts(results);

if (cmd === 'list') {
	for (const r of results) console.log(`${r.path}:${r.line}: ${r.text.replace(/\n/g, '\n    ')}`);
	console.log(`\n${results.length} comments, ${results.reduce((n, r) => n + r.linesShed, 0)} lines shed if all are deleted`);
} else if (cmd === 'json') {
	console.log(JSON.stringify(results, null, 2));
} else if (cmd === 'update') {
	const baseline = readBaseline();
	const grown = baseline ? Object.entries(current).filter(([f, n]) => n > (baseline[f] ?? 0)) : [];
	if (grown.length) {
		grown.forEach(([f, n]) => console.error(`${f}: ${n} comments, baseline allows ${baseline[f] ?? 0}`));
		console.error('The baseline only goes down. Delete the new comments instead.');
		process.exit(1);
	}
	writeFileSync(baselinePath, JSON.stringify(current, null, '\t') + '\n');
	console.log(`Baseline now allows ${results.length} comments in ${Object.keys(current).length} files.`);
} else if (cmd === 'check') {
	const baseline = readBaseline() ?? {};
	let failed = false;
	for (const [f, n] of Object.entries(current)) {
		const allowed = baseline[f] ?? 0;
		if (n > allowed) {
			failed = true;
			console.error(`${f}: ${n} comments, baseline allows ${allowed}. Comments are banned; see docs/adr/ for why.`);
			results.filter((r) => r.path === f).forEach((r) => console.error(`  ${f}:${r.line}: ${r.text.split('\n')[0]}`));
		}
	}
	const shrunk = Object.entries(baseline).filter(([f, n]) => (current[f] ?? 0) < n);
	if (shrunk.length) {
		failed = true;
		shrunk.forEach(([f, n]) => console.error(`${f}: ${current[f] ?? 0} comments, baseline still allows ${n}.`));
		console.error('Comments were deleted. Lock that in with: npm run lint:comments -- update');
	}
	if (failed) process.exit(1);
	console.log(`No new comments (${results.length} remaining in ${Object.keys(current).length} files).`);
} else {
	console.error('usage: no-comments.mjs [check|list|json|update]');
	process.exit(2);
}
