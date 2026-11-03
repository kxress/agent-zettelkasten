#!/usr/bin/env node
import crypto from 'node:crypto';
import fs from 'node:fs';
import path from 'node:path';

const ROOT = process.cwd();
const VAULT = path.join(ROOT, 'zettelkasten', 'zettels');
const INBOX = path.join(VAULT, 'inbox');
const MAX_PROMPT_BYTES = 1024 * 1024;

function fail(message) {
  throw new Error(message);
}

function option(args, name, fallback) {
  const index = args.indexOf(name);
  if (index < 0) return fallback;
  if (index + 1 >= args.length || args[index + 1].startsWith('--')) fail(`Missing value for ${name}`);
  return args[index + 1];
}

function has(args, name) {
  return args.includes(name);
}

function ensureDirectories() {
  fs.mkdirSync(INBOX, { recursive: true });
}

function nowUtc() {
  return new Date().toISOString().replace(/\.\d{3}Z$/u, 'Z');
}

function validTimestamp(value) {
  if (!/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$/u.test(value)) return false;
  const date = new Date(value);
  return Number.isFinite(date.valueOf()) && date.toISOString().replace(/\.\d{3}Z$/u, 'Z') === value;
}

function safeId(value) {
  return /^[A-Za-z0-9][A-Za-z0-9._-]{0,180}$/u.test(value) && value !== '.' && value !== '..';
}

function quote(value) {
  return JSON.stringify(String(value));
}

