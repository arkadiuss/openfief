#!/usr/bin/env node
// Browser checks of the built-in UI over its in-memory fakes (task ui:browser). It starts them itself with
// TestServeForBrowser (go test) on ADDR, default localhost:8099, and stops them when done: a screenshot of every main page at 390 px in light and dark and at desktop width; no page
// scrolls sideways at 360 or 390 px; the menu folds the navigation away on a phone, with the Inbox's open count; the check
// pages D-192 removed land on the Inbox at 360 px with its in-place forms, and an account's banner links there; the Inbox shows the
// maintainer's proposal with its figures, Apply and Dismiss, and the model portfolio's page its latest note (D-204); the manifest makes the UI
// installable; the service worker caches only static files, serves the offline page instead of a page when the
// network is gone, and empties its cache on sign-out; an action the fake core refuses for want of a recent passkey
// check (D-183) asks to confirm with a passkey, runs the check with Chromium's virtual authenticator, and goes ahead;
// adding a passkey takes two buttons and two prompts, and an enrollment link is shown only once a passkey signed it (D-183);
// signing in opens the page that was asked for, and a link from another site opens its page without a new sign-in;
// at 360 px the overview's Ask box (D-194) takes "/", answers a suggestion chip, a typed command and one it doesn't
// understand, its chart card switches to the performance, and the Inbox shows its side column of Ask suggestions; with a
// model (D-203) it says where a question goes, shows the model's text with the card it read, a refusal with the box's commands as chips, a clarifying answer with its choices, and refuses a question no model may receive;
// at 360 px an account's tabs wrap and switch in place (D-195), an instrument's page shows its parts and takes the
// owner's rename, and the overview's chart card switches to the allocation, whose currency bar opens its holdings; the overview is kept offline only
// encrypted, under a key that can't be exported, shown offline marked as a copy, and wiped on sign-out and when the
// session ends (D-151); the Access page's People section invites a viewer (one-time link) and asks to confirm a revoke, and a viewer
// granted nothing sees "Nothing has been shared with you yet" on every page (D-210); Settings' Audit log filters by its form and, while
// changes' entries wait to enter the log, shows the audit-log-behind item's words in a banner (D-211).
// The Ask box's conversation (D-224): at 360 and 390 px the Ask button sits on the field's row, answers form a thread, a follow-up sends
// the earlier turns in a POST body, New conversation clears them, and nothing is written to storage or cookies.
// Opinions and draft theses (D-225, D-229): at 360 and 390 px the Models page offers opinions off, and turning them on says which data tiers
// they need; with them on the Ask box's thesis answer is a card with a "Save as draft thesis" button that saves in place, so the conversation
// stays; the Theses page lists the drafts, a draft's page shows its versions, and an edit adds one and keeps the others; no page scrolls sideways;
// a viewer's pages have no Theses link and the page is refused them.
// The Ask box's progress and layout (D-194, D-203): a question in flight shows itself under the field with a quiet indicator (still under
// reduced motion), the Ask button off and "Thinking…" or "Looking it up…"; the answer sits directly under the field and in view with one
// attribution line, the help is folded behind "How this works", and the suggestions are one row that scrolls on its own at 360 px.
// With Cloudflare Turnstile in front of the Ask box's model (D-208), on a second UI over the fakes whose Cloudflare is a fake too: the check
// runs on demand. The policy allows Cloudflare's script and frame and nothing else outside; a command is answered with no check; a model
// question goes without a token, is told a check is needed, runs the widget (explicit render, execute, interaction-only) and goes again with
// its one-time token, the same question, and is answered; nothing is checked again by itself, and a second model question within the pass's
// window (a signed cookie the page cannot read, 30 minutes after the last model question and 2 hours from the check, by the UI's test clock)
// does not run the check, while one after it does; an interaction-needed widget gets time;
// an error, a timeout, a blocked script and an unsupported browser each give one message with the code; a stalled widget becomes a visible
// one; the page reports each state and the console holds no policy violation; the first UI has no widget.
// The owner's approvals (D-244), over a test-only kind: what waits is listed and counted, a request's page shows what is signed, one passkey
// prompt approves it, and one this UI can't read, or a page that shows something else, can't be approved; a new fief's page shows its thesis's text above the button.
// The owner's fiefs (D-239): the Accounts page links to them, and the list and a fief's page can be read without JavaScript in both themes, at
// 360 px and at desktop width, the meters drawn inside their track; a reader's (D-297) have nothing to press and no thesis without its grant, and a viewer of no fief's account finds none.
// The owner's kills (D-275): a fief's page leads to the page that confirms the kill of its agent, one passkey prompt kills, the page that follows
// says what came of it, a cancelled prompt kills nothing, and an answer that is lost is said to be.
// What the owner changes of their fiefs (D-239, D-250): a new one is typed, corrected and asked for, a lower mode holds at once, and one is revoked with
// one passkey prompt.
// The owner's own sale (D-271): the page shows the units and the lowest prices of what a suspended fief holds, one passkey prompt sells it, and the
// page then says what came of each fief.
// The owner's switch for the pages' client events (D-227) is in Settings: on by default, off removes the reporting script from every page.
// Usage: node scripts/ui-browser.mjs <screenshot-dir>
// The browser is DOCS_CHROMIUM, else a Playwright-managed Chromium, else the installed Google Chrome.
import { existsSync, mkdirSync, mkdtempSync, readdirSync, rmSync } from 'node:fs';
import { spawn } from 'node:child_process';
import { generateKeyPairSync, randomBytes } from 'node:crypto';
import os from 'node:os';
import path from 'node:path';
import { chromium } from 'playwright-core';

const [out] = process.argv.slice(2);
if (!out) {
  console.error('usage: node scripts/ui-browser.mjs <screenshot-dir>');
  process.exit(2);
}
mkdirSync(out, { recursive: true });
const addr = process.env.ADDR || 'localhost:8099';
const base = `http://${addr}`;
// A second UI over the fakes has Cloudflare Turnstile in front of the Ask box's model (D-208), checked against a fake Cloudflare.
const turnstileAddr = process.env.ADDR_TURNSTILE || 'localhost:8098';
const turnstileBase = `http://${turnstileAddr}`;

// serve starts the UI over its fakes on at, with the environment extra, in a process group of its own and waits until it answers.
async function serve(at = addr, extra = {}) {
  const server = spawn('go', ['test', './internal/views/ui/', '-run', '^TestServeForBrowser$', '-count=1', '-timeout', '15m'], {
    env: { ...process.env, OPENFIEF_UI_SERVE: at, ...extra }, stdio: ['ignore', 'inherit', 'inherit'], detached: true,
  });
  for (let i = 0; i < 120; i++) {
    try {
      if ((await fetch(`http://${at}/healthz`)).ok) {
        return server;
      }
    } catch {
      // not listening yet
    }
    await new Promise((resolve) => setTimeout(resolve, 1000));
  }
  process.kill(-server.pid);
  throw new Error(`the UI over its fakes did not answer on http://${at}`);
}

// The fakes' one account is acc-synthetic-1 (internal/views/ui/fakes_test.go).
const pages = {
  overview: '/', 'overview-ask': '/?q=what+needs+me', 'overview-performance': '/?over=performance', 'overview-allocation': '/?over=allocation',
  accounts: '/accounts', account: '/accounts/acc-synthetic-1', 'account-transactions': '/accounts/acc-synthetic-1?tab=transactions',
  'account-lots': '/accounts/acc-synthetic-1?tab=lots', 'account-cash': '/accounts/acc-synthetic-1?tab=cash',
  'account-reconciliation': '/accounts/acc-synthetic-1?tab=reconciliation', 'account-settings': '/accounts/acc-synthetic-1?tab=settings',
  instrument: '/instruments/XX0000000001?account=acc-synthetic-1', 'instrument-isin-pending': '/instruments/PLCOI1130004', holdings: '/holdings?by=currency&key=EUR', inbox: '/inbox',
  'inbox-acknowledged': '/inbox?view=acknowledged', 'inbox-done': '/inbox?view=done', sleeves: '/sleeves', plugins: '/plugins',
  settings: '/settings', models: '/settings/models', theses: '/settings/theses', approvals: '/inbox/approvals', approval: '/inbox/approvals/00112233445566aa', 'approval-free-text': '/inbox/approvals/00112233445566dd', 'approval-unknown-kind': '/inbox/approvals/00112233445566cc', 'approval-new-fief': '/inbox/approvals/00112233445566ee', 'approval-reapproval': '/inbox/approvals/00112233445566ff', thesis: '/settings/theses/0000000000000001', access: '/access', audit: '/settings/audit', 'audit-filtered': '/settings/audit?outcome=refused&from=2026-03-01&to=2026-03-03', setup: '/setup', model: '/model',
  fiefs: '/fiefs', 'fief-active': '/fiefs/fief-active', 'fief-suspended': '/fiefs/fief-suspended', 'fief-proposed': '/fiefs/fief-proposed', 'fief-unreadable': '/fiefs/fief-unreadable', 'fief-revoked': '/fiefs/fief-revoked', 'fief-manual': '/fiefs/fief-manual',
  'fief-approved': '/fiefs/fief-approved', 'fief-propose': '/fiefs/new', 'fief-terms': '/fiefs/terms/fief-proposed', 'fief-change': '/fiefs/change/fief-active', 'fief-change-suspended': '/fiefs/change/fief-suspended',
  'fief-again-killed': '/fiefs/again/fief-suspended', 'fief-again': '/fiefs/again/fief-fallen', 'fief-end': '/fiefs/end/fief-active', 'fief-end-empty': '/fiefs/end/fief-empty',
  'kill-choice': '/fiefs/kill', 'kill-agent': '/fiefs/kill?scope=agent&id=agent-forest', 'kill-everything': '/fiefs/kill?scope=everything',
};
// The check pages D-192 removed; each redirects to the Inbox.
const removedPages = ['/attention', '/tickers', '/assertions', '/price-checks', '/transfers'];
const signedOut = { login: '/login', enroll: '/enroll', offline: '/static/offline.html' };

// browserOptions picks the Chromium to drive, without downloading one (as docs-diagrams.mjs does).
function browserOptions() {
  if (process.env.DOCS_CHROMIUM) {
    return { executablePath: process.env.DOCS_CHROMIUM };
  }
  const roots = [process.env.PLAYWRIGHT_BROWSERS_PATH, '/opt/pw-browsers', path.join(os.homedir(), '.cache', 'ms-playwright')];
  for (const dir of roots.filter((r) => r && existsSync(r))) {
    for (const sub of readdirSync(dir).filter((d) => /^chromium-\d+$/.test(d)).sort().reverse()) {
      for (const bin of ['chrome-linux64/chrome', 'chrome-linux/chrome', 'chrome-mac/Chromium.app/Contents/MacOS/Chromium']) {
        const candidate = path.join(dir, sub, bin);
        if (existsSync(candidate)) {
          return { executablePath: candidate };
        }
      }
    }
  }
  return { channel: 'chrome' };
}

const failures = [];
function check(ok, message) {
  if (!ok) {
    failures.push(message);
    console.error(`FAIL ${message}`);
  }
}

async function context(browser, options, signedIn) {
  const ctx = await browser.newContext(options);
  if (signedIn) {
    // The fakes' server sets the owner's session cookie here (TestServeForBrowser), as a sign-in does.
    const page = await ctx.newPage();
    await page.goto(base + '/test/sign-in');
    await page.close();
  }
  return ctx;
}

// shoot opens every page in a context and screenshots it, checking that none scrolls sideways.
async function shoot(browser, label, options) {
  for (const [list, signedIn] of [[pages, true], [signedOut, false]]) {
    const ctx = await context(browser, options, signedIn);
    const page = await ctx.newPage();
    for (const [name, target] of Object.entries(list)) {
      const response = await page.goto(base + target, { waitUntil: 'networkidle' });
      check(response && response.status() < 400, `${label} ${name}: status ${response && response.status()}`);
      const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
      check(overflow <= 0, `${label} ${name}: scrolls ${overflow} px sideways`);
      await page.screenshot({ path: path.join(out, `${label}-${name}.png`), fullPage: true });
    }
    await ctx.close();
  }
}

// phoneRows checks that rows an htmx swap adds to a table are labelled like the first ones: the account's next page
// of transactions replaces the "More transactions" row.
async function phoneRows(browser) {
  const ctx = await context(browser, { viewport: { width: 390, height: 844 }, isMobile: true, hasTouch: true }, true);
  const page = await ctx.newPage();
  await page.goto(base + '/accounts/acc-synthetic-1?tab=transactions', { waitUntil: 'networkidle' });
  const more = page.locator('a', { hasText: 'More transactions' });
  if (await more.count() > 0) {
    const rows = await page.locator('.table.stack tbody tr').count();
    await more.first().click();
    // Wait for the swap to add rows, then for every row to carry its labels.
    await page.waitForFunction((n) => document.querySelectorAll('.table.stack tbody tr').length > n, rows);
    const labelled = await page.waitForFunction(
      () => document.querySelectorAll('.table.stack tbody tr:not([data-labelled])').length === 0, null, { timeout: 5000 },
    ).then(() => true, () => false);
    check(labelled, 'phone: rows swapped into a table carry no labels');
  } else {
    console.log('note: the fakes have no second page of transactions; swapped rows not checked');
  }
  await ctx.close();
}

// phoneMenu checks that the navigation is folded away on a phone and the menu button opens it.
async function phoneMenu(browser) {
  const ctx = await context(browser, { viewport: { width: 390, height: 844 }, isMobile: true, hasTouch: true }, true);
  const page = await ctx.newPage();
  await page.goto(base + '/', { waitUntil: 'networkidle' });
  check(!(await page.isVisible('nav[aria-label="Main"]')), 'phone: navigation shown before the menu opens');
  await page.click('.menu-toggle');
  check(await page.isVisible('nav[aria-label="Main"] a[href="/settings"]'), 'phone: menu button does not open the navigation');
  check(await page.isVisible('nav[aria-label="Main"] a[href="/inbox"] .pill-gold'), 'phone: the menu shows no Inbox with its open count');
  check((await page.getAttribute('.menu-toggle', 'aria-expanded')) === 'true', 'phone: aria-expanded not true when open');
  await page.screenshot({ path: path.join(out, 'phone-light-menu-open.png') });
  await ctx.close();
}

// removedRedirect checks at phone width that each check page D-192 removed lands on the Inbox, which neither
// scrolls sideways nor hides its open items' forms, and that an account's banner links its own items there.
async function removedRedirect(browser) {
  const ctx = await context(browser, { viewport: { width: 360, height: 780 }, isMobile: true, hasTouch: true }, true);
  const page = await ctx.newPage();
  for (const target of removedPages) {
    const response = await page.goto(base + target, { waitUntil: 'networkidle' });
    check(new URL(page.url()).pathname === '/inbox', `phone: ${target} lands on ${page.url()}, not the Inbox`);
    check(response && response.status() === 200, `phone: ${target} ends with status ${response && response.status()}`);
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
    check(overflow <= 0, `phone: the Inbox from ${target} scrolls ${overflow} px sideways`);
  }
  for (const form of ['/inbox/tickers/confirm', '/inbox/retry-sync', '/accounts/bind', '/inbox/price-checks/acknowledge', '/inbox/proposals/apply', '/inbox/proposals/dismiss']) {
    check(await page.locator(`form[action="${form}"]`).count() > 0, `phone: the Inbox has no ${form} form`);
  }
  // The maintainer's proposal card (D-204): the figures behind the change are in the page and the table fits the phone.
  await page.goto(base + '/inbox', { waitUntil: 'networkidle' });
  check((await page.textContent('#item-70')).includes('63.1%'), "phone: the proposal's card shows no current weight");
  check(await page.locator('#item-70 form[action="/inbox/proposals/apply"] button').isVisible(), 'phone: the proposal has no visible Apply button');
  const proposalOverflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
  check(proposalOverflow <= 0, `phone: the proposal's card scrolls ${proposalOverflow} px sideways`);
  await page.screenshot({ path: path.join(out, 'phone360-light-inbox-proposal.png'), fullPage: true });
  // The model portfolio's page: the maintainer's latest note and the owner's Ask button.
  await page.goto(base + '/model', { waitUntil: 'networkidle' });
  check(await page.isVisible('#maintainer-note'), "phone: the model portfolio's page shows no maintainer note");
  check(await page.locator('form[action="/model/maintainer/ask"] button').isVisible(), 'phone: the owner has no Ask the maintainer button');
  const modelOverflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
  check(modelOverflow <= 0, `phone: the model portfolio's page scrolls ${modelOverflow} px sideways`);
  await page.screenshot({ path: path.join(out, 'phone360-light-model.png'), fullPage: true });
  await page.goto(base + '/accounts/acc-synthetic-1', { waitUntil: 'networkidle' });
  check(await page.isVisible('.banner a[href^="/inbox#item-"]'), "phone: the account's banner doesn't link its items");
  await page.screenshot({ path: path.join(out, 'phone360-light-account-banner.png') });
  await ctx.close();
}

