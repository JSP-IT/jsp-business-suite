// The journeys of scripts/journeys.sh, which finds Playwright and reads the settings. See its --help.
//
// Each journey is one person's task that goes through several apps. It uses the same links and buttons as people do
// and checks what they would see: the right page, the right record, and no "sign in again" on the way. The texts are
// looked up in Finnish and English, because the apps remember each person's own language.
import { createHash, randomBytes } from 'node:crypto';
import { mkdir, mkdtemp, writeFile } from 'node:fs/promises';
import { createRequire } from 'node:module';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import care from './journeys/care.mjs';
import sales from './journeys/sales.mjs';
import { acceptedQuotation, amount, check, deleteProject, deleteQuotation, escape, Failure, issueInvoice, tidily, undoInvoice } from './journeys/tools.mjs';
import work from './journeys/work.mjs';

const names = [];
let modules = process.cwd();
let pictures = null;
let write = false;
let headed = false;
let list = false;
let coverage = null;
const args = process.argv.slice(2);
for (let i = 0; i < args.length; i++) {
  if (args[i] === '--modules') modules = args[++i];
  else if (args[i] === '--pictures') pictures = args[++i] ?? stop('--pictures needs a folder');
  else if (args[i] === '--write') write = true;
  else if (args[i] === '--headed') headed = true;
  else if (args[i] === '--list') list = true;
  else if (args[i] === '--coverage') coverage = args[++i] ?? stop('--coverage needs a file');
  else if (args[i].startsWith('-')) stop(`Unknown option: ${args[i]}`);
  else names.push(args[i]);
}

function stop(message) {
  console.error(message);
  process.exit(2);
}

const base = (process.env.PORTAL_URL || 'http://localhost:8480').replace(/\/+$/, '');
const roles = ['supervisor', 'employee', 'finance', 'hr', 'admin'];
const people = Object.fromEntries(roles.map((role) => {
  const name = `JOURNEY_${role.toUpperCase()}`;
  return [role, { role, email: process.env[name], password: process.env[`${name}_PASSWORD`] || process.env.JOURNEY_PASSWORD }];
}));

const signInAgain = /kirjaudu uudelleen|sign in again|kirjautumisesi .* (päättynyt|vanhentunut)|your sign-in .* (ended|expired)/i;

// One person's browser. The sign-in is done once and shared by the journeys of the same person.
class Person {
  constructor(context, page, journey) {
    Object.assign(this, { context, page, journey });
    // The browser's own question, such as before cancelling, is answered yes.
    page.on('dialog', (dialog) => dialog.accept());
  }

  async settle(page = this.page) {
    await page.waitForLoadState('load');
    await page.waitForLoadState('networkidle', { timeout: 4000 }).catch(() => {});
  }

  async dashboard() {
    await this.page.goto(`${base}/`);
    await this.settle();
  }

  // The apps on the dashboard: the name and the sign-in link of each tile, as the person sees them.
  async tiles() {
    return this.page.locator('li.tile h3 a[href*="/auth/oidc/login"]').evaluateAll((links) =>
      links.map((a) => ({ name: a.textContent.trim(), href: a.href, id: a.closest('li').className.match(/\bm-([a-z-]+)/)?.[1] })));
  }

  // The address of an app from its tile. The person may have hidden the app or lack the role for it.
  async app(id) {
    this.apps ??= (await this.dashboard(), Object.fromEntries((await this.tiles()).map((t) => [t.id, t])));
    check(this.apps[id], `The dashboard shows no app "${id}" to this person (has ${Object.keys(this.apps).join(', ')})`);
    return new URL(this.apps[id].href).origin;
  }

  // Opens a page of an app through its sign-in, as the dashboard's links do.
  async open(id, path = '/') {
    const origin = await this.app(id);
    await this.visit(`${origin}/auth/oidc/login?next=${encodeURIComponent(path)}`, origin);
  }

  async visit(url, origin = new URL(url).origin, page = this.page) {
    const response = await page.goto(url);
    await this.settle(page);
    await this.arrived(origin, response, page);
  }

  // The page is the app's own: no error page, no sign-in form and no notice to sign in again.
  async arrived(origin, response, page = this.page) {
    const at = new URL(page.url());
    check(!response || response.status() < 400, `${at.origin}${at.pathname} answered ${response?.status()}`);
    check(at.origin === origin, `Expected a page of ${origin}, got ${at.origin}${at.pathname}`);
    check(!(await page.locator('#kc-login, input[type=password]').count()), `${at.origin}${at.pathname} asks to sign in`);
    // The apps that draw their pages in the browser show nothing until their data has come.
    await page.waitForFunction(() => document.body?.innerText.trim().length > 40, null, { timeout: 15000 }).catch(() => {});
    const text = await page.locator('body').innerText();
    check(text.trim().length > 40, `${at.origin}${at.pathname} is empty`);
    const notice = text.split('\n').find((line) => signInAgain.test(line));
    check(!notice, `${at.origin}${at.pathname} says: ${notice}`);
  }

  // Follows a link that opens a new tab and returns the tab.
  async newTab(link, opener = this.page) {
    const [tab] = await Promise.all([this.context.waitForEvent('page', { predicate: (p) => p !== opener, timeout: 10_000 }), link.click()]);
    await this.settle(tab);
    return tab;
  }

  async see(locator, what, timeout = 12_000) {
    await locator.first().waitFor({ state: 'visible', timeout }).catch(() => {
      throw new Failure(`Did not find ${what} on ${locator.page().url()}`);
    });
    return locator.first();
  }

  button(name) {
    return this.page.getByRole('button', { name });
  }

  async step(text) {
    this.journey.steps.push(text);
    if (pictures) await this.picture(`${this.journey.name}-${this.journey.steps.length}`);
  }

  async picture(name, page = this.page) {
    const file = join(pictures ?? (pictures = await mkdtemp(join(tmpdir(), 'suite-journeys-'))), `${name}.png`);
    await page.screenshot({ path: file }).catch(() => {});
    return file;
  }

  // A picture of each open page of this person.
  async pictures(name) {
    const files = [];
    for (const [i, page] of this.context.pages().entries()) files.push(await this.picture(`${name}-${i + 1}`, page));
    return files;
  }

  note(text) {
    this.journey.notes.push(text);
  }
}

// The numbers on the apps' tiles that count open matters, and the rows of Today that must agree with them: `late` are the
// open items before today, `day` those of today that are not done. `least`: Today may have more, such as an unread handover
// beside those to acknowledge, or a decision that came today and is not late.
const counted = [
  { app: 'checklists', numbers: ['overdue'], rows: ['late'] },
  { app: 'checklists', numbers: ['due_today'], rows: ['day'] },
  { app: 'meetings', numbers: ['overdue_actions'], rows: ['late'] },
  { app: 'contracts', numbers: ['overdue'], rows: ['late'] },
  { app: 'documents', numbers: ['expired'], rows: ['late'] },
  { app: 'onboarding', numbers: ['overdue_tasks'], rows: ['late'], or: ['my_overdue_tasks'] },
  { app: 'calendar', numbers: ['overdue'], rows: ['late'] },
  { app: 'calendar', numbers: ['due_today'], rows: ['day'] },
  { app: 'equipment', numbers: ['overdue'], rows: ['late'] },
  { app: 'equipment', numbers: ['due_today'], rows: ['day'] },
  { app: 'handovers', numbers: ['to_acknowledge', 'overdue_followups'], rows: ['late', 'day'], least: true },
  { app: 'staff', numbers: ['absences_to_decide'], rows: ['late', 'day'], least: true },
  { app: 'timesheet', numbers: ['weeks_to_approve', 'weeks_to_submit'], rows: ['late', 'day'], least: true },
  { app: 'projects', numbers: ['overdue'], rows: ['late'] },
  { app: 'projects', numbers: ['due_today'], rows: ['day'] },
  { app: 'invoices', numbers: ['overdue'], rows: ['late'] },
];

// Runs in the page: what is wrong with its header at this width, or null. `home` is the dashboard's address, whose link
// must come first in an app's header.
function headerProblem({ home }) {
  const at = (e) => e.getBoundingClientRect();
  const name = (e) => (e.innerText || e.getAttribute('aria-label') || e.tagName).trim().replace(/\s+/g, ' ').slice(0, 24);
  const visible = (e) => {
    const r = at(e);
    if (e.closest('details:not([open])') && !e.closest('summary')) return false;
    return r.width > 2 && r.height > 2 && r.top < 200 && r.bottom > 0
      && e.checkVisibility({ contentVisibilityAuto: true, opacityProperty: true, visibilityProperty: true });
  };
  const all = [...document.querySelectorAll('header, aside, nav')].filter(visible);
  const parts = new Set();
  for (const root of all) {
    for (const e of root.querySelectorAll('a, button, select, summary, span, strong, small')) {
      const control = e.matches('a, button, select, summary');
      const text = !e.closest('a, button, select, summary') && [...e.childNodes].some((n) => n.nodeType === 3 && n.data.trim());
      if ((control || text) && visible(e) && !/bell/.test(`${e.className} ${e.parentElement.className}`)) parts.add(e);
    }
  }
  const items = [...parts];
  if (!items.length) return 'no header';
  for (const [i, a] of items.entries()) {
    const x = at(a);
    if (x.right > innerWidth + 2 || (x.left < -2 && x.right > 2)) return `"${name(a)}" is outside the screen`;
    for (const b of items.slice(i + 1)) {
      const y = at(b);
      const over = Math.min(x.right, y.right) - Math.max(x.left, y.left) > 4 && Math.min(x.bottom, y.bottom) - Math.max(x.top, y.top) > 8;
      if (over && !a.contains(b) && !b.contains(a)) return `"${name(a)}" and "${name(b)}" are on top of each other`;
    }
  }
  if (document.documentElement.scrollWidth > innerWidth + 1) return `the page is ${document.documentElement.scrollWidth} px wide`;
  if (!home) return null;
  const link = [...document.querySelectorAll('a[href]')].find((a) => a.href.replace(/\/$/, '') === home && visible(a));
  if (!link) return 'no link back to the dashboard';
  const says = link.innerText.replace(/\s+/g, ' ').trim();
  if (!/^\W*Business Suite$/.test(says)) return `the link back says "${says}"`;
  const before = items.find((e) => e.matches('a') && e !== link && at(e).bottom <= at(link).bottom + 8 && at(e).left < at(link).left);
  return before ? `"${name(before)}" is before the link back` : null;
}

// Runs in the page: the buttons, links and fields that a narrow screen cuts away, although nothing scrolls to them.
function cutControls() {
  const cut = new Set();
  for (const control of document.querySelectorAll('a[href], button, input:not([type=hidden]), select, textarea, summary')) {
    if (!control.checkVisibility({ opacityProperty: true, visibilityProperty: true })) continue;
    const box = control.getBoundingClientRect();
    if (box.width < 4 || box.height < 4 || box.bottom < 0) continue; // for screen readers only, or a skip link
    const name = (control.innerText || control.getAttribute('aria-label') || control.id || control.tagName).trim().slice(0, 30);
    if (control.matches('input:not([type=checkbox], [type=radio]), select, textarea') &&
      box.right > control.parentElement.getBoundingClientRect().right + 3) cut.add(name);
    for (let around = control.parentElement; around; around = around.parentElement) {
      const style = getComputedStyle(around);
      if (/auto|scroll/.test(style.overflowX) || style.position === 'fixed') break;
      const edge = around.getBoundingClientRect();
      if (/hidden|clip/.test(style.overflowX) && style.textOverflow !== 'ellipsis' && edge.width > 4 &&
        (box.right > edge.right + 3 || box.left < edge.left - 3)) cut.add(name);
    }
  }
  return [...cut];
}