function redactSecrets(prompt) {
  let text = prompt;
  text = text.replace(/-----BEGIN [A-Z ]*PRIVATE KEY-----[\s\S]*?-----END [A-Z ]*PRIVATE KEY-----/gu, '[REDACTED PRIVATE KEY]');
  text = text.replace(/\b(api[_-]?key|x-api-key|access[_-]?token|client[_-]?secret|aws_secret_access_key|password|passwd|credential|authorization|bearer|private[_-]?key|secret|token)\b(\s*[:=]\s*)(?:"[^"]*"|'[^']*'|[^\s,;]+)/giu, '$1$2[REDACTED]');
  text = text.replace(/\bBearer\s+[A-Za-z0-9._~+/-]+=*/giu, 'Bearer [REDACTED]');
  return { text, changed: text !== prompt };
}

function requestQuote(prompt) {
  const lines = prompt.replace(/\r\n?/gu, '\n').split('\n');
  return lines.map((line) => line.length === 0 ? '>' : `> ${line}`).join('\n');
}

function captureContent({ id, prompt, agent, harness, session, capturedUtc, eventId }) {
  return [
    '---',
    `title: ${quote('Pending title')}`,
    `summary: ${quote('Pending summary')}`,
    `agent: ${quote(agent)}`,
    `harness: ${quote(harness)}`,
    `capture_id: ${quote(id)}`,
    `session_id: ${quote(session)}`,
    `captured_utc: ${quote(capturedUtc)}`,
    `event_id: ${quote(eventId)}`,
    'tags: []',
    '---',
    '',
    '# Pending title',
    '',
    '## Request',
    '',
    requestQuote(prompt),
    '',
  ].join('\n');
}

function readStdin() {
  return fs.readFileSync(0, 'utf8');
}

function capture(args) {
  ensureDirectories();
  const hook = has(args, '--hook');
  const manual = has(args, '--manual');
  if (hook === manual) fail('Choose exactly one of --hook or --manual');

  let prompt;
  let harness;
  let agent;
  let session;
  let eventId;
  let capturedUtc;
  if (hook) {
    let input;
    try { input = JSON.parse(readStdin()); } catch { fail('Hook input must be JSON on stdin'); }
    if (typeof input?.prompt !== 'string' || input.prompt.length === 0) fail('Hook input has no prompt');
    prompt = input.prompt;
    harness = option(args, '--harness', 'unknown');
    agent = option(args, '--agent', harness);
    session = typeof input.session_id === 'string' ? input.session_id : '';
    eventId = typeof input.turn_id === 'string' ? input.turn_id : (typeof input.event_id === 'string' ? input.event_id : 'unavailable');
    capturedUtc = nowUtc();
  } else {
    prompt = option(args, '--prompt', undefined);
    if (prompt === undefined) prompt = readStdin();
    if (prompt.length === 0) fail('Manual capture has no prompt');
    harness = option(args, '--harness', 'manual');
    agent = option(args, '--agent', harness);
    session = option(args, '--session-id', '');
    eventId = option(args, '--event-id', 'unavailable');
    capturedUtc = option(args, '--captured-utc', nowUtc());
  }
  if (Buffer.byteLength(prompt, 'utf8') > MAX_PROMPT_BYTES) fail('Prompt exceeds the 1 MiB capture limit');
  if (!validTimestamp(capturedUtc)) fail('captured_utc must use YYYY-MM-DDTHH:mm:ssZ');

  const redacted = redactSecrets(prompt);
  const timePart = capturedUtc.replace(/[-:]/gu, '');
  const id = eventId !== 'unavailable'
    ? `event-${crypto.createHash('sha256').update(`${harness}\0${session}\0${eventId}`).digest('hex').slice(0, 24)}`
    : `auto-${timePart}-${crypto.randomBytes(4).toString('hex')}`;
  const filePath = path.join(INBOX, `${id}.md`);
  if (fs.existsSync(filePath) || findArchivedEntry(id)) {
    process.stdout.write(`duplicate ${id}\n`);
    return;
  }
  fs.writeFileSync(filePath, captureContent({
    id,
    prompt: redacted.text,
    agent,
    harness,
    session,
    capturedUtc,
    eventId,
  }), { flag: 'wx' });
  if (redacted.changed) process.stderr.write(`warning: credential-like text was redacted from capture ${id}\n`);
  process.stdout.write(`captured ${id} ${path.relative(ROOT, filePath)}\n`);
}

function parseFrontmatter(text) {
  const match = /^---\r?\n([\s\S]*?)\r?\n---(?:\r?\n|$)/u.exec(text);
  if (!match) fail('Invalid journal file: missing YAML frontmatter');
  const values = {};
  for (const line of match[1].split(/\r?\n/u)) {
    const field = /^([a-z_]+):\s*(.*)$/u.exec(line);
    if (!field) continue;
    const raw = field[2];
    if (raw.startsWith('"')) {
      try { values[field[1]] = JSON.parse(raw); } catch { fail(`Invalid quoted metadata value: ${field[1]}`); }
    } else {
      values[field[1]] = raw;
    }
  }
  return { values, body: text.slice(match[0].length) };
}

function readRequest(body) {
  const match = /^## Request\r?\n\r?\n([\s\S]*?)(?:\r?\n## |$)/mu.exec(body);
  if (!match) fail('Invalid capture: missing request body');
  return match[1].split(/\r?\n/u).map((line) => {
    if (line === '>') return '';
    if (line.startsWith('> ')) return line.slice(2);
    if (line.startsWith('>')) return line.slice(1);
    fail('Invalid capture: request lines must be quoted');
  }).join('\n');
}

function allMarkdown(directory) {
  if (!fs.existsSync(directory)) return [];
  return fs.readdirSync(directory, { withFileTypes: true }).flatMap((entry) => {
    const item = path.join(directory, entry.name);
    if (entry.isDirectory()) return allMarkdown(item);
    return entry.isFile() && entry.name.endsWith('.md') ? [item] : [];
  });
}

function findArchivedEntry(id) {
  return allMarkdown(VAULT).filter((file) => !file.startsWith(`${INBOX}${path.sep}`)).find((file) => {
    try { return parseFrontmatter(fs.readFileSync(file, 'utf8')).values.capture_id === id; } catch { return false; }
  });
}

function finalize(args) {
  ensureDirectories();
  const id = option(args, '--capture-id', undefined);
  const summary = option(args, '--summary', undefined);
  if (!id || !safeId(id)) fail('Provide a valid --capture-id');
  if (!summary || summary.trim() !== summary || summary.includes('\n')) fail('Provide a one-line --summary');
  if (Array.from(summary).length > 120) fail('Summary must be 120 characters or fewer');

  const source = path.join(INBOX, `${id}.md`);
  if (!fs.existsSync(source)) {
    const existing = findArchivedEntry(id);
    if (existing) {
      process.stdout.write(`already finalized ${id} ${path.relative(ROOT, existing)}\n`);
      return;
    }
    fail(`Capture not found: ${id}`);
  }

  const { values, body } = parseFrontmatter(fs.readFileSync(source, 'utf8'));
  if (values.capture_id !== id || !validTimestamp(values.captured_utc)) fail('Capture metadata is invalid');
  const prompt = readRequest(body);
  const day = values.captured_utc.slice(0, 10);
  const year = day.slice(0, 4);
  const month = day.slice(0, 7);
  const destinationDirectory = path.join(VAULT, year, month, day);
  fs.mkdirSync(destinationDirectory, { recursive: true });
  const destination = path.join(destinationDirectory, `${id}.md`);
  const title = summary;
  const entry = [
    '---',
    `title: ${quote(title)}`,
    `summary: ${quote(summary)}`,
    `agent: ${quote(values.agent ?? 'unknown')}`,
    `harness: ${quote(values.harness ?? 'unknown')}`,
    `capture_id: ${quote(id)}`,
    `session_id: ${quote(values.session_id ?? '')}`,
    `captured_utc: ${quote(values.captured_utc)}`,
    `event_id: ${quote(values.event_id ?? 'unavailable')}`,
    'tags: []',
    '---',
    '',
    `# ${title}`,
    '',
    '## Request',
    '',
    requestQuote(prompt),
    '',
  ].join('\n');

  if (findArchivedEntry(id)) {
    fs.unlinkSync(source);
    process.stdout.write(`recovered finalized ${id}\n`);
    return;
  }
  fs.writeFileSync(destination, entry, { flag: 'wx' });
  fs.unlinkSync(source);
  process.stdout.write(`finalized ${id} ${path.relative(ROOT, destination)}\n`);
}

function catchUp() {
  ensureDirectories();
  const pending = fs.readdirSync(INBOX).filter((name) => name.endsWith('.md')).sort();
  process.stdout.write(`catch-up: ${pending.length} capture${pending.length === 1 ? '' : 's'} awaiting finalization\n`);
  for (const name of pending) process.stdout.write(`- ${name.slice(0, -3)}\n`);
}

function check() {
  ensureDirectories();
  const ids = new Map();
  let errors = 0;
  for (const file of allMarkdown(VAULT)) {
    try {
      const { values } = parseFrontmatter(fs.readFileSync(file, 'utf8'));
      if (!safeId(values.capture_id ?? '')) fail('Missing or invalid capture_id');
      if (!values.captured_utc || !validTimestamp(values.captured_utc)) fail('Missing or invalid captured_utc');
      if (!values.agent || !values.harness || !values.summary) fail('Missing journal metadata');
      if (Array.from(values.summary).length > 120) fail('Summary exceeds 120 characters');
      const prior = ids.get(values.capture_id);
      if (prior) fail(`Duplicate capture_id also used by ${path.relative(ROOT, prior)}`);
      ids.set(values.capture_id, file);
    } catch (error) {
      errors += 1;
      process.stderr.write(`${path.relative(ROOT, file)}: ${error.message}\n`);
    }
  }
  if (errors > 0) fail(`Journal check found ${errors} error${errors === 1 ? '' : 's'}`);
  process.stdout.write(`journal check: ${ids.size} record${ids.size === 1 ? '' : 's'}, no errors\n`);
}

function main() {
  const [command, ...args] = process.argv.slice(2);
  if (command === 'capture') return capture(args);
  if (command === 'finalize') return finalize(args);
  if (command === 'catch-up') return catchUp();
  if (command === 'check') return check();
  fail('Usage: node tools/zettelkasten.mjs <capture|finalize|catch-up|check> [options]');
}

try {
  main();
} catch (error) {
  process.stderr.write(`zettelkasten: ${error.message}\n`);
  process.exitCode = 1;
}