// askBox checks the overview's Ask box at phone width (D-194): "/" focuses it, a suggestion chip and a typed command
// are answered in place as cards with an Open link, a question it doesn't understand gets the commands it does, the
// chart card switches to the performance, and none of it scrolls sideways; then the Inbox's side column of Ask
// suggestions shows and links to the overview.
async function askBox(browser) {
  const ctx = await context(browser, { viewport: { width: 360, height: 780 }, isMobile: true, hasTouch: true }, true);
  const page = await ctx.newPage();
  await page.goto(base + '/', { waitUntil: 'networkidle' });
  await page.keyboard.press('/');
  check(await page.evaluate(() => document.activeElement && document.activeElement.id === 'ask-q'), 'phone: "/" does not focus the Ask box');
  check((await page.textContent('#ask-help')).includes('no AI model'), 'phone: the Ask box does not say it holds no AI model');
  await page.click('.chips .chip >> nth=0');
  await page.waitForSelector('#answer .answer .open', { timeout: 5000 });
  await page.screenshot({ path: path.join(out, 'phone360-light-ask-chip.png'), fullPage: true });
  for (const [question, expected] of [['allocation by currency', 'By currency'], ['why is xtb failing', 'the latest with the error class timeout'], ['buy more bonds', "can't answer that yet"]]) {
    await page.fill('#ask-q', question);
    await page.click('.ask-form button[type="submit"]');
    const answered = await page.waitForFunction(
      (want) => document.querySelector('#answer .answer') && document.querySelector('#answer').textContent.includes(want), expected, { timeout: 5000 },
    ).then(() => true, () => false);
    check(answered, `phone: the Ask box does not answer "${question}" with "${expected}"`);
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
    check(overflow <= 0, `phone: the answer to "${question}" scrolls ${overflow} px sideways`);
    await page.screenshot({ path: path.join(out, `phone360-light-ask-${question.replace(/\W+/g, '-')}.png`), fullPage: true });
  }
  check(new URL(page.url()).search === '', 'phone: an answer in place changed the address');
  await page.click('#over-time nav a:has-text("Performance")');
  await page.waitForSelector('#over-time #history-title', { timeout: 5000 });
  await page.goto(base + '/inbox', { waitUntil: 'networkidle' });
  check(await page.isVisible('.ask-about .chip'), 'phone: the Inbox shows no Ask suggestions');
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
  check(overflow <= 0, `phone: the Inbox with its Ask column scrolls ${overflow} px sideways`);
  await page.screenshot({ path: path.join(out, 'phone360-light-inbox-ask.png'), fullPage: true });
  await ctx.close();
}

// askModelBox checks the Ask box with a model (D-203) at phone width, in light and dark: the box says a question beyond its
// commands goes to the model; the answer shows the model's text and the card it read; a refusal shows the box's commands as
// chips and a clarifying answer its candidates as choices, each of which the box answers itself at once; a model that may not
// receive the question's data tier (T0) is refused with nothing sent, and the page says so; a command still answers as before;
// and none of it scrolls sideways. The model is the fakes' (browserAskModel); it is taken away again at the end.
async function askModelBox(browser) {
  for (const scheme of ['light', 'dark']) {
    const ctx = await context(browser, { viewport: { width: 360, height: 780 }, colorScheme: scheme, isMobile: true, hasTouch: true }, true);
    const page = await ctx.newPage();
    const ask = async (question, selector) => {
      // Each of these checks reads one answer on its own: a new conversation first (the conversation itself is askConversation's).
      if (await page.isVisible('#ask-new')) { await page.click('#ask-new'); }
      await page.fill('#ask-q', question);
      await page.click('.ask-form button[type="submit"]');
      await page.waitForSelector(selector, { timeout: 5000 });
      const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
      check(overflow <= 0, `phone ${scheme}: the answer to "${question}" scrolls ${overflow} px sideways`);
    };
    await page.goto(base + '/test/ask-model?tiers=T0,T2', { waitUntil: 'networkidle' });
    check((await page.textContent('#ask-help')).includes('goes to the model'), `phone ${scheme}: the Ask box does not say where a question goes`);
    await ask('how diversified am I', '#answer .used-card');
    const text = await page.textContent('#answer .model-text');
    check(text.includes('Most of it is listed.') && text.includes('The rest is cash.'), `phone ${scheme}: the model's text is not shown`);
    check((await page.textContent('#answer .used-card')).includes('By asset class'), `phone ${scheme}: the card the model read is not shown`);
    // D-222: a model's answer says who answered, that it can be wrong, and links to the eval's results.
    const note = await page.textContent('#answer .ask-note');
    check(note.includes('Answered by') && note.includes('used 1 card') && ((await page.textContent('#answer')).match(/Answered by/g) || []).length === 1 && note.includes('AI can be wrong; check the cards. Not investment advice.') && note.includes('How models did in our evaluation'),
      `phone ${scheme}: a model's answer does not show its name, the disclaimer and the link to the evaluation`);
    const evalHref = await page.getAttribute('#answer .ask-note a.ask-eval-link', 'href');
    check(evalHref === 'https://openfief.dev/docs/reference/ask-eval/', `phone ${scheme}: the evaluation link is ${evalHref}`);
    await page.screenshot({ path: path.join(out, `phone360-${scheme}-ask-model.png`), fullPage: true });
    await ask('allocation by currency', '#answer:has-text("By currency")');
    check((await page.locator('#answer .ask-note').count()) === 0, `phone ${scheme}: a command's answer shows the model note`);
    check((await page.textContent('#answer')).includes('no AI model') && (await page.locator('#answer .used-card').count()) === 0,
      `phone ${scheme}: a command is not answered by the box itself`);
    // A refusal: the model's words, and the box's own four commands as chips (D-194).
    await ask('sell everything', '#answer .ask-suggestions .chip');
    const refusal = await page.textContent('#answer');
    check(refusal.includes("I can only read, so I can't sell anything.") && refusal.includes('From ') && !refusal.includes("it can't do that") && (await page.locator('#answer .ask-suggestions .chip').count()) === 4
      && (await page.locator('#answer .ask-choices').count()) === 0 && (await page.locator('#answer .used-card').count()) === 0,
      `phone ${scheme}: a refusal does not show the model's words and the box's four command chips`);
    check((await page.locator('#answer .ask-suggestions .chip').first().boundingBox()).height >= 44, `phone ${scheme}: a command chip is under 44 px tall`);
    await page.screenshot({ path: path.join(out, `phone360-${scheme}-ask-model-refuse.png`), fullPage: true });
    await page.click('#answer .ask-suggestions .chip:has-text("Allocation by currency")');
    await page.waitForSelector('#answer:has-text("no AI model")', { timeout: 5000 });
    check((await page.textContent('#answer')).includes('By currency'), `phone ${scheme}: a command chip of a refusal is not answered by the box itself`);
    // A clarifying answer: the model's question, and its candidates as choices that ask the box's own show command.
    await ask('i mean the fund', '#answer .ask-choices .chip');
    const clarify = await page.textContent('#answer');
    check(clarify.includes('Which one do you mean?') && !clarify.includes('it asks which you mean') && (await page.locator('#answer .ask-choices .chip').count()) === 2
      && (await page.locator('#answer .ask-suggestions').count()) === 0,
      `phone ${scheme}: a clarifying answer does not show its question and two choices`);
    await page.screenshot({ path: path.join(out, `phone360-${scheme}-ask-model-clarify.png`), fullPage: true });
    await page.click('#answer .ask-choices .chip:has-text("Synthetic Fund")');
    await page.waitForSelector('#answer:has-text("no AI model")', { timeout: 5000 });
    check((await page.textContent('#answer .conversation:last-child')).includes('Synthetic Fund') && (await page.locator('#answer .conversation:last-child .ask-choices').count()) === 0,
      `phone ${scheme}: a choice of a clarifying answer is not answered by the box itself`);
    await page.goto(base + '/test/ask-model?tiers=T2', { waitUntil: 'networkidle' });
    await ask('how diversified am I', '#answer .answer-title');
    check((await page.textContent('#answer .answer-title')).includes('No model may see this question') && (await page.textContent('#answer')).includes('Nothing was sent')
      && (await page.locator('#answer .used-card').count()) === 0,
      `phone ${scheme}: the refusal of a question no model may receive is not shown, or a card is drawn anyway`);
    await page.screenshot({ path: path.join(out, `phone360-${scheme}-ask-model-refused.png`), fullPage: true });
    await page.goto(base + '/test/ask-model?tiers=off', { waitUntil: 'networkidle' });
    check((await page.textContent('#ask-help')).includes('no AI model'), `phone ${scheme}: the Ask box does not go back to no model`);
    await ctx.close();
  }
}

// askConversation checks the Ask box as a conversation (D-224) at 360 and 390 px: the Ask button sits on the field's row (inside it, on
// the right) and the page never scrolls sideways; an answer is added to a thread instead of replacing the last; a follow-up sends the
// earlier turns with the question, in the body of a POST (never in the URL), and a command inside the conversation still answers
// itself and joins it; "New conversation" clears the thread and the next question sends no history; and nothing is written to
// localStorage, sessionStorage or cookies by any of it. The fakes' model is the same as askModelBox's.
async function askConversation(browser) {
  for (const width of [360, 390]) {
    const ctx = await context(browser, { viewport: { width, height: 800 }, isMobile: true, hasTouch: true }, true);
    const page = await ctx.newPage();
    const asks = []; // the form fields of the box's requests, in order
    const urls = [];
    page.on('request', (r) => {
      if (new URL(r.url()).pathname === '/ask') { urls.push(r.url()); asks.push(new URLSearchParams(r.postData() || '')); }
    });
    await page.goto(base + '/test/ask-model?tiers=T0,T2', { waitUntil: 'networkidle' });
    // Storage is watched from here on, with every write counted (the page's own scripts run in this document).
    await page.evaluate(() => {
      window.__writes = 0;
      for (const name of ['setItem', 'removeItem', 'clear']) {
        const original = Storage.prototype[name];
        Storage.prototype[name] = function (...args) { window.__writes++; return original.apply(this, args); };
      }
      const cookie = Object.getOwnPropertyDescriptor(Document.prototype, 'cookie');
      Object.defineProperty(document, 'cookie', { get() { return cookie.get.call(this); }, set(v) { window.__writes++; cookie.set.call(this, v); } });
    });
    const before = await page.evaluate(() => ({ local: localStorage.length, session: sessionStorage.length, cookie: document.cookie }));
    const ask = async (q) => {
      await page.fill('#ask-q', q);
      const turns = await page.locator('#answer .conversation').count();
      await page.click('.ask-form button[type="submit"]');
      await page.waitForFunction((n) => document.querySelectorAll('#answer .conversation').length > n, turns, { timeout: 5000 });
    };
    // The Ask button is on the field's row, inside it, at every width, and the page does not scroll sideways.
    const geometry = async (label) => {
      const { f, i, b } = await page.evaluate(() => ({
        f: document.querySelector('.ask-field').getBoundingClientRect().toJSON(),
        i: document.querySelector('#ask-q').getBoundingClientRect().toJSON(),
        b: document.querySelector('.ask-form button[type="submit"]').getBoundingClientRect().toJSON(),
      }));
      const sameRow = Math.abs((b.top + b.height / 2) - (i.top + i.height / 2)) < 4 && b.top >= f.top - 1 && b.bottom <= f.bottom + 1;
      check(sameRow && b.left >= i.right - 1 && b.right <= f.right + 1, `conversation ${width}px ${label}: the Ask button is not on the field's row, inside it on the right`);
      check(b.width >= 44 && b.height >= 44 && i.width >= 120, `conversation ${width}px ${label}: the button is under 44 px or the field under 120 px (${b.width}x${b.height}, ${i.width})`);
      check((await sideways(page)) <= 0, `conversation ${width}px ${label}: the page scrolls sideways`);
    };
    check((await page.getAttribute('.ask-form button[type="submit"]', 'aria-label')) === 'Ask', `conversation ${width}px: the Ask button has no accessible label`);
    check(await page.isHidden('#ask-new'), `conversation ${width}px: New conversation shows with nothing to clear`);
    await geometry('at rest');
    await ask('how diversified am I');
    check(asks.length === 1 && !asks[0].has('history'), `conversation ${width}px: the first question sent a history: ${asks[0]}`);
    check(await page.isVisible('#ask-new') && (await page.textContent('#ask-new')) === 'New conversation', `conversation ${width}px: New conversation does not show after an answer`);
    await geometry('after an answer');
    // A follow-up: the earlier question and answer go with it, in the body.
    await ask('and by currency');
    const history = JSON.parse(asks[1].get('history') || 'null');
    check(Array.isArray(history) && history.length === 1 && history[0].q === 'how diversified am I' && history[0].a.includes('Most of it is listed.') && history[0].c.length === 1,
      `conversation ${width}px: the follow-up's history is ${asks[1].get('history')}`);
    check(urls.every((u) => !u.includes('?') && !u.includes('diversified')), `conversation ${width}px: a question or history was in a URL: ${urls}`);
    check((await page.locator('#answer .conversation').count()) === 2 && (await page.locator('#answer .bubble').count()) === 2, `conversation ${width}px: the thread does not hold both turns`);
    check((await page.locator('#answer .ask-note').count()) === 2, `conversation ${width}px: each answer does not carry its own foot note`);
    // A command inside the conversation answers itself, and joins the thread and the history.
    await ask('allocation by currency');
    check((await page.textContent('#answer .conversation:last-child')).includes('no AI model') && asks[2].has('history'), `conversation ${width}px: a command inside the conversation is not answered by the box itself`);
    await ask('and one more');
    const third = JSON.parse(asks[3].get('history'));
    check(third.length === 3 && third[2].q === 'allocation by currency', `conversation ${width}px: the command's turn is not in the next history: ${asks[3].get('history')}`);
    await geometry('in a conversation');
    await page.screenshot({ path: path.join(out, `phone${width}-light-ask-conversation.png`), fullPage: true });
    // New conversation clears the thread and what the next question carries.
    await page.click('#ask-new');
    check((await page.locator('#answer .conversation').count()) === 0 && await page.isHidden('#ask-new'), `conversation ${width}px: New conversation did not clear the thread`);
    await ask('how diversified am I');
    check(!asks[asks.length - 1].has('history'), `conversation ${width}px: a question after New conversation still sent a history`);
    // Nothing was stored.
    const after = await page.evaluate(() => ({ local: localStorage.length, session: sessionStorage.length, cookie: document.cookie, writes: window.__writes }));
    check(after.local === before.local && after.session === before.session && after.cookie === before.cookie && after.writes === 0,
      `conversation ${width}px: the conversation wrote to storage: ${JSON.stringify({ before, after })}`);
    check((await sideways(page)) <= 0, `conversation ${width}px: the page scrolls sideways`);
    await ctx.close();
  }
}

