// Takes the README screenshots of the dashboard from a running suite: the English ones into docs/screenshots/ and
// the Finnish ones with the same file names into docs/screenshots/fi/, in the dark theme at 1280 pixels wide.
//   npm install --no-save playwright-core
//   set -a; . ./.env; set +a
//   node scripts/screenshots.mjs [base URL] [--lang en|fi] [--only name,name] [--modules <folder with node_modules>]
//                                [--apps <folder with the repositories of the apps>]
// With --apps it takes only the pictures of what two apps do together, which an app cannot show alone: they go to
// <folder>/<repository>/docs/screenshots/ and its fi/, in the light theme. They are not taken without it.
// The base URL defaults to PORTAL_URL, else http://localhost:8480. It signs in with SUITE_ADMIN_EMAIL and
// SUITE_ADMIN_PASSWORD (the administrator must have signed in once already, so that Keycloak asks no new password).
// Without --lang it takes both languages, English first. Uses the locally installed Microsoft Edge (set
// BROWSER_CHANNEL=chrome for Google Chrome); --modules looks for playwright-core in other folders too.
//
// Use a test installation with every app running: the script changes it. For each language it adds the example
// data again (written in that language), so the apps show the same example records in English and in Finnish.
// For the pictures it switches the organisation's app set (All apps, Retail and shops on the layout editor) and
// puts it back at the end, shows a warning message to everyone for a moment and deletes it, and creates a
// calendar subscription if the administrator has none, stopping it again at the end. The calendar address is
// replaced by a made-up one in the picture. The download pages are taken as from a Windows computer. In the apps it
// also presses their own language switch, which some of them remember for the administrator.
import { mkdir } from 'node:fs/promises';
import { createRequire } from 'node:module';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';

const args = process.argv.slice(2);
const folders = [fileURLToPath(new URL('..', import.meta.url))];
const positional = [];
let languages = ['en', 'fi'];
let only = null;
let repositories = null;
for (let i = 0; i < args.length; i++) {
  if (args[i] === '--modules') folders.push(args[++i]);
  else if (args[i] === '--lang') languages = [args[++i]];
  else if (args[i] === '--apps') repositories = args[++i];
  else if (args[i] === '--only') only = new Set(args[++i].split(','));
  else positional.push(args[i]);
}
if (languages.some((l) => l !== 'en' && l !== 'fi')) throw new Error('--lang is en or fi');
function load(name) {
  for (const folder of folders) {
    try {
      return createRequire(join(folder, 'package.json')).resolve(name);
    } catch { /* try the next folder */ }
  }
  throw new Error(`${name} not found: npm install --no-save ${name}, or give --modules`);
}
const { chromium } = createRequire(import.meta.url)(load('playwright-core'));

const base = (positional[0] ?? process.env.PORTAL_URL ?? 'http://localhost:8480').replace(/\/+$/, '');
const email = process.env.SUITE_ADMIN_EMAIL;
const password = process.env.SUITE_ADMIN_PASSWORD;
if (!email || !password) throw new Error('Set SUITE_ADMIN_EMAIL and SUITE_ADMIN_PASSWORD, for example from .env');
const root = fileURLToPath(new URL('../docs/screenshots/', import.meta.url));

// The browser's language and the search on the quotation in each language, and the message shown in the banners.
// Both searches find the same three rows of the office cleaning price list (the results are sorted by the translated
// list names, so a broader word would show other rows first in one of the languages).
const texts = {
  en: { locale: 'en-GB', search: 'office' },
  fi: { locale: 'fi-FI', search: 'toimisto' },
};
const message = {
  fi: 'Huoltokatko lauantaina klo 10–12: sovellukset eivät ole käytettävissä.',
  en: 'Service break on Saturday 10–12: the apps are not available.',
  link: 'https://www.example.com/',
};
// The example action item and quotation of Meeting Minutes and Quotation Calculator, in both languages.
const actionItem = /^(Book the venue for the strategy day|Varaa tila strategiapäivälle)$/;
const quotation = /Yard storage lighting|Pihavaraston valaistus/;
const fakeCalendar = 'https://suite.example.com/calendar/Xq7v…c2Rk.ics';

const browser = await chromium.launch({ channel: process.env.BROWSER_CHANNEL ?? 'msedge' });
const problems = [];
const cleanup = [];
let originalSet = null;