const journeys = {
  access: {
    each: ['supervisor', 'employee', 'finance', 'hr', 'admin'],
    async run({ person }) {
      await person.dashboard();
      const tiles = await person.tiles();
      check(tiles.length > 0, 'The dashboard shows no apps');
      const broken = [];
      for (const tile of tiles) {
        try {
          await person.visit(tile.href, new URL(tile.href).origin);
        } catch (e) {
          broken.push(`${tile.name}: ${e.message.split('\n')[0]}`);
        }
      }
      check(!broken.length, broken.join('; '));
      await person.step(`${tiles.length} apps opened: ${tiles.map((t) => t.id).join(', ')}`);
    },
  },

  today: {
    each: ['supervisor', 'employee', 'finance', 'hr', 'admin'],
    async run({ person }) {
      const { page } = person;
      const box = page.locator('[data-only-mine]');
      const read = async () => {
        await person.see(page.locator('section.today .feed-group, section.today .feed > p'), 'the items of Today');
        await person.settle();
        return page.locator('section.today .feed-item').evaluateAll((all) => all.map((li) => ({
          app: li.className.match(/\bm-([a-z-]+)/)?.[1],
          when: { overdue: 'late', allday: 'day' }[li.closest('.feed-group').dataset.group] ?? li.closest('.feed-group').dataset.group,
          done: li.classList.contains('tone-good'),
          title: li.querySelector('.what').textContent.replace(/\s+/g, ' ').trim(),
        })));
      };
      await person.dashboard();
      if (await box.isChecked()) {
        await box.uncheck();
        await person.dashboard();
      }
      const rows = await read();
      const numbers = await page.locator('li.tile [data-number]').evaluateAll((all) => all.map((li) => ({
        app: li.closest('li.tile').className.match(/\bm-([a-z-]+)/)?.[1], id: li.dataset.number, value: Number(li.dataset.value),
      })));
      check(numbers.length > 0, 'The tiles show no numbers');
      const wrong = [];
      let compared = 0;
      for (const c of counted) {
        const values = (ids) => numbers.filter((n) => n.app === c.app && ids.includes(n.id));
        const of = values(c.numbers).length ? values(c.numbers) : values(c.or ?? []);
        if (!of.length) continue; // the person does not have the app, or not this number
        compared++;
        const number = of.reduce((sum, n) => sum + n.value, 0);
        const found = rows.filter((r) => r.app === c.app && c.rows.includes(r.when) && !r.done).length;
        if (c.least ? found < number : found !== number) wrong.push(`${c.app} says ${of.map((n) => `${n.id} ${n.value}`).join(' + ')}, Today has ${found}`);
      }
      check(!wrong.length, wrong.join('; '));
      await person.step(`${compared} numbers of the tiles agree with the ${rows.length} rows of Today`);

      // Only my tasks: a part of the same rows, remembered on the next visit, and everything comes back.
      const reload = page.waitForResponse((r) => new URL(r.url()).pathname === '/feed');
      await box.check();
      await reload;
      const mine = await read();
      const all = new Set(rows.map((r) => `${r.app} ${r.title}`));
      const strange = mine.find((r) => !all.has(`${r.app} ${r.title}`));
      check(!strange, `Only my tasks shows "${strange?.title}", which is not among all the items`);
      const untold = await page.locator('section.today').innerText().then((t) => t.match(/(?:mikä on omaasi|what is yours): (.*)/)?.[1]);
      check(!untold, `These apps do not tell what is the person's own: ${untold}`);
      await person.dashboard();
      check(await box.isChecked(), 'Only my tasks is not remembered');
      check((await read()).length === mine.length, 'Only my tasks shows other items after a reload');
      await box.uncheck();
      await person.dashboard();
      check((await read()).length === rows.length, 'All the items do not come back');
      await person.step(`Only my tasks shows ${mine.length} of them, and is remembered`);
    },
  },

  header: {
    who: ['admin'],
    async run({ admin: person }) {
      const { page } = person;
      const usual = page.viewportSize();
      await person.dashboard();
      const tiles = [{ id: 'dashboard', href: `${base}/`, own: true }, ...(await person.tiles())];
      const wrong = [];
      for (const tile of tiles) {
        await person.visit(tile.href, new URL(tile.href).origin);
        for (const width of [1920, 1366, 1200, 1024, 768, 390, 320]) {
          await page.setViewportSize({ width, height: 800 });
          // The browser apps draw their header after the page has loaded, and a menu may slide away first.
          let found = await page.evaluate(headerProblem, { home: tile.own ? null : base });
          for (let i = 0; found && i < 10; i++) {
            await page.waitForTimeout(150);
            found = await page.evaluate(headerProblem, { home: tile.own ? null : base });
          }
          if (found) wrong.push(`${tile.id} at ${width} px: ${found}`);
        }
        await page.setViewportSize(usual);
      }
      check(!wrong.length, wrong.join('; '));
      await person.step(`The headers of ${tiles.length - 1} apps and the dashboard fit from a phone to a wide screen, with the link back first`);
    },
  },

  widths: {
    who: ['admin'],
    async run({ admin: person }) {
      await person.dashboard();
      const queue = [{ id: 'dashboard', href: `${base}/` }, ...(await person.tiles())];
      const count = queue.length - 1;
      const wrong = [];
      let pages = 0;
      // Three apps at a time, each in a tab of its own.
      await Promise.all([0, 1, 2].map(async () => {
        const page = await person.context.newPage();
        for (let app = queue.shift(); app; app = queue.shift()) {
          const { origin } = new URL(app.href);
          await person.visit(app.href, origin, page);
          // The pages of the menus; not what signs out, changes the language or downloads a file.
          const menu = await page.locator('header a[href], nav a[href], aside a[href]').evaluateAll((links, own) =>
            links.map((a) => a.href).filter((h) => h.startsWith(`${own}/`) && !/logout|language|lang=|locale|\/auth\/|\.(csv|pdf|json|ics)\b|#(?!\/)/i.test(h)), origin);
          for (const href of [...new Set([`${origin}/`, ...menu])].slice(0, 20)) {
            const response = await page.goto(href, { waitUntil: 'load' });
            pages++;
            const path = href.slice(origin.length);
            if (response && response.status() >= 400) wrong.push(`${app.id} ${path} answered ${response.status()}`);
            await page.waitForTimeout(400);
            for (const width of [1024, 768, 390, 320]) {
              await page.setViewportSize({ width, height: 800 });
              await page.waitForTimeout(100);
              const wide = await page.evaluate(() => (document.documentElement.scrollWidth > innerWidth + 1 ? document.documentElement.scrollWidth : 0));
              if (wide) wrong.push(`${app.id} ${path} is ${wide} px wide on a screen of ${width} px`);
              for (const name of await page.evaluate(cutControls)) wrong.push(`${app.id} ${path} cuts "${name}" on a screen of ${width} px`);
            }
            await page.setViewportSize({ width: 1280, height: 900 });
          }
        }
        await page.close();
      }));
      check(!wrong.length, wrong.join('; '));
      await person.step(`${pages} pages in the menus of ${count} apps and the dashboard fit a phone, a tablet and a small laptop, with every button and field in sight`);
    },
  },

  language: {
    who: ['supervisor'],
    alone: true,
    async run({ supervisor: person }) {
      const { page } = person;
      const shown = () => page.evaluate(() => document.documentElement.lang.slice(0, 2));
      // The app may load its page again, or draw it again, when it hears of the language.
      const becomes = async (language, what) => {
        await page.waitForFunction((l) => document.documentElement.lang.startsWith(l), language, { timeout: 8000 }).catch(() => {});
        if ((await shown()) !== language) wrong.push(`${what} is in ${await shown()}, not ${language}`);
      };
      const wrong = [];
      const choose = async (language) => {
        await person.dashboard();
        if ((await shown()) === language) return;
        await Promise.all([page.waitForLoadState('load'), page.locator(`a[href^="/language?lang=${language}"]`).click()]);
        await person.settle();
        await becomes(language, 'the dashboard');
      };
      await person.dashboard();
      const usual = await shown();
      const other = usual === 'fi' ? 'en' : 'fi';
      const tiles = await person.tiles();
      const origins = tiles.map((tile) => [tile.id, new URL(tile.href).origin]);
      const named = [];
      try {
        for (const language of [other, usual]) {
          await choose(language);
          const names = await person.tiles();
          for (const tile of names) {
            await person.visit(tile.href, new URL(tile.href).origin);
            await becomes(language, tile.id);
            // The app has the same name as on the dashboard: Finnish in Finnish and English in English.
            const own = await page.evaluate(() => [document.title, ...[...document.querySelectorAll('header, aside')].map((e) => e.innerText)].join(' '));
            if (!own.includes(tile.name)) wrong.push(`${tile.id} does not call itself "${tile.name}" in ${language}`);
          }
          named.push(new Set(names.map((tile) => tile.name)));
        }
        const same = [...named[0]].filter((name) => named[1].has(name));
        if (same.length) wrong.push(`the dashboard has the same name in both languages: ${same.join(', ')}`);
        check(!wrong.length, wrong.join('; '));
        await person.step(`${tiles.length} apps open in the language and with the name of the dashboard, first in ${other} and then in ${usual}`);

        // The apps are signed in to already: a bookmark or a link from another app has no language in it. An app may have
        // asked the dashboard a moment ago, and asks again after a minute.
        await choose(other);
        await page.waitForTimeout(61000);
        for (const [id, origin] of origins) {
          await person.visit(`${origin}/`, origin);
          await becomes(other, `${id} from a bookmark`);
        }
        check(!wrong.length, wrong.join('; '));
        await person.step(`${tiles.length} apps follow also when they are opened from a bookmark`);
      } finally {
        await choose(usual);
      }

      // An app's own switch changes the whole suite.
      const switches = (language) => page.locator(`button[lang=${language}], select:has(option[value=${language}])`).first();
      let changed = 0;
      try {
        for (const tile of await person.tiles()) {
          await person.visit(tile.href, new URL(tile.href).origin);
          await becomes(usual, tile.id);
          const button = switches(other);
          if (!(await button.count()) || !(await button.isVisible())) continue;
          const answered = page.waitForResponse((r) => r.request().method() !== 'GET' && r.status() < 400, { timeout: 5000 }).catch(() => {});
          if (await button.evaluate((e) => e.matches('select'))) await button.selectOption(other);
          else await button.click();
          await answered;
          await becomes(other, tile.id);
          await person.dashboard();
          if ((await shown()) !== other) wrong.push(`the dashboard does not follow the switch of ${tile.id}`);
          changed++;
          await choose(usual);
        }
        check(!wrong.length, wrong.join('; '));
        check(changed > 0, 'No app has a language switch in its header');
        await person.step(`The switch of ${changed} apps changes the dashboard too`);
      } finally {
        await choose(usual);
      }
    },
  },

  morning: {
    who: ['supervisor'],
    async run({ supervisor: person }) {
      await person.dashboard();
      const links = await person.page.locator('section.today a[href*="/auth/oidc/login"]').evaluateAll((all) =>
        all.map((a) => ({ title: a.textContent.trim(), href: a.href, app: new URL(a.href).host })));
      check(links.length > 0, "Today's list is empty: is the example data added?");
      const first = [...new Map(links.reverse().map((l) => [l.app, l])).values()];
      check(first.length > 1, `Today's list has items of one app only: ${first[0].app}`);
      await person.step(`Today has ${links.length} items of ${first.length} apps`);
      for (const link of first) {
        await person.dashboard();
        // Two items can have the same title, so the link is found by its address.
        const target = person.page.locator(`section.today a[href="${link.href}"]`).first();
        // A long group shows its first items; the rest open from a line under them.
        const folded = person.page.locator('section.today details:not([open])').filter({ has: person.page.locator(`a[href="${link.href}"]`) });
        if (!(await target.isVisible()) && (await folded.count())) await folded.first().locator('summary').click();
        await Promise.all([person.page.waitForURL((u) => u.host === link.app), target.click()]);
        await person.settle();
        await person.arrived(new URL(link.href).origin, null);
        const back = person.page.locator(`a[href^="${base}"]`);
        check(await back.count(), `${link.app} has no link back to the suite`);
      }
      await person.step(`Each app opened from its item: ${first.map((l) => l.app.split('.')[0]).join(', ')}`);
      await person.visit(`${base}/notifications`);
      await person.step('Notifications opened');
    },
  },

  calendar: {
    who: ['supervisor'],
    async run({ supervisor: person }) {
      await person.open('calendar', '/#/');
      const { page } = person;
      const layer = await person.see(page.locator('.layer-toggle input'), "the switch for the other apps' deadlines");
      const wasOn = await layer.isChecked();
      if (!wasOn) await layer.check();
      try {
        const marker = await person.see(page.locator('.wheel-layer-marker'), "the other apps' deadlines in the wheel");
        await person.settle();
        const notes = (await page.locator('.layer-notes').innerText()).trim();
        check(!notes, `The calendar says: ${notes}`);
        const labels = await page.locator('.wheel-layer-marker').evaluateAll((all) => all.map((m) => m.getAttribute('aria-label')));
        const apps = new Set(labels.flatMap((l) => [...l.matchAll(/\(([^()]+)\)(?=;|$)/g)].map((m) => m[1])));
        await person.step(`${labels.length} days with deadlines of ${[...apps].join(', ')}`);
        await marker.focus();
        await page.keyboard.press('Enter');
        const link = await person.see(page.locator('.layer-detail a'), 'the link to the app in the opened item');
        const target = new URL(await link.getAttribute('href'));
        const tab = await person.newTab(link);
        await person.arrived(target.origin, null, tab);
        await tab.close();
        await person.step(`An item opened in ${target.host}`);
        await page.keyboard.press('Escape');
      } finally {
        if (!wasOn) await layer.uncheck({ timeout: 3000 }).catch(() => {});
      }
    },
  },

  meeting: {
    who: ['supervisor'],
    async run({ supervisor: person }) {
      const { page } = person;
      await person.open('meetings', '/meetings?status=planned');
      const origin = new URL(page.url()).origin;
      await person.see(page.locator('a[href^="/meetings/"]'), 'a planned meeting');
      const paths = [...new Set(await page.locator('a[href^="/meetings/"]').evaluateAll((all) =>
        all.map((a) => a.getAttribute('href')).filter((h) => /^\/meetings\/\d+$/.test(h))))];
      // The first planned meeting that has a time and no room yet.
      let found = false;
      for (const path of paths.slice(0, 12)) {
        await person.visit(origin + path);
        found = await person.button(/^(Varaa huone|Book a room)$/).first().isEnabled({ timeout: 1000 }).catch(() => false);
        if (found) break;
      }
      check(found, `None of the ${paths.length} planned meetings can take a room`);
      const title = (await page.getByRole('heading', { level: 1 }).innerText()).trim();
      await person.button(/^(Varaa huone|Book a room)$/).first().click();
      const dialog = page.getByRole('dialog');
      await person.see(dialog.getByRole('radio'), 'the rooms of Office Booking');
      const rooms = await dialog.getByRole('radio').count();
      const free = await dialog.locator('input[type=radio]:not([disabled])').count();
      check(free > 0, `None of the ${rooms} rooms is free for "${title}"`);
      await person.step(`"${title}": ${free} of ${rooms} rooms are free`);
      await dialog.getByRole('button', { name: /^(Peruuta|Cancel)$/ }).last().click();
      await page.getByRole('tab', { name: /^(Esityslista|Agenda)/ }).click();
      await (await person.see(person.button(/Lisää muista sovelluksista|Add from other apps/), 'the button for topics')).click();
      const topics = page.getByRole('dialog').getByRole('checkbox');
      await person.see(topics, 'topics from the other apps');
      check(!signInAgain.test(await page.getByRole('dialog').innerText()), 'The topics ask to sign in again');
      await person.step(`${await topics.count()} topics offered from the other apps`);
      // Closed without saving: this journey changes nothing.
      await page.keyboard.press('Escape');
    },
  },

  money: {
    who: ['finance'],
    async run({ finance: person }) {
      const { page } = person;
      await person.open('cashflow', '/#/plan');
      const linked = page.getByRole('region', { name: /^(Muista sovelluksista|From other apps)$/ });
      const quotes = await person.app('quotes');
      const contracts = await person.app('contracts');
      const accepted = linked.getByRole('row', { name: /Hyväksytty|Accepted/ }).filter({ has: page.locator(`a[href^="${quotes}/"]`) });
      await person.see(accepted, 'an accepted quotation in the linked payments');
      const expected = amount((await accepted.first().getByRole('cell').allInnerTexts()).at(-2));
      const link = accepted.first().getByRole('link').first();
      const number = (await link.innerText()).match(/[A-Z][A-Z0-9-]*\d/)?.[0];
      await person.step(`The forecast has the accepted quotation ${number}, ${expected} €`);

      const quote = await person.newTab(link);
      await person.arrived(quotes, null, quote);
      const summary = quote.getByRole('complementary', { name: /^(Yhteenveto|Summary)$/ });
      const summaryText = await summary.innerText();
      const totals = summaryText.split('\n').map(amount);
      check(totals.includes(expected), `The forecast has ${expected} € for ${number}, but the quotation's summary has ${totals.filter(Boolean).join(', ')}`);
      const panel = quote.getByRole('region', { name: /^(Sopimus|Contract)$/ });
      check(await panel.count(), `The accepted quotation ${number} offers no contract`);
      const quoteTitle = await quote.getByRole('textbox', { name: /^(Otsikko|Title)$/ }).inputValue();
      const made = await panel.locator(`a[href^="${contracts}/"]`).count();
      await person.step(`The quotation has the same total and ${made ? 'links to its contract' : 'offers to make the contract'}`);
      await quote.close();

      const contractLink = linked.locator(`a[href^="${contracts}/"]`).first();
      await person.see(contractLink, 'a contract in the linked payments');
      const contractName = (await contractLink.innerText()).replace(/\s*\(.*$/, '').trim();
      const contract = await person.newTab(contractLink);
      await person.arrived(contracts, null, contract);
      const heading = (await contract.getByRole('heading', { level: 1 }).innerText()).trim();
      check(contractName.includes(heading), `The forecast's "${contractName}" opened the contract "${heading}"`);
      await contract.close();
      await person.step(`The contract "${heading}" opened from the forecast`);

      // The example data of the apps should tell the same story.
      if (!made && quoteTitle) {
        await person.open('contracts', `/contracts?q=${encodeURIComponent(quoteTitle)}`);
        const twin = page.getByRole('link', { name: new RegExp(`^${escape(quoteTitle)}`) });
        if (await twin.count()) {
          person.note(`Contract Reminder has a contract "${quoteTitle}", but the quotation ${number} does not know it`);
        }
      }
    },
  },

  hr: {
    who: ['hr'],
    async run({ hr: person }) {
      const { page } = person;
      await person.open('onboarding', '/plans?status=active');
      const plan = await person.see(page.locator('table a[href*="/plans/"]'), 'an active plan');
      const newcomer = (await plan.innerText()).trim();
      await plan.click();
      await person.settle();
      await person.see(page.getByRole('heading', { level: 2, name: /^(Voimassa pidettävät asiakirjat|Documents to keep valid)$/ }), 'the documents of the newcomer');
      await person.see(page.getByRole('heading', { level: 2, name: /^(Työpiste ensimmäisiksi päiviksi|Workspace for the first days)$/ }), 'the workspace of the newcomer');
      await person.arrived(await person.app('onboarding'), null);
      const url = page.url().split('?')[0];
      await person.button(/^(Näytä vapaat|Show free)$/).click();
      await person.settle();
      await person.see(page.locator('#workspace-results, [id*=workspace]').getByText(/\S/), 'the free desks of Office Booking');
      await person.arrived(await person.app('onboarding'), null);
      await person.step(`The plan of ${newcomer} shows the free desks of Office Booking`);
      await person.visit(`${url}?document=add`);
      const kinds = await page.getByRole('region', { name: /^(Voimassa pidettävät asiakirjat|Documents to keep valid)$/ }).getByRole('radio').count();
      check(kinds > 0, 'The categories of Document Expiry Tracker are not offered');
      await person.step(`${kinds} document categories of Document Expiry Tracker are offered`);
      await person.open('staff', '/employees');
      await person.see(page.getByRole('heading', { level: 1 }), 'the directory');
      const known = await page.getByText(newcomer).count();
      await person.step(`The directory of Staff Manager opened`);
      if (!known) person.note(`The newcomer ${newcomer} is not in the directory of Staff Manager`);
    },
  },

  handover: {
    who: ['supervisor'],
    async run({ supervisor: person }) {
      const { page } = person;
      await person.open('equipment', '/');
      const equipment = new URL(page.url()).origin;
      await person.visit(`${equipment}/equipment`);
      const tag = (await page.locator('main').innerText()).match(/\b[A-ZÅÄÖ]{2,}(?:-[A-Z0-9ÅÄÖ]+)+\b/)?.[0];
      check(tag, 'Equipment Checkout lists no equipment');
      await person.open('handovers', '/history');
      const links = await page.locator('main a[href*="/handovers/"]').evaluateAll((all) =>
        all.map((a) => a.href).filter((h) => /\/handovers\/\d+$/.test(h)));
      check(links.length > 0, 'The history has no handovers');
      await person.visit(links[0]);
      const title = (await page.getByRole('heading', { level: 1 }).innerText()).trim();
      const search = await person.see(page.getByRole('searchbox', { name: /^(Hae väline|Find an item)$/ }), 'the search for equipment');
      await search.fill(tag);
      const card = page.getByRole('region', { name: /^(Välineongelmat|Equipment problems)$/ });
      await card.getByRole('button', { name: /^(Hae|Search)$/ }).click();
      await person.see(card.getByText(tag), `${tag} of Equipment Checkout`);
      await person.step(`"${title}" found ${tag} of Equipment Checkout`);
      // Not sent: a reported problem would stay in both apps.
    },
  },

  links: {
    who: ['supervisor'],
    async run({ supervisor: person }) {
      // A link in an email or a chat opens the app before it knows the person: after the sign-in the person must be on
      // the page of the link and not on the front page. The links are pressed on a page of no site, as in a mail program.
      const pages = {
        checklists: '/history', meetings: '/actions', booking: '/bookings', contracts: '/contracts', documents: '/documents',
        onboarding: '/plans', quotes: '/quotes', calendar: '/#/settings', pricelists: '/#/lists', equipment: '/equipment',
        handovers: '/history', cashflow: '/#/plan', staff: '/absences', timesheet: '/account',
        customers: '/customers', projects: '/deadlines', invoices: '/customers',
      };
      await person.app('checklists');
      const lost = [];
      const ids = Object.keys(person.apps).filter((id) => pages[id]);
      for (const id of ids) {
        const target = (await person.app(id)) + pages[id];
        const mail = await person.context.newPage();
        await mail.setContent(`<a href="${target}" target="_blank" rel="noopener noreferrer">link</a>`);
        const tab = await person.newTab(mail.locator('a'), mail);
        await tab.waitForURL((u) => u.href.startsWith(target), { timeout: 5000 }).catch(() => {});
        if (!tab.url().startsWith(target)) lost.push(`${id}: ${pages[id]} opened ${tab.url().slice(0, 90)}`);
        await tab.close();
        await mail.close();
      }
      check(!lost.length, `The page of the link was lost in the sign-in. ${lost.join('; ')}`);
      await person.step(`A link from outside opened its page in ${ids.length} apps`);
    },
  },

  pages: {
    who: ['supervisor'],
    alone: true,
    async run({ supervisor: person }) {
      const { page } = person;
      for (const path of ['/today', '/customize', '/calendar', '/notifications', '/notifications/settings']) await person.visit(base + path);
      await person.step("The dashboard's own pages opened");
      await person.dashboard();
      const downloads = await page.locator('a[href^="/downloads/"]').evaluateAll((all) => [...new Set(all.map((a) => a.href))]);
      for (const url of downloads) await person.visit(url);
      await person.step(`${downloads.length} download pages opened`);
      const greeting = async () => (await page.getByRole('heading', { level: 1 }).innerText()).trim();
      await person.dashboard();
      const before = await greeting();
      // The language link of the other language and back again.
      await Promise.all([page.waitForLoadState('load'), page.locator('a[href^="/language"]').click()]);
      await person.settle();
      const other = await greeting();
      await Promise.all([page.waitForLoadState('load'), page.locator('a[href^="/language"]').click()]);
      await person.settle();
      check(other !== before && (await greeting()) === before, `The language did not change: "${before}", "${other}"`);
      await person.step(`The language changed: "${before}" and "${other}"`);
    },
  },

  example: {
    who: ['admin'],
    writes: true,
    alone: true,
    async run({ admin: person }) {
      const { page } = person;
      const action = (name) => page.locator(`button[name=action][value=${name}]`);
      const rows = () => page.locator('ol.rows > li').evaluateAll((all) => all.map((row) => {
        const state = row.querySelector('.row-state');
        const text = state.innerText.trim();
        return { name: row.querySelector('.row-name').innerText.trim(), text, present: state.classList.contains('is-on'), problem: state.classList.contains('is-problem') };
      }));
      // Every app answers in turn, so the page can take longer than others.
      const press = async (name) => {
        await Promise.all([page.waitForURL((u) => u.searchParams.has('done'), { timeout: 120_000 }), action(name).click()]);
        await person.settle();
        const failed = new URL(page.url()).searchParams.get('failed');
        check(!failed, `"${name}" was not done in ${failed}`);
        return rows();
      };
      await person.visit(`${base}/demo`);
      const before = await rows();
      const problems = before.filter((row) => row.problem);
      check(before.length > 0 && !problems.length, `Not manageable: ${problems.map((row) => `${row.name} (${row.text})`).join(', ') || 'no apps'}`);
      try {
        if (await action('remove').count()) {
          const left = (await press('remove')).filter((row) => row.present);
          check(!left.length, `Example data was left in ${left.map((row) => row.name).join(', ')}`);
          check(!(await action('remove').count()), 'The page still offers to remove example data');
          await person.step(`Example data is removed from ${before.length} apps with one button`);
        }
      } finally {
        // The other journeys and the people trying the suite need the example data.
        await person.visit(`${base}/demo`);
        const after = await press('add');
        const empty = after.filter((row) => !row.present);
        check(!empty.length, `No example data was added to ${empty.map((row) => `${row.name} (${row.text})`).join(', ')}`);
        await person.step(`Example data is back in ${after.length} apps with one button`);
      }
    },
  },

  roles: {
    who: ['employee'],
    async run({ employee: person }) {
      const { page } = person;
      await person.dashboard();
      const tiles = await person.tiles();
      const [first] = tiles;
      check(first, 'The dashboard shows no apps');
      for (const path of ['/demo', '/transfer', '/messages', '/setup']) {
        const response = await page.goto(base + path);
        // A page either refuses or leads back to the dashboard.
        check(response.status() >= 400 || new URL(page.url()).pathname === '/', `${path} opened to an employee`);
      }
      await person.step("The administrator's pages of the dashboard are closed");
      // An app that is not on the person's dashboard must not let the person in by its address either.
      const shown = tiles.map((t) => t.id);
      const host = new URL(first.href);
      const closed = [];
      for (const id of ['contracts', 'cashflow', 'invoices'].filter((id) => !shown.includes(id))) {
        // The addresses may have a common beginning: acme-checklists.example.com and acme-contracts.example.com.
        const url = first.href.replace(host.host, host.host.replace(/^[^.]+/, (own) => (own.endsWith(`-${first.id}`) ? own.slice(0, -first.id.length) : '') + id));
        const response = await page.goto(url).catch(() => null);
        await person.settle();
        const text = await page.locator('body').innerText();
        check(response && (response.status() >= 400 || /pääsy|oikeu|access|permission/i.test(text)), `${id} let the employee in`);
        closed.push(id);
      }
      if (closed.length) await person.step(`Not on the dashboard and closed: ${closed.join(', ')}`);
      const closedPages = { staff: '/approvals', timesheet: '/admin/projects' };
      for (const [id, path] of Object.entries(closedPages).filter(([id]) => shown.includes(id))) {
        await page.goto((await person.app(id)) + '/auth/oidc/login?next=%2F');
        await person.settle();
        await page.goto((await person.app(id)) + path);
        await person.settle();
        const actions = await page.locator('main').getByRole('button', { name: /^(Hyväksy|Approve|Tallenna|Save)/ }).count();
        check(!actions, `${id}${path} offers actions to an employee`);
      }
      if (shown.includes('timesheet')) {
        await page.goto(`${await person.app('timesheet')}/invoiced-time`);
        await person.settle();
        check(!(await page.locator('#i-from, #i-entries').count()), 'Timesheet shows an employee what has been invoiced');
      }
      await person.step("The supervisor's and the administrator's pages of the apps offer nothing");
    },
  },

  signout: {
    who: ['employee'],
    fresh: true,
    async run({ employee: person }) {
      const { page } = person;
      const form = page.locator('#username, #kc-login');
      const signIn = form.or(page.getByRole('link', { name: /^(kirjaudu(?! ulos)|sign in)/i })).or(page.getByRole('button', { name: /^(kirjaudu(?! ulos)|sign in)/i }));
      await person.dashboard();
      const apps = await person.tiles();
      // Every app gets a session of its own. Without it the apps would ask to sign in anyway.
      const openAll = async () => {
        for (const app of apps) await person.visit(app.href, new URL(app.href).origin);
      };
      const stillOpen = async (list) => {
        const open = [];
        for (const app of list) {
          await page.goto(`${new URL(app.href).origin}/`);
          await person.settle();
          if (!(await signIn.first().waitFor({ timeout: 4000 }).then(() => true, () => false))) open.push(app.name);
        }
        return open;
      };
      const asksPassword = async () => {
        await page.goto(`${base}/auth/login`);
        await person.see(form, 'the password form after signing out');
      };

      await openAll();
      await person.dashboard();
      await person.button(/^(Kirjaudu ulos|Sign out)$/).click();
      await person.settle();
      await page.goto(`${base}/`);
      await person.settle();
      check(!(await page.locator('li.tile').count()), 'The dashboard still shows the apps after signing out');
      let open = await stillOpen(apps);
      check(!open.length, `Still signed in after signing out of the dashboard: ${open.join(', ')}`);
      await asksPassword();
      await person.step(`Signing out of the dashboard signs out of all ${apps.length} apps, and the password is asked again`);

      await page.fill('#username', people.employee.email);
      await page.fill('#password', people.employee.password);
      await page.click('#kc-login');
      await person.see(page.locator('li.tile'), 'the dashboard after signing in again');
      await openAll();
      const first = apps.find((app) => app.id === 'meetings') ?? apps[0];
      await page.goto(`${new URL(first.href).origin}/`);
      await (await person.see(page.getByRole('button', { name: /^(kirjaudu ulos|sign out)/i }), `the sign-out of ${first.name}`)).click();
      await person.settle();
      open = await stillOpen(apps);
      check(!open.length, `Still signed in after signing out of ${first.name}: ${open.join(', ')}`);
      await page.goto(`${base}/`);
      await person.settle();
      check(!(await page.locator('li.tile').count()), `The dashboard is still signed in after signing out of ${first.name}`);
      await asksPassword();
      await person.step(`Signing out of ${first.name} signs out of the dashboard and the other apps too`);
    },
  },

  tasks: {
    who: ['supervisor'],
    async run({ supervisor: person }) {
      const { page } = person;
      const send = /tehtäväksi|as a task/i;
      // Each app opens its own list of places the task can go to; nothing is sent.
      const targets = async (from) => {
        const radio = page.getByRole('group', { name: /Tarkistuslistat|Business Checklists/ }).getByRole('radio');
        await person.see(radio, `Business Checklists as a place for a task of ${from}`);
        await person.step(`${from} can send a task to Business Checklists`);
      };
      const firstWith = async (from, links, action) => {
        for (const link of links.slice(0, 15)) {
          await person.visit(link);
          if (await action().first().waitFor({ timeout: 2000 }).then(() => true, () => false)) return action().first().click();
        }
        throw new Failure(`Found nothing to send as a task in ${from}`);
      };
      const hrefs = (pattern) => page.locator('main a').evaluateAll((all, source) =>
        [...new Set(all.map((a) => a.href))].filter((h) => new RegExp(source).test(h)), pattern.source);

      await person.open('meetings', '/actions');
      await person.see(page.locator('main a[href*="/meetings/"]'), 'an action item');
      const action = () => page.getByRole('button', { name: send });
      await firstWith('Meeting Minutes', await hrefs(/\/meetings\/\d+\?tab=actions$/), action);
      await targets('Meeting Minutes');

      await person.open('contracts', '/contracts');
      await firstWith('Contract Reminder', await hrefs(/\/contracts\/\d+$/), () => page.getByRole('link', { name: send }));
      await targets('Contract Reminder');

      await person.open('documents', '/documents');
      await firstWith('Document Expiry Tracker', await hrefs(/\/documents\/\d+$/), action);
      await targets('Document Expiry Tracker');

      await person.open('handovers', '/history');
      await firstWith('Handover Log', await hrefs(/\/handovers\/\d+$/), action);
      await targets('Handover Log');

      await person.open('calendar', '/#/');
      await page.getByRole('tab', { name: /^(Kuukausi|Month)$/ }).click();
      await (await person.see(page.locator('.occurrence-main'), 'an activity of the month')).click();
      await (await person.see(page.getByRole('dialog').getByRole('button', { name: send }), 'the button to send the activity')).click();
      await targets('Business Calendar');
    },
  },

  customers: {
    who: ['finance'],
    async run({ finance: person }) {
      const { page } = person;
      await person.open('quotes', '/customers');
      const name = (await (await person.see(page.getByRole('rowheader'), 'a customer')).innerText()).split('\n')[0].trim();
      await person.open('contracts', '/partners');
      const partners = page.locator('main table a[href*="/partners/"], main li a[href*="/partners/"]').filter({ hasText: /\S/, hasNotText: name });
      const partner = (await (await person.see(partners, 'a partner')).innerText()).trim();

      const lookup = /Hae toisesta sovelluksesta|Look up in another app|Find in another app/;
      await person.open('contracts', '/partners/create');
      let search = page.getByRole('search', { name: lookup });
      await person.see(search, 'the search in the other app');
      await search.getByRole('searchbox').fill(name);
      await search.getByRole('button').click();
      await person.settle();
      const use = await person.see(page.getByRole('link', { name: new RegExp(escape(name)) }), `the customer ${name} of Quotation Calculator`);
      await use.click();
      await person.settle();
      check((await page.locator('input[name=name]').inputValue()) === name, 'The form was not filled in with the customer');
      await person.step(`A new partner is filled in with the customer ${name} of Quotation Calculator`);

      await person.open('quotes', '/customers');
      await page.waitForTimeout(1000);
      await person.button(/^(Uusi asiakas|New customer)$/).click();
      search = page.getByRole('search', { name: lookup });
      await person.see(search, 'the search in the other app');
      await search.getByRole('searchbox').fill(partner);
      await search.getByRole('button').click();
      await person.see(page.getByRole('region', { name: lookup }).getByRole('button', { name: new RegExp(escape(partner)) }), `the partner ${partner} of Contract Reminder`);
      await person.step(`A new customer finds the partner ${partner} of Contract Reminder`);
    },
  },

  projects: {
    who: ['admin'],
    async run({ admin: person }) {
      const { page } = person;
      await person.open('quotes', '/customers');
      const name = (await (await person.see(page.getByRole('rowheader'), 'a customer')).innerText()).split('\n')[0].trim();
      await person.open('timesheet', '/admin/projects');
      await page.waitForTimeout(1500);
      // The page has two searches: the customers first, and the projects of Project Management.
      await page.getByRole('searchbox').first().fill(name);
      await person.button(/^(Hae|Search)$/).first().click();
      await person.see(person.button(new RegExp(`^${escape(name)}`)), `the customer ${name} of Quotation Calculator`);
      await person.step(`A project of Timesheet finds the customer ${name} of Quotation Calculator`);
    },
  },

  register: {
    who: ['finance'],
    async run({ finance: person }) {
      const { page } = person;
      await person.open('customers', '/customers?q=Koivurinne');
      const link = await person.see(page.locator('main a[href*="/customers/"]').filter({ hasText: /Koivurinne/ }), 'the customer Koivurinne of the example data');
      const name = (await link.innerText()).trim();
      await link.click();
      await person.settle();
      // The apps are asked when the page is open, and each has a part of its own, also when it has nothing.
      const parts = page.locator('[data-records-app]');
      await person.see(parts, "the other apps on the customer's page");
      const failed = await parts.filter({ has: page.locator('.alert-warning') }).evaluateAll((all) => all.map((e) => e.innerText.trim().replace(/\s+/g, ' ')));
      // Finance has no role in some apps; the page says so.
      if (failed.length) person.note(`On the page of ${name}: ${failed.join('; ')}`);
      check(failed.length < (await parts.count()), `No app gave its records of ${name}: ${failed.join('; ')}`);
      await person.step(`The page of ${name} shows the records of ${(await parts.count()) - failed.length} apps`);

      await person.open('quotes', '/customers');
      await page.waitForTimeout(1000);
      await person.button(/^(Uusi asiakas|New customer)$/).click();
      const search = page.getByRole('search', { name: /Hae toisesta sovelluksesta|Find in another app/ });
      await person.see(search, 'the search in the other apps');
      await search.getByRole('searchbox').fill(name);
      await search.getByRole('button').click();
      const found = page.getByRole('list', { name: /Asiakkuudenhallinta|Customer Management/ });
      await person.see(found.getByRole('button', { name: new RegExp(escape(name)) }), `${name} of Customer Management in the results`);
      await person.step(`A new customer of Quotation Calculator finds ${name} of Customer Management`);
    },
  },

  delivery: {
    who: ['admin'],
    async run({ admin: person }) {
      const { page } = person;
      // Only searches and views: nothing is saved.
      await person.open('projects', '/projects/new');
      await (await person.see(person.button(/^(Asiakasprojekti|Customer project)$/), 'the choice of a customer project')).click();
      await page.getByRole('searchbox', { name: /^(Etsi asiakas|Search for a customer)/ }).fill('Koivurinne');
      await person.see(page.getByRole('listitem').getByRole('button', { name: /Koivurinne/ }), 'the customer Koivurinne in a new project');
      await person.step('A new project finds the customer in the other apps');

      await person.open('projects', '/projects?status=active');
      const link = await person.see(page.locator('main a[href*="/projects/"]').filter({ hasText: /Kerhohuoneen remontti|Club room renovation/ }), 'the club room renovation of the example data');
      const project = (await link.innerText()).split('\n')[0].trim();
      const title = /Kerhohuoneen remontti|Club room renovation/.exec(project)[0];

      const find = async (app, path, what) => {
        await person.open(app, path);
        await page.waitForTimeout(1500);
        await (await person.see(page.locator('#m-find'), `the search of projects in ${what}`)).fill(title);
        await page.locator('#m-search').click();
        await person.see(page.locator('#m-found').getByRole('button', { name: new RegExp(escape(title)) }), `the project "${title}" in ${what}`);
        await person.step(`${what} finds the project "${title}"`);
      };
      await find('timesheet', '/admin/projects', 'Timesheet');
      await find('invoices', '/invoices/new', 'Invoicing');

      await page.locator('#add-hours').click();
      await page.locator('#h-search').click();
      // Either a table of hours or the sentence that there are none on these days. Any other sentence is a problem.
      const none = page.getByText(/^(Näille päiville ei ole|Näiltä päiviltä ei ole|Ei hyväksyttyjä|No approved billable hours)/);
      await person.see(page.locator('#h-found').or(none), 'the approved hours of Timesheet in Invoicing');
      await person.step('Invoicing gets the approved hours of Timesheet');
    },
  },

  prices: {
    who: ['finance'],
    async run({ finance: person }) {
      const { page } = person;
      const lists = await person.app('pricelists');
      await person.open('quotes', '/quotes/new');
      await page.waitForTimeout(1000);
      await (await person.see(person.button(/Lisää hinnastosta|Add from price list/), 'the button for the price lists')).click();
      const dialog = page.getByRole('dialog');
      const options = dialog.getByRole('option');
      await person.see(options, 'the products of Price List Builder');
      await person.step(`${await options.count()} products of the price lists are offered to a quotation`);
      const link = dialog.locator(`a[href^="${lists}/"]`).first();
      const tab = await person.newTab(link);
      await person.arrived(lists, null, tab);
      await person.step('Its price list opened in Price List Builder');
      await tab.close();
    },
  },

  certificates: {
    who: ['finance'],
    async run({ finance: person }) {
      const { page } = person;
      await person.open('contracts', '/contracts');
      const links = await page.locator('main table a').evaluateAll((all) => [...new Set(all.map((a) => a.href))].filter((h) => /\/contracts\/\d+$/.test(h)));
      check(links.length > 0, 'There are no contracts');
      await person.visit(`${links[0]}?document=add`);
      const card = page.getByRole('region', { name: /^(Voimassa pidettävät asiakirjat|Documents to keep valid)$/ });
      await person.see(card, 'the documents of the contract');
      const categories = await card.getByRole('radio').count();
      if (!categories) person.note('This person cannot add documents to Document Expiry Tracker, so its categories are not offered');
      await person.step(`A contract offers ${categories} document categories of Document Expiry Tracker`);
    },
  },

  room: {
    who: ['supervisor'],
    writes: true,
    async run({ supervisor: person }) {
      const { page } = person;
      const book = /^(Varaa huone|Book a room)$/;
      await person.open('meetings', '/meetings?status=planned');
      const origin = new URL(page.url()).origin;
      await person.see(page.locator('a[href^="/meetings/"]'), 'a planned meeting');
      const paths = [...new Set(await page.locator('a[href^="/meetings/"]').evaluateAll((all) =>
        all.map((a) => a.getAttribute('href')).filter((h) => /^\/meetings\/\d+$/.test(h))))].reverse();
      const dialog = page.getByRole('dialog');
      const free = dialog.locator('input[type=radio]:not([disabled])');
      let found = false;
      for (const path of paths.slice(0, 12)) {
        await person.visit(origin + path);
        await page.waitForTimeout(500);
        // A meeting without a time shows the button but cannot take a room.
        if (!(await person.button(book).first().isEnabled({ timeout: 1500 }).catch(() => false))) continue;
        await person.button(book).first().click();
        await person.see(dialog.getByRole('radio'), 'the rooms of Office Booking');
        found = (await free.count()) > 0;
        if (found) break;
      }
      check(found, 'No planned meeting can take a room');
      const title = (await page.getByRole('heading', { level: 1, includeHidden: true }).innerText()).trim();
      await free.first().check();
      await dialog.getByRole('button', { name: /^(Varaa|Book)$/ }).click();
      const cancel = person.button(/^(Peru varaus|Cancel the booking|Cancel booking)$/);
      await person.see(cancel, 'the booked room');
      await person.step(`"${title}" got a room`);
      const meeting = page.url();
      await tidily(person, async () => {
        await person.open('booking', '/bookings');
        await person.see(page.getByText(title), `the booking of "${title}" in Office Booking`);
        await person.step('Office Booking shows the booking');
      }, async () => {
        await person.visit(meeting);
        await cancel.click();
        await person.see(person.button(book), 'the meeting without a room after cancelling');
      }, `The room of "${title}" is still booked: cancel it in the meeting`);
      await person.open('booking', '/bookings');
      check(!(await page.getByText(title).count()), 'The cancelled booking is still in Office Booking');
      await person.step('The room was given up again in both apps');
    },
  },

  task: {
    who: ['supervisor'],
    writes: true,
    async run({ supervisor: person }) {
      const { page } = person;
      const mark = `Journey ${Date.now().toString(36)}`;
      const send = /tehtäväksi|as a task/i;
      await person.open('meetings', '/meetings?status=planned');
      const origin = new URL(page.url()).origin;
      await person.see(page.locator('a[href^="/meetings/"]'), 'a planned meeting');
      const [first] = await page.locator('main a').evaluateAll((all) => all.map((a) => a.pathname).filter((path) => /^\/meetings\/\d+$/.test(path)));
      check(first, 'There is no planned meeting');
      await person.visit(`${origin}${first}?tab=actions`);
      const meeting = page.url();
      const add = page.getByRole('region', { name: /^(Lisää toimenpide|Add an action item|Add action item)$/ });
      await person.see(add, 'the form for an action item');
      await add.getByRole('textbox').first().fill(mark);
      const due = add.locator('input[type=date]');
      if (await due.count()) await due.first().fill(new Date(Date.now() + 5 * 86_400_000).toISOString().slice(0, 10));
      await add.getByRole('button', { name: /^(Lisää|Add)/ }).click();
      const item = page.getByRole('listitem').filter({ hasText: mark });
      await person.see(item, 'the new action item');
      await person.step('An action item was added to a meeting');
      await tidily(person, async () => {
        await item.getByRole('button', { name: send }).click();
        const dialog = page.getByRole('dialog');
        await (await person.see(dialog.getByRole('group', { name: /Tarkistuslistat|Business Checklists/ }).getByRole('radio'), 'Business Checklists as a target')).check();
        await dialog.getByRole('button', { name: /^(Lähetä|Send)$/ }).click();
        const link = await person.see(item.locator('a[href*="/checklists/"]'), 'the link to the sent task');
        const sent = Date.now();
        await person.step('It was sent to Business Checklists');
        const checklist = await person.newTab(link);
        await person.arrived(new URL(checklist.url()).origin, null, checklist);
        const opened = (await (await person.see(checklist.getByRole('heading', { level: 1 }), 'the task in Business Checklists')).innerText()).trim();
        check(opened.includes(mark), `The new action item "${mark}" was linked to another task: "${opened}"`);
        // The person does the task there.
        const done = checklist.locator('main').getByRole('checkbox').or(checklist.locator('main').getByRole('button', { name: /^(OK|Tehty|Done|Kunnossa|Merkitse tehdyksi|Mark as done)/ }));
        await (await person.see(done, 'the item to tick')).click();
        await person.settle(checklist);
        const complete = checklist.getByRole('button', { name: /^(Kuittaa valmiiksi|Complete checklist)$/ });
        await complete.click();
        await person.see(checklist.getByText(/Valmistui|Completed|kuitattu/), 'the completed checklist');
        await checklist.close();
        await person.step('The task was done in Business Checklists');
        // Meeting Minutes asks for the status of a task at most once a minute.
        await page.waitForTimeout(Math.max(0, 62_000 - (Date.now() - sent)));
        await person.visit(meeting);
        await person.see(item.filter({ hasText: /(Tehty|Done)( on)? \d/ }), 'the task as done in Meeting Minutes');
        await person.step('Meeting Minutes shows that it is done');
      }, async () => {
        await person.visit(meeting).catch(() => {});
        await item.getByRole('button', { name: /^(Poista|Delete)/ }).click({ timeout: 5000 });
        const sure = page.getByRole('dialog').getByRole('button', { name: /^(Poista|Delete)/ });
        if (await sure.waitFor({ timeout: 1500 }).then(() => true, () => false)) await sure.click();
        await item.waitFor({ state: 'detached', timeout: 8000 });
      }, `The action item "${mark}" is left in Meeting Minutes: delete it there`);
      await person.step('The action item was deleted. The completed checklist stays in the history of Business Checklists');
    },
  },

  sale: {
    who: ['finance'],
    writes: true,
    async run({ finance: person }) {
      const { page } = person;
      const mark = `Journey ${Date.now().toString(36)}`;
      await person.open('quotes', '/quotes/new');
      await page.waitForTimeout(1500);
      await page.getByRole('textbox', { name: /^(Otsikko|Title)$/ }).fill(mark);
      await page.getByRole('combobox', { name: /^(Asiakas|Customer)$/ }).selectOption({ index: 1 });
      await person.button(/Lisää hinnastosta|Add from price list/).click();
      const dialog = page.getByRole('dialog');
      await (await person.see(dialog.getByRole('option'), 'the products of Price List Builder')).click();
      await page.keyboard.press('Escape');
      // A new quotation starts with an empty row, which would stop the saving.
      await person.button(/^(Poista rivi 1|Delete row 1|Remove row 1|Delete line 1|Remove line 1)$/).click();
      const status = page.getByRole('combobox', { name: /^(Tila|Status)$/ });
      await status.selectOption((await status.locator('option').filter({ hasText: /^(Hyväksytty|Accepted)$/ }).getAttribute('value')));
      await person.button(/^(Tallenna|Save)$/).click();
      await page.waitForURL(/\/quotes\/\d+/, { timeout: 12_000 }).catch(() => { throw new Failure('The quotation was not saved'); });
      const quote = page.url();
      await person.step('A quotation was made of a product in the price lists and marked accepted');
      let contract = null;
      await tidily(person, async () => {
        const panel = page.getByRole('region', { name: /^(Sopimus|Contract)$/ });
        await person.visit(quote);
        await page.waitForTimeout(1500);
        await (await person.see(panel.getByRole('button', { name: /^(Tee sopimusluonnos|Make a contract draft|Create a contract draft|Create contract draft)$/ }), 'the button for the contract draft')).click();
        const link = await person.see(panel.locator('a[href*="/contracts/"]'), 'the link to the contract draft');
        contract = await link.getAttribute('href');
        await person.step('A contract draft was made of it');
        await person.open('cashflow', '/#/plan');
        const linked = page.getByRole('region', { name: /^(Muista sovelluksista|From other apps)$/ });
        // The forecast may still show what it asked a moment ago.
        await (await person.see(linked.getByRole('button', { name: /^(Päivitä|Refresh)$/ }), 'the payments from the other apps')).click();
        await person.see(linked.getByText(mark), 'the quotation in the cash flow forecast');
        await person.step('The cash flow forecast has its payment');
        await person.open('contracts', new URL(contract).pathname);
        await person.see(page.getByRole('heading', { level: 1, name: mark }), 'the contract draft');
        await person.step('Contract Reminder has the draft');
      }, async () => {
        if (contract) {
          await person.open('contracts', new URL(contract).pathname);
          // Only an administrator deletes contracts; others put them in the archive.
          const remove = person.button(/^(Poista sopimus|Delete contract|Delete the contract)$/);
          await ((await remove.count()) ? remove : person.button(/^(Arkistoi|Archive)$/)).click({ timeout: 6000 });
          await person.settle();
        }
        await deleteQuotation(person, quote);
      }, `The quotation "${mark}" or its contract draft is left: delete them in their apps`);
      await person.step('The quotation was deleted and its contract draft is out of the way');
    },
  },

  opening: {
    who: ['supervisor', 'admin'],
    writes: true,
    async run({ supervisor, admin }) {
      const mark = `Journey ${Date.now().toString(36)}`;
      const quote = await acceptedQuotation(supervisor, mark);
      const { page } = supervisor;
      let project = null;
      let opened = false;
      await tidily(supervisor, async () => {
        // A manager may make the project, but only an administrator of Timesheet opens projects there.
        await supervisor.button(/^(Tee projekti…|Make a project…)$/).click();
        const form = page.locator('[data-draft-form=project]');
        await (await supervisor.see(form.locator('#project-time'), 'the choice to open the project in Timesheet too')).check();
        await form.getByRole('button', { name: /^(Tee projekti|Make the project)$/ }).click();
        const made = await supervisor.see(page.locator('[data-links=project-management] li a'), 'the link to the project');
        project = new URL(await made.getAttribute('href')).pathname;
        const warning = await (await supervisor.see(page.locator('[data-time-warning]'), 'the notice that Timesheet did not open the project')).innerText();
        check(/ylläpitäjä|administrator/i.test(warning), `The notice does not tell who can open it: ${warning}`);
        check(!(await page.locator('[data-time-link]').count()), 'A project that was not opened in Timesheet has a link to it');
        await supervisor.step('The project was made, and the supervisor was told that only an administrator of Timesheet can open it there');

        // The administrator has the quotation open twice, and presses the button in both.
        const { page: first } = admin;
        await admin.open('quotes', new URL(quote).pathname);
        const second = await admin.context.newPage();
        await admin.visit(quote, new URL(quote).origin, second);
        await first.waitForTimeout(1500);
        opened = true;
        await (await admin.see(first.locator('[data-time-open]'), 'the button to open the project in Timesheet')).click();
        const link = await (await admin.see(first.locator('[data-time-link]'), 'the link to the project in Timesheet')).getAttribute('href');
        await second.locator('[data-time-open]').click();
        await second.waitForTimeout(2500);
        const again = second.locator('[data-time-link]');
        if (await again.count()) check((await again.first().getAttribute('href')) === link, 'The second time gave another project');
        await second.close();
        await admin.open('timesheet', `${new URL(link).pathname}${new URL(link).search}`);
        await admin.see(first.locator('#p-link a'), 'the link back to Project Management');
        check((await first.locator('#p-name').inputValue()) === mark, 'The link opens another project of Timesheet');
        const rows = await first.locator('main tbody tr').filter({ hasText: mark }).count();
        check(rows === 1, `Timesheet has ${rows} projects "${mark}"`);
        await admin.step('The administrator opened it in Timesheet twice, and there is one project, linked both ways');
      }, async () => {
        if (opened) {
          // Timesheet never deletes a project, so it is closed.
          await admin.open('timesheet', '/admin/projects');
          await admin.page.waitForTimeout(1500);
          const row = admin.page.locator('main tbody tr').filter({ hasText: mark });
          if (await row.count()) {
            await row.first().getByRole('button', { name: /^(Muokkaa|Edit)$/ }).click();
            await admin.page.getByRole('checkbox', { name: /^(Käytössä|Active)$/ }).uncheck();
            await admin.button(/^(Tallenna|Save)$/).click();
            await admin.see(row.filter({ hasText: /Ei käytössä|Inactive/ }), 'the closed project');
          }
        }
        if (project) await deleteProject(admin, project);
        await deleteQuotation(supervisor, quote);
      }, `The quotation or the project "${mark}" is left: delete it in Quotation Calculator and Project Management, and close it in Timesheet`);
      await admin.step('The quotation and the project were deleted. The project in Timesheet was closed, and stays in its list');
    },
  },

  invoiced: {
    who: ['admin'],
    writes: true,
    async run({ admin: person }) {
      const { page } = person;
      const mark = `Journey ${Date.now().toString(36)}`;
      const entries = page.locator('#i-entries');
      const rows = entries.locator('tbody tr');
      let days = '';
      // What Timesheet shows with the choice: the rows, or none of them.
      const look = async (show) => {
        await person.open('timesheet', `/invoiced-time?show=${show}${days}`);
        await person.see(entries, 'the approved hours and their invoicing');
        const warning = page.locator('main .alert-warn').filter({ hasText: /Ei ole tiedossa|not known/ });
        check(!(await warning.count()), `Timesheet does not know what has been invoiced: ${(await warning.allInnerTexts()).join(' ')}`);
        return rows.count();
      };
      const free = await look('not-invoiced');
      check(free > 0, 'No approved hours of the example data wait for an invoice');
      const [date, who, , text] = (await rows.first().locator('td').allInnerTexts()).map((cell) => cell.trim());
      const [from, to] = [await page.locator('#i-from').inputValue(), await page.locator('#i-to').inputValue()];
      days = `&from=${from}&to=${to}`;
      const alike = (all) => [date, who, text].reduce((left, part) => left.filter({ hasText: part }), all);
      const same = await alike(rows).count();
      await person.step(`${free} approved entries have not been invoiced`);

      let invoice = null;
      let issued = false;
      await tidily(person, async () => {
        await person.open('invoices', '/invoices/new');
        await page.waitForTimeout(1500);
        await page.locator('#add-hours').click();
        await page.locator('#h-from').fill(from);
        await page.locator('#h-to').fill(to);
        await page.locator('#h-search').click();
        const entry = alike(page.locator('#h-found tbody tr')).filter({ has: page.getByRole('checkbox') });
        await (await person.see(entry, 'the same entry in Invoicing')).getByRole('checkbox').check();
        await page.locator('#h-rate').fill('60');
        await page.locator('#h-add').click();
        await person.see(page.locator('#r-name-0'), 'the row of the hours');
        await page.locator('#e-name').fill(`${mark} Oy`);
        await page.locator('#e-address').fill('Koekuja 1\n00100 Helsinki');
        await page.locator('#e-title').fill(mark);
        await page.locator('#save').click();
        await page.waitForURL(/\/invoices\/\d+$/, { timeout: 12_000 }).catch(() => { throw new Failure('The invoice draft was not saved'); });
        invoice = new URL(page.url()).pathname;

        const mine = rows.filter({ has: page.locator(`a[href$="${invoice}"]`) });
        await look('draft');
        await person.see(alike(mine), 'the entry on the invoice draft');
        let left = await look('not-invoiced');
        check(left === free - 1 && (await alike(rows).count()) === same - 1, `${left} entries are not invoiced, although one of ${free} is on a draft`);
        await person.step('An entry was put on an invoice draft, and Timesheet shows the draft');

        await person.open('invoices', invoice);
        await page.waitForTimeout(1500);
        issued = await issueInvoice(person);
        if (!issued) return;
        const number = (await page.getByRole('heading', { level: 1 }).innerText()).match(/\d+/)?.[0];
        await look('issued');
        await person.see(alike(mine).filter({ hasText: number }), `the entry on the invoice ${number}`);
        await look('draft');
        check(!(await mine.count()), 'The entry is still told to be on a draft');
        await person.step(`The invoice ${number} was issued, and Timesheet shows its number`);
      }, async () => {
        if (!invoice) return;
        await undoInvoice(person, invoice, issued);
      }, `The invoice "${mark}" is left in Invoicing: delete the draft or credit the invoice`);
      const back = await look('not-invoiced');
      check(back === free, `${back} entries are not invoiced after the invoice was undone, ${free} before it`);
      await person.step(issued ? 'The invoice was credited, and the entry waits for an invoice again. The invoice and its credit note stay' : 'The draft was deleted, and the entry waits for an invoice again');
    },
  },

  details: {
    who: ['supervisor', 'admin'],
    writes: true,
    async run({ supervisor: person, admin }) {
      const { page } = person;
      const mark = `Journey ${Date.now().toString(36)}`;
      const name = `${mark} Oy`;
      const [before, now] = ['Vanhakatu 1', 'Uusikatu 2'];
      await person.open('customers', '/customers/create');
      await page.locator('[name=name]').fill(name);
      await page.locator('[name=address]').fill(`${before}\n00100 Helsinki`);
      const save = page.locator('form:has([name=name]) button[type=submit]');
      await save.click();
      await page.waitForURL(/\/customers\/\d+$/, { timeout: 12_000 }).catch(() => { throw new Failure('The customer was not saved'); });
      const customer = new URL(page.url()).pathname;
      let project = null;
      let invoice = null;
      let issued = false;
      await tidily(person, async () => {
        await person.open('projects', '/projects/new');
        await (await person.see(person.button(/^(Asiakasprojekti|Customer project)$/), 'the choice of a customer project')).click();
        await page.getByLabel(/^(Nimi|Name)/).first().fill(mark);
        await page.getByRole('searchbox', { name: /^(Etsi asiakas|Search for a customer)/ }).fill(mark);
        await (await person.see(page.getByRole('listitem').getByRole('button', { name: new RegExp(mark) }), 'the new customer in Project Management')).click();
        await person.button(/^(Luo projekti|Create project)$/).click();
        await page.waitForURL(/\/projects\/\d+$/, { timeout: 12_000 }).catch(() => { throw new Failure('The project was not saved'); });
        project = new URL(page.url()).pathname;

        await person.open('invoices', '/invoices/new');
        await page.waitForTimeout(1500);
        await page.locator('#p-find').fill(mark);
        await page.locator('#p-search').click();
        await (await person.see(page.locator('#p-found').getByRole('button', { name: new RegExp(mark) }), 'the new customer in Invoicing')).click();
        await page.waitForFunction((text) => document.querySelector('#e-address')?.value.includes(text), before, { timeout: 8000 })
          .catch(() => { throw new Failure("The draft did not get the customer's address"); });
        await page.locator('#e-title').fill(mark);
        if (!(await page.locator('#r-name-0').count())) await page.locator('#add-row').click();
        for (const [field, value] of [['name', mark], ['quantity', '1'], ['unit', 'h'], ['price', '10']]) await page.locator(`#r-${field}-0`).fill(value);
        await page.locator('#save').click();
        await page.waitForURL(/\/invoices\/\d+$/, { timeout: 12_000 }).catch(() => { throw new Failure('The invoice draft was not saved'); });
        invoice = new URL(page.url()).pathname;
        const notice = page.locator('#buyer-check');
        await person.see(notice.getByText(/tiedot ovat samat|details are as in/), 'that nothing has changed yet');
        await person.step('A new customer got a project and an invoice draft');

        await person.open('customers', `${customer}/edit`);
        await page.locator('[name=address]').fill(`${now}\n00200 Helsinki`);
        await save.click();
        await page.waitForURL(/\/customers\/\d+$/, { timeout: 12_000 });

        await person.open('projects', project);
        const told = page.locator('.customer-now');
        await person.see(told.filter({ hasText: before }).filter({ hasText: now }), 'the earlier and the current address in the project');
        await told.getByRole('button', { name: /^(Ota nykyiset tiedot käyttöön|Take the current details)$/ }).click();
        await person.see(told.getByText(/on nyt nykyiset tiedot|now has the current details/), 'that the project has the current details');
        await person.visit(page.url());
        check(!(await page.locator('main').innerText()).includes(before), 'The project still has the earlier address');
        await person.step("The project told that the customer's address had changed, and took the new one");

        await person.open('invoices', `${invoice}/edit`);
        await person.see(notice.filter({ hasText: before }).filter({ hasText: now }), 'the earlier and the current address on the draft');
        await page.locator('#take-changes').click();
        await page.waitForFunction((text) => document.querySelector('#e-address')?.value.includes(text), now, { timeout: 8000 })
          .catch(() => { throw new Failure('The current address did not come to the form'); });
        // It is not saved: the person leaves the form, and the draft is as it was.
        await person.open('invoices', invoice);
        await person.see(notice.filter({ hasText: before }).filter({ hasText: now }), 'the change on the page of the unsaved draft');
        await page.locator('#keep-draft').click();
        await person.see(notice.getByText(/tiedot pysyvät ennallaan|The draft keeps/), 'that the draft keeps its details');
        await person.step('The invoice draft told the same, and nothing changed before saving');

        issued = await issueInvoice(person);
        if (!issued) return;
        await person.open('invoices', invoice);
        await page.waitForTimeout(2500);
        const text = await page.locator('main').innerText();
        check(text.includes(before) && !text.includes(now), 'The issued invoice has the new address');
        check(!(await notice.count()), 'An issued invoice is compared with the customer register');
        await person.step('The issued invoice keeps the address it was made with');
      }, async () => {
        if (invoice) await undoInvoice(person, invoice, issued);
        if (project) await deleteProject(admin, project);
        await admin.open('customers', `${customer}/delete`);
        await admin.page.locator('[name=confirm_name]').fill(name);
        await admin.page.locator('[name=understood]').check();
        await admin.page.locator('form:has([name=confirm_name]) button[type=submit]').click();
        await admin.page.waitForURL((u) => !u.pathname.startsWith(customer), { timeout: 8000 });
      }, `The customer "${name}", its project or its invoice is left: delete them, and credit the invoice if it was issued`);
      await person.step(`The customer and the project were deleted${issued ? '. The credited invoice and its credit note stay' : ''}`);
    },
  },

  desk: {
    who: ['employee'],
    writes: true,
    async run({ employee: person }) {
      const { page } = person;
      const day = new Date(Date.now() + 20 * 86_400_000);
      while ([0, 6].includes(day.getUTCDay())) day.setUTCDate(day.getUTCDate() + 1);
      const date = day.toISOString().slice(0, 10);
      await person.open('booking', `/?date=${date}`);
      await page.waitForTimeout(1500);
      await page.locator('main input[type=date]').first().fill(date);
      await page.waitForTimeout(1200);
      const desk = page.getByRole('article').filter({ hasText: /Työpiste|Desk/ }).filter({ has: page.getByRole('button', { name: /^(Varaa|Book) / }) }).first();
      await person.see(desk, 'a free desk');
      const name = (await desk.getByRole('heading').innerText()).trim();
      await desk.getByRole('button', { name: /^(Varaa|Book) / }).click();
      const sure = page.getByRole('dialog').getByRole('button', { name: /^(Varaa|Book|Vahvista|Confirm)/ });
      if (await sure.waitFor({ timeout: 2500 }).then(() => true, () => false)) await sure.click();
      await page.waitForTimeout(1200);
      await person.open('booking', '/bookings');
      const mine = page.locator('main li, main article, main tr').filter({ hasText: name });
      await person.see(mine, `the booking of ${name}`);
      await person.step(`${name} was booked for ${date}`);
      await page.waitForTimeout(1000);
      const cancel = page.getByRole('dialog').getByRole('button', { name: /^(Peru varaus|Cancel booking|Cancel the booking)$/ });
      await mine.last().getByRole('button', { name: /^(Muokkaa|Edit)/ }).first().click();
      await (await person.see(cancel, 'the button to cancel the booking')).click();
      // The same button asks once more.
      await page.waitForTimeout(500);
      await cancel.click();
      await mine.first().waitFor({ state: 'detached', timeout: 8000 }).catch(() => { throw new Failure(`The booking of ${name} on ${date} was not cancelled`); });
      await person.step('The booking was cancelled');
    },
  },

  phone: {
    who: ['supervisor'],
    async run({ supervisor: person, write: mayWrite }) {
      // Signs in and calls Equipment Checkout as Stock Counter does on an Android phone: the same public client, the
      // same redirect address and the same requests. The app's own screens are tested in its repository.
      const http = person.context.request;
      const equipment = await person.app('equipment');
      const signIn = await http.get(`${equipment}/auth/oidc/login?next=%2F`, { maxRedirects: 0 });
      const issuer = signIn.headers().location?.match(/^(.*\/realms\/[^/]+)\//)?.[1];
      check(issuer, 'The address of the sign-in was not found');
      const discovery = await (await http.get(`${issuer}/.well-known/openid-configuration`)).json();
      check(discovery.issuer === issuer, `The sign-in calls itself ${discovery.issuer}, not ${issuer}`);
      const redirect = 'fi.jspit.stockcounter:/oauth2redirect';
      const verifier = randomBytes(32).toString('base64url');
      const state = randomBytes(16).toString('base64url');
      const authorize = await http.get(discovery.authorization_endpoint, {
        maxRedirects: 0,
        params: {
          response_type: 'code', client_id: 'stock-counter', redirect_uri: redirect, scope: 'openid profile email', state,
          code_challenge: createHash('sha256').update(verifier).digest('base64url'), code_challenge_method: 'S256',
        },
      });
      const answer = authorize.headers().location ?? '';
      check(answer.startsWith(`${redirect}?`), `The sign-in did not return to the phone app (${authorize.status()})`);
      const back = new URL(answer);
      check(back.searchParams.get('state') === state && back.searchParams.get('code'), `The sign-in was refused: ${back.searchParams.get('error')}`);
      const tokens = await http.post(discovery.token_endpoint, {
        form: { grant_type: 'authorization_code', client_id: 'stock-counter', redirect_uri: redirect, code: back.searchParams.get('code'), code_verifier: verifier },
      });
      check(tokens.ok(), `The phone app got no access (${tokens.status()})`);
      const headers = { Authorization: `Bearer ${(await tokens.json()).access_token}`, 'Accept-Language': 'fi' };
      await person.step('Stock Counter signed in with the suite account');

      const response = await http.get(`${equipment}/api/v1/inventory/items?limit=500`, { headers });
      check(response.ok(), `Equipment Checkout did not list the items to the phone (${response.status()})`);
      const { items } = await response.json();
      check(items.length > 0 && items.every((i) => i.codes.length > 0), 'Equipment Checkout has no items with codes to scan');
      await person.step(`${items.length} items to count, each with a code to scan`);

      const elsewhere = await http.get(`${await person.app('documents')}/api/suite/summary`, { headers });
      check([401, 403].includes(elsewhere.status()), `The phone's access opens Document Expiry Tracker too (${elsewhere.status()})`);
      await person.step("The phone's access opens Equipment Checkout only");

      if (!mayWrite) return;
      // Items that are at their place and not marked missing, so that the count changes none of them.
      const found = items.filter((i) => !i.onLoan && !i.missing).slice(0, 3).map((i) => i.id);
      check(found.length > 0, 'No item is at its place');
      const count = {
        headers: { ...headers, 'Idempotency-Key': `journey-${randomBytes(8).toString('hex')}` },
        data: { countedAt: new Date().toISOString(), app: 'stock-counter', found, missing: [], onLoan: [], unknown: [], note: 'Journey' },
      };
      const sent = await http.post(`${equipment}/api/v1/inventory/counts`, count);
      check(sent.status() === 201, `The count was not taken (${sent.status()})`);
      const record = await sent.json();
      const again = await (await http.post(`${equipment}/api/v1/inventory/counts`, count)).json();
      check(again.id === record.id, 'Sending the same count again made a second one');
      await person.visit(record.url);
      await person.step(`A count of ${found.length} items is in Equipment Checkout, once. It stays in the list of counts`);
    },
  },

  absence: {
    who: ['employee', 'supervisor'],
    writes: true,
    async run({ employee, supervisor }) {
      // A working day about ten months ahead, so that it meets no real absence and no reminder. Not always the same
      // day, so that an absence left by a failed run does not stop the next one.
      const day = new Date(Date.now() + (280 + Math.floor(Math.random() * 60)) * 86_400_000);
      while ([0, 6].includes(day.getUTCDay())) day.setUTCDate(day.getUTCDate() + 1);
      const date = day.toISOString().slice(0, 10);
      const shown = `${day.getUTCDate()}.${day.getUTCMonth() + 1}.${day.getUTCFullYear()}`;
      const mark = `Journey ${Date.now().toString(36)}`;

      const { page } = employee;
      await employee.open('staff', '/absences');
      await (await employee.see(employee.button(/^(Hae poissaoloa|Request absence)$/), 'the button to request an absence')).click();
      const form = page.getByRole('form', { name: /^(Hae poissaoloa|Request absence)$/ });
      await form.locator('input[type=date]').first().fill(date);
      // The last type is a free day that does not use the holiday balance.
      const type = form.locator('select');
      await type.selectOption({ index: (await type.locator('option').count()) - 1 });
      await form.locator('input[type=text], textarea').last().fill(mark);
      await form.getByRole('button', { name: /^(Lähetä hakemus|Send request)$/ }).click();
      const own = page.getByRole('listitem').filter({ hasText: mark });
      await employee.see(own, 'the sent request');
      await employee.step(`Requested a free day on ${date}`);

      const cancelled = async () => {
        const cancel = own.getByRole('button', { name: /^(Peru poissaolo|Cancel the absence)$/ });
        await cancel.click({ timeout: 5000 });
        await cancel.waitFor({ state: 'detached', timeout: 8000 });
      };
      await tidily(supervisor, async () => {
        await supervisor.open('staff', '/approvals');
        const request = supervisor.page.getByRole('region').filter({ hasText: mark });
        await supervisor.see(request, "the request in the supervisor's approvals (is this person the employee's supervisor in Staff Manager?)");
        await request.getByRole('button', { name: /^(Hyväksy|Approve)/ }).click();
        await request.waitFor({ state: 'detached', timeout: 8000 }).catch(() => { throw new Failure('The approved request is still waiting'); });
        await supervisor.step('The supervisor approved it');

        await supervisor.open('calendar', '/#/');
        const { page: plan } = supervisor;
        const layer = await supervisor.see(plan.locator('.layer-toggle input'), "the switch for the other apps' deadlines");
        const wasOn = await layer.isChecked();
        if (!wasOn) await layer.check();
        const nextYear = plan.getByRole('button', { name: /^(Seuraava|Next)$/ });
        for (let year = new Date().getFullYear(); year < day.getUTCFullYear(); year++) await nextYear.click();
        // 7.12.2027 in Finnish and 7 Dec 2027 in English (and Sept for September). The space keeps 17 Dec from being taken for 7 Dec.
        const english = `${day.getUTCDate()} ${day.toLocaleDateString('en-GB', { month: 'short', timeZone: 'UTC' }).slice(0, 3)}`;
        const marker = plan.locator([shown, english].map((d) => `.wheel-layer-marker[aria-label*=" ${d}"]`).join(', '));
        await supervisor.see(marker, `the absence of ${shown} in Business Calendar`);
        await supervisor.step("Business Calendar shows it among the other apps' deadlines");
        if (!wasOn) await layer.uncheck();

        await page.reload();
        await employee.settle();
        await employee.see(own.filter({ hasText: /Hyväksytty|Approved/ }), 'the approved absence');
        await employee.step('The employee sees the approval');
      }, cancelled, `The absence "${mark}" of ${date} is left in Staff Manager: cancel it there`);
      await employee.step('The employee cancelled it again');
    },
  },

  hours: {
    who: ['employee'],
    writes: true,
    async run({ employee: person }) {
      const { page } = person;
      const mark = `Journey ${Date.now().toString(36)}`;
      await person.open('timesheet', '/');
      // The page is interactive only when its connection is up, so what is typed before that is lost.
      await page.waitForTimeout(1500);
      const save = await person.see(person.button(/^(Tallenna|Save)$/), 'the form for an entry (is the week already sent?)');
      await page.getByLabel(/^(tai pelkkä kesto|or only a duration)$/i).fill('0:15');
      await page.getByLabel(/^(Kuvaus|Description)$/).last().fill(mark);
      await save.click();
      const row = page.getByRole('row').or(page.getByRole('listitem')).filter({ hasText: mark });
      await person.see(row, 'the saved entry');
      await person.step('A quarter of an hour was added');
      await row.last().getByRole('button', { name: /^(Poista|Delete)/ }).click();
      await row.first().waitFor({ state: 'detached', timeout: 8000 }).catch(() => {
        throw new Failure(`The entry "${mark}" was not deleted`);
      });
      await person.step('The entry was deleted');
    },
  },
};

Object.assign(journeys, sales, work, care);

if (list) {
  console.log(Object.keys(journeys).join('\n'));
  process.exit(0);
}
const unknown = names.filter((n) => !journeys[n]);
if (unknown.length) stop(`No such journey: ${unknown.join(', ')}. There are ${Object.keys(journeys).join(', ')}.`);
if (!roles.some((r) => people[r].email)) stop('Set at least one person, for example JOURNEY_SUPERVISOR and JOURNEY_PASSWORD. See --help.');
for (const r of roles) if (people[r].email && !people[r].password) stop(`${people[r].email} has no password: set JOURNEY_PASSWORD`);
if (pictures) await mkdir(pictures, { recursive: true });

// One run for each person of the journey access, one for each of the others.
const runs = Object.entries(journeys)
  .filter(([name]) => !names.length || names.includes(name))
  .flatMap(([name, j]) => (j.each
    ? j.each.map((role) => ({ name: `${name} ${role}`, who: { person: role }, run: j.run, alone: j.alone }))
    : [{ name, who: Object.fromEntries(j.who.map((r) => [r, r])), run: j.run, writes: j.writes, fresh: j.fresh, alone: j.alone }]));

const { chromium } = createRequire(join(modules, 'package.json'))('playwright-core');
const browser = await chromium.launch({ channel: process.env.BROWSER_CHANNEL || 'chrome', headless: !headed, args: ['--disable-dev-shm-usage'] })
  .catch((e) => stop(`Could not start the browser: ${e.message.split('\n')[0]}`));

// With --coverage: the pages that were opened and the requests that change something, with the ids left out. The apps that
// draw their pages on the server send the presses of their buttons in another way, so only their pages are seen.
const seen = new Set();
function noteRequest(request) {
  const url = new URL(request.url());
  const page = request.isNavigationRequest() && request.method() === 'GET';
  if (!url.host.includes(new URL(base).hostname) || (!page && ['GET', 'HEAD', 'OPTIONS'].includes(request.method()))) return;
  if (/\/(auth|realms|_blazor)\//.test(`${url.pathname}/`)) return;
  const path = `${url.pathname}${url.hash.startsWith('#/') ? url.hash : ''}`.replace(/\/(\d+|[0-9a-f-]{32,36})(?=\/|$)/g, '/:id');
  seen.add(`${url.host.split('.')[0].replace(/:.*/, '')} ${page ? 'page' : request.method()} ${path}`);
}

// Signs in once for each person and keeps the session for the person's other journeys.
const sessions = {};
const session = (role) => (sessions[role] ??= signIn(role));
async function signIn(role) {
  const context = await browser.newContext({ locale: 'fi-FI', viewport: { width: 1280, height: 900 } });
  const page = await context.newPage();
  await page.goto(`${base}/auth/login`);
  await page.fill('#username', people[role].email);
  await page.fill('#password', people[role].password);
  await page.click('#kc-login');
  await page.waitForURL((u) => u.origin === new URL(base).origin && !u.pathname.startsWith('/auth/'), { timeout: 20_000 })
    .catch(() => { throw new Failure(`${people[role].email} could not sign in (wrong password, or a new one is asked)`); });
  const state = await context.storageState();
  await context.close();
  return state;
}

async function travel({ name, who, run, writes, fresh }) {
  const journey = { name: name.replace(' ', '-'), steps: [], notes: [] };
  const started = Date.now();
  const missing = Object.values(who).filter((role) => !people[role].email);
  if (missing.length) return { name, skipped: `no ${missing.map((r) => `JOURNEY_${r.toUpperCase()}`).join(', ')}` };
  if (writes && !write) return { name, skipped: 'writes to the apps: add --write' };
  const travellers = {};
  let error = null;
  const files = [];
  try {
    for (const [as, role] of Object.entries(who)) {
      const context = await browser.newContext({ locale: 'fi-FI', viewport: { width: 1280, height: 900 }, storageState: await (fresh ? signIn(role) : session(role)) });
      context.setDefaultTimeout(15_000);
      if (coverage) context.on('request', noteRequest);
      travellers[as] = new Person(context, await context.newPage(), journey);
    }
    await run({ ...travellers, write });
  } catch (e) {
    error = e instanceof Failure ? e.message : `${e.message.split('\n')[0]}`;
    if (e.pictures) files.push(...e.pictures);
    else for (const [as, t] of Object.entries(travellers)) files.push(...await t.pictures(`${journey.name}-failed-${as}`));
  }
  for (const t of Object.values(travellers)) await t.context.close();
  return { error, files, ...journey, name, seconds: Math.round((Date.now() - started) / 1000) };
}

function report(r) {
  if (r.skipped) return console.log(`SKIP  ${r.name}: ${r.skipped}`);
  console.log(`${r.error ? 'FAIL' : 'OK  '}  ${r.name} (${r.seconds} s)`);
  for (const s of r.steps) console.log(`        ${s}`);
  if (r.error) console.log(`      ! ${r.error}`);
  for (const f of r.files) console.log(`        picture: ${f}`);
  for (const n of r.notes) console.log(`      * ${n}`);
}

// Three at a time: the journeys wait for the apps most of the time, and a small server still answers quickly. The
// journeys that only look go first, as some of them compare two pages that the writing ones would change in between. Those
// that change something for everyone, such as the language or the example data, come last, one at a time.
const results = [];
async function take(queue) {
  while (queue.length) {
    const result = await travel(queue.shift());
    results.push(result);
    report(result);
  }
}
const atOnce = (queue) => Promise.all([1, 2, 3].map(() => take(queue)));
await atOnce(runs.filter((r) => !r.alone && !r.writes));
await atOnce(runs.filter((r) => !r.alone && r.writes));
await take(runs.filter((r) => r.alone));
await browser.close();
if (coverage) await writeFile(coverage, `${[...seen].sort().join('\n')}\n`);
const failed = results.filter((r) => r.error);
const skipped = results.filter((r) => r.skipped);
console.log(`\n${results.length - failed.length - skipped.length} ok, ${failed.length} failed, ${skipped.length} skipped`);
process.exit(failed.length ? 1 : 0);