// opinionsAndTheses checks D-225 and D-229 at 360 and 390 px, over the fakes: the owner turns opinions on, asks the Ask box for a thesis,
// saves the card's draft in place, and finds it on the Theses page with a version history that an edit extends.
async function opinionsAndTheses(browser) {
  for (const width of [360, 390]) {
    const ctx = await context(browser, { viewport: { width, height: 800 }, isMobile: true, hasTouch: true }, true);
    const page = await ctx.newPage();
    const label = `opinions ${width}px`;
    // Settings: opinions are off, and turning them on names the tiers they use.
    await page.goto(base + '/settings/models', { waitUntil: 'networkidle' });
    let body = await page.textContent('body');
    check(body.includes('Opinions in the Ask box') && body.includes('Turn opinions on') && !body.includes('Turn opinions off'), `${label}: the Models page does not offer opinions off`);
    check(await sideways(page) <= 0, `${label}: the Models page scrolls sideways`);
    await Promise.all([page.waitForNavigation({ waitUntil: 'networkidle' }), page.click('form[action="/settings/models/opinions"] button[type="submit"]')]);
    body = await page.textContent('body');
    check(body.includes('Opinions are on. The Ask box sends your question and the cards it reads (T0), prices (T2) and a suggested thesis (T1) to its model')
      && body.includes('Turn opinions off'), `${label}: turning opinions on does not name the tiers`);
    check(await sideways(page) <= 0, `${label}: the Models page scrolls sideways with opinions on`);
    await page.screenshot({ path: path.join(out, `phone${width}-light-opinions-on.png`), fullPage: true });
    await Promise.all([page.waitForNavigation({ waitUntil: 'networkidle' }), page.click('form[action="/settings/models/opinions"] button[type="submit"]')]);
    check((await page.textContent('body')).includes('Opinions are off.'), `${label}: opinions did not turn off again`);

    // The Ask box: a thesis answer is a card with its save button, and saving keeps the conversation.
    await page.goto(base + '/test/ask-model?tiers=T0,T1,T2&opinions=1', { waitUntil: 'networkidle' });
    await page.fill('#ask-q', 'suggest a thesis on the fund');
    await page.click('.ask-form button[type="submit"]');
    await page.waitForSelector('#answer .thesis-card', { timeout: 5000 });
    const card = await page.textContent('#answer .thesis-card');
    check(card.includes('Synthetic Fund keeps compounding') && card.includes('Wrong if') && card.includes('not investment advice') && card.includes('no lease size'), `${label}: the thesis card lacks its parts: ${card}`);
    check((await page.textContent('#answer .ask-note')).includes("AI model's opinion") && (await page.textContent('#answer .ask-note')).includes('Not investment advice. This is'), `${label}: the answer's note does not say it is an opinion and not advice`);
    check((await page.locator('#answer .thesis-card form button[type="submit"]').textContent()).trim() === 'Save as draft thesis', `${label}: no Save as draft thesis button`);
    check((await page.locator('#answer .thesis-card button').count()) === 1 && !(await page.textContent('#answer')).match(/Start an agent|Spawn|lease it/i), `${label}: the card has a button beyond saving, or offers an agent`);
    const box = await page.locator('#answer .thesis-card form button[type="submit"]').boundingBox();
    check(box && box.height >= 44, `${label}: the save button is under 44 px: ${box && box.height}`);
    check(await sideways(page) <= 0, `${label}: the thesis card scrolls the page sideways`);
    await page.screenshot({ path: path.join(out, `phone${width}-light-thesis-card.png`), fullPage: true });
    const url = page.url();
    await page.click('#answer .thesis-card form button[type="submit"]');
    await page.waitForSelector('#answer .thesis-saved', { timeout: 5000 });
    const saved = await page.textContent('#answer .thesis-saved');
    check(saved.includes('Saved as a draft thesis.') && saved.includes('Open it on the Theses page'), `${label}: saving did not say it saved: ${saved}`);
    check(page.url() === url && (await page.locator('#answer .conversation').count()) === 1 && (await page.locator('#answer .bubble').count()) === 1, `${label}: saving left the conversation`);
    const href = await page.getAttribute('#answer .thesis-saved a', 'href');
    check(/^\/settings\/theses\/[0-9a-f]{16}$/.test(href || ''), `${label}: the saved draft's link is ${href}`);

    // The Theses page lists the drafts, and a draft's page shows its versions.
    await page.goto(base + '/settings/theses', { waitUntil: 'networkidle' });
    const rows = await page.locator('.theses > li').count();
    check(rows >= 2 && (await page.textContent('.theses')).includes('Synthetic Fund keeps compounding'), `${label}: the Theses page lists ${rows} drafts without the saved one`);
    check(await page.locator('nav[aria-label="Settings"] a[href="/settings/theses"][aria-current="page"]').count() === 1, `${label}: the settings navigation does not mark Theses`);
    check(await sideways(page) <= 0, `${label}: the Theses page scrolls sideways`);
    await page.screenshot({ path: path.join(out, `phone${width}-light-theses-list.png`), fullPage: true });
    await page.goto(base + '/settings/theses/0000000000000001', { waitUntil: 'networkidle' });
    body = await page.textContent('body');
    check(body.includes('Version 2 (current)') && body.includes('Version 1 ·') && body.includes('Propose a fief on this thesis'), `${label}: the draft's page lacks its versions or the link that proposes a fief`);
    check(await page.locator('.versions details').count() === 2 && await page.locator('.versions details[open]').count() === 1, `${label}: the history is not two folds with the current one open`);
    check(await sideways(page) <= 0, `${label}: a draft's page scrolls sideways`);
    await page.screenshot({ path: path.join(out, `phone${width}-light-thesis-page.png`), fullPage: true });
    // The draft the card saved takes an edit: a second version, and the first stays.
    await page.goto(base + href, { waitUntil: 'networkidle' });
    check((await page.textContent('body')).includes('Version 1 (current)'), `${label}: the saved draft is not at version 1`);
    await page.fill('#thesis-statement', `An edit at ${width} px: the fund keeps compounding.`);
    await Promise.all([page.waitForNavigation({ waitUntil: 'networkidle' }), page.click('form.thesis-form button[type="submit"]')]);
    body = await page.textContent('body');
    check(body.includes('Saved as version 2.') && body.includes(`An edit at ${width} px`) && body.includes('Version 2 (current)') && body.includes('Version 1 ·')
      && body.includes('Synthetic Fund keeps compounding at the pace'), `${label}: an edit did not add version 2 and keep the first: ${body.slice(0, 200)}`);
    check(await sideways(page) <= 0, `${label}: the edited draft's page scrolls sideways`);
    await ctx.close();
  }
  // A viewer has no Theses link, and the page is refused them (D-229: the owner's alone).
  for (const width of [360, 390]) {
    const ctx = await browser.newContext({ viewport: { width, height: 800 }, isMobile: true, hasTouch: true });
    const page = await ctx.newPage();
    await page.goto(base + '/test/sign-in-viewer');
    await page.goto(base + '/sleeves', { waitUntil: 'networkidle' });
    check(await page.locator('a[href="/settings/theses"]').count() === 0, `opinions ${width}px: a viewer's pages link to the Theses page`);
    for (const target of ['/settings/theses', '/settings/theses/0000000000000001']) {
      const response = await page.goto(base + target, { waitUntil: 'networkidle' });
      check(response && response.status() === 403 && !(await page.textContent('body')).includes('compounding'), `opinions ${width}px: a viewer got ${response && response.status()} on ${target}`);
    }
    await ctx.close();
  }
}

// The widget's script, as Cloudflare would serve it, for the page to load where the check's script is allowed. It models the part of
// Turnstile's explicit API the page uses: render(container, options) returns a widget id and runs nothing (the page renders with
// execution "execute"), execute(id) starts the challenge, reset(id) and remove(id) clear or drop the widget. A token is "ok-browser-N",
// which the fake Cloudflare accepts once, put in a hidden field inside the container as the real widget does and passed to the
// options' callback. window.__fakeTurnstileMode, set before the page's scripts run, says what execute() does: "auto" makes a
// token at once, "manual" does nothing until the test calls succeed(), and "click" first calls the before-interactive callback,
// as Cloudflare does when it needs a click. The test reads what the page did through window.__fakeTurnstile (renders, executes,
// resets, removes) and plays Cloudflare through succeed(), fail(code), expire() and unsupported(), the last three returning what
// the page's callback returned.
const fakeTurnstileScript = `(function () {
  var mode = window.__fakeTurnstileMode || 'auto';
  var n = window.__fakeTurnstileSeed || 0; // a token is good once, so each page's tokens start where no other page's did
  var widgets = [];
  var renders = []; // what turnstile.render was called with, for the test to read
  var executes = 0, resets = 0, removes = 0;
  function current() { return widgets[widgets.length - 1]; }
  function call(name, argument) {
    var w = current();
    var given = w && w.options[name];
    return typeof given === 'function' ? given(argument) : undefined;
  }
  function succeed() {
    var w = current();
    if (!w) { return; }
    var input = w.div.querySelector('input[name="cf-turnstile-response"]');
    if (!input) {
      input = document.createElement('input');
      input.type = 'hidden';
      input.name = 'cf-turnstile-response';
      w.div.appendChild(input);
    }
    n += 1;
    input.value = 'ok-browser-' + n;
    call('callback', input.value);
  }
  window.turnstile = {
    render: function (div, options) {
      renders.push({ sitekey: options.sitekey, appearance: options.appearance, execution: options.execution, retry: options.retry,
        callbacks: Object.keys(options).filter(function (k) { return typeof options[k] === 'function'; }).sort() });
      widgets.push({ div: div, options: options });
      return 'fake-widget-' + renders.length;
    },
    execute: function () {
      executes += 1;
      if (mode === 'auto') { Promise.resolve().then(succeed); }
      if (mode === 'click') { call('before-interactive-callback'); }
    },
    reset: function () {
      resets += 1;
      var w = current();
      var input = w && w.div.querySelector('input[name="cf-turnstile-response"]');
      if (input) { input.value = ''; }
    },
    remove: function () {
      removes += 1;
      var w = widgets.pop();
      var input = w && w.div.querySelector('input[name="cf-turnstile-response"]');
      if (input) { input.remove(); }
    }
  };
  window.__fakeTurnstile = {
    renders: function () { return renders; },
    executes: function () { return executes; },
    resets: function () { return resets; },
    removes: function () { return removes; },
    succeed: succeed,
    fail: function (code) { return call('error-callback', code); },
    expire: function () { return call('expired-callback'); },
    unsupported: function () { return call('unsupported-callback'); }
  };
})();`;

let nextSeed = 0; // the fake Cloudflare takes each token once, so every page after the first makes its own range
let nextFreshSeed = 10000; // an auto page that is not the first (options.fresh) starts in a range of its own
const checkingText = 'Checking you\'re a person…';

// turnstileContext opens a signed-in page on the Turnstile UI with the fake widget in the given mode (and a fake clock when asked), counting
// the requests the Ask box makes and noting whether the no-token card was ever drawn.
async function turnstileContext(browser, mode, options = {}) {
  const ctx = await browser.newContext({ viewport: { width: options.width || 360, height: 780 }, colorScheme: 'light', isMobile: true, hasTouch: true });
  const seed = options.fresh ? (nextFreshSeed += 1000) : mode === 'auto' ? 0 : (nextSeed += 100);
  await ctx.addInitScript(([m, sd]) => {
    window.__fakeTurnstileMode = m;
    window.__fakeTurnstileSeed = sd;
    new MutationObserver(() => {
      const a = document.getElementById('answer');
      if (a && a.textContent.includes('A check comes before the model answers')) { window.__sawNoTokenCard = true; }
    }).observe(document, { childList: true, subtree: true, characterData: true });
  }, [mode, seed]);
  if (options.block) {
    await ctx.route('https://challenges.cloudflare.com/**', (route) => route.abort());
  } else {
    await ctx.route('https://challenges.cloudflare.com/**', (route) => route.fulfill({ status: 200, contentType: 'text/javascript', body: fakeTurnstileScript }));
  }
  if (options.clock) {
    await ctx.clock.install();
  }
  const page = await ctx.newPage();
  const asks = []; // the form fields of the box's requests (POSTs to /ask, D-224), in order
  const posts = []; // the bodies of the page's reports about itself (D-227)
  page.on('request', (r) => {
    if (r.method() === 'POST' && new URL(r.url()).pathname === '/ask') { asks.push(new URLSearchParams(r.postData() || '')); }
    if (r.method() === 'POST' && r.url().endsWith('/client-events')) { posts.push(r.postData() || ''); }
  });
  await page.goto(turnstileBase + '/test/sign-in');
  await page.goto(turnstileBase + '/test/ask-model?tiers=T0,T2', { waitUntil: 'networkidle' });
  const fake = (what) => page.evaluate((w) => (w === 'renders' ? window.__fakeTurnstile.renders() : window.__fakeTurnstile[w]()), what);
  const submit = async (q) => {
    await page.fill('#ask-q', q);
    await page.click('.ask-form button[type="submit"]');
  };
  return { ctx, page, asks, posts, fake, submit };
}