const wanted = (name) => !only || only.has(name);

async function settle(page) {
  await page.waitForLoadState('networkidle');
  await page.waitForTimeout(800);
}

async function go(page, url) {
  await page.goto(url.startsWith('http') ? url : `${base}${url}`);
  await settle(page);
}

// A screenshot of the top of the page, as high as the README picture, or of the whole page.
async function shot(page, out, name, height, fullPage = false) {
  await page.setViewportSize({ width: 1280, height });
  await page.waitForTimeout(400);
  await page.screenshot({ path: join(out, name), fullPage });
  console.log('saved', join(out, name));
}

// A screenshot of the page from the top down to the given bottom edge, so that it ends at a natural boundary.
async function shotTo(page, out, name, bottom) {
  await page.waitForTimeout(400);
  const height = Math.ceil(bottom);
  await page.screenshot({ path: join(out, name), fullPage: true, clip: { x: 0, y: 0, width: 1280, height } });
  console.log('saved', join(out, name), `(1280x${height})`);
}

async function signIn(page) {
  await page.goto(`${base}/auth/login`);
  await page.fill('#username', email);
  await page.fill('#password', password);
  await Promise.all([page.waitForURL((u) => u.origin === new URL(base).origin), page.click('#kc-login')]);
  await settle(page);
}

async function csrfPost(page, path, fields) {
  // Posts a form of the dashboard with the session's CSRF token, as its own buttons do.
  await page.evaluate(({ path, fields }) => {
    const form = document.createElement('form');
    form.method = 'post';
    form.action = path;
    const all = { ...fields, csrf: document.querySelector('input[name=csrf]').value };
    for (const [k, v] of Object.entries(all)) {
      const input = document.createElement('input');
      input.type = 'hidden';
      input.name = k;
      input.value = v;
      form.append(input);
    }
    document.body.append(form);
    form.submit();
  }, { path, fields });
  await page.waitForLoadState('load');
  await settle(page);
}

async function setAppSet(page, id) {
  await go(page, '/customize');
  originalSet ??= await page.locator('input[name=set]:checked').getAttribute('value');
  await csrfPost(page, '/settings/app-set', { set: id, from: 'customize' });
}

// The address of an app, from its tile on the dashboard (the app set must show it).
async function appURL(page, id) {
  await go(page, '/');
  const href = await page.locator(`li.tile.m-${id} h3 a`).getAttribute('href');
  return href;
}

// Opens an app and chooses the language in its own switch too: some apps remember the person's earlier choice.
async function enterApp(page, id, lang) {
  const href = await appURL(page, id);
  await go(page, href);
  const choice = page.locator(`button[lang="${lang}"][aria-pressed="false"]`);
  if (await choice.count()) {
    await choice.first().click();
    await settle(page);
  }
  return new URL(page.url()).origin;
}