// turnstileBox checks the Ask box with Turnstile in front of its model (D-208), checked on demand: the page's policy allows Cloudflare's
// script and frame and no other outside host; the widget is not rendered, let alone executed, while the person only reads, types or asks
// a command; a question to the model goes without a token first, is told a check is needed (and the no-token card is never drawn), runs
// the check, and goes again with the token, the same question, and is answered; the token is not kept (the form never holds one) and
// nothing is checked again after the answer, only when the next model question needs it; and the console holds no policy violation.
async function turnstileBox(browser) {
  const { ctx, page, asks, fake, submit } = await turnstileContext(browser, 'auto');
  const violations = [];
  page.on('console', (message) => {
    if (message.text().includes('Content Security Policy')) { violations.push(message.text()); }
  });
  const response = await page.goto(turnstileBase + '/test/ask-model?tiers=T0,T2', { waitUntil: 'networkidle' });
  const policy = response.headers()['content-security-policy'] || '';
  check(policy.includes('script-src \'self\' https://challenges.cloudflare.com') && policy.includes('frame-src https://challenges.cloudflare.com')
    && (policy.match(/https:\/\//g) || []).length === 2 && !policy.includes('unsafe'), `turnstile: the page's policy is ${policy}`);
  check((await page.locator('.ask-box .ask-check[data-sitekey]').count()) === 1 && (await page.locator('.cf-turnstile').count()) === 0,
    'turnstile: the page has no container for an explicit widget, or it renders one by itself');
  check((await page.locator('#ask-check-status').count()) === 0, 'turnstile: the page still has a status line for the check');
  check((await page.locator('.ask-form input[name="cf-turnstile-response"]').count()) === 0, 'turnstile: the form holds a token field before any check');
  check((await page.getAttribute('script[src*="challenges.cloudflare.com"]', 'src')).endsWith('?render=explicit'), 'turnstile: the widget script is not loaded for explicit render');
  await page.waitForTimeout(1000);
  check((await fake('renders')).length === 0 && (await fake('executes')) === 0, 'turnstile: the widget was rendered or run before any question needed it');
  // A command is answered at once, with no check.
  await submit('what needs me');
  await page.waitForSelector('#answer:has-text("no AI model")', { timeout: 5000 });
  check(asks.length === 1 && !asks[0].has('cf-turnstile-response') && (await fake('executes')) === 0, `turnstile: a command asked ${asks.length} times or ran the check`);
  // A model question: no token first, then the check, then the same question with its token.
  const question = 'how diversified am I';
  await submit(question);
  await page.waitForSelector('#answer .used-card', { timeout: 5000 });
  check(asks.length === 3 && !asks[1].has('cf-turnstile-response') && asks[1].get('q') === question, `turnstile: the question did not go first without a token (${asks.length} requests)`);
  check(asks[2].get('q') === question && asks[2].get('cf-turnstile-response') === 'ok-browser-1' && asks[2].get('ask-check-path') === 'invisible',
    `turnstile: the question did not go again with its token: ${asks[2]}`);
  const rendered = await fake('renders');
  check(rendered.length === 1 && rendered[0].appearance === 'interaction-only' && rendered[0].execution === 'execute' && rendered[0].sitekey.length > 0
    && rendered[0].callbacks.join() === 'before-interactive-callback,callback,error-callback,expired-callback,unsupported-callback',
  `turnstile: the widget was rendered as ${JSON.stringify(rendered)}`);
  check((await fake('executes')) === 1, 'turnstile: the check did not run exactly once for the question');
  check(!(await page.evaluate(() => window.__sawNoTokenCard === true)), 'turnstile: the no-token card was drawn on the way');
  const text = await page.textContent('#answer');
  check((text.match(/Answered by/g) || []).length === 1 && text.includes('AI can be wrong; check the cards. Not investment advice.'),
    'turnstile: the answer does not say who answered exactly once');
  check((await page.locator('.ask-form input[name="cf-turnstile-response"]').count()) === 0, 'turnstile: the form holds a token after the check');
  check(await page.isHidden('#ask-pending') && await page.isEnabled('.ask-form button[type="submit"]'), 'turnstile: after the answer the progress shows or the button is disabled');
  // Nothing is checked again by itself: no reset, no second execute, however long the person reads.
  await page.waitForTimeout(2000);
  check((await fake('executes')) === 1 && (await fake('resets')) === 0 && (await fake('renders')).length === 1, 'turnstile: the check ran again after the answer');
  await page.screenshot({ path: path.join(out, 'phone360-light-ask-turnstile.png'), fullPage: true });
  // The check left a pass (D-208): a signed cookie the page cannot read, for the Ask box's own request. A second model question within
  // the window goes once, with no token, is answered, and does not run the check: execute() is not called again.
  await submit('how diversified am I really');
  await page.waitForSelector('#answer .bubble:has-text("how diversified am I really")', { timeout: 5000 });
  await page.waitForSelector('#answer .used-card', { timeout: 5000 });
  check(asks.length === 4 && !asks[3].has('cf-turnstile-response') && asks[3].get('q') === 'how diversified am I really'
    && (await fake('executes')) === 1 && (await fake('resets')) === 0 && (await fake('renders')).length === 1,
  `turnstile: the second question within the pass's window made a check or went twice (${asks.length} requests, ${await fake('executes')} runs)`);
  const passes = (await ctx.cookies()).filter((c) => c.name === '__Secure-openfief_ask_pass');
  check(passes.length === 1 && passes[0].httpOnly && passes[0].secure && passes[0].sameSite === 'Strict' && passes[0].path === '/ask',
    `turnstile: the pass cookie is ${JSON.stringify(passes.map((c) => ({ ...c, value: '…' })))}`);
  check(passes.length === 1 && /^v1\.\d+\.\d+\.[A-Za-z0-9_-]+$/.test(passes[0].value) && !passes[0].value.includes('session'),
    'turnstile: the pass cookie holds more than the version, two times and the MAC');
  check(!(await page.evaluate(() => document.cookie)).includes('ask_pass'), 'turnstile: a script can read the pass cookie');
  // After the window (half an hour from the last model question, by the UI's test clock) the pass is refused and the check runs again, once.
  await ctx.request.get(turnstileBase + '/test/advance-clock?minutes=31');
  await submit('how diversified am I now');
  await page.waitForSelector('#answer .bubble:has-text("how diversified am I now")', { timeout: 5000 });
  await page.waitForSelector('#answer .used-card', { timeout: 5000 });
  check(asks.length === 6 && !asks[4].has('cf-turnstile-response') && asks[5].get('cf-turnstile-response') === 'ok-browser-2'
    && (await fake('executes')) === 2 && (await fake('resets')) === 1,
  `turnstile: after the pass expired the question did not make one new check (${asks.length} requests, ${await fake('executes')} runs)`);
  const overflow = await sideways(page);
  check(overflow <= 0, `turnstile: the answer scrolls ${overflow} px sideways at 360 px`);
  check(violations.length === 0, `turnstile: the console holds policy violations: ${violations.join('; ')}`);
  await ctx.close();
}

// turnstilePassCap checks the pass's hard cap (D-208): a visitor who keeps asking is not checked again for 2 hours from the check, however
// often the window is renewed (the UI's test clock moves in steps of 25 minutes, each a question that renews the half hour), and the question
// after that, with the last one 21 minutes behind it, runs the check again.
async function turnstilePassCap(browser) {
  const { ctx, page, asks, fake, submit } = await turnstileContext(browser, 'auto', { fresh: true });
  const ask = async (q) => {
    await submit(q);
    await page.waitForSelector(`#answer .bubble:has-text("${q}")`, { timeout: 5000 });
  };
  await ask('cap check zero');
  check((await fake('executes')) === 1 && asks.length === 2, `turnstile cap: the first question made ${await fake('executes')} checks in ${asks.length} requests`);
  for (const [i, minutes] of [1, 2, 3, 4].map((n) => [n, 25])) {
    await ctx.request.get(turnstileBase + `/test/advance-clock?minutes=${minutes}`);
    await ask(`cap check ${i}`);
  }
  check((await fake('executes')) === 1 && asks.length === 6 && asks.slice(2).every((a) => !a.has('cf-turnstile-response')),
    `turnstile cap: within 100 minutes of the check, renewed each time, ${await fake('executes')} checks ran in ${asks.length} requests`);
  await ctx.request.get(turnstileBase + '/test/advance-clock?minutes=21');
  await ask('cap check last');
  check((await fake('executes')) === 2 && asks.length === 8 && asks[7].has('cf-turnstile-response'),
    `turnstile cap: past 2 hours from the check the question made ${await fake('executes')} checks in ${asks.length} requests, want a new check`);
  await ctx.close();
}

// turnstileOnDemand checks the states of the check against a widget the test drives (the fake's "manual" mode, a fake clock for the
// waits): while it runs the box shows the question and "Checking you're a person…" with the Ask button off; the question that goes
// again is the one asked, not what the field says by then; an error, a timeout, a blocked script and an unsupported browser each give ONE
// message in the answer with the code (and Brave's hint where it helps), after which the box asks again with a new check; a widget that
// asks for a click gets time; a check that stalls is swapped for a visible one that later checks start with; and the page reports each
// state (D-227) without a word typed or a token.
async function turnstileOnDemand(browser) {
  // The check waits for Cloudflare; the question that goes again is the one that was asked.
  {
    const { ctx, page, asks, fake, submit } = await turnstileContext(browser, 'manual');
    await submit('how diversified am I');
    await page.waitForSelector('#ask-pending.is-checking', { timeout: 5000 });
    check((await page.textContent('#ask-pending-label')) === checkingText && (await page.textContent('#ask-pending-q')) === 'how diversified am I',
      `turnstile on demand: while the check runs the box says ${await page.textContent('#ask-pending-label')}`);
    check(await page.isDisabled('.ask-form button[type="submit"]') && await page.isHidden('#answer'), 'turnstile on demand: the button is on, or the old answer shows, during the check');
    check((await page.locator('#ask-check-status').count()) === 0 && (await fake('executes')) === 1, 'turnstile on demand: a status line exists or the check did not start once');
    await page.screenshot({ path: path.join(out, 'phone360-light-ask-turnstile-checking.png'), fullPage: true });
    await page.fill('#ask-q', 'something else entirely');
    await fake('succeed');
    await page.waitForSelector('#answer .used-card', { timeout: 5000 });
    check(asks.length === 2 && asks[1].get('q') === 'how diversified am I' && asks[1].get('cf-turnstile-response') === 'ok-browser-101',
      `turnstile on demand: the question that went again was ${asks[asks.length - 1]}`);
    check(await page.isEnabled('.ask-form button[type="submit"]') && await page.isHidden('#ask-pending'), 'turnstile on demand: the box is still busy after the answer');
    // An error: one message with the code and the hint; the box is free; the next question makes a new check. The check that just passed left a
    // pass (D-208), so the UI's test clock moves past its window first: the next model question is checked again.
    await ctx.request.get(turnstileBase + '/test/advance-clock?minutes=31');
    await page.fill('#ask-q', 'and by currency');
    await page.click('.ask-form button[type="submit"]');
    await page.waitForSelector('#ask-pending.is-checking', { timeout: 5000 });
    const handled = await page.evaluate(() => window.__fakeTurnstile.fail('110200'));
    check(handled === true, `turnstile on demand: the error callback returned ${handled}, not true`);
    await page.waitForSelector('#answer .answer-title:has-text("Couldn\'t confirm you\'re a person")', { timeout: 5000 });
    // The failure is one message at the end of the thread (the earlier answer stays above it).
    const message = await page.textContent('#answer .conversation:last-child');
    check(message.includes('Cloudflare error 110200') && message.includes('Brave') && (await page.locator('#answer .conversation:last-child .answer').count()) === 1 && message.includes('and by currency'),
      `turnstile on demand: the error says ${message}`);
    check(await page.isEnabled('.ask-form button[type="submit"]') && await page.isHidden('#ask-pending') && !(await page.evaluate(() => window.__sawNoTokenCard === true)),
      'turnstile on demand: after an error the box is busy or the no-token card was drawn');
    await page.screenshot({ path: path.join(out, 'phone360-light-ask-turnstile-error.png'), fullPage: true });
    await submit('and by currency');
    await page.waitForSelector('#ask-pending.is-checking', { timeout: 5000 });
    check((await fake('executes')) === 3 && (await fake('resets')) === 2, `turnstile on demand: asking again after an error ran the check ${await fake('executes')} times in all`);
    await page.evaluate(() => window.__fakeTurnstile.unsupported());
    await page.waitForSelector('#answer:has-text("unsupported")', { timeout: 5000 });
    check((await page.textContent('#answer')).includes('This browser can\'t run the check'), 'turnstile on demand: an unsupported browser is not told so');
    await ctx.close();
  }
  // Cloudflare asks for a click: the person gets time, and the widget is not swapped for another.
  {
    const { ctx, page, asks, fake, submit } = await turnstileContext(browser, 'click', { clock: true });
    await submit('how diversified am I');
    await present(page, '#ask-pending-label:has-text("Complete the check if it asks.")');
    await ctx.clock.fastForward(30000);
    check((await page.locator('#answer .answer-title:has-text("Couldn")').count()) === 0 && (await fake('renders')).length === 1 && (await fake('removes')) === 0,
      'turnstile on demand: a widget that asked for a click timed out, or was swapped, within 30 seconds');
    await page.evaluate(() => window.__fakeTurnstile.succeed());
    await settle(ctx);
    await present(page, '#answer .used-card');
    await ctx.close();
  }
  // A check that does not finish in 15 seconds is called timed out; before that, the stalled invisible one is swapped for a visible one.
  {
    const { ctx, page, asks, posts, fake, submit } = await turnstileContext(browser, 'manual', { clock: true });
    await submit('how diversified am I');
    await present(page, '#ask-pending.is-checking');
    await ctx.clock.fastForward(7000);
    check((await fake('renders')).length === 1 && (await page.textContent('#ask-pending-label')) === checkingText, 'turnstile on demand: the widget was swapped before it had waited');
    check((await page.inputValue('#ask-check-path')) === 'invisible', 'turnstile on demand: the path was not invisible before the fallback');
    await ctx.clock.fastForward(1500);
    const rendered = await fake('renders');
    check(rendered.length === 2 && rendered[1].appearance === 'always' && rendered[1].execution === 'execute' && (await fake('removes')) === 1 && (await fake('executes')) === 2,
      `turnstile on demand: the stalled widget became ${JSON.stringify(rendered)}`);
    check((await page.textContent('#ask-pending-label')) === checkingText + ' Complete the check below.' && (await page.inputValue('#ask-check-path')) === 'visible-fallback',
      `turnstile on demand: after the swap the box says ${await page.textContent('#ask-pending-label')}`);
    await page.screenshot({ path: path.join(out, 'phone360-light-ask-turnstile-fallback.png'), fullPage: true });
    await ctx.clock.fastForward(16000);
    await present(page, '#answer:has-text("The check timed out (timeout)")');
    check((await page.textContent('#answer')).includes('Brave') && await page.isEnabled('.ask-form button[type="submit"]'), 'turnstile on demand: the timeout message lacks the hint, or the box stays busy');
    // The next question starts with the visible widget, which the person ticks: the question goes with its path.
    await submit('how diversified am I');
    await present(page, '#ask-pending.is-checking');
    check((await fake('renders')).length === 2 && (await fake('removes')) === 1 && (await fake('executes')) === 3 && (await fake('resets')) === 1,
      'turnstile on demand: the next check did not start with the visible widget');
    await page.evaluate(() => window.__fakeTurnstile.succeed());
    await settle(ctx);
    await present(page, '#answer .used-card');
    const last = asks[asks.length - 1];
    check(last.get('ask-check-path') === 'visible-fallback' && last.get('cf-turnstile-response').startsWith('ok-browser-'), `turnstile on demand: the question went as ${last}`);
    // What the page reported (D-227), with no word typed and no token.
    await page.evaluate(() => window.__fakeTurnstile.fail('110200'));
    await ctx.clock.fastForward(3000);
    await new Promise((resolve) => setTimeout(resolve, 500)); // the beacons leave the page after the clock moves
    const sentEvents = posts.flatMap((p) => JSON.parse(p).events);
    const kinds = sentEvents.map((e) => e.k);
    check(['turnstile-execute', 'turnstile-script-loaded', 'turnstile-timeout', 'turnstile-fallback-shown', 'turnstile-error', 'turnstile-success'].every((k) => kinds.includes(k)),
      `client events: the page reported ${kinds.join(', ')}`);
    check(kinds.indexOf('turnstile-execute') < kinds.indexOf('turnstile-timeout') && kinds.indexOf('turnstile-timeout') < kinds.indexOf('turnstile-fallback-shown'),
      `client events: the states came in the order ${kinds.join(', ')}`);
    const success = sentEvents.find((e) => e.k === 'turnstile-success');
    check(success && success.path === 'visible-fallback' && Number.isInteger(success.ms), `client events: the success was ${JSON.stringify(success)}`);
    const timeout = sentEvents.find((e) => e.k === 'turnstile-error' && e.code === 'timeout') || sentEvents.find((e) => e.k === 'turnstile-error');
    check(timeout !== undefined, 'client events: the failure was not reported');
    const everything = posts.join('\n');
    check(!everything.includes('how diversified') && !/ok-browser-/.test(everything), 'client events: the payload holds what was typed or a token');
    const allowed = new Set(['k', 'ms', 'code', 'path', 'msg', 'src', 'line', 'status', 'brave']);
    check(sentEvents.every((e) => Object.keys(e).every((key) => allowed.has(key))), 'client events: an event carries a field outside the vocabulary');
    await ctx.close();
  }
  // Cloudflare's script is blocked (an extension, Brave's Shields): one message that says to allow it.
  {
    const { ctx, page, submit } = await turnstileContext(browser, 'manual', { clock: true, block: true });
    await submit('how diversified am I');
    await present(page, '#ask-pending.is-checking');
    await ctx.clock.fastForward(9000);
    await present(page, '#answer:has-text("Your browser blocked the check (blocked)")');
    const said = await page.textContent('#answer');
    check(said.includes('Allow challenges.cloudflare.com for this site (in Brave: turn Shields off for it), then reload.'), `turnstile on demand: with the script blocked the answer says ${said}`);
    await ctx.close();
  }
}

// askProgress checks, with no Turnstile and a model, what a person sees while a question is in flight (the response is held back): the
// question echoed under the field with a quiet animated indicator (a still one under prefers-reduced-motion), "Thinking…" for a model
// and "Looking it up…" for a chip, the Ask button off and the old answer out of the way; then the answer directly under the field and
// in view, one attribution line, the help folded away behind "How this works", the suggestions in one row that scrolls on its own and
// no sideways page scroll at 360 px.
async function askProgress(browser) {
  for (const reduced of [false, true]) {
    const ctx = await context(browser, { viewport: { width: 360, height: 780 }, isMobile: true, hasTouch: true, reducedMotion: reduced ? 'reduce' : 'no-preference' }, true);
    const page = await ctx.newPage();
    await page.goto(base + '/test/ask-model?tiers=T0,T2', { waitUntil: 'networkidle' });
    const tag = reduced ? 'reduced motion' : 'motion';
    check((await page.locator('details.ask-howto:not([open])').count()) === 1 && await page.isHidden('#ask-help'), `ask ux (${tag}): the help is not folded behind "How this works"`);
    check((await page.textContent('details.ask-howto summary')) === 'How this works' && (await page.locator('#ask-check-status').count()) === 0, `ask ux (${tag}): the summary or a status line is wrong`);
    check((await page.locator('.chips-row').count()) === 1 && (await page.locator('.chips-row .chip').count()) > 1, `ask ux (${tag}): the suggestions are not in one group`);
    const tops = await page.locator('.chips-row .chip').evaluateAll((els) => els.map((e) => Math.round(e.getBoundingClientRect().top)));
    const heights = await page.locator('.chips-row .chip').evaluateAll((els) => els.map((e) => e.getBoundingClientRect().height));
    check(new Set(tops).size === 1 && heights.every((h) => h >= 44), `ask ux (${tag}): the chips are not one row of tall targets: ${tops} ${heights}`);
    check((await page.locator('.chips-row').evaluate((el) => el.scrollWidth > el.clientWidth)) && (await sideways(page)) <= 0, `ask ux (${tag}): the chips row does not scroll on its own, or the page does`);
    await page.screenshot({ path: path.join(out, `phone360-light-ask-home-${reduced ? 'reduced' : 'motion'}.png`) });
    // The response is held back so the in-flight state can be seen.
    let release;
    const held = new Promise((resolve) => { release = resolve; });
    await page.route('**/ask', async (route) => { await held; await route.continue(); });
    await page.fill('#ask-q', 'how diversified am I');
    await page.click('.ask-form button[type="submit"]');
    await page.waitForSelector('#ask-pending.htmx-request', { state: 'visible', timeout: 5000 });
    check((await page.textContent('#ask-pending-q')) === 'how diversified am I' && (await page.textContent('#ask-pending-label')) === 'Thinking…',
      `ask ux (${tag}): the pending answer says ${await page.textContent('#ask-pending-q')} / ${await page.textContent('#ask-pending-label')}`);
    check(await page.isDisabled('.ask-form button[type="submit"]'), `ask ux (${tag}): the Ask button is on while a question is in flight`);
    const animation = await page.locator('.dots i').first().evaluate((el) => getComputedStyle(el).animationName);
    check(reduced ? animation === 'none' : animation !== 'none', `ask ux (${tag}): the indicator's animation is ${animation}`);
    const pendingBox = await page.locator('#ask-pending').boundingBox();
    const fieldBox = await page.locator('.ask-field').boundingBox();
    check(pendingBox.y > fieldBox.y && pendingBox.y - (fieldBox.y + fieldBox.height) < 120, `ask ux (${tag}): the pending answer is not directly under the field`);
    await page.screenshot({ path: path.join(out, `phone360-light-ask-pending-${reduced ? 'reduced' : 'motion'}.png`) });
    release();
    await page.waitForSelector('#answer .used-card', { timeout: 5000 });
    await page.unroute('**/ask');
    check(await page.isHidden('#ask-pending') && await page.isEnabled('.ask-form button[type="submit"]'), `ask ux (${tag}): the progress stays after the answer`);
    // The answer is directly under the field (the suggestions come after it), in view, with ONE attribution line.
    const answerBox = await page.locator('#answer .conversation').boundingBox();
    const fieldNow = await page.locator('.ask-field').boundingBox();
    const chipsBox = await page.locator('.chips-row').boundingBox();
    const viewport = page.viewportSize();
    check(answerBox.y > fieldNow.y && answerBox.y < chipsBox.y && answerBox.y >= 0 && answerBox.y < viewport.height, `ask ux (${tag}): the answer is not directly under the field and in view (${answerBox.y} vs chips ${chipsBox.y})`);
    const text = await page.textContent('#answer');
    check((text.match(/Answered by/g) || []).length === 1 && !text.includes('it read only the cards below') && (await page.locator('#answer .answer-head').count()) === 0,
      `ask ux (${tag}): the answer carries more than one attribution line`);
    const note = await page.textContent('#answer .ask-note');
    check(note.includes('used 1 card') && note.includes('AI can be wrong; check the cards. Not investment advice.') && note.includes('How models did in our evaluation'), `ask ux (${tag}): the note says ${note}`);
    check((await sideways(page)) <= 0, `ask ux (${tag}): the answer scrolls sideways at 360 px`);
    await page.screenshot({ path: path.join(out, `phone360-light-ask-answered-${reduced ? 'reduced' : 'motion'}.png`), fullPage: true });
    // A chip is answered with "Looking it up…" and a command's answer says it needs no model.
    await page.route('**/ask', async (route) => { await new Promise((r) => setTimeout(r, 400)); await route.continue(); });
    await page.click('.chips-row .chip >> nth=0');
    await page.waitForSelector('#ask-pending.htmx-request', { state: 'visible', timeout: 5000 });
    check((await page.textContent('#ask-pending-label')) === 'Looking it up…', `ask ux (${tag}): a chip's pending answer says ${await page.textContent('#ask-pending-label')}`);
    await page.waitForSelector('#answer .answer', { timeout: 5000 });
    await page.click('details.ask-howto summary');
    check(await page.isVisible('#ask-help'), `ask ux (${tag}): "How this works" does not open`);
    await ctx.close();
  }
}


// withoutTurnstile checks that the first UI, which has no Turnstile, has no widget and loads nothing from Cloudflare.
async function withoutTurnstile(browser) {
  const ctx = await context(browser, { viewport: { width: 360, height: 780 }, colorScheme: 'light', isMobile: true, hasTouch: true }, true);
  const page = await ctx.newPage();
  const outside = [];
  page.on('request', (r) => {
    if (!r.url().startsWith(base)) {
      outside.push(r.url());
    }
  });
  const response = await page.goto(base + '/test/ask-model?tiers=T0,T2', { waitUntil: 'networkidle' });
  check(!(response.headers()['content-security-policy'] || '').includes('cloudflare'), 'no turnstile: the page\'s policy names Cloudflare');
  check((await page.locator('.cf-turnstile').count()) === 0 && outside.length === 0, `no turnstile: the page shows a widget or loads ${outside.join(', ')}`);
  await ctx.close();
}

// clientEventsSetting checks the owner's switch for the pages' client events (D-227) in Settings, at 360 px: on until turned off, with the one line
// that says what is collected; turning it off reloads Settings with it off and every page loses the reporting script, while the endpoint still
// answers 204; turning it on brings the script back. The switch is left on.
async function clientEventsSetting(browser) {
  const ctx = await context(browser, { viewport: { width: 360, height: 780 }, colorScheme: 'light', isMobile: true, hasTouch: true }, true);
  const page = await ctx.newPage();
  const line = 'The pages report a fixed list of events about themselves, such as the person check\'s states, script errors and failed requests: '
    + 'nothing you type and no amounts. They stay on this install unless OpenTelemetry export is set.';
  const script = () => page.locator('script[src="/static/events.js"]').count();
  await page.goto(base + '/settings', { waitUntil: 'networkidle' });
  const card = page.locator('section[aria-labelledby="client-events-title"]');
  check((await card.count()) === 1 && (await card.textContent()).includes(line) && (await card.locator('.pill-ok').textContent()).trim() === 'On',
    'client events: Settings does not show the switch on, with what is collected');
  check((await script()) === 1, 'client events: the page does not load the reporting script by default');
  await page.screenshot({ path: path.join(out, 'phone360-light-settings-client-events.png'), fullPage: true });
  check((await sideways(page)) <= 0, 'client events: Settings scrolls sideways at 360 px');
  await Promise.all([page.waitForNavigation(), card.locator('button:has-text("Turn client events off")').click()]);
  check((await card.locator('.pill-neutral').textContent()).trim() === 'Off' && (await card.locator('button:has-text("Turn client events on")').count()) === 1,
    'client events: Settings does not show the switch off after the owner turned it off');
  check((await script()) === 0, 'client events: the page still loads the reporting script with the events off');
  const status = await page.evaluate(async () => (await fetch('/client-events', {
    method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ events: [{ k: 'turnstile-expired' }] }),
  })).status);
  check(status === 204, `client events: the endpoint answered ${status} with the events off, want 204`);
  await Promise.all([page.waitForNavigation(), card.locator('button:has-text("Turn client events on")').click()]);
  check((await card.locator('.pill-ok').textContent()).trim() === 'On' && (await script()) === 1, 'client events: turning them on did not bring the script back');
  await ctx.close();
}

// present waits, in real time, for a selector to match: Playwright's own wait polls on the page's timers, which a fake clock holds.
async function present(page, selector) {
  for (let i = 0; i < 100; i++) {
    if ((await page.locator(selector).count()) > 0) {
      return;
    }
    await new Promise((resolve) => setTimeout(resolve, 50));
  }
  throw new Error(`${selector} did not appear`);
}

// settle lets htmx finish a request under a fake clock: its response is handled on timers the clock holds, so the clock runs a little,
// and the network gets real time, a few times over.
async function settle(ctx) {
  for (let i = 0; i < 4; i++) {
    await new Promise((resolve) => setTimeout(resolve, 250));
    await ctx.clock.runFor(250);
  }
}

// sideways returns how many pixels the page scrolls sideways.
async function sideways(page) {
  return page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
}

// recordPages checks the pages of D-195 at 360 px: an account's six tabs wrap without scrolling sideways and switch in
// place with htmx, the address following; an instrument's page shows its name, price chart, holdings, transactions,
// price checks and tax class, and the owner's rename form saves; the overview's chart card switches to the allocation,
// and a currency's bar opens the holdings behind it.
async function recordPages(browser) {
  const ctx = await context(browser, { viewport: { width: 360, height: 780 }, isMobile: true, hasTouch: true }, true);
  const page = await ctx.newPage();
  await page.goto(base + '/accounts/acc-synthetic-1', { waitUntil: 'networkidle' });
  check(await page.locator('.tab-list a').count() === 6, 'phone: the account has not six tabs');
  check(await page.isVisible('nav.breadcrumb'), 'phone: the account has no breadcrumb');
  check(await sideways(page) <= 0, 'phone: the account with its tabs scrolls sideways');
  for (const [label, heading] of [['Lots', '#lots-title'], ['Reconciliation', '#checks-title'], ['Account settings', '#settings-title']]) {
    await page.click(`.tab-list a:has-text("${label}")`);
    const swapped = await page.waitForSelector(`#account-tabs ${heading}`, { timeout: 5000 }).then(() => true, () => false);
    check(swapped, `phone: the ${label} tab does not swap in`);
    check(new URL(page.url()).searchParams.has('tab'), `phone: the ${label} tab leaves the address without its tab`);
    check(await sideways(page) <= 0, `phone: the ${label} tab scrolls sideways`);
  }
  await page.screenshot({ path: path.join(out, 'phone360-light-account-settings-tab.png'), fullPage: true });
  await page.goto(base + '/accounts/acc-synthetic-1', { waitUntil: 'networkidle' });
  await page.click('#holdings-title ~ .table a[href^="/instruments/"] >> nth=0');
  await page.waitForSelector('#prices-title', { timeout: 5000 });
  for (const part of ['#prices-title', '#instrument-holdings-title', '#instrument-tx-title', '#instrument-checks-title', '#classes-title', '#rename-title']) {
    check(await page.locator(part).count() === 1, `phone: the instrument page has no ${part}`);
  }
  check(await page.locator('#prices-title ~ .chart canvas').count() > 0, 'phone: the instrument page draws no price chart');
  check(await sideways(page) <= 0, 'phone: the instrument page scrolls sideways');
  await page.screenshot({ path: path.join(out, 'phone360-light-instrument.png'), fullPage: true });
  await page.fill('#instrument-name', 'Synthetic World Fund');
  await Promise.all([page.waitForURL('**/instruments/XX0000000001?renamed=1'), page.click('form[action$="/name"] button[type="submit"]')]);
  check((await page.textContent('main')).includes('The name is saved.'), 'phone: the rename does not say it is saved');
  await page.screenshot({ path: path.join(out, 'phone360-light-instrument-renamed.png'), fullPage: true });
  await page.goto(base + '/', { waitUntil: 'networkidle' });
  await page.click('#over-time nav a:has-text("Allocation")');
  await page.waitForSelector('#over-time #allocation .bars', { timeout: 5000 });
  check(await sideways(page) <= 0, 'phone: the allocation tab scrolls sideways');
  await page.screenshot({ path: path.join(out, 'phone360-light-overview-allocation.png'), fullPage: true });
  await page.click('#allocation nav[aria-label="Split by"] a:has-text("Currency")');
  await page.waitForSelector('#allocation a.bar[href^="/holdings?by=currency"]', { timeout: 5000 });
  await Promise.all([page.waitForURL('**/holdings?**'), page.click('#allocation a.bar >> nth=0')]);
  check(await page.isVisible('#filtered-holdings-title'), 'phone: a currency bar does not open its holdings');
  check(await sideways(page) <= 0, 'phone: the holdings behind a bar scroll sideways');
  await ctx.close();
}

// ownersAuthenticator gives page a virtual authenticator that holds one synthetic passkey for localhost.
async function ownersAuthenticator(ctx, page) {
  const cdp = await ctx.newCDPSession(page);
  await cdp.send('WebAuthn.enable');
  const { authenticatorId } = await cdp.send('WebAuthn.addVirtualAuthenticator', {
    options: { protocol: 'ctap2', transport: 'internal', hasResidentKey: true, hasUserVerification: true, isUserVerified: true, automaticPresenceSimulation: true },
  });
  const { privateKey } = generateKeyPairSync('ec', { namedCurve: 'P-256' });
  await cdp.send('WebAuthn.addCredential', {
    authenticatorId,
    credential: {
      credentialId: randomBytes(16).toString('base64'), isResidentCredential: true, rpId: 'localhost',
      privateKey: privateKey.export({ type: 'pkcs8', format: 'der' }).toString('base64'),
      userHandle: randomBytes(32).toString('base64'), signCount: 0,
    },
  });
  return { cdp, authenticatorId };
}

// addPasskey adds a passkey from the settings page at 360 px (D-183): creating it is one button and one prompt, after
// which the page names the new passkey and its host and asks for a passkey the owner has, behind a second button; then a
// link for another host says what it is for, with no link, until the passkey signs it.
async function addPasskey(browser) {
  const ctx = await context(browser, { viewport: { width: 360, height: 780 }, colorScheme: 'light', isMobile: true, hasTouch: true }, true);
  const page = await ctx.newPage();
  const { cdp, authenticatorId } = await ownersAuthenticator(ctx, page);
  await page.goto(base + '/settings', { waitUntil: 'networkidle' });
  const second = page.locator('[data-enroll-step="confirm"]');
  check(!(await second.isVisible()), 'add a passkey: step 2 shows before step 1');
  check(await sideways(page) <= 0, 'add a passkey: the settings page scrolls sideways at 360 px');
  await page.fill('#passkey-name', 'synthetic phone');
  await page.click('[data-webauthn="enroll"]');
  await second.waitFor({ state: 'visible', timeout: 30_000 });
  const asked = await second.textContent();
  check(asked.includes('synthetic phone') && asked.includes('localhost'), 'add a passkey: step 2 does not name the new passkey and its host');
  check(new URL(page.url()).pathname === '/settings', 'add a passkey: finished without the second prompt');
  check(!(await page.locator('[data-webauthn="enroll"]').isVisible()), 'add a passkey: step 1 stays next to step 2');
  check(await sideways(page) <= 0, 'add a passkey: step 2 scrolls sideways at 360 px');
  await page.screenshot({ path: path.join(out, 'phone360-light-add-passkey-confirm.png'), fullPage: true });
  const finished = page.waitForResponse((r) => r.url() === base + '/settings/passkeys/finish', { timeout: 30_000 });
  // The page leaves by itself after the answer: a goto before that has happened would clash with it.
  const left = page.waitForNavigation({ waitUntil: 'networkidle', timeout: 30_000 });
  await page.click('[data-webauthn="enroll-confirm"]');
  check((await finished).status() === 200, 'add a passkey: the signature was not taken');
  await left;
  const { credentials } = await cdp.send('WebAuthn.getCredentials', { authenticatorId });
  check(credentials.length === 2, `add a passkey: the authenticator holds ${credentials.length} passkeys, want 2`);

  await page.goto(base + '/settings', { waitUntil: 'networkidle' });
  await page.fill('#target-origin', 'https://other.example.com');
  await Promise.all([page.waitForNavigation({ waitUntil: 'networkidle' }), page.click('form[action="/settings/enrollment-links"] button[type="submit"]')]);
  const body = await page.textContent('body');
  check(body.includes('Confirm the enrollment link') && body.includes('other.example.com') && !body.includes('#code='), 'enrollment link: the page does not say what is signed, or shows a link before it is');
  await page.screenshot({ path: path.join(out, 'phone360-light-link-confirm.png'), fullPage: true });
  await Promise.all([page.waitForURL('**/settings/enrollment-links/issue'), page.click('[data-webauthn="sign"]')]);
  check((await page.textContent('body')).includes('https://other.example.com/enroll#code='), 'enrollment link: no link after the signature');
  await ctx.close();
}

// passkeyCheck creates a script token while the fake core wants a recent passkey check (D-183): the Access page asks to
// confirm with a passkey, the button runs an assertion with Chromium's virtual authenticator, which holds a synthetic
// passkey for localhost, and the token is then created and its secret shown.
async function passkeyCheck(browser) {
  const ctx = await context(browser, { viewport: { width: 1280, height: 800 }, colorScheme: 'light' }, true);
  const page = await ctx.newPage();
  const { cdp, authenticatorId } = await ownersAuthenticator(ctx, page);
  await page.goto(base + '/access', { waitUntil: 'networkidle' });
  await page.fill('#token-name', 'nightly');
  await Promise.all([page.waitForNavigation({ waitUntil: 'networkidle' }), page.click('form[action="/access/tokens"] button[type="submit"]')]);
  const confirm = page.locator('[data-webauthn="check"]');
  check(await confirm.isVisible(), 'passkey check: no "Confirm with your passkey" after a refused action');
  await page.screenshot({ path: path.join(out, 'desktop-light-passkey-check.png'), fullPage: true });
  // The page is already at /access/tokens, the refused post's answer, so wait for the post again, not the URL.
  const posted = page.waitForResponse((r) => r.url() === base + '/access/tokens' && r.request().method() === 'POST', { timeout: 30_000 });
  await confirm.click();
  await posted;
  await page.waitForLoadState('networkidle');
  await page.screenshot({ path: path.join(out, 'desktop-light-passkey-checked.png'), fullPage: true });
  const body = await page.textContent('body');
  check(body.includes('Script token nightly created'), 'passkey check: the action did not go ahead after the check');
  const { credentials } = await cdp.send('WebAuthn.getCredentials', { authenticatorId });
  check(credentials.length === 1 && credentials[0].signCount > 0, 'passkey check: the virtual authenticator signed nothing');
  await ctx.close();
}

// returnAfterLogin opens a page without a session, signs in with a passkey and must land on that page; then it follows a link to a
// page from another site, as from a mail: the browser holds back the SameSite=Strict cookie, and the page opens all the same, with
// no new sign-in, while a browser without a session ends on the login page and stays there. The first round runs without the
// service worker, the second with it, since it sends a page's request on itself.
async function returnAfterLogin(browser) {
  const asked = base + '/inbox/approvals/00112233445566aa';
  for (const serviceWorkers of ['block', 'allow']) {
    const ctx = await browser.newContext({ serviceWorkers });
    const page = await ctx.newPage();
    await ownersAuthenticator(ctx, page);
    await page.route('http://mail.example/', (r) => r.fulfill({ contentType: 'text/html', body: `<a href="${asked}">the approval</a>` }));
    const fromMail = async () => {
      await page.goto('http://mail.example/');
      await page.click('a');
    };
    await fromMail();
    await page.waitForSelector('[data-webauthn="login"]', { timeout: 10_000 });
    await page.waitForLoadState('networkidle');
    check(new URL(page.url()).pathname === '/login', `${serviceWorkers}: a link from a mail without a session opened ${page.url()}`);
    await Promise.all([page.waitForURL(asked, { timeout: 30_000 }), page.click('[data-webauthn="login"]')]);
    await page.waitForLoadState('networkidle');
    const session = (await ctx.cookies()).find((c) => c.name === '__Host-openfief_session');
    check(session?.sameSite === 'Strict', `${serviceWorkers}: the session cookie is SameSite=${session?.sameSite}, want Strict`);
    if (serviceWorkers === 'allow') {
      await page.waitForFunction(() => navigator.serviceWorker.controller !== null, null, { timeout: 10_000 });
    }
    const sent = [];
    page.on('request', (r) => { if (r.isNavigationRequest()) { sent.push(r.url()); } });
    await fromMail();
    await page.waitForSelector('.top nav', { timeout: 10_000 }).catch(() => {});
    await page.waitForLoadState('networkidle');
    check(page.url() === asked && await page.locator('[data-webauthn="login"]').count() === 0,
      `${serviceWorkers}: a link from a mail while signed in ended on ${page.url()} after ${sent.join(' ')}`);
    await ctx.close();
  }
}

// people checks the Access page's People section (D-210): the invitation form first shows who, what and until when, with no
// link, and shows the one-time link once the owner's passkey signs it (D-183), and Revoke asks for a confirmation first; the section
// does not scroll sideways at 360 px.
async function people(browser) {
  const ctx = await context(browser, { viewport: { width: 360, height: 780 }, colorScheme: 'light', isMobile: true, hasTouch: true }, true);
  const page = await ctx.newPage();
  await ownersAuthenticator(ctx, page);
  await page.goto(base + '/access', { waitUntil: 'networkidle' });
  const section = await page.textContent('#people-title ~ .table');
  check(section.includes('Alice') && section.includes('no access yet') && section.includes('revoked'), 'people: the section lacks Alice, Bob\'s "no access yet" or Carol\'s revoked mark');
  check(await sideways(page) <= 0, 'people: the Access page scrolls sideways at 360 px');
  const pending = await page.textContent('#pending-invites-title ~ .table');
  check(pending.includes('Dana') && pending.includes('Cancel invitation') && !pending.includes('#code='), 'people: the pending invitation lacks Dana or its cancel button, or shows a link');
  const history = await page.textContent('#history-title ~ .table');
  check(history.includes('Access granted') && history.includes('Alice') && history.includes('Invitation cancelled'), 'history: the section lacks the grants, Alice or the cancelled invitation');
  check(await page.locator('#history-title ~ p a[href="/settings/audit"]').count() === 1, 'history: no link to the whole audit log');
  await page.fill('#viewer-name', 'Dana');
  await Promise.all([page.waitForNavigation({ waitUntil: 'networkidle' }), page.click('form[action="/access/people"] button[type="submit"]')]);
  let body = await page.textContent('body');
  check(body.includes('Confirm the invitation for Dana') && !body.includes('#code='), 'people: the invitation is not shown for signing, or its link shows before');
  check(await sideways(page) <= 0, 'people: the invitation to sign scrolls the page sideways at 360 px');
  await page.screenshot({ path: path.join(out, 'phone360-light-people-invite-confirm.png'), fullPage: true });
  await Promise.all([page.waitForURL('**/access/invites/issue'), page.click('[data-webauthn="sign"]')]);
  body = await page.textContent('body');
  check(body.includes('Invitation for Dana created') && body.includes('/enroll#code='), 'people: no invitation link after inviting a viewer');
  check(await sideways(page) <= 0, 'people: the invitation link scrolls the page sideways at 360 px');
  await page.screenshot({ path: path.join(out, 'phone360-light-people-invited.png'), fullPage: true });
  await page.goto(base + '/access', { waitUntil: 'networkidle' });
  await Promise.all([page.waitForNavigation({ waitUntil: 'networkidle' }), page.click('form[action$="/revoke"] button.danger')]);
  body = await page.textContent('body');
  check(body.includes('Revoke Alice?') && body.includes('Yes, revoke Alice'), 'people: Revoke did not ask for a confirmation');
  await page.screenshot({ path: path.join(out, 'phone360-light-people-revoke.png'), fullPage: true });
  await page.goto(base + '/settings', { waitUntil: 'networkidle' });
  const signOuts = [];
  page.on('request', (r) => { if (new URL(r.url()).pathname === '/logout') signOuts.push(r.method()); });
  await Promise.all([page.waitForURL('**/login'), page.click('form:has(input[name="everywhere"]) button')]);
  body = await page.textContent('#invites-left-title ~ .table');
  check(body.includes('Dana') && body.includes('UTC') && !body.includes('#code='), 'people: signing out everywhere does not list the invitation still open, or shows its link');
  check(await sideways(page) <= 0, 'people: the invitations still open scroll the page sideways at 360 px');
  await page.screenshot({ path: path.join(out, 'phone360-light-signed-out-everywhere.png'), fullPage: true });
  await page.reload({ waitUntil: 'networkidle' });
  check(page.url() === base + '/login' && await page.locator('#invites-left-title').count() === 0, 'people: Reload after signing out everywhere is not the plain login page');
  await page.goto(base + '/settings', { waitUntil: 'networkidle' });
  await page.goBack({ waitUntil: 'networkidle' });
  check(signOuts.join() === 'POST', `people: Reload or Back after signing out everywhere asked for /logout again: ${signOuts.join()}`);
  await ctx.close();
}

// approvals checks the owner's approvals (D-244) at 360 px, over a test-only kind: the Inbox counts what waits; opening
// a request decides nothing; its page says what approving does above the button; one passkey prompt approves it, over the
// digest the page was served with; it can then be taken back; a request of a kind this UI doesn't know can only be denied;
// a page with another digest than what waits is refused before the prompt; a signature whose answer is lost opens the page
// again, which says that nobody knows; the signed text stands in stored order, also with letters read from right to left; and a core that asks for none shows no link.
async function approvals(browser) {
  const ctx = await context(browser, { viewport: { width: 360, height: 780 }, colorScheme: 'light', isMobile: true, hasTouch: true }, true);
  const page = await ctx.newPage();
  const { cdp, authenticatorId } = await ownersAuthenticator(ctx, page);
  const signatures = async () => (await cdp.send('WebAuthn.getCredentials', { authenticatorId })).credentials[0].signCount;
  const status = () => page.textContent('[data-approval-status]');
  await page.goto(base + '/inbox/approvals', { waitUntil: 'networkidle' });
  const count = await page.textContent('nav[aria-label="Inbox views"] a[aria-current="page"] .count');
  check(count === '5', `approvals: the Inbox counts ${JSON.stringify(count)} approvals, want 5`);
  await Promise.all([page.waitForURL('**/inbox/approvals/00112233445566aa'), page.click('a[href="/inbox/approvals/00112233445566aa"]')]);
  check(await status() === 'Waiting for you', 'approvals: opening a request decided on it');
  const does = await page.locator('text=Sets the test record').boundingBox();
  const button = page.locator('[data-webauthn="approve"]');
  check(does && does.y < (await button.boundingBox()).y, 'approvals: the page does not say what approving does above the button');

  const shown = await button.getAttribute('data-shown');
  await button.evaluate((el) => { el.dataset.shown = '00'.repeat(32); });
  await button.click();
  await page.locator('[data-webauthn-error]').waitFor({ state: 'visible', timeout: 30_000 });
  check((await page.textContent('[data-webauthn-error]')).includes('Reload it') && await signatures() === 0, 'approvals: a page that shows something else was not refused before the prompt');
  check(await sideways(page) <= 0, 'approvals: the refusal scrolls the page sideways at 360 px');
  await button.evaluate((el, digest) => { el.dataset.shown = digest; }, shown);
  await page.route('**/sign/finish', (route) => route.abort());
  await Promise.all([page.waitForURL('**/approvals/00112233445566aa?unsure'), button.click()]);
  check(await page.locator('[data-approval-unsure]').isVisible() && await status() === 'Waiting for you', 'approvals: a signature nobody answered does not say that its outcome is unknown');
  check(await sideways(page) <= 0, 'approvals: the page of a lost answer scrolls sideways at 360 px');
  await page.unroute('**/sign/finish');
  await page.goto(base + '/inbox/approvals/00112233445566aa', { waitUntil: 'networkidle' });
  await page.route('**/sign/finish', (route) => route.fulfill({ status: 200, contentType: 'application/json', body: '{}' }));
  await Promise.all([page.waitForURL('**/approvals/**'), page.waitForNavigation({ waitUntil: 'networkidle' }), button.click()]);
  check(page.url().endsWith('/approvals/00112233445566aa?unsure'), `approvals: an answer that says nothing leads to ${page.url()}`);
  await page.unroute('**/sign/finish');
  await page.goto(base + '/inbox/approvals/00112233445566aa', { waitUntil: 'networkidle' });
  await Promise.all([page.waitForNavigation({ waitUntil: 'networkidle' }), button.click()]);
  check(await status() === 'Approved, not used yet' && await signatures() > 0, `approvals: after the signature the page says ${JSON.stringify(await status())}`);
  check(await page.locator('[data-webauthn="approve"]').count() === 0, 'approvals: an approved request can be approved again');
  await page.screenshot({ path: path.join(out, 'phone360-light-approval-approved.png'), fullPage: true });
  await Promise.all([page.waitForNavigation({ waitUntil: 'networkidle' }), page.click('form[action$="/withdraw"] button')]);
  check(await status() === 'Withdrawn', `approvals: after taking it back the page says ${JSON.stringify(await status())}`);

  await page.goto(base + '/inbox/approvals/00112233445566dd', { waitUntil: 'networkidle' });
  const stored = await page.evaluate(() => {
    const walk = document.createTreeWalker(document.querySelector('.shown-content'), NodeFilter.SHOW_TEXT);
    for (let node = walk.nextNode(); node; node = walk.nextNode()) {
      const at = node.data.indexOf('\u05d0\u05d1 12');
      if (at >= 0) {
        return [0, 1, 3, 4].map((i) => {
          const range = document.createRange();
          range.setStart(node, at + i);
          range.setEnd(node, at + i + 1);
          const box = range.getBoundingClientRect();
          return box.top * 10000 + box.left; // reading order over lines
        });
      }
    }
    return [];
  });
  check(stored.length === 4 && stored.every((x, i) => i === 0 || x > stored[i - 1]), `approvals: the signed text does not stand in stored order: ${JSON.stringify(stored)}`);

  await page.goto(base + '/inbox/approvals/00112233445566ee', { waitUntil: 'networkidle' });
  const thesis = await page.locator('[data-approval-thesis]').boundingBox();
  check(thesis && thesis.y < (await page.locator('[data-webauthn="approve"]').boundingBox()).y, 'approvals: the page of a new fief does not show its thesis above the button');
  const priced = page.locator('[data-approval-prices]');
  check(await priced.locator('dt').count() === 2 && await priced.locator('[data-approval-lacking]').isVisible() && await page.locator('[data-webauthn="approve"]').count() === 1, 'approvals: the page of a new fief does not say which of its instruments lack a price, or offers no approval for it');
  check(await sideways(page) <= 0, 'approvals: the page of a new fief scrolls sideways at 360 px');
  await page.goto(base + '/inbox/approvals/00112233445566ff', { waitUntil: 'networkidle' });
  check((await page.textContent('main')).includes('settled with 3 units filled') && await page.locator('[data-webauthn="approve"]').count() === 1, 'approvals: the page of a suspended fief does not name the order settled by hand, or offers no approval');
  check((await page.textContent('[data-approval-worth]')).includes('25% below its highest value'), 'approvals: the page of a suspended fief does not say what it is worth now');
  check(await sideways(page) <= 0, 'approvals: the page of a suspended fief scrolls sideways at 360 px');
  await page.goto(base + '/inbox/approvals/00112233445566cc', { waitUntil: 'networkidle' });
  check(await page.locator('[data-webauthn="approve"]').count() === 0, 'approvals: a request this UI cannot read can be approved');
  await Promise.all([page.waitForNavigation({ waitUntil: 'networkidle' }), page.click('form[action$="/deny"] button[type="submit"]')]);
  check(await status() === 'Denied', `approvals: after denying the page says ${JSON.stringify(await status())}`);
  await page.goto(turnstileBase + '/test/sign-in', { waitUntil: 'networkidle' });
  await page.goto(turnstileBase + '/inbox', { waitUntil: 'networkidle' });
  check(await page.locator('nav[aria-label="Inbox views"]').count() === 1 && await page.locator('a[href="/inbox/approvals"]').count() === 0, 'approvals: a core that asks for none shows the link');
  await ctx.close();
}

// fiefs checks the owner's fiefs (D-239) with JavaScript off, narrow and wide, in both themes: the Accounts page links to them, a fief opens from the
// list, a meter's parts stay inside it, no page scrolls sideways, and the pages only read. So it goes for a reader, with the thesis grant and without; a viewer who may see no fief finds none, and no reader gets the pages that change or stop one.
async function fiefs(browser) {
  for (const [width, scheme] of [[360, 'light'], [360, 'dark'], [1280, 'light'], [1280, 'dark']]) {
    const label = `fiefs ${width} px ${scheme}`;
    const ctx = await context(browser, { viewport: { width, height: 800 }, colorScheme: scheme, javaScriptEnabled: false }, true);
    const page = await ctx.newPage();
    await page.goto(base + '/accounts', { waitUntil: 'networkidle' });
    await Promise.all([page.waitForURL('**/fiefs'), page.click('nav[aria-label="Accounts views"] a[href="/fiefs"]')]);
    check(await page.locator('nav[aria-label="Main"] a[href="/accounts"][aria-current="page"]').isVisible(), `${label}: the navigation does not mark Accounts`);
    check(await page.locator('.fiefs > li').count() === 6, `${label}: the list does not have the fakes' 6 fiefs`);
    check(await sideways(page) <= 0, `${label}: the list scrolls sideways`);
    await page.screenshot({ path: path.join(out, `nojs-${width}-${scheme}-fiefs.png`), fullPage: true });
    for (const meter of await page.locator('.fief-meter svg').all()) {
      const track = await meter.locator('.track').boundingBox();
      for (const part of await meter.locator('.fill').all()) {
        const box = await part.boundingBox();
        check(box.x >= track.x - 1 && box.x + box.width <= track.x + track.width + 1, `${label}: a part of a meter lies outside it`);
      }
    }
    await Promise.all([page.waitForURL('**/fiefs/fief-suspended'), page.click('a[href="/fiefs/fief-suspended"]')]);
    check((await page.textContent('main')).includes('Why it is suspended'), `${label}: a suspended fief's page does not say why`);
    // What waits for the owner is said, with nothing to press.
    for (const [id, wants] of [['fief-suspended', ['Unaccounted for', 'Not booked', "A kill over it isn't finished", 'Settled by you', 'Prices that two sources disagree on', 'Open in your Inbox', "Something about this fief's account waits in the Inbox"]], ['fief-unreadable', ['The record has to be repaired first', 'may be over it']], ['fief-manual', ['Is it the order?', 'Orders without a transaction', 'Gone from the import', "doesn't compare this account"]]]) {
      await page.goto(`${base}/fiefs/${id}`, { waitUntil: 'networkidle' });
      const text = await page.textContent('main');
      for (const want of wants) check(text.includes(want), `${label}: ${id} does not say "${want}"`);
      check(!text.includes('Nothing waits for you.'), `${label}: ${id} says that nothing waits`);
      check(await page.locator('#waiting form, #waiting button').count() === 0, `${label}: ${id} has something to press`);
      check(await sideways(page) <= 0, `${label}: ${id} scrolls sideways`);
      await page.screenshot({ path: path.join(out, `nojs-${width}-${scheme}-${id}.png`), fullPage: true });
    }
    check(await page.locator('main form').count() === 0, `${label}: a fief's page has a form`);
    await ctx.close();
  }
  const ctx = await context(browser, { viewport: { width: 360, height: 780 } }, false);
  const page = await ctx.newPage();
  await page.goto(base + '/test/sign-in-viewer', { waitUntil: 'networkidle' });
  await page.goto(base + '/accounts', { waitUntil: 'networkidle' });
  check(await page.locator('a[href="/fiefs"]').count() === 0, "fiefs: a viewer's pages link to them");
  check((await page.goto(base + '/fiefs')).status() === 200 && (await page.textContent('main')).includes('No fiefs yet.'), 'fiefs: a viewer who may see none is not told that there is none');
  check((await page.goto(base + '/fiefs/fief-active')).status() === 404, 'fiefs: a viewer finds a fief they may not see');
  await ctx.close();
  for (const theses of [true, false]) {
    for (const [width, scheme] of [[360, 'light'], [360, 'dark'], [1280, 'light'], [1280, 'dark']]) await fiefReader(browser, width, scheme, theses);
  }
}

// fiefReader checks the fiefs' pages as a reader has them (D-297), with JavaScript off: with the thesis grant or without, nothing to press, no way to a
// page of the owner's, no word to the owner, and no sideways scroll.
async function fiefReader(browser, width, scheme, theses) {
  const kind = theses ? 'reader-theses' : 'reader';
  const label = `fiefs ${kind} ${width} px ${scheme}`;
  const ctx = await context(browser, { viewport: { width, height: 800 }, colorScheme: scheme, javaScriptEnabled: false }, false);
  const page = await ctx.newPage();
  await page.goto(base + '/test/sign-in-reader' + (theses ? '?theses' : ''), { waitUntil: 'networkidle' });
  await page.goto(base + '/accounts', { waitUntil: 'networkidle' });
  await Promise.all([page.waitForURL('**/fiefs'), page.click('nav[aria-label="Accounts views"] a[href="/fiefs"]')]);
  for (const target of ['/fiefs', '/fiefs/fief-active', '/fiefs/fief-suspended', '/fiefs/fief-proposed', '/fiefs/fief-unreadable', '/fiefs/fief-revoked', '/fiefs/fief-manual']) {
    await page.goto(base + target, { waitUntil: 'networkidle' });
    const text = await page.textContent('main');
    check(text.includes('Synthetic Fund keeps compounding') === (theses && ['/fiefs', '/fiefs/fief-active'].includes(target)), `${label}: ${target} has the thesis where it should not, or lacks it`);
    check(!text.includes('Waits for you') && await page.locator('main form, main button, main a[href^="/inbox"], main a[href^="/fiefs/kill"], main a[href^="/fiefs/change"], main a[href^="/fiefs/end"], main a[href^="/fiefs/sell"]').count() === 0, `${label}: ${target} has something of the owner's`);
    check(await sideways(page) <= 0, `${label}: ${target} scrolls sideways`);
    await page.screenshot({ path: path.join(out, `nojs-${width}-${scheme}-${kind}-${target.split('/').pop()}.png`), fullPage: true });
  }
  for (const target of ['/fiefs/kill', '/fiefs/new', '/fiefs/change/fief-active', '/fiefs/end/fief-active', '/fiefs/sell']) {
    check((await page.goto(base + target)).status() === 403, `${label}: a reader is not refused ${target}`);
  }
  await ctx.close();
}

// kills checks the owner's kills (D-275) at 360 px: a fief's page leads to the page that names the agent and what the kill reaches; opening it kills
// nothing; a signature whose answer is lost opens the page again, which says that nobody knows; one passkey prompt kills, and the kill's page and the
// list of the fiefs say that it stands.
async function kills(browser) {
  const ctx = await context(browser, { viewport: { width: 360, height: 780 }, colorScheme: 'light', isMobile: true, hasTouch: true }, true);
  const page = await ctx.newPage();
  const { cdp, authenticatorId } = await ownersAuthenticator(ctx, page);
  const button = page.locator('[data-webauthn="kill"]');
  await page.goto(base + '/fiefs/fief-active', { waitUntil: 'networkidle' });
  await Promise.all([page.waitForURL('**/fiefs/kill?**'), page.click('text=Kill this agent')]);
  check((await page.textContent('#kill-title')).includes('agent-forest') && (await page.textContent('main')).includes('A kill sells nothing.'), 'kills: the page does not name the agent, or say that nothing is sold');
  check(await page.locator('[data-kill-stands]').count() === 0, 'kills: opening the page killed the agent');
  await cdp.send('WebAuthn.setUserVerified', { authenticatorId, isUserVerified: false });
  await button.click();
  await page.locator('[data-webauthn-error]').waitFor({ state: 'visible', timeout: 90_000 });
  check(page.url().includes('/fiefs/kill?'), `kills: a prompt that failed leads to ${page.url()}`);
  await cdp.send('WebAuthn.setUserVerified', { authenticatorId, isUserVerified: true });
  await page.route('**/sign/finish', (route) => route.abort());
  await Promise.all([page.waitForURL('**/fiefs/kill?**&unsure'), button.click()]);
  check(await page.locator('[data-kill-unsure]').isVisible() && await page.locator('[data-kill-stands]').count() === 0, 'kills: a signature nobody answered does not say that its outcome is unknown');
  check(await sideways(page) <= 0, 'kills: the page of a lost answer scrolls sideways at 360 px');
  await page.screenshot({ path: path.join(out, 'phone360-light-kill-unsure.png'), fullPage: true });
  await page.unroute('**/sign/finish');
  await Promise.all([page.waitForURL('**/fiefs/kills/*'), button.click()]);
  check((await page.textContent('#killed-title')).includes('agent-forest'), 'kills: the page of the kill does not name the agent');
  check(await sideways(page) <= 0, 'kills: the page of a kill scrolls sideways at 360 px');
  await page.screenshot({ path: path.join(out, 'phone360-light-killed.png'), fullPage: true });
  await page.goto(base + '/fiefs', { waitUntil: 'networkidle' });
  check((await page.textContent('.banner')).includes('agent-forest'), 'kills: the list of the fiefs does not say that a kill stands');
  check(await sideways(page) <= 0, 'kills: the list of the fiefs with a kill scrolls sideways at 360 px');
  await page.screenshot({ path: path.join(out, 'phone360-light-fiefs-killed.png'), fullPage: true });
  await ctx.close();
}

// fiefChanges checks what the owner changes (D-239, D-250) at 360 px: a new fief is typed and corrected without losing a field, and leads to the
// request to approve; a mode the agent does less in holds at once, and the fief's page says what it ended; revoking takes one passkey prompt, a
// cancelled one revokes nothing, and an answer that is lost is said to be.
async function fiefChanges(browser) {
  const ctx = await context(browser, { viewport: { width: 360, height: 780 }, colorScheme: 'light', isMobile: true, hasTouch: true }, true);
  const page = await ctx.newPage();
  const { cdp, authenticatorId } = await ownersAuthenticator(ctx, page);
  const said = async () => (await page.textContent('main')).replace(/\s+/g, ' ');
  await page.goto(base + '/fiefs', { waitUntil: 'networkidle' });
  await Promise.all([page.waitForURL('**/fiefs/new'), page.click('text=Propose a fief')]);
  await page.fill('#lease', '3 000');
  await page.fill('#instruments', 'XS0000000009 SYNF\nSYNB');
  await page.fill('#largest', '500');
  await page.fill('#turnover', '20 000,00');
  await Promise.all([page.waitForNavigation({ waitUntil: 'networkidle' }), page.click('text=Go on to your approval')]);
  const wrong = page.locator('[data-form-errors] li');
  check(await wrong.count() === 3, `fief changes: the page names ${await wrong.count()} wrong fields, want the lease, line 2 and the end`);
  check(await page.inputValue('#largest') === '500' && await page.inputValue('#instruments') === 'XS0000000009 SYNF\nSYNB', 'fief changes: a field was lost with the ones that are wrong');
  check(await sideways(page) <= 0, 'fief changes: the form with errors scrolls sideways at 360 px');
  await page.screenshot({ path: path.join(out, 'phone360-light-fief-propose-wrong.png'), fullPage: true });
  await page.fill('#lease', '1 000');
  await page.fill('#instruments', 'XS0000000009 SYNF');
  await page.fill('#until', '2099-09-30');
  await Promise.all([page.waitForURL('**/inbox/approvals/*'), page.click('text=Go on to your approval')]);

  await page.goto(base + '/fiefs/change/fief-active', { waitUntil: 'networkidle' });
  await page.check('input[name="mode"][value="draft-only"]');
  await Promise.all([page.waitForURL('**/fiefs/fief-active?changed=mode*'), page.click('text=Change the mode')]);
  check((await said()).includes('The mode is draft-only now. 1 order that waited for you has ended.'), 'fief changes: the page does not say what a lower mode did');
  check((await said()).includes('nothing is placed'), 'fief changes: a draft-only fief is said to trade');
  check(await sideways(page) <= 0, 'fief changes: the page of a changed fief scrolls sideways at 360 px');
  await page.screenshot({ path: path.join(out, 'phone360-light-fief-changed.png'), fullPage: true });

  const button = page.locator('[data-webauthn="revoke"]');
  await Promise.all([page.waitForURL('**/fiefs/end/fief-active'), page.click('text=End it')]);
  await cdp.send('WebAuthn.setUserVerified', { authenticatorId, isUserVerified: false });
  await button.click();
  await page.locator('[data-webauthn-error]').waitFor({ state: 'visible', timeout: 90_000 });
  check(page.url().endsWith('/fiefs/end/fief-active'), `fief changes: a prompt that failed leads to ${page.url()}`);
  await cdp.send('WebAuthn.setUserVerified', { authenticatorId, isUserVerified: true });
  await page.route('**/sign/finish', (route) => route.abort());
  await Promise.all([page.waitForURL('**/fiefs/fief-active?unsure'), button.click()]);
  check(await page.locator('[data-fief-unsure]').isVisible() && !(await said()).includes('You revoked it'), 'fief changes: a signature nobody answered does not say that its outcome is unknown');
  await page.unroute('**/sign/finish');
  await page.goto(base + '/fiefs/end/fief-active', { waitUntil: 'networkidle' });
  await Promise.all([page.waitForURL('**/fiefs/fief-active?changed=revoked'), button.click()]);
  check((await said()).includes('You revoked it. Revoking sold nothing.') && await page.locator('[data-fief-unsure]').count() === 0, 'fief changes: the page of a revoked fief does not say that nothing was sold');
  check(await sideways(page) <= 0, 'fief changes: the page of a revoked fief scrolls sideways at 360 px');
  await page.screenshot({ path: path.join(out, 'phone360-light-fief-revoked-now.png'), fullPage: true });
  await ctx.close();
}

// sales checks the owner's own sale (D-271), at 1280 px before it and then at 360 px: a suspended fief's page leads to the page that shows the units and
// the lowest prices; a percentage that was typed since is refused before any prompt; a signature whose answer is lost says that nobody knows; one passkey
// prompt orders the sale of the holding with a price, and the page shows the units on sale apart from those left; the same page signed again from an old
// tab sells nothing and says so; a price for the last holding puts everything on sale, and no button is left. The fief's page then lists both sales. The
// table of the holdings scrolls in itself, never the page.
async function sales(browser) {
  const shot = (p, name) => p.screenshot({ path: path.join(out, name), fullPage: true });
  const wide = await context(browser, { viewport: { width: 1280, height: 800 }, colorScheme: 'dark' }, true);
  const desk = await wide.newPage();
  await desk.goto(base + '/fiefs/sell?fief=fief-suspended', { waitUntil: 'networkidle' });
  check(await sideways(desk) <= 0, 'sales: the page scrolls sideways at 1280 px');
  await shot(desk, 'desktop-dark-sell.png');
  await wide.close();
  const ctx = await context(browser, { viewport: { width: 360, height: 780 }, colorScheme: 'light', isMobile: true, hasTouch: true, serviceWorkers: 'block' }, true);
  // Without the service worker, whose requests no route of a page sees: the page opened second lets it take over.
  const page = await ctx.newPage();
  await ownersAuthenticator(ctx, page);
  const old = await ctx.newPage();
  await ownersAuthenticator(ctx, old);
  const button = page.locator('[data-webauthn="sell"]');
  await page.goto(base + '/fiefs/fief-suspended', { waitUntil: 'networkidle' });
  await Promise.all([page.waitForURL('**/fiefs/sell?**'), page.click('text=Sell what it holds')]);
  check(await page.locator('[data-sale-holding]').count() === 2 && (await page.textContent('main')).includes('not the prices'), 'sales: the page does not show both holdings, or say what is signed');
  check(await page.getByLabel('Your lowest price, in EUR, for', { exact: false }).count() === 1, 'sales: the field for a price does not name its instrument');
  check(await sideways(page) <= 0, 'sales: the page scrolls sideways at 360 px');
  await shot(page, 'phone360-light-sell.png');
  await old.goto(page.url(), { waitUntil: 'networkidle' });
  await page.fill('#sale-below', '5');
  await button.click();
  await page.locator('[data-webauthn-error]').waitFor({ state: 'visible', timeout: 90_000 });
  check((await page.textContent('[data-webauthn-error]')).includes('Show the prices for it first'), 'sales: a percentage without its prices is not refused');
  await Promise.all([page.waitForURL('**/fiefs/sell?**below=5**'), page.click('text=Show the prices for this')]);
  await page.route('**/sign/finish', (route) => route.abort());
  await Promise.all([page.waitForURL('**/fiefs/sell?**&unsure'), button.click()]);
  check(await page.locator('[data-sale-unsure]').isVisible() && await page.locator('[data-sale-result]').count() === 0, 'sales: a signature nobody answered does not say that its outcome is unknown');
  await page.unroute('**/sign/finish');
  await Promise.all([page.waitForURL('**/fiefs/sell?**sold=**'), button.click()]);
  check((await page.textContent('[data-sale-result]')).includes('1 sale is ordered.'), 'sales: the page does not say what came of the sale');
  check((await page.textContent('[data-sale-on-sale]')).includes('51') && await page.locator('[data-sale-holding]').count() === 1, 'sales: units on sale are still offered, or not said to be on sale');
  check(await sideways(page) <= 0, 'sales: the page of a sale that was ordered scrolls sideways at 360 px');
  await shot(page, 'phone360-light-sold-some-left.png');
  await Promise.all([old.waitForURL('**/fiefs/sell?**sold=**'), old.locator('[data-webauthn="sell"]').click()]);
  check((await old.textContent('[data-sale-result]')).includes('Nothing was sold. The fief or the price of a holding is no longer as this page showed.'), 'sales: the old page signed again does not say that nothing was sold');
  await shot(old, 'phone360-light-sell-changed.png');
  await page.fill('[data-sale-price]', '9,40');
  const before = page.url();
  await Promise.all([page.waitForURL((url) => url.href !== before), button.click()]);
  check(await page.locator('[data-sale-nothing]').isVisible() && await button.count() === 0, 'sales: with everything on sale the page still offers a sale');
  await shot(page, 'phone360-light-sold-all.png');
  await page.goto(base + '/fiefs/fief-suspended', { waitUntil: 'networkidle' });
  check(await page.getByRole('button', { name: 'Cancel this sale' }).count() === 2, 'sales: the page of the fief does not list both sales');
  await shot(page, 'phone360-light-fief-own-sales.png');
  // What can't be sold here offers no sale: on an account that lost its connection, and more than one sale takes.
  await page.goto(base + '/test/sale?is=lost', { waitUntil: 'networkidle' });
  check(await page.locator('[data-sale-no-connection]').isVisible() && await button.count() === 0, 'sales: an account without a connection is offered a sale');
  await shot(page, 'phone360-light-sell-no-connection.png');
  await page.goto(base + '/test/sale?is=many', { waitUntil: 'networkidle' });
  check((await page.textContent('[data-sale-too-many]')).includes('There are 202 holdings to sell here, and one sale takes at most 200.') && await button.count() === 0, 'sales: more holdings than one sale takes are offered');
  await page.locator('[data-sale-too-many]').scrollIntoViewIfNeeded();
  await page.screenshot({ path: path.join(out, 'phone360-light-sell-too-many.png') });
  // What nobody can tell the close of stays open, which the page says before and after.
  await page.goto(base + '/test/sale?is=open', { waitUntil: 'networkidle' });
  check(await page.locator('[data-sale-open-ended]').isVisible(), 'sales: the page does not say that a sale stays open');
  check(await sideways(page) <= 0, 'sales: the page of a sale that stays open scrolls sideways at 360 px');
  await shot(page, 'phone360-light-sell-open-ended.png');
  await page.fill('[data-sale-price]', '9,40');
  await Promise.all([page.waitForURL('**/fiefs/sell?**sold=**'), button.click()]);
  check((await page.textContent('[data-sale-result]')).includes('1 of them stays open until you cancel it'), 'sales: the result does not say that a sale stays open');
  await shot(page, 'phone360-light-sold-open-ended.png');
  await page.goto(base + '/test/sale?is=by-hand', { waitUntil: 'networkidle' });
  await page.goto(base + '/fiefs/fief-suspended', { waitUntil: 'networkidle' });
  await Promise.all([page.waitForURL('**/fiefs/sell/cancel'), page.getByRole('button', { name: 'Cancel this sale' }).first().click()]);
  check((await page.textContent('main')).includes('so cancel it there'), 'sales: a cancel of an order placed by hand does not say who cancels it');
  await shot(page, 'phone360-light-sale-not-cancelled.png');
  await page.goto(base + '/test/sale', { waitUntil: 'networkidle' });
  await ctx.close();
}

// auditLog checks Settings' Audit log (D-211) at phone and desktop width: the filter applies from its form, a viewer's
// row is named, and the table does not scroll the page sideways.
async function auditLog(browser) {
  for (const [label, options] of [['phone', { viewport: { width: 360, height: 780 }, isMobile: true, hasTouch: true }], ['desktop', { viewport: { width: 1280, height: 800 } }]]) {
    const ctx = await context(browser, options, true);
    const page = await ctx.newPage();
    await page.goto(base + '/settings/audit', { waitUntil: 'networkidle' });
    const all = await page.locator('tbody tr').count();
    check(all === 12, `audit ${label}: ${all} rows, want the fake log's 12`);
    check((await page.textContent('tbody')).includes('Alice'), `audit ${label}: the viewer's sign-in is not named`);
    await page.selectOption('#audit-outcome', 'refused');
    await Promise.all([page.waitForNavigation({ waitUntil: 'networkidle' }), page.click('form[aria-label="Filter the audit log"] button[type="submit"]')]);
    const refused = await page.locator('tbody tr').count();
    check(refused === 2, `audit ${label}: ${refused} refused rows, want 2`);
    check(await sideways(page) <= 0, `audit ${label}: scrolls sideways`);
    await page.screenshot({ path: path.join(out, `${label}-audit-filtered-by-form.png`), fullPage: true });
    // While changes' entries wait to enter the log, the page says so, in the item's words, without scrolling sideways.
    check(await page.locator('[data-audit-behind]').count() === 0, `audit ${label}: a banner without an audit-log-behind item`);
    await page.goto(base + '/test/audit-behind?n=3', { waitUntil: 'networkidle' });
    const banner = await page.locator('[data-audit-behind]').allTextContents();
    check(banner.length === 1 && banner[0].startsWith('3 changes are waiting to enter the audit log; OpenFief keeps retrying.'), `audit ${label}: the banner says ${JSON.stringify(banner)}`);
    check(await sideways(page) <= 0, `audit ${label}: the banner scrolls sideways`);
    await page.screenshot({ path: path.join(out, `${label}-audit-behind.png`), fullPage: true });
    await page.goto(base + '/test/audit-behind?n=0', { waitUntil: 'networkidle' });
    check(await page.locator('[data-audit-behind]').count() === 0, `audit ${label}: the banner stays after the item is gone`);
    await ctx.close();
  }
}

// viewerEmpty checks a viewer the owner granted nothing yet (D-210): every page they have says plainly that nothing has
// been shared with them, with no chart and no error, at phone and desktop width.
async function viewerEmpty(browser) {
  for (const [label, options] of [['phone', { viewport: { width: 390, height: 844 }, isMobile: true, hasTouch: true }], ['desktop', { viewport: { width: 1280, height: 800 } }]]) {
    const ctx = await browser.newContext(options);
    const page = await ctx.newPage();
    await page.goto(base + '/test/sign-in-viewer');
    for (const target of ['/', '/accounts', '/sleeves', '/inbox']) {
      const response = await page.goto(base + target, { waitUntil: 'networkidle' });
      check(response && response.status() === 200, `viewer ${label} ${target}: status ${response && response.status()}`);
      check((await page.textContent('body')).includes('Nothing has been shared with you yet'), `viewer ${label} ${target}: no empty state`);
      check(await page.locator('canvas').count() === 0, `viewer ${label} ${target}: an empty chart`);
      check(await sideways(page) <= 0, `viewer ${label} ${target}: scrolls sideways`);
      await page.screenshot({ path: path.join(out, `${label}-viewer-empty${target === '/' ? '-overview' : target.replace('/', '-')}.png`), fullPage: true });
    }
    await ctx.close();
  }
}

// cachedPaths lists the path of every entry in every cache of the page's origin.
async function cachedPaths(page) {
  return page.evaluate(async () => {
    const urls = [];
    for (const name of await caches.keys()) {
      for (const request of await (await caches.open(name)).keys()) {
        urls.push(new URL(request.url).pathname);
      }
    }
    return urls;
  });
}

// isStatic says whether the service worker may cache url: a static file or the manifest, never a page.
function isStatic(url) {
  return url.startsWith('/static/') || url === '/manifest.webmanifest';
}

// app checks installability, the worker's cache, the offline page and sign-out, in a profile of its own: an
// incognito context is never installable.
async function app() {
  const profile = mkdtempSync(path.join(os.tmpdir(), 'openfief-ui-'));
  const ctx = await chromium.launchPersistentContext(profile, { ...browserOptions(), viewport: { width: 1280, height: 800 } });
  const page = ctx.pages()[0] || await ctx.newPage();
  await page.goto(base + '/test/sign-in', { waitUntil: 'networkidle' });
  await page.goto(base + '/', { waitUntil: 'networkidle' });
  await page.evaluate(() => navigator.serviceWorker.ready);
  await page.reload({ waitUntil: 'networkidle' });
  const cdp = await ctx.newCDPSession(page);
  const { installabilityErrors } = await cdp.send('Page.getInstallabilityErrors');
  check(installabilityErrors.length === 0, `not installable: ${JSON.stringify(installabilityErrors)}`);
  const manifest = await cdp.send('Page.getAppManifest');
  check(manifest.errors.length === 0, `manifest errors: ${JSON.stringify(manifest.errors)}`);
  check(await page.evaluate(() => navigator.serviceWorker.controller !== null), 'the service worker does not control the page');
  const cached = await cachedPaths(page);
  check(cached.length > 0, 'the service worker cached nothing');
  for (const url of cached) {
    check(isStatic(url), `the service worker cached ${url}`);
  }
  await ctx.setOffline(true);
  await page.goto(base + '/accounts', { waitUntil: 'load' }).catch(() => {});
  const offline = await page.textContent('body');
  check(offline.includes("can't be reached") && !offline.includes('Synthetic brokerage'), 'offline: a page instead of the offline page');
  await page.screenshot({ path: path.join(out, 'desktop-light-offline-navigation.png') });
  await ctx.setOffline(false);
  await page.goto(base + '/', { waitUntil: 'networkidle' });
  // Sign-out wipes the cache, and the login page then registers the worker again, which fills a new one at any moment. So count no
  // caches: an entry planted before the sign-out must be gone, and whatever is cached by now must be a static file.
  const planted = '/planted-before-sign-out';
  await page.evaluate(async (at) => (await caches.open((await caches.keys())[0])).put(at, new Response('synthetic')), planted);
  check((await cachedPaths(page)).includes(planted), 'the entry planted before the sign-out is not in the cache');
  await Promise.all([page.waitForURL('**/login'), page.click('form[action="/logout"] button')]);
  const left = (await cachedPaths(page)).filter((url) => !isStatic(url));
  check(left.length === 0, `sign-out left in the cache: ${JSON.stringify(left)}`);
  await ctx.close();
  rmSync(profile, { recursive: true, force: true });
}

// The IndexedDB database in which offline.js keeps the last overview (internal/views/ui/offline.go's offlineDB).
const offlineDB = 'openfief-offline';

// stored reads what the page's origin keeps besides the static cache: the IndexedDB databases' names, the kept
// overview's entries with its key's properties, and whether its bytes hold anything of the overview in plain text.
async function stored(page) {
  return page.evaluate(async (name) => {
    const dbs = (await indexedDB.databases()).map((d) => d.name);
    const out = { dbs, local: Object.keys(localStorage), session: Object.keys(sessionStorage) };
    if (!dbs.includes(name)) {
      return out;
    }
    const db = await new Promise((resolve, reject) => {
      const req = indexedDB.open(name);
      req.onsuccess = () => resolve(req.result);
      req.onerror = () => reject(req.error);
    });
    const get = (what) => new Promise((resolve, reject) => {
      const req = what(db.transaction('overview', 'readonly').objectStore('overview'));
      req.onsuccess = () => resolve(req.result);
      req.onerror = () => reject(req.error);
    });
    const entries = await get((s) => s.getAllKeys());
    const key = await get((s) => s.get('key'));
    const copy = await get((s) => s.get('copy'));
    db.close();
    out.entries = entries.map(String).sort();
    out.key = key && { cryptoKey: key instanceof CryptoKey, extractable: key.extractable, algorithm: key.algorithm.name, usages: key.usages.slice().sort() };
    out.exportRefused = await crypto.subtle.exportKey('raw', key).then(() => false, () => true);
    // Every way the overview could sit in the copy's bytes as text: UTF-8 read as Latin-1 keeps ASCII intact.
    const bytes = new Uint8Array(copy.data);
    const text = Array.from(bytes, (b) => String.fromCharCode(b)).join('');
    out.plain = ['Synthetic', 'PLN', 'sessionEnds', 'listed', 'core'].filter((s) => text.includes(s));
    out.sealed = copy.data instanceof ArrayBuffer && copy.iv instanceof Uint8Array && copy.iv.length === 12;
    return out;
  }, offlineDB);
}

// keptOverview checks D-151 in Chromium, in a profile of its own: opening the overview keeps it in IndexedDB,
// encrypted with AES-GCM under a key that can't be exported, and nothing else; offline, the overview's address shows
// that copy marked as offline with its time, and every other page the plain offline page; the copy is wiped on
// sign-out, when its session has ended, and when the server rejects the session.
async function keptOverview() {
  const profile = mkdtempSync(path.join(os.tmpdir(), 'openfief-ui-'));
  const ctx = await chromium.launchPersistentContext(profile, { ...browserOptions(), viewport: { width: 390, height: 844 }, isMobile: true, hasTouch: true });
  const page = ctx.pages()[0] || await ctx.newPage();
  const signIn = async () => {
    await page.goto(base + '/test/sign-in', { waitUntil: 'networkidle' });
    await page.goto(base + '/', { waitUntil: 'networkidle' });
    await page.evaluate(() => navigator.serviceWorker.ready);
    await page.waitForFunction(async (name) => (await indexedDB.databases()).some((d) => d.name === name), offlineDB);
  };
  await signIn();
  // A switch of the allocation pushes its URL into the history, for which htmx would keep the page it leaves.
  const switches = page.locator('#allocation nav a:not([aria-current])');
  if (await switches.count() > 0) {
    await switches.first().click();
    await page.waitForLoadState('networkidle');
  }
  const kept = await stored(page);
  check(kept.dbs.length === 1 && kept.dbs[0] === offlineDB, `databases kept: ${JSON.stringify(kept.dbs)}`);
  // htmx remembers only the current path in sessionStorage, never a page.
  check(kept.local.length === 0 && kept.session.every((k) => k === 'htmx-current-path-for-history'),
    `kept in localStorage or sessionStorage: ${JSON.stringify([kept.local, kept.session])}`);
  check(JSON.stringify(kept.entries) === '["copy","key"]', `kept entries: ${JSON.stringify(kept.entries)}`);
  check(kept.key && kept.key.cryptoKey && kept.key.extractable === false && kept.key.algorithm === 'AES-GCM',
    `the key is not a non-extractable AES-GCM CryptoKey: ${JSON.stringify(kept.key)}`);
  check(kept.exportRefused, 'the key can be exported');
  check(kept.sealed, 'the copy is not ciphertext with a 12-byte IV');
  check(kept.plain && kept.plain.length === 0, `the kept copy holds plain text: ${JSON.stringify(kept.plain)}`);

  await ctx.setOffline(true);
  await page.goto(base + '/', { waitUntil: 'load' }).catch(() => {});
  const shown = await page.waitForSelector('#offline-copy:not([hidden])', { timeout: 5000 }).then(() => true, () => false);
  check(shown, 'offline: the overview shows no kept copy');
  const copy = shown ? await page.textContent('#offline-copy') : '';
  check(copy.includes('Offline copy.') && copy.includes('when you last opened it, at '), 'offline: the copy is not marked as offline with its time');
  check(copy.includes('Synthetic brokerage') && copy.includes('66.7%') && copy.includes('1 500,00 PLN'), 'offline: the copy lacks the account, a share or the total');
  const labelled = await page.locator('#offline-copy .table.stack td[data-label]').count();
  check(labelled > 0, 'offline: the copy\'s tables are not labelled for the phone');
  await page.screenshot({ path: path.join(out, 'phone-light-offline-overview.png'), fullPage: true });
  await page.goto(base + '/accounts/acc-synthetic-1', { waitUntil: 'load' }).catch(() => {});
  check(await page.isHidden('#offline-copy') && !(await page.textContent('body')).includes('Synthetic brokerage'),
    'offline: another page shows the kept overview');
  await ctx.setOffline(false);

  await page.goto(base + '/', { waitUntil: 'networkidle' });
  await Promise.all([page.waitForURL('**/login'), page.click('.menu-toggle').then(() => page.click('form[action="/logout"] button'))]);
  await page.waitForLoadState('networkidle');
  const out1 = await stored(page);
  check(!out1.dbs.includes(offlineDB), `sign-out left the kept overview: ${JSON.stringify(out1.dbs)}`);

  // The session ends (the fakes' sessions end on 2030-01-02): offline, the copy is wiped unread.
  await signIn();
  await ctx.clock.setFixedTime(new Date('2030-01-03T00:00:00Z'));
  await ctx.setOffline(true);
  await page.goto(base + '/', { waitUntil: 'load' }).catch(() => {});
  await page.waitForFunction(async (name) => !(await indexedDB.databases()).some((d) => d.name === name), offlineDB, { timeout: 5000 })
    .catch(() => {});
  check(await page.isHidden('#offline-copy'), 'offline: a copy whose session ended is shown');
  check(!(await stored(page)).dbs.includes(offlineDB), 'offline: a copy whose session ended is not wiped');
  await ctx.setOffline(false);
  await ctx.clock.setFixedTime(new Date());

  // The server rejects the session (expired or revoked at the core): the next page wipes the copy.
  await signIn();
  await page.goto(base + '/test/ended-session', { waitUntil: 'networkidle' });
  check(page.url().endsWith('/login'), `a rejected session opened ${page.url()}`);
  check(!(await stored(page)).dbs.includes(offlineDB), 'a rejected session left the kept overview');
  await ctx.close();
  rmSync(profile, { recursive: true, force: true });
}

const server = await serve();
const turnstileServer = await serve(turnstileAddr, { OPENFIEF_UI_TURNSTILE: '1' });
const browser = await chromium.launch(browserOptions());
try {
  for (const scheme of ['light', 'dark']) {
    await shoot(browser, `phone-${scheme}`, { viewport: { width: 390, height: 844 }, colorScheme: scheme, isMobile: true, hasTouch: true });
  }
  await shoot(browser, 'phone360-light', { viewport: { width: 360, height: 780 }, colorScheme: 'light', isMobile: true, hasTouch: true });
  await shoot(browser, 'desktop-light', { viewport: { width: 1280, height: 800 }, colorScheme: 'light' });
  await phoneMenu(browser);
  await phoneRows(browser);
  await removedRedirect(browser);
  await askBox(browser);
  await askModelBox(browser);
  await askConversation(browser);
  await opinionsAndTheses(browser);
  await withoutTurnstile(browser);
  await clientEventsSetting(browser);
  await turnstileBox(browser);
  await turnstilePassCap(browser);
  await turnstileOnDemand(browser);
  await askProgress(browser);
  await recordPages(browser);
  await passkeyCheck(browser);
  await addPasskey(browser);
  await approvals(browser);
  await fiefs(browser);
  await sales(browser);
  await kills(browser);
  await fiefChanges(browser);
  await returnAfterLogin(browser);
  await people(browser);
  await auditLog(browser);
  await viewerEmpty(browser);
  await app();
  await keptOverview();
} finally {
  await browser.close();
  process.kill(-server.pid);
  process.kill(-turnstileServer.pid);
}
if (failures.length > 0) {
  console.error(`${failures.length} browser check(s) failed`);
  process.exit(1);
}
console.log(`browser checks passed; screenshots in ${out}`);