function localTime(offsetHours) {
  const d = new Date(Date.now() + offsetHours * 3600 * 1000);
  const p = (n) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}T${p(d.getHours())}:${p(d.getMinutes())}`;
}

async function createMessage(page) {
  await go(page, '/messages');
  await page.check('#severity-warning');
  await page.fill('#text-fi', message.fi);
  await page.fill('#text-en', message.en);
  await page.fill('#link', message.link);
  await page.fill('#starts', localTime(-24));
  await page.fill('#ends', localTime(24));
  await Promise.all([page.waitForLoadState('load'), page.click('.messages-form button[type=submit]')]);
  await settle(page);
}

async function deleteMessage(page) {
  await go(page, '/messages');
  const either = new RegExp([message.en, message.fi].map((t) => t.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')).join('|'));
  const rows = page.locator('li.message-row').filter({ hasText: either });
  while (await rows.count()) {
    await Promise.all([page.waitForLoadState('load'), rows.first().locator('button[value=delete]').click()]);
    await settle(page);
  }
}

async function run(lang) {
  const out = lang === 'en' ? root : join(root, 'fi');
  await mkdir(out, { recursive: true });
  const context = await browser.newContext({
    viewport: { width: 1280, height: 900 },
    colorScheme: 'dark',
    locale: texts[lang].locale,
    timezoneId: 'Europe/Helsinki',
    extraHTTPHeaders: { 'Sec-CH-UA-Platform': '"Windows"' },
  });
  const page = await context.newPage();
  current = { context, page };
  page.on('dialog', (d) => d.accept());
  page.on('pageerror', (e) => problems.push(`[${lang}] page error on ${page.url()}: ${e.message}`));
  page.on('response', (r) => { if (r.status() >= 500) problems.push(`[${lang}] HTTP ${r.status()} ${r.url()}`); });
  await signIn(page);
  await go(page, `/language?lang=${lang}&next=/demo`);

  // The example data in this language, then the page with its numbers.
  await Promise.all([page.waitForLoadState('load'), page.click('form[action="/demo"] button[value=add]')]);
  await go(page, '/demo');
  if (wanted('example-data.png')) await shot(page, out, 'example-data.png', 1216, true);

  await setAppSet(page, 'all');
  if (repositories) {
    await together(page, lang);
    return;
  }
  if (wanted('dashboard.png')) {
    // The whole Today section, down to the middle of the space below it.
    await go(page, '/');
    await page.setViewportSize({ width: 1280, height: 1240 });
    await settle(page);
    const bottom = await page.locator('section.today').evaluate((el) => el.getBoundingClientRect().bottom + window.scrollY);
    await shotTo(page, out, 'dashboard.png', bottom + 20);
  }
  if (wanted('dashboard-apps.png')) {
    await go(page, '/');
    await page.setViewportSize({ width: 1280, height: 1600 });
    await settle(page);
    await page.locator('section[aria-labelledby=apps-title]').screenshot({ path: join(out, 'dashboard-apps.png') });
    console.log('saved', join(out, 'dashboard-apps.png'));
  }
  if (wanted('bell-panel.png')) {
    // The notifications that fit in 1824 pixels, ending in the space below the last whole one.
    await go(page, '/notifications');
    await page.setViewportSize({ width: 1280, height: 1824 });
    await settle(page);
    const boxes = await page.locator('li.notice-item').evaluateAll((els) => els.map((el) => {
      const r = el.getBoundingClientRect();
      return { top: r.top + window.scrollY, bottom: r.bottom + window.scrollY };
    }));
    const ends = boxes.map((b, i) => (i + 1 < boxes.length ? (b.bottom + boxes[i + 1].top) / 2 : b.bottom + 24));
    const end = Math.max(...ends.filter((e) => e <= 1824));
    await shotTo(page, out, 'bell-panel.png', Number.isFinite(end) ? end : 1824);
  }
  if (wanted('calendar-subscription.png')) {
    await go(page, '/calendar');
    if (!(await page.locator('#calendar-url').count())) {
      const back = (u) => u.origin === new URL(base).origin && u.pathname === '/calendar' && u.search !== '';
      await Promise.all([page.waitForURL(back), page.click('form[action="/calendar"] button[value=create]')]);
      cleanup.push(async (p) => {
        await go(p, '/calendar');
        if (await p.locator('form[action="/calendar"] button[value=stop]').count()) {
          await Promise.all([p.waitForLoadState('load'), p.click('form[action="/calendar"] button[value=stop]')]);
        }
      });
    }
    await go(page, '/calendar?done=created');
    await page.locator('#calendar-url').evaluate((el, v) => { el.value = v; }, fakeCalendar);
    await shot(page, out, 'calendar-subscription.png', 1202);
  }
  if (wanted('download-page.png')) {
    await go(page, '/downloads/expenses');
    await shot(page, out, 'download-page.png', 1444, true);
  }
  if (wanted('download-page-qr.png')) {
    await go(page, '/downloads/stock');
    await shot(page, out, 'download-page-qr.png', 1160, true);
  }
  if (wanted('first-run-app-set.png')) {
    // Only chosen on the page, not saved.
    await go(page, '/setup');
    await page.check('#set-retail');
    await page.locator('#set-retail').blur();
    await shot(page, out, 'first-run-app-set.png', 1169, true);
  }

  // The apps, with the example data of this language.
  if (wanted('meetings-send-as-task.png')) {
    const origin = await enterApp(page, 'meetings', lang);
    await go(page, `${origin}/actions`);
    const card = page.locator('.action-card', { has: page.locator('.action-card__title', { hasText: actionItem }) }).first();
    const meeting = await card.locator('a[href^="/meetings/"]').first().getAttribute('href');
    await go(page, `${origin}${meeting}`);
    await page.setViewportSize({ width: 1280, height: 860 });
    await page.locator('.action-card', { has: page.locator('.action-card__title', { hasText: actionItem }) })
      .first().locator('button:has(svg.lucide-send)').click();
    await page.locator('[role=dialog]').first().waitFor();
    await settle(page);
    await shot(page, out, 'meetings-send-as-task.png', 860);
  }
  if (wanted('quotes-from-price-list.png')) {
    const origin = await enterApp(page, 'quotes', lang);
    await go(page, `${origin}/quotes`);
    const href = await page.locator('tr', { hasText: quotation }).first().locator('a[href*="quotes/"]').first().getAttribute('href');
    await go(page, new URL(href, `${origin}/`).href);
    await page.setViewportSize({ width: 1280, height: 860 });
    await page.locator('button', { hasText: /Add from price list|Lisää hinnastosta/ }).first().click();
    await page.fill('#catalog-q', texts[lang].search);
    await page.locator('.catalog-item').first().waitFor();
    await settle(page);
    await page.locator('.catalog-search').evaluate((el) => el.scrollIntoView({ block: 'end' }));
    await shot(page, out, 'quotes-from-price-list.png', 860);
  }

  // A warning to everyone, under the top bar of the dashboard and of an app.
  if (wanted('message-banner.png') || wanted('message-banner-app.png')) {
    await createMessage(page);
    try {
      if (wanted('message-banner.png')) {
        await go(page, '/today');
        await shot(page, out, 'message-banner.png', 620);
      }
      if (wanted('message-banner-app.png')) {
        await enterApp(page, 'checklists', lang);
        await page.getByText(message[lang]).first().waitFor();
        await settle(page);
        await shot(page, out, 'message-banner-app.png', 620);
      }
    } finally {
      await deleteMessage(page);
    }
  }

  // The layout editor with Retail and shops in use; the app set is put back below.
  if (wanted('customize-app-set.png')) {
    await setAppSet(page, 'retail');
    await go(page, '/customize');
    await shot(page, out, 'customize-app-set.png', 1893);
  }
}

// What two apps do together: the forms of an accepted quotation, the hours that have not been invoiced, and a customer whose
// details have changed. The forms are only opened, and the customer, its project and its draft are deleted at the end.
async function together(page, lang) {
  await page.emulateMedia({ colorScheme: 'light' });
  const fi = lang === 'fi';
  const save = async (repository, name, { element, height = 900 } = {}) => {
    const out = join(repositories, repository, 'docs', 'screenshots', fi ? 'fi' : '');
    await mkdir(out, { recursive: true });
    if (!element) return shot(page, out, name, height, true);
    await page.setViewportSize({ width: 1280, height });
    await page.waitForTimeout(400);
    await element.screenshot({ path: join(out, name) });
    console.log('saved', join(out, name));
  };
  const button = (name) => page.getByRole('button', { name }).first();

  if (wanted('project-draft.png') || wanted('invoice-draft.png')) {
    const origin = await enterApp(page, 'quotes', lang);
    await go(page, `${origin}/quotes`);
    const href = await page.locator('tr', { hasText: /Height-adjustable|[Ss]ähköpöydät|[Ss]äädettävät/ }).first().locator('a[href*="quotes/"]').first().getAttribute('href');
    await go(page, new URL(href, `${origin}/`).href);
    for (const [form, name, file] of [['project', /^(Make a project|Tee projekti)…$/, 'project-draft.png'], ['invoice', /^(Make an invoice draft|Tee laskuluonnos)…$/, 'invoice-draft.png']]) {
      await button(name).click();
      const opened = page.locator(`[data-draft-form=${form}]`);
      await opened.waitFor();
      await settle(page);
      if (wanted(file)) await save('quotation-calculator', file, { element: opened });
      await go(page, page.url());
    }
  }
  if (wanted('invoiced-time.png') || wanted('projects.png')) {
    const origin = await enterApp(page, 'timesheet', lang);
    for (const [path, file] of [['/invoiced-time', 'invoiced-time.png'], ['/admin/projects', 'projects.png'], ['/admin/customers', 'customers.png'], ['/admin/references', 'references.png']]) {
      await go(page, `${origin}${path}`);
      await page.waitForTimeout(1500);
      if (wanted(file)) await save('timesheet', file);
    }
  }
  if (wanted('customer-changed.png')) await changedCustomer(page, lang, save, button);
}

async function changedCustomer(page, lang, save, button) {
  const fi = lang === 'fi';
  const name = fi ? 'Kahvila Kaneli Oy' : 'Cinnamon Café Ltd';
  const title = fi ? 'Terassin kalusteet' : 'Terrace furniture';
  const address = (street) => `${street}\n33100 Tampere`;
  const customers = await enterApp(page, 'customers', lang);
  await go(page, `${customers}/customers/create`);
  await page.fill('[name=name]', name);
  await page.fill('[name=address]', address('Satamakatu 4'));
  const submit = page.locator('form:has([name=name]) button[type=submit]');
  await submit.click();
  await page.waitForURL(/\/customers\/\d+$/);
  const customer = page.url();
  let project, invoice;
  const projects = await enterApp(page, 'projects', lang);
  const invoices = await enterApp(page, 'invoices', lang);
  try {
    await go(page, `${projects}/projects/new`);
    await button(/^(Asiakasprojekti|Customer project)$/).click();
    await page.getByLabel(/^(Nimi|Name)/).first().fill(title);
    await page.getByRole('searchbox', { name: /^(Etsi asiakas|Search for a customer)/ }).fill(name);
    await page.getByRole('listitem').getByRole('button', { name }).first().click();
    await button(/^(Luo projekti|Create project)$/).click();
    await page.waitForURL(/\/projects\/\d+$/);
    project = page.url();

    await go(page, `${invoices}/invoices/new`);
    await page.waitForTimeout(1500);
    await page.fill('#p-find', name);
    await page.click('#p-search');
    await page.locator('#p-found').getByRole('button', { name }).first().click();
    await page.waitForFunction(() => document.querySelector('#e-address')?.value.includes('Satamakatu'));
    await page.fill('#e-title', title);
    if (!(await page.locator('#r-name-0').count())) await page.click('#add-row');
    for (const [field, value] of [['name', fi ? 'Pöytäryhmä' : 'Table and chairs'], ['quantity', '6'], ['unit', fi ? 'kpl' : 'pcs'], ['price', '240']]) await page.fill(`#r-${field}-0`, value);
    await page.click('#save');
    await page.waitForURL(/\/invoices\/\d+$/);
    invoice = page.url();

    await go(page, `${customer}/edit`);
    await page.fill('[name=address]', address('Hämeenkatu 12'));
    await submit.click();
    await page.waitForURL(/\/customers\/\d+$/);
    await go(page, project);
    await page.locator('.customer-now').filter({ hasText: 'Hämeenkatu' }).waitFor();
    await save('project-management', 'customer-changed.png');
    await go(page, `${invoice}/edit`);
    await page.locator('#buyer-check').filter({ hasText: 'Hämeenkatu' }).waitFor();
    await save('invoicing', 'customer-changed.png');
  } finally {
    if (invoice) {
      await go(page, invoice);
      await page.waitForTimeout(1500);
      await button(/^(Poista luonnos|Delete the draft)…$/).click();
      await button(/^(Poista luonnos|Delete the draft)$/).click();
      await page.waitForURL((u) => !/\/invoices\/\d+/.test(u.pathname));
    }
    if (project) {
      await go(page, project);
      await button(/^(Arkistoi|Archive)$/).click();
      await button(/^(Poista pysyvästi|Delete for good)$/).click();
      await page.waitForURL((u) => !/\/projects\/\d+/.test(u.pathname));
    }
    await go(page, `${customer}/delete`);
    await page.fill('[name=confirm_name]', name);
    await page.check('[name=understood]');
    await page.locator('form:has([name=confirm_name]) button[type=submit]').click();
    await page.waitForURL((u) => !/\/customers\/\d+/.test(u.pathname));
  }
}

let current;
try {
  for (const lang of languages) {
    if (current) await current.context.close();
    await run(lang);
  }
} finally {
  if (current) {
    for (const step of cleanup) await step(current.page).catch((e) => problems.push(`cleanup: ${e.message}`));
    if (originalSet) await setAppSet(current.page, originalSet).catch((e) => problems.push(`app set: ${e.message}`));
  }
  await browser.close();
}
for (const p of problems) console.log('problem:', p);
