// Journeys: from a quotation to the money. Each has the form that scripts/journeys.mjs runs.
import { randomUUID } from 'node:crypto';
import { readFile } from 'node:fs/promises';
import { amount, check, deleteProject, deleteQuotation, escape, Failure, issueInvoice, tidily, undoInvoice } from './tools.mjs';

const newMark = () => `Journey ${Date.now().toString(36)}`;

// A day from today in the form of a date field.
const inDays = (days) => {
  const day = new Date();
  day.setDate(day.getDate() + days);
  return [day.getFullYear(), day.getMonth() + 1, day.getDate()].map((n) => String(n).padStart(2, '0')).join('-');
};

// Reads until the value is the wanted one. The apps that draw their pages in the browser show a change a moment later.
async function until(person, read, wanted, what, tries = 30) {
  let value;
  for (let i = 0; i < tries; i++) {
    value = await read();
    if (value === wanted) return;
    await person.page.waitForTimeout(250);
  }
  throw new Failure(`${what}: expected ${wanted}, got ${value} on ${person.page.url()}`);
}

const shown = (locator) => locator.first().waitFor({ state: 'visible', timeout: 6000 }).then(() => true, () => false);

// A page of an app. Only the first one of the person in the journey goes through the sign-in, because the apps
// take a limited number of sign-ins in a minute from one person.
const signedIn = new WeakMap();
async function go(person, app, path) {
  const apps = signedIn.get(person) ?? signedIn.set(person, new Set()).get(person);
  if (apps.has(app)) {
    // An address that differs only after the # would not load the page again.
    if (path.includes('#')) await person.page.goto('about:blank');
    return person.visit(`${await person.app(app)}${path}`);
  }
  await person.open(app, path);
  apps.add(app);
}

// Presses a button whose form loads a page again.
async function send(person, button) {
  await Promise.all([person.page.waitForEvent('domcontentloaded', { timeout: 15_000 }), button.click()]);
  await person.settle();
}

// An app, or one of its pages, refuses the person and shows nothing of the record.
async function closed(person, url, mark) {
  const { page } = person;
  const response = await page.goto(url).catch(() => null);
  await person.settle();
  const text = await page.locator('body').innerText();
  // An app either says that the page is not for the person or takes them to its front page.
  const sentAway = !url.includes('#') && new URL(page.url()).pathname === '/' && new URL(url).pathname !== '/' && !url.includes('/auth/');
  check(response && (response.status() >= 400 || sentAway || /pääsy|oikeu|access|permission/i.test(text)), `${url} opened to ${person.role ?? 'a person without the right'}`);
  check(!text.includes(mark), `${url} shows "${mark}" to ${person.role}`);
}

// The amount beside a name in a list of details.
const detail = async (list, name) => {
  const pair = list.locator('div, dl').filter({ has: list.page().locator('> dt', { hasText: name }) }).last();
  return amount(await pair.locator('> dd').first().innerText());
};

// --- Quotation Calculator

// The status by its name in either language.
async function setStatus(page, name) {
  const status = page.locator('#status');
  await status.selectOption(await status.locator('option').filter({ hasText: name }).getAttribute('value'));
}

const accepted = /^(Hyväksytty|Accepted)$/;
const netTotal = /^(Yhteensä alv 0 %|Total excl\. VAT)$/;
const grossTotal = /^(Yhteensä sis\. alv|Total incl\. VAT)$/;

async function saveQuotation(person) {
  const { page } = person;
  await person.button(/^(Tallenna|Save)$/).click();
  await page.waitForURL(/\/quotes\/\d+/, { timeout: 12_000 }).catch(() => { throw new Failure('The quotation was not saved'); });
  return page.url();
}

// A quotation with one row of a fixed price. The VAT rate is the one that the installation has for new rows, if any. Returns its address.
async function makeQuotation(person, title, row, status) {
  const { page } = person;
  await newQuotation(person, title);
  for (const [field, value] of [['desc', title], ['qty', row.quantity], ['unit', 'h'], ['cost', row.cost]]) await page.locator(`#l0-${field}`).fill(value);
  await page.locator('#l0-pricing').selectOption('FixedPrice');
  await page.locator('#l0-value').fill(row.price);
  if (status) await setStatus(page, status);
  return saveQuotation(person);
}

async function newQuotation(person, title) {
  const { page } = person;
  await go(person, 'quotes', '/quotes/new');
  await page.waitForTimeout(1500);
  await page.locator('#title').fill(title);
  await page.locator('#customer').selectOption({ index: 1 });
}

// A new quotation whose only row is a product of a price list, which also brings its VAT rate.
async function quoteProduct(person, title) {
  const { page } = person;
  await newQuotation(person, title);
  await person.button(/Lisää hinnastosta|Add from price list/).click();
  await page.locator('#catalog-q').fill(title);
  const product = page.locator('.catalog-item');
  await until(person, () => product.count(), 1, 'The products found with the name of one');
  await product.click();
  await until(person, () => page.locator('li.line-item').count(), 2, 'The rows of the new quotation');
  // A new quotation starts with an empty row.
  await page.locator('li.line-item').first().locator('button.danger').click();
  await until(person, () => page.locator('#l0-desc').inputValue().then((text) => text.includes(title)), true, 'The row of the product');
}

async function openQuotation(person, url) {
  await go(person, 'quotes', new URL(url).pathname);
  await person.page.waitForTimeout(1500);
}

// --- Price List Builder

// Does the change and waits until the app has sent it: the app saves by itself, a moment after the typing.
async function savedList(person, change, text) {
  const { page } = person;
  const sent = page.waitForResponse((r) => r.request().method() === 'PUT' && (r.request().postData() ?? '').includes(text), { timeout: 15_000 })
    .catch(() => { throw new Failure(`The price list was not saved (${text})`); });
  await change();
  const response = await sent;
  check(response.ok(), `The price list was not saved (${response.status()})`);
}

// A price list with one product. Prices are entered with VAT, as in a new list. Returns the path of the list.
async function makePriceList(person, mark, price) {
  const { page } = person;
  await go(person, 'pricelists', '/#/');
  await (await person.see(person.button(/^(Uusi hinnasto|New price list)$/).first(), 'the button for a new price list')).click();
  await page.waitForURL(/#\/lists\/[^/]+$/);
  const path = `/${new URL(page.url()).hash}`;
  await page.locator('#list-name').fill(mark);
  await person.button(/^(Lisää kategoria|Add category)$/).click();
  await page.locator('.category-name').fill(mark);
  await person.button(/^(Lisää rivi|Add row)$/).click();
  await page.locator('.row-name').fill(mark);
  await page.locator('.row-unit').fill('h');
  await page.locator('.row-vat').selectOption({ label: await page.locator('.row-vat option').filter({ hasText: /^25[.,]5/ }).first().innerText() });
  await setPrice(person, price);
  return path;
}

// In cents, as the app sends it.
async function setPrice(person, price) {
  const input = person.page.locator('.row-price input');
  await savedList(person, async () => {
    await input.fill(price.toFixed(2).replace('.', ','));
    await input.blur();
  }, `"price":${Math.round(price * 100)}`);
}

async function deletePriceList(person, mark) {
  const { page } = person;
  await go(person, 'pricelists', '/#/');
  const card = page.locator('li.list-card').filter({ hasText: mark });
  await (await person.see(card, 'the price list')).getByRole('button', { name: /^(Poista|Delete) / }).click();
  await page.getByRole('dialog').getByRole('button', { name: /^(Poista|Delete)$/ }).click();
  await card.first().waitFor({ state: 'detached', timeout: 8000 });
  // The server hears of it a moment after the page.
  await person.settle();
}

// --- Cashflow Planner

// The payments from the other apps as they are now, and not as they were a moment ago.
async function forecast(person) {
  const { page } = person;
  await go(person, 'cashflow', '/#/plan');
  const linked = page.getByRole('region', { name: /^(Muista sovelluksista|From other apps)$/ });
  await refresh(person, linked);
  return linked;
}

async function refresh(person, linked) {
  const button = await person.see(linked.getByRole('button', { name: /^(Päivitä|Refresh)$/ }), 'the payments from the other apps');
  await Promise.all([person.page.waitForResponse((r) => r.url().includes('/api/linked-payments?refresh=1')), button.click()]);
  await until(person, () => linked.getAttribute('aria-busy'), null, 'The payments from the other apps are still being read');
}

// What the forecast has of a record: its whole sum, and how much of that is counted. Null when the record is not there.
async function payment(linked, path) {
  const row = linked.locator('tbody tr').filter({ has: linked.page().locator(`th > a[href$="${path}"]`) });
  if (!(await row.count())) return null;
  const cell = row.locator('td.num');
  const total = amount(await cell.innerText());
  const note = cell.locator('.cell-note');
  return { row, total, counted: (await note.count()) ? amount(await note.innerText()) ?? 0 : total };
}

const sums = (p) => (p ? `${p.total} € (${p.counted} € counted)` : 'nothing');

// Checks what the forecast has of the records: [whole sum, counted sum] by the path of the record, or null for nothing.
// The app asks the other apps at most once in ten seconds, so a change that was just made may take that long.
async function expectForecast(person, wanted, when) {
  const linked = await forecast(person);
  const differing = async () => {
    for (const [path, want] of Object.entries(wanted)) {
      const [found, right] = [sums(await payment(linked, path)), sums(want && { total: want[0], counted: want[1] })];
      if (found !== right) return `The forecast has ${found} for ${path} ${when}, not ${right}`;
    }
    return null;
  };
  for (let left = 5; ; left--) {
    const wrong = await differing();
    if (!wrong) return linked;
    check(left > 0, wrong);
    await person.page.waitForTimeout(2500);
    await refresh(person, linked);
  }
}

// Opens one of the import windows of the plan and gives it a file.
async function importFile(person, opener, name, content) {
  const { page } = person;
  const dialog = page.getByRole('dialog');
  if (!(await dialog.count())) await person.button(opener).click();
  await dialog.locator('input[type=file]').setInputFiles({ name, mimeType: 'text/plain', buffer: Buffer.from(content) });
  return dialog;
}

const planRow = (page, text) => page.locator('main table').first().locator('tbody tr').filter({ hasText: text });

async function deletePlanned(person, text) {
  const { page } = person;
  const row = planRow(page, text);
  for (let left = await row.count(); left > 0; left--) {
    await row.first().getByRole('button', { name: /^(Poista|Delete): / }).click();
    await page.getByRole('dialog').getByRole('button', { name: /^(Poista|Delete)$/ }).click();
    await until(person, () => row.count(), left - 1, `The payments "${text}" in the plan`);
  }
  await person.settle();
}

// --- Invoicing

const openAmount = (page) => page.locator('#open-amount');

// Records a payment on an issued invoice. `left` is what is open after it.
async function pay(person, path, sum, left, note) {
  const { page } = person;
  await go(person, 'invoices', path);
  await page.waitForTimeout(1500);
  await page.locator('#p-amount').fill(sum);
  await page.locator('#p-note').fill(note);
  await page.locator('#payment-form button[type=submit]').click();
  await until(person, async () => amount(await openAmount(page).innerText()), left, 'The open amount after a payment');
}

// Removes the payment of the sum, or all of them, for example because a credited invoice keeps its payments.
async function removePayment(person, path, reason, sum = null) {
  const { page } = person;
  await go(person, 'invoices', path);
  await page.waitForTimeout(1500);
  const button = (at) => at.getByRole('button', { name: /^(Poista maksu|Remove the payment) / });
  const buttons = button(page.locator('#payments'));
  const chosen = async () => {
    if (sum === null) return buttons.last();
    const rows = page.locator('#payments > li');
    for (let i = 0; i < (await rows.count()); i++) if (amount(await rows.nth(i).locator('strong').innerText()) === sum) return button(rows.nth(i));
    throw new Failure(`The invoice has no payment of ${sum} €`);
  };
  for (let left = sum === null ? await buttons.count() : 1; left > 0; left--) {
    const before = await buttons.count();
    await (await chosen()).click();
    await page.locator('#p-reason').fill(reason);
    await page.locator('#payments form button[type=submit]').click();
    await until(person, () => page.locator('#p-reason').count(), 0, 'The open forms for the reason');
    check((await buttons.count()) === before - 1, 'The payment was not removed');
  }
}

// --- Customer Management

// A Finnish business ID with a right check digit, so that the app has nothing to say about it.
function businessId() {
  for (;;) {
    const digits = String(Math.floor(Math.random() * 10_000_000)).padStart(7, '0');
    const rest = [7, 9, 10, 5, 8, 4, 2].reduce((sum, weight, i) => sum + weight * digits[i], 0) % 11;
    if (rest !== 1) return `${digits}-${rest ? 11 - rest : 0}`;
  }
}

async function makeCustomer(person, fields) {
  const { page } = person;
  await go(person, 'customers', '/customers/create');
  for (const [name, value] of Object.entries(fields)) await page.locator(`[name=${name}]`).fill(value);
  await page.locator('form:has([name=payment_term_days]) button[type=submit]').click();
  await page.waitForURL(/\/customers\/\d+$/, { timeout: 12_000 }).catch(() => { throw new Failure('The customer was not saved'); });
  return new URL(page.url()).pathname;
}

// The customers that the list shows with a search.
async function customersFound(person, query, state = 'active') {
  await go(person, 'customers', `/customers?q=${encodeURIComponent(query)}&state=${state}`);
  return person.page.locator('main tbody tr').count();
}

// Only an administrator deletes a customer, and writes its name first.
async function deleteCustomer(admin, path, name) {
  const { page } = admin;
  await go(admin, 'customers', `${path}/delete`);
  await page.locator('[name=confirm_name]').fill(name);
  await page.locator('[name=understood]').check();
  await send(admin, page.locator('form:has([name=confirm_name]) button[type=submit]'));
  check(!new URL(page.url()).pathname.startsWith(path), `The customer "${name}" was not deleted`);
}

export default {
  invoice: {
    who: ['admin', 'employee'],
    writes: true,
    async run({ admin: person, employee }) {
      const { page } = person;
      const mark = newMark();
      const [first, second] = [`${mark} first`, `${mark} second`];
      // The price list brings the VAT rate, 25.5 %, so that every amount is known beforehand.
      await makePriceList(person, mark, 62.75);
      let quote = null;
      let path = null;
      let project = null;
      const invoices = [];
      let issued = false;
      const links = page.locator('[data-links=invoicing]');
      const form = page.locator('[data-draft-form=invoice]');
      const make = form.getByRole('button', { name: /^(Tee luonnos 1 rivistä|Make a draft of 1 rows?)$/ });
      const box = (name) => form.getByRole('checkbox', { name });
      const openForm = async () => {
        await links.getByRole('button', { name: /^(Tee (toinen )?laskuluonnos…|Make an(other)? invoice draft…)$/ }).click();
        await person.see(form, 'the form for an invoice draft');
      };
      const removePayments = () => removePayment(person, invoices[0], mark);
      await tidily(person, async () => {
        await quoteProduct(person, mark);
        await person.button(/^(Kopioi rivi 1|Copy row 1)$/).click();
        await until(person, () => page.locator('li.line-item').count(), 2, 'The rows after copying one');
        for (const [i, [name, quantity, price]] of [[first, '2', '50'], [second, '1', '200']].entries()) {
          for (const [field, value] of [['desc', name], ['qty', quantity], ['value', price]]) await page.locator(`#l${i}-${field}`).fill(value);
        }
        await setStatus(page, accepted);
        quote = await saveQuotation(person);
        path = new URL(quote).pathname;
        await until(person, () => detail(page.locator('dl.totals'), grossTotal), 376.5, 'The total of the quotation');

        // A person of Quotation Calculator who has no role in Invoicing sees the form, and is told.
        await openQuotation(employee, quote);
        const theirs = employee.page.locator('[data-draft-form=invoice]');
        await employee.page.locator('[data-links=invoicing]').getByRole('button').click();
        await theirs.getByRole('button', { name: /^(Tee luonnos 2 rivistä|Make a draft of 2 rows)$/ }).click();
        await employee.see(theirs.getByText(/Sinulla ei ole oikeutta tehdä laskuja|You may not make invoices/), 'that the employee may not make invoices');
        check(!(await employee.page.locator('[data-links=invoicing] li').count()), 'The quotation got an invoice from a person without the role');
        await employee.step('An employee without a role in Invoicing was refused an invoice draft');

        await openQuotation(person, quote);
        await person.button(/^(Tee projekti…|Make a project…)$/).click();
        const draft = page.locator('[data-draft-form=project]');
        await (await person.see(draft.getByRole('button', { name: /^(Tee projekti|Make the project)$/ }), 'the form for a project')).click();
        const made = await person.see(page.locator('[data-links=project-management] li a'), 'the link to the project');
        project = new URL(await made.getAttribute('href')).pathname;

        await openForm();
        await box(second).uncheck();
        await until(person, () => detail(form, grossTotal), 125.5, 'The sum of the first row on the form');
        check((await detail(form, netTotal)) === 100, 'The form has another sum without VAT');
        await make.click();
        await person.see(links.locator('li a'), 'the link to the invoice draft');
        invoices.push(new URL(await links.locator('li a').getAttribute('href')).pathname);

        // The same row again: the form does not offer it, and Invoicing asks when the person chooses it anyway.
        await openForm();
        check(!(await box(first).isChecked()) && (await box(second).isChecked()), 'The form offers the row that is on a draft already');
        await box(first).check();
        await box(second).uncheck();
        await make.click();
        const notice = await person.see(form.locator('.alert-warning'), 'the notice that the row is on an invoice already');
        check((await notice.innerText()).includes(first), 'The notice does not name the row');
        check(await notice.locator(`a[href$="${invoices[0]}"]`).count(), 'The notice has no link to the draft that has the row');
        check(await notice.getByRole('button', { name: /^(Tee luonnos silti|Make the draft anyway)$/ }).count(), 'The notice does not ask');
        check((await links.locator('li').count()) === 1, 'The same row went to a second draft without asking');
        await box(first).uncheck();
        await box(second).check();
        await make.click();
        await until(person, () => links.locator('li').count(), 2, 'The invoice drafts of the quotation');
        invoices.push(...(await links.locator('li a').evaluateAll((all) => all.map((a) => new URL(a.href).pathname))).filter((p) => p !== invoices[0]));
        await person.step('The quotation got a project and two invoice drafts, one for each row; the same row again was asked about first');

        const names = page.locator('main table').first().locator('tbody tr');
        const total = page.locator('.totals .total-row');
        for (const [i, [name, sum]] of [[second, 251], [first, 125.5]].entries()) {
          await go(person, 'invoices', invoices[1 - i]);
          check((await names.count()) === 1 && (await names.first().innerText()).includes(name), `The draft of "${name}" has other rows`);
          check(amount(await total.locator('td').last().innerText()) === sum, `The draft of "${name}" is not ${sum} €`);
        }
        check(await page.locator(`main aside a[href$="${path}"]`).count(), 'The draft does not link to its quotation');
        check(await page.locator(`main aside a[href$="${project}"]`).count(), 'The draft does not link to its project');

        await go(person, 'invoices', invoices[0]);
        await page.waitForTimeout(1500);
        issued = await issueInvoice(person);
        if (!issued) return;
        const open = page.locator('#open-amount');
        check(amount(await open.innerText()) === 125.5, 'The issued invoice has another open amount');
        check(!(await page.locator('#issue-button').count()), 'An issued invoice can be issued again');
        await expectForecast(person, { [path]: [376.5, 251], [invoices[0]]: [125.5, 125.5], [invoices[1]]: null }, 'after the first invoice');
        await person.step('The first invoice was issued: the forecast has it and the rest of the quotation, 125.50 + 251.00 €');

        const facts = page.locator('main');
        const invoiced = async () => `${await detail(facts, /^(Laskutettu, ilman|Invoiced, without)/)} / ${await detail(facts, /^(Maksamatta|Unpaid)/)}`;
        await pay(person, invoices[0], '25,50', 100, mark);
        await go(person, 'projects', project);
        await person.see(page.getByText(/^(Laskutettu, ilman|Invoiced, without)/), 'what has been invoiced of the project');
        await until(person, invoiced, '100 / 100', 'Invoiced without VAT / unpaid with VAT in the project');
        await expectForecast(person, { [path]: [376.5, 251], [invoices[0]]: [100, 100] }, 'after a part was paid');
        await pay(person, invoices[0], '100', 0, mark);
        check(await page.getByText(/^(Maksettu|Paid)$/).count(), 'The paid invoice is not told to be paid');
        await person.step('It was paid in two parts: the forecast expects only what is left, and the project shows 100.00 € invoiced');

        await removePayments();
        check(amount(await page.locator('#open-amount').innerText()) === 125.5, 'The invoice without its payments is not open as a whole');
        await undoInvoice(person, invoices[0], true);
        issued = 'credited';
        check(amount(await total.locator('td').last().innerText()) === 125.5, 'The credit note is not for the whole invoice');
        await go(person, 'invoices', invoices[0]);
        check(amount(await open.innerText()) === 0, 'The credited invoice has something open');
        await expectForecast(person, { [path]: [376.5, 376.5], [invoices[0]]: null }, 'after the credit note');
        await go(person, 'projects', project);
        await person.see(page.getByText(/^(Laskutettu, ilman|Invoiced, without)/), 'what has been invoiced of the project');
        await until(person, invoiced, '0 / 0', 'Invoiced without VAT / unpaid with VAT in the project after the credit note');
        await person.step('The credit note took the invoice out of the project and the forecast, which expects the whole quotation again');
      }, async () => {
        if (invoices[0] && issued !== 'credited') {
          if (issued) await removePayments();
          await undoInvoice(person, invoices[0], issued);
        }
        for (const draft of invoices.slice(1)) await undoInvoice(person, draft, false);
        if (project) await deleteProject(person, project);
        if (quote) await deleteQuotation(person, quote);
        await deletePriceList(person, mark);
      }, `The quotation "${mark}", its price list, its project or its invoices are left: delete them, and credit the invoice if it was issued`);
      const stays = issued ? '. The credited invoice and its credit note stay' : '';
      await person.step(`The quotation, the project, the other draft and the price list were deleted${stays}`);
    },
  },

  catalog: {
    who: ['finance', 'employee'],
    writes: true,
    async run({ finance: person, employee }) {
      const { page } = person;
      const mark = newMark();
      let invoice = null;
      const list = await makePriceList(person, mark, 125.5);
      await tidily(person, async () => {
        await go(person, 'invoices', '/invoices/new');
        await page.waitForTimeout(1500);
        const found = page.locator('#k-found li');
        const search = async (text) => {
          await page.locator('#k-find').fill(text);
          await page.locator('#k-search').click();
        };
        await page.locator('#add-catalog').click();
        await search(`${mark} nothing`);
        await person.see(page.getByText(/^(Tuotteita ei löytynyt\.|No items found\.)$/), 'that there is no such product');
        await search(mark);
        await person.see(found, 'the product of Price List Builder in Invoicing');
        check((await found.count()) === 1, `${await found.count()} products were found with the name of one`);
        check(/ 125[.,]50? EUR/.test(await found.innerText()), `The product is offered with another price: ${await found.innerText()}`);
        // The row that a new invoice starts with is empty, and the product may take its place.
        const rows = page.locator('fieldset.invoice-row');
        await found.getByRole('button').click();
        const products = () => page.locator('[id^="r-name-"]').evaluateAll((all, name) => all.filter((e) => e.value === name).length, mark);
        await until(person, products, 1, 'The rows of the product');
        while ((await rows.count()) > 1) {
          const before = await rows.count();
          await rows.first().getByRole('button', { name: /^(Poista rivi|Remove row) 1$/ }).click();
          await until(person, () => rows.count(), before - 1, 'The rows of the draft');
        }
        const value = (field) => page.locator(`#r-${field}-0`).inputValue();
        check(Number((await value('price')).replace(',', '.')) === 100, `The row has the price ${await value('price')}, not 100 without VAT`);
        check((await value('name')) === mark && (await value('unit')) === 'h' && (await value('vat')) === '25.5', 'The row has another name, unit or VAT rate');
        await page.locator('#r-quantity-0').fill('3');
        await page.locator('#e-name').fill(`${mark} Oy`);
        await page.locator('#e-address').fill('Koekuja 1\n00100 Helsinki');
        await page.locator('#e-title').fill(mark);
        await page.locator('#save').click();
        await page.waitForURL(/\/invoices\/\d+$/, { timeout: 12_000 }).catch(() => { throw new Failure('The invoice draft was not saved'); });
        invoice = new URL(page.url()).pathname;
        const draft = page.url();
        const total = async () => (await page.locator('.totals .total-row td').allInnerTexts()).map(amount).join(' ');
        await until(person, total, '300 76.5 376.5', 'The sums of the draft');
        await person.step('A row of an invoice draft came from the price list: 125.50 € with VAT became 100.00 € without it');

        await go(person, 'pricelists', list);
        await person.see(page.locator('.row-price input'), 'the product in the price list');
        await setPrice(person, 200);
        await go(person, 'invoices', invoice);
        await until(person, total, '300 76.5 376.5', 'The sums of the draft after the price list changed');
        await closed(employee, draft, mark);
        await person.step('The draft keeps its price when the price list changes, and is closed to an employee');
      }, async () => {
        if (invoice) await undoInvoice(person, invoice, false);
        await deletePriceList(person, mark);
      }, `The price list "${mark}" or its invoice draft is left: delete them in their apps`);
      await person.step('The draft and the price list were deleted');
    },
  },

  contract: {
    who: ['finance', 'admin', 'employee'],
    writes: true,
    async run({ finance: person, admin, employee }) {
      const { page } = person;
      const mark = newMark();
      const name = `${mark} Oy`;
      // Paid every month from today on: three payments before the first end and a fourth before the second, whatever the lengths of the months.
      const [start, end, renewed] = [inDays(0), inDays(85), inDays(115)];
      const decision = (days) => inDays(days - 30);
      const deadlines = page.locator('li[id^="deadline-"]');
      const decides = (date) => deadlines.filter({ hasText: /Uusimispäätös|Renewal decision/ }).locator(`time[datetime^="${date}"]`).count();
      await go(person, 'contracts', '/partners/create');
      await page.locator('[name=name]').fill(name);
      await page.locator('[name=contact_person]').fill('Anna Laine');
      await page.locator('form:has([name=name]) button[type=submit]').click();
      await page.waitForURL(/\/partners\/\d+$/, { timeout: 12_000 }).catch(() => { throw new Failure('The partner was not saved'); });
      const partner = new URL(page.url()).pathname;
      let contract = null;
      await tidily(person, async () => {
        await page.locator(`a[href*="/contracts/create?partner="]`).click();
        await page.waitForURL(/\/contracts\/create/);
        check((await page.locator('[name=partner_id]').inputValue()) === partner.split('/').pop(), 'The form does not have the partner it was opened from');
        await page.locator('[name=title]').fill(mark);
        await page.locator('[name=renewal_type]').selectOption('manual');
        await page.locator('[name=start_date]').fill(start);
        await page.locator('[name=notice_period]').fill('30');
        await page.locator('[name=notice_unit]').selectOption('days');
        await page.locator('[name=reminders][value=none]').check();
        for (const [field, value] of [['value_amount', '100'], ['value_vat_rate', '25,5']]) await page.locator(`[name=${field}]`).fill(value);
        await page.locator('[name=value_period]').selectOption('monthly');
        await page.locator('[name=value_direction]').selectOption('income');
        const save = person.button(/^(Luo sopimus|Create contract)$/);
        await send(person, save);
        check(await page.locator('[name=end_date][aria-invalid=true]').count(), 'A contract that is renewed by decision was saved without an end');
        await page.locator('[name=end_date]').fill(end);
        await save.click();
        await page.waitForURL(/\/contracts\/\d+$/, { timeout: 12_000 }).catch(() => { throw new Failure('The contract was not saved'); });
        contract = new URL(page.url()).pathname;
        await person.see(page.getByRole('heading', { level: 1, name: mark }), 'the contract');
        check(await decides(decision(85)), `The renewal is not to be decided by ${decision(85)}: ${(await deadlines.allInnerTexts()).join('; ')}`);
        await expectForecast(person, { [contract]: [376.5, 376.5] }, 'for three monthly payments');
        await person.step('A contract was made for a new partner, and the forecast has its three payments');

        const { page: plan } = admin;
        await go(admin, 'calendar', '/#/');
        const layer = await admin.see(plan.locator('.layer-toggle input'), "the switch for the other apps' deadlines");
        const wasOn = await layer.isChecked();
        if (!wasOn) await layer.check();
        try {
          const nextYear = plan.getByRole('button', { name: /^(Seuraava|Next)$/ });
          for (let year = new Date().getFullYear(); year < Number(decision(85).slice(0, 4)); year++) await nextYear.click();
          const marker = await admin.see(plan.locator(`.wheel-layer-marker[aria-label*="${mark}"]`), 'the deadline of the contract in Business Calendar');
          const label = await marker.getAttribute('aria-label');
          const day = new Date(`${decision(85)}T12:00:00`);
          const days = [['fi-FI', 'numeric'], ['en-GB', 'short']]
            .map(([language, month]) => day.toLocaleDateString(language, { day: 'numeric', month, year: 'numeric' }));
          check(days.some((text) => label.includes(text)), `Business Calendar has the deadline on another day than ${days[1]}: ${label}`);
          await marker.focus();
          await plan.keyboard.press('Enter');
          const link = plan.locator('.layer-detail a').and(plan.locator(`[href$="${contract}"], [href$="${encodeURIComponent(contract)}"]`));
          const tab = await admin.newTab(await admin.see(link, 'the link to the contract'));
          check((await tab.getByRole('heading', { level: 1 }).innerText()).includes(mark), 'The link opened another contract');
          await tab.close();
          await plan.keyboard.press('Escape');
        } finally {
          if (!wasOn) await layer.uncheck();
        }
        await admin.step('Business Calendar shows the day of the decision, and opens the contract');

        await go(person, 'contracts', contract);
        await page.locator('#renew-end-date').fill(renewed);
        await send(person, person.button(/^(Kirjaa uusiminen|Renew)$/));
        check((await decides(decision(115))) && !(await decides(decision(85))), 'The renewed contract still has the earlier day of decision');
        await expectForecast(person, { [contract]: [502, 502] }, 'after the renewal');
        await go(person, 'contracts', contract);
        await send(person, person.button(/^(Kirjaa päätös olla uusimatta|Record decision not to renew)$/));
        check(await page.getByText(/^(Irtisanottu|Notice given)$/).count(), 'The decision not to renew does not show');
        check(!(await decides(decision(115))), 'The renewal is still to be decided');
        await send(person, person.button(/^(Merkitse päättyneeksi|Mark as ended)$/));
        check(await page.getByText(/^(Päättynyt|Ended)$/).count(), 'The contract is not told to have ended');
        check(!(await deadlines.count()), 'An ended contract has deadlines');
        // The dashboard keeps an app's answer for half a minute.
        const news = page.locator('section.today .feed-item').filter({ hasText: mark });
        await until(person, async () => {
          await person.dashboard();
          return news.first().waitFor({ state: 'attached', timeout: 3000 }).then(() => true, () => false);
        }, true, 'Today tells of the new contract', 12);
        await person.step('It was renewed for a month, which brought a fourth payment, then not renewed again and ended. Today tells of the new contract');

        await go(person, 'contracts', contract);
        await person.see(person.button(/^(Arkistoi|Archive)$/), 'the button to archive the contract');
        check(!(await person.button(/^(Poista sopimus|Delete contract)$/).count()), 'A person who is not an administrator is offered to delete the contract');
        await send(person, person.button(/^(Arkistoi|Archive)$/));
        await go(person, 'contracts', `/contracts?q=${encodeURIComponent(mark)}`);
        check(!(await page.locator(`main a[href$="${contract}"]`).count()), 'The archived contract is still in the list');
        // The payment of today, the day of the archiving, is still expected.
        await expectForecast(person, { [contract]: [125.5, 125.5] }, 'after archiving');
        await closed(employee, `${await person.app('contracts')}${contract}`, mark);
        await person.step('The archived contract left the list and the forecast expects no later payment of it. It is closed to an employee');
      }, async () => {
        if (contract) {
          // The partner cannot go before its contract.
          await go(admin, 'contracts', partner);
          await send(admin, admin.button(/^(Poista kumppani|Delete partner)$/));
          check(await admin.page.getByText(/^(Kumppanilla on sopimuksia|The partner has contracts)/).count(), 'A partner with a contract was deleted');
          await go(admin, 'contracts', contract);
          await send(admin, admin.button(/^(Poista sopimus|Delete contract)$/));
        }
        await go(admin, 'contracts', partner);
        await send(admin, admin.button(/^(Poista kumppani|Delete partner)$/));
        check(new URL(admin.page.url()).pathname === '/partners', `The partner "${name}" was not deleted`);
      }, `The contract "${mark}" or its partner is left: an administrator deletes them in Contract Reminder`);
      await admin.step('The administrator deleted the contract and then the partner, which could not go first');
    },
  },

  billing: {
    who: ['finance', 'admin', 'employee'],
    writes: true,
    async run({ finance: person, admin, employee }) {
      const { page } = person;
      const mark = newMark();
      const name = `${mark} Oy`;
      let contract = null;
      const invoices = [];
      let issued = false;
      await go(person, 'contracts', '/partners/create');
      await page.locator('[name=name]').fill(name);
      await page.locator('[name=address]').fill('Koekuja 1\n00100 Helsinki');
      await page.locator('form:has([name=name]) button[type=submit]').click();
      await page.waitForURL(/\/partners\/\d+$/, { timeout: 12_000 }).catch(() => { throw new Failure('The partner was not saved'); });
      const partner = new URL(page.url()).pathname;
      const row = (i, at = page) => at.locator('[data-payment]').nth(i);
      const boxes = page.locator('[data-payment] input[type=checkbox]');
      const make = (at = person) => at.button(/^(Tee laskuluonnos|Make an invoice draft)$/);
      const choose = () => go(person, 'contracts', `${contract}?invoice=choose`);
      // Chooses a payment, makes the draft and returns its path.
      const draft = async (i) => {
        await choose();
        await row(i).locator('input').check();
        await send(person, make());
        const link = await person.see(page.locator('[data-invoice-draft] a'), 'the link to the draft');
        const path = new URL(await link.getAttribute('href')).pathname;
        invoices.push(path);
        return path;
      };
      await tidily(person, async () => {
        await page.locator(`a[href*="/contracts/create?partner="]`).click();
        await page.waitForURL(/\/contracts\/create/);
        await page.locator('[name=title]').fill(mark);
        await page.locator('[name=renewal_type]').selectOption('fixed');
        // Three payments before the end, whatever the lengths of the months.
        await page.locator('[name=start_date]').fill(inDays(0));
        await page.locator('[name=end_date]').fill(inDays(85));
        await page.locator('[name=reminders][value=none]').check();
        for (const [field, value] of [['value_amount', '100'], ['value_vat_rate', '25,5']]) await page.locator(`[name=${field}]`).fill(value);
        await page.locator('[name=value_period]').selectOption('monthly');
        await page.locator('[name=value_direction]').selectOption('cost');
        await person.button(/^(Luo sopimus|Create contract)$/).click();
        await page.waitForURL(/\/contracts\/\d+$/, { timeout: 12_000 }).catch(() => { throw new Failure('The contract was not saved'); });
        contract = new URL(page.url()).pathname;
        check(!(await page.locator('[data-invoice-payments]').count()), 'A contract that is a cost is offered to be invoiced');
        await go(person, 'contracts', `${contract}/edit`);
        await page.locator('[name=value_direction]').selectOption('income');
        await send(person, page.locator('form:has([name=value_direction]) button[type=submit]').first());

        await go(person, 'contracts', contract);
        await send(person, page.locator('[data-choose-payments]'));
        check((await boxes.count()) === 3, `${await boxes.count()} payments are offered, not 3`);
        await send(person, make());
        check(await page.locator('[data-invoice-failure=choose]').count(), 'A draft without a payment was not refused');
        // The same form is open in another tab, as it was before the draft.
        const other = await page.context().newPage();
        await other.goto(page.url());
        await row(1, other).locator('input').check();
        const first = await draft(1);
        check((await boxes.count()) === 2 && (await row(1).locator(`a[href$="${first}"]`).count()), 'The payment on the draft is not shown with its invoice');
        check(/\((luonnos|draft)\)/.test(await row(1).innerText()), 'The payment is not told to be on a draft');
        await other.getByRole('button', { name: /^(Tee laskuluonnos|Make an invoice draft)$/ }).click();
        const refusal = other.locator('[data-invoice-failure=invoiced]');
        await refusal.waitFor({ timeout: 12_000 }).catch(() => { throw new Failure('The same payment was not refused the second time'); });
        check(await refusal.locator(`a[href$="${first}"]`).count(), 'The refusal has no link to the invoice');
        await other.close();
        await person.step('The second month went to an invoice draft. The same month again was refused, with a link to the draft');

        await go(person, 'invoices', first);
        const names = page.locator('main table').first().locator('tbody tr');
        check((await names.count()) === 1 && (await names.first().innerText()).includes(mark), 'The draft has other rows');
        check(amount(await page.locator('.totals .total-row td').last().innerText()) === 125.5, 'The draft is not 125.50 €');
        check(await page.locator(`main aside a[href$="${contract}"]`).count(), 'The draft does not link to its contract');
        await undoInvoice(person, first, false);
        invoices.pop();
        await choose();
        check((await boxes.count()) === 3, 'The payment of a deleted draft is not free again');
        const second = await draft(1);
        check(second !== first, 'The deleted draft was given again');
        await person.step('Deleting the draft freed the month, and it went to a new draft');

        await expectForecast(person, { [contract]: [376.5, 376.5], [second]: null }, 'with a draft');
        await go(person, 'invoices', second);
        await page.waitForTimeout(1500);
        issued = await issueInvoice(person);
        if (issued) {
          await expectForecast(person, { [contract]: [376.5, 251], [second]: [125.5, 125.5] }, 'after the invoice');
          const covers = await page.evaluate(async () => (await (await fetch('/api/linked-payments')).json()).sources.flatMap((s) => s.covers ?? []));
          const ours = covers.filter((c) => `/contracts/${c.source.split(':')[1]}` === contract && c.app === 'contract-reminder');
          const asked = `contract:${contract.split('/').pop()}:`;
          check(ours.length === 1 && ours[0].item?.startsWith(asked) && ours[0].item !== `${asked}${inDays(0)}`, `The invoice is not told to be for the second month: ${JSON.stringify(ours)}`);
          await choose();
          check(/\((laadittu|issued)\)/.test(await row(1).innerText()), 'The payment is not told to be on an issued invoice');
          await person.step('The invoice was issued: the forecast has it in the place of the second month');
          await undoInvoice(person, second, true);
          issued = 'credited';
          await choose();
          check((await boxes.count()) === 3, 'The payment of a credited invoice is not free again');
          await expectForecast(person, { [contract]: [376.5, 376.5], [second]: null }, 'after the credit note');
          await person.step('The credit note freed the month, and the forecast expects it from the contract again');
        }
        await closed(employee, `${await person.app('contracts')}${contract}?invoice=choose`, mark);
      }, async () => {
        for (const path of invoices) if (issued !== 'credited') await undoInvoice(person, path, issued);
        if (contract) {
          await go(admin, 'contracts', contract);
          await send(admin, admin.button(/^(Poista sopimus|Delete contract)$/));
        }
        await go(admin, 'contracts', partner);
        await send(admin, admin.button(/^(Poista kumppani|Delete partner)$/));
      }, `The contract "${mark}", its partner or its invoices are left: delete them, and credit the invoice if it was issued`);
      await admin.step(`The contract and its partner were deleted${issued ? '. The credited invoice and its credit note stay' : ''}`);
    },
  },

  payments: {
    who: ['finance', 'employee'],
    writes: true,
    async run({ finance: person, employee }) {
      const { page } = person;
      const mark = newMark();
      const [buyer, transfer] = [`${mark} Oy`, `${mark} transfer`];
      let invoice = null;
      let issued = false;
      const section = (at = page) => at.getByRole('region', { name: /^(Laskutukseen kirjatut maksut|Payments recorded in Invoicing)$/ });
      const select = (row) => row.locator('select');
      const save = (at = page) => section(at).getByRole('button', { name: /^(Tallenna valinnat|Save choices)$/ });
      const ofInvoice = (rows) => rows.filter({ has: page.locator(`a[href$="${invoice}"]`) });
      const waiting = () => ofInvoice(section().locator('[data-payment]'));
      // The payment of the sum: the texts are in the person's language, so the amounts are read one by one.
      const ofSum = async (rows, cell, sum) => {
        for (let i = 0; i < (await rows.count()); i++) if (amount(await rows.nth(i).locator(cell).innerText()) === sum) return rows.nth(i);
        throw new Failure(`There is no payment of ${sum} € on ${page.url()}`);
      };
      const offered = (sum) => ofSum(waiting(), 'td.num', sum);
      // The other payments that wait are not the journey's to decide.
      const leaveOthers = async (at = page) => {
        const all = section(at).locator('[data-payment]');
        for (let i = 0; i < (await all.count()); i++) {
          if (!(await all.nth(i).locator(`a[href$="${invoice}"]`).count())) await select(all.nth(i)).selectOption('later');
        }
      };
      // Invoicing is asked at most once in ten seconds, so a change that was just made may take that long.
      const expectRows = async (rows, wanted, what) => {
        await go(person, 'cashflow', '/#/actuals');
        await person.see(section(), 'the payments recorded in Invoicing');
        for (let left = 6; (await rows().count()) !== wanted; left--) {
          check(left > 0, `${what}: expected ${wanted}, got ${await rows().count()}`);
          await page.waitForTimeout(2500);
          const again = section().getByRole('button', { name: /^(Päivitä|Refresh)$/ });
          await Promise.all([page.waitForResponse((r) => r.url().includes('/api/received-payments?refresh=1')), again.click()]);
          await until(person, () => section().getAttribute('aria-busy'), null, 'The recorded payments are still being read');
        }
      };
      const entries = () => page.locator('main table').last().locator('tbody tr').filter({ hasText: mark });
      const entry = (sum) => ofSum(entries(), 'td.num', sum);
      const saved = async () => {
        await person.settle();
        await save().click();
        await person.see(page.getByText(/^(Valinnat tallennettiin\.|The choices were saved\.)$/), 'that the choices were saved');
        await person.settle();
      };
      const dialog = page.getByRole('dialog');
      await tidily(person, async () => {
        await go(person, 'invoices', '/invoices/new');
        await page.waitForTimeout(1500);
        for (const [field, value] of [['name', mark], ['quantity', '1'], ['price', '100']]) await page.locator(`#r-${field}-0`).fill(value);
        await page.locator('#r-vat-0').selectOption('25.5');
        await page.locator('#e-name').fill(buyer);
        await page.locator('#e-address').fill('Koekuja 1\n00100 Helsinki');
        await page.locator('#e-title').fill(mark);
        await page.locator('#save').click();
        await page.waitForURL(/\/invoices\/\d+$/, { timeout: 12_000 }).catch(() => { throw new Failure('The invoice draft was not saved'); });
        invoice = new URL(page.url()).pathname;
        await page.waitForTimeout(1500);
        issued = await issueInvoice(person);
        if (!issued) return;
        check(amount(await openAmount(page).innerText()) === 125.5, 'The issued invoice is not 125.50 €');
        await pay(person, invoice, '25,50', 100, mark);
        await pay(person, invoice, '40,16', 59.84, mark);
        await pay(person, invoice, '10', 49.84, mark);

        // The bank statement was there first: an entry of the same amount as one of the payments.
        await go(person, 'cashflow', '/#/actuals');
        await person.button(/^(Lisää toteutunut maksu|Add actual payment)$/).click();
        await dialog.getByLabel(/^(Nimi|Name)$/).fill(transfer);
        await dialog.getByLabel(/^(Summa|Amount) \(/).fill('40,16');
        await dialog.getByRole('button', { name: /^(Tallenna|Save)$/ }).click();
        await until(person, () => entries().count(), 1, 'The entry made by hand');
        await person.settle();

        await expectRows(waiting, 3, 'The payments of the invoice that wait for a choice');
        await go(person, 'cashflow', '/#/forecast');
        await (await person.see(page.getByRole('link', { name: /^(Avaa toteuma|Open actuals)$/ }), 'the notice of the payments that wait')).click();
        await person.see(waiting(), 'the payments that wait, opened from the notice');
        check((await select(await offered(25.5)).inputValue()) === 'add', 'A payment without an entry of the same amount is not offered as a new one');
        const same = select(await offered(40.16)).locator('option:checked');
        check((await same.innerText()).includes(transfer), 'The entry of the same amount is not suggested to be the same money');
        await person.step('Three payments of an invoice wait for a choice, and the entry that was there already is suggested for one of them');

        // The same list is open in another tab, as it was before the choices.
        const other = await page.context().newPage();
        await other.goto(page.url());
        await section(other).locator('[data-payment]').first().waitFor({ timeout: 15_000 });
        await leaveOthers(other);
        await leaveOthers();
        await select(await offered(10)).selectOption('leave');
        await saved();
        await until(person, () => waiting().count(), 0, 'The payments of the invoice that wait after the choices');
        check((await entries().count()) === 2, `The plan has ${await entries().count()} entries of the three payments, not 2`);
        const tagged = async (sum) => (await (await entry(sum)).locator('.tag').count()) === 1;
        check((await tagged(25.5)) && (await tagged(40.16)), 'The entries do not tell that they are payments of Invoicing');
        check((await (await entry(40.16)).innerText()).includes(transfer), 'The entry from the bank statement lost its name');
        await save(other).click();
        const refused = other.getByText(/^(Joku muu muutti suunnitelmaa samaan aikaan|Someone else changed the plan at the same time)/);
        await refused.first().waitFor({ timeout: 12_000 }).catch(() => { throw new Failure('The same payments were not refused the second time'); });
        await other.close();
        await expectRows(waiting, 0, 'The payments that wait after the second try');
        check((await entries().count()) === 2, 'The same payment went to the plan twice');
        await person.step('One became an entry, one joined the entry of the bank statement and one was left out. The same choices from another tab were refused');

        await expectForecast(person, { [invoice]: [49.84, 49.84] }, 'after the payments');
        const leftOut = () => ofInvoice(section().locator('[data-left-out]'));
        await expectRows(leftOut, 1, 'The payments that were left out');
        await section().locator('details summary').click();
        await leftOut().getByRole('button', { name: /^(Valitse uudelleen|Choose again)/ }).click();
        await until(person, () => waiting().count(), 1, 'The payment that was taken back');
        await leaveOthers();
        await select(await offered(10)).selectOption('add');
        await saved();
        check((await entries().count()) === 3, 'The payment that was taken back is not in the plan');
        await person.step('The forecast expects what is left of the invoice, 49.84 €. The payment that was left out was taken back');

        await removePayment(person, invoice, mark, 10);
        await removePayment(person, invoice, mark, 40.16);
        const removed = () => section().locator('[data-removed]').filter({ hasText: mark });
        await expectRows(removed, 2, 'The payments that have been removed in Invoicing');
        await (await ofSum(removed(), '.flow-amount', 10)).getByRole('button', { name: /^(Poista suunnitelmasta|Delete from the plan)/ }).click();
        await until(person, () => removed().count(), 1, 'The removed payments after deleting one from the plan');
        await person.settle();
        await removed().getByRole('button', { name: /^(Säilytä omana maksuna|Keep as own payment)/ }).click();
        await until(person, () => removed().count(), 0, 'The removed payments after keeping one');
        await person.settle();
        check((await entries().count()) === 2, 'The plan has another number of entries after the removed payments');
        check(!(await tagged(40.16)), 'The entry that was kept still tells that it is a payment of Invoicing');
        await person.step('Two payments were removed in Invoicing: one was deleted from the plan, and the entry of the bank statement stayed');

        await closed(employee, `${await person.app('cashflow')}/#/actuals`, mark);
        const status = await employee.page.evaluate(async () => (await fetch('/api/received-payments')).status);
        check(status === 401 || status === 403, `The recorded payments answered ${status} to an employee`);
      }, async () => {
        await go(person, 'cashflow', '/#/actuals');
        await person.see(section(), 'the payments recorded in Invoicing');
        for (let left = await entries().count(); left > 0; left--) {
          await entries().first().getByRole('button', { name: /^(Poista|Delete): / }).click();
          await dialog.getByRole('button', { name: /^(Poista|Delete)$/ }).click();
          await until(person, () => entries().count(), left - 1, 'The entries of the journey in the plan');
          await person.settle();
        }
        if (!invoice) return;
        if (issued) await removePayment(person, invoice, mark);
        await undoInvoice(person, invoice, issued);
      }, `The invoice "${mark}" or its payments in the plan are left: delete the entries, remove the payments and credit the invoice`);
      await person.step(`An employee saw nothing of them. The entries were deleted${issued ? '. The credited invoice and its credit note stay' : ''}`);
    },
  },

  // Mileage Tracker has no page to open, so the file is written here as its own test writes it, with a customer of the suite.
  travel: {
    who: ['finance', 'admin', 'employee'],
    writes: true,
    async run({ finance: person, admin, employee }) {
      const { page } = person;
      const mark = newMark();
      const name = `${mark} Oy`;
      const other = `${mark} another`;
      const invoices = [];
      let issued = false;
      const path = await makeCustomer(person, { name, address: 'Koekuja 1\n00100 Helsinki' });
      const day = (back) => inDays(-back);
      const id = (n) => `${mark.split(' ')[1]}-${n}`;
      const customer = { app: 'customer-management', id: `customer:${path.split('/').pop()}`, name };
      const project = { app: 'timesheet', id: 'timesheet-project:999999', name: `${mark} project`, code: 'J-1' };
      const journey = (n, back, meters, of) => ({ id: id(n), version: 1, date: day(back), origin: 'Toimisto', destination: `Kohde ${n}`, purpose: 'Huolto', meters, customer: null, project: null, ...of });
      const file = (change = {}) => JSON.stringify({
        format: 'business-suite/customer-journeys', version: 1, app: 'mileage-tracker', exportedAt: `${new Date().toISOString().slice(0, 19)}Z`, from: day(20), to: day(0),
        journeys: [
          journey(1, 9, 12_500, { customer }),
          journey(2, 6, 41_000, { customer, project }),
          journey(3, 3, 7_250, { customer }),
          journey(4, 2, 30_000, { customer: { ...customer, id: 'customer:999999', name: other } }),
        ],
        ...change,
      });
      const found = (at = page) => at.locator('#j-found tbody tr');
      const free = (at = page) => at.locator('#j-found tbody input[type=checkbox]');
      const choose = (n, at = page) => found(at).filter({ hasText: `Kohde ${n}` }).getByRole('checkbox').check();
      const give = async (content, at = page) => {
        await at.locator('#j-file').setInputFiles({ name: 'matkat.json', mimeType: 'application/json', buffer: Buffer.from(content) });
      };
      // A new draft for the customer of Customer Management, with the picker open.
      const start = async (at = page) => {
        if (at === page) await go(person, 'invoices', '/invoices/new');
        else await at.goto(`${await person.app('invoices')}/invoices/new`);
        await at.waitForTimeout(1500);
        await at.locator('#p-find').first().fill(name);
        await at.locator('#p-search').first().click();
        await at.locator('#p-found button').filter({ hasText: name }).first().click({ timeout: 12_000 })
          .catch(() => { throw new Failure(`Invoicing does not find "${name}" in Customer Management`); });
        await until(person, () => at.locator('#e-name').inputValue(), name, 'The customer on the draft');
        await at.locator('#e-register').uncheck();
        await at.locator('#e-title').fill(mark);
        await at.locator('#add-journeys').click();
      };
      const save = async () => {
        await page.locator('#save').click();
        await page.waitForURL(/\/invoices\/\d+$/, { timeout: 12_000 }).catch(() => { throw new Failure('The invoice draft was not saved'); });
        const saved = new URL(page.url()).pathname;
        if (!invoices.includes(saved)) invoices.push(saved);
        return saved;
      };
      // The address changes a moment before the page, and the form has a table of its own.
      const rows = page.locator('main:not(:has(#invoice-form)) table').first().locator('tbody tr');
      const total = async () => amount(await page.locator('.totals .total-row td').last().innerText());

      await tidily(person, async () => {
        await start();
        for (const [wrong, why] of [
          ['Päivä;Mistä;Minne', /ei ole asiakasmatkojen tiedosto|not a file of customer journeys/],
          [file({ format: 'jsp-it/mileage-tracker-backup' }), /ei ole asiakasmatkojen tiedosto|not a file of customer journeys/],
          [file({ version: 2 }), /uudemmalla muodolla|later version of the format/],
          [file({ journeys: [journey(1, 9, 12_500, { customer }), journey(2, 6, 0, { customer })] }), /journeys 2: meters/],
          [file({ journeys: [journey(1, 9, 12_500, { customer }), journey(1, 6, 100, { customer })] }), /journeys 2: id/],
          [file({ journeys: [journey(1, 9, 12_500, {})] }), /journeys 1: project/],
        ]) {
          await give(wrong);
          await person.see(page.getByText(why), `the refusal ${why}`);
          check(!(await found().count()), 'A file that was refused still shows journeys');
        }
        await person.step('Files of another kind, of a later version and with a mistake were refused, each with its reason');

        await give(file());
        await until(person, () => found().count(), 3, 'The journeys of the customer of the draft');
        check(!(await page.locator('#j-found').innerText()).includes(other), 'The journey of another customer is offered first');
        await page.locator('#j-target').selectOption('');
        await until(person, () => found().count(), 4, 'All journeys of the file');
        await choose(4);
        await person.see(page.locator('#j-other'), 'the notice that a journey was made for another customer');
        await page.locator('#j-target').selectOption(`p:${project.app}/${project.id}`);
        await until(person, () => found().count(), 1, 'The journeys of the project');
        await page.locator('#j-target').selectOption(`c:${customer.app}/${customer.id}`);
        await until(person, () => found().count(), 3, 'The journeys of the customer');
        check(!(await page.locator('#j-other').count()) && await page.locator('#j-add').isDisabled(), 'A journey that is no longer shown is still chosen');
        await choose(1);
        await choose(2);
        await page.locator('#j-add').click();
        await person.see(page.getByText(/^(Anna kilometrin hinta|Give the price of a kilometre)\.$/), 'the notice that the price is missing');
        await page.locator('#j-price').fill('0,80');
        await page.locator('#j-add').click();
        await person.see(page.locator('#r-name-1'), 'the rows of the journeys');
        check(await page.locator('#r-quantity-0').inputValue().then((v) => v.replace(',', '.')) === '12.5' && await page.locator('#r-unit-0').inputValue() === 'km', 'The first row is not 12.5 km');
        check((await page.locator('#r-name-1').inputValue()).includes('Toimisto – Kohde 2'), 'The second row does not tell the route');
        check(await page.locator('#r-quantity-0').getAttribute('readonly') !== null, 'The kilometres of a journey can be changed on the row');
        await page.locator('#add-journeys').click();
        await give(file());
        await until(person, () => free().count(), 1, 'The journeys that can still be chosen for this draft');
        await person.see(found().filter({ hasText: /Jo tällä luonnoksella|On this draft already/ }), 'the journeys that are on the draft');

        // The same journey is chosen in another tab before the first draft is saved.
        const tab = await page.context().newPage();
        await start(tab);
        await give(file(), tab);
        await until(person, () => found(tab).count(), 3, 'The journeys in the other tab');
        await choose(1, tab);
        await tab.locator('#j-price').fill('1');
        await tab.locator('#j-add').click();
        await tab.locator('#r-name-0').waitFor({ timeout: 8000 });

        const first = await save();
        await until(person, () => rows.count(), 2, 'The rows of the draft');
        check((await page.locator('main table').first().getByText(/^(Matka: Ajopäiväkirja|A journey from Mileage Tracker)$/).count()) === 2, 'The rows do not tell where the journeys are from');
        await tab.locator('#save').click();
        await tab.getByText(/jo toisella laskulla|already on another invoice/).waitFor({ timeout: 12_000 }).catch(() => { throw new Failure('The same journey was saved on two drafts'); });
        check(new URL(tab.url()).pathname === '/invoices/new', 'The second draft with the same journey was saved');
        await tab.close();
        await person.step('Two journeys became rows with the price of the person. The same journey was refused on another draft');

        await start();
        await give(file());
        await until(person, () => found().count(), 3, 'The journeys of the customer');
        check((await page.locator(`#j-found a[href$="${first}"]`).count()) === 2 && (await free().count()) === 1, 'The journeys on the first draft are not told to be there');
        await undoInvoice(person, first, false);
        invoices.pop();
        await start();
        await give(file());
        await until(person, () => free().count(), 3, 'The journeys that are free after the draft was deleted');
        await page.locator('#j-found thead input[type=checkbox]').check();
        await page.locator('#j-combined').check();
        await page.locator('#j-price').fill('0.80');
        await page.locator('#j-add').click();
        await until(person, async () => (await page.locator('#r-quantity-0').inputValue()).replace(',', '.'), '60.75', 'The kilometres of the combined row');
        const second = await save();
        await until(person, () => rows.count(), 1, 'The rows of the combined draft');
        const sum = await total();
        await person.step('The deleted draft freed the journeys, and all three went to a new draft as one row of 60.75 km');

        await page.waitForTimeout(1500);
        check(!(await page.getByText(/tarkistetaan|are checked with the app/).count()), 'The journeys are told to be checked with another app');
        issued = await issueInvoice(person);
        if (issued) {
          check(sum >= 48.6 && amount(await page.locator('#open-amount').innerText()) === sum, `The invoice of 60.75 km at 0.80 € is ${sum} €`);
          await start();
          await give(file());
          const number = (await page.locator(`#j-found a[href$="${second}"]`).first().innerText({ timeout: 8000 })).trim();
          check(/\d/.test(number) && !(await free().count()), 'The journeys on the issued invoice can be chosen again');
          await person.step(`The invoice ${number} was issued, and the same file tells that its journeys are on it`);
          await undoInvoice(person, second, true);
          issued = 'credited';
          await start();
          await give(file());
          await until(person, () => free().count(), 3, 'The journeys that are free after the credit note');
          await person.step('The credit note freed the journeys');
        }
        await closed(employee, `${await person.app('invoices')}${second}`, mark);
      }, async () => {
        for (const draft of invoices) if (issued !== 'credited') await undoInvoice(person, draft, issued);
        await deleteCustomer(admin, path, name);
      }, `The customer "${name}" or the invoices "${mark}" are left: delete them, and credit the invoice if it was issued`);
      await admin.step(`The customer was deleted${issued ? '. The credited invoice and its credit note stay' : ''}`);
    },
  },

  customer: {
    who: ['finance', 'admin', 'employee'],
    writes: true,
    async run({ finance: person, admin, employee }) {
      const { page } = person;
      const mark = newMark();
      const name = `${mark} Oy`;
      const id = businessId();
      const made = [await makeCustomer(person, { name, business_id: id, address: 'Koekuja 1\n00100 Helsinki', payment_term_days: '21' })];
      const [customer] = made;
      const main = page.locator('main');
      await tidily(person, async () => {
        await page.locator('a[href$="/contacts/create"]').click();
        await page.waitForURL(/\/contacts\/create$/);
        for (const [field, value] of [['name', `Anna ${mark}`], ['title', 'Isännöitsijä']]) await page.locator(`[name=${field}]`).fill(value);
        await send(person, page.locator('form:has([name=title]) button[type=submit]').first());
        check((await page.locator('#contacts li').filter({ hasText: `Anna ${mark}` }).count()) === 1, 'The contact person is not on the page');
        await page.locator('#activities summary').click();
        await page.locator('#activities [name=activity_kind]').selectOption({ index: 1 });
        await page.locator('#activities [name=body]').fill(`Called about ${mark}`);
        await send(person, page.locator('#activities form button[type=submit]'));
        check((await page.locator('#activities li').filter({ hasText: `Called about ${mark}` }).count()) === 1, 'The note is not on the page');
        await person.step('A customer was added with a contact person and a note');

        // The same company again, by mistake.
        made.push(await makeCustomer(person, { name: `${mark} Ltd`, business_id: id, phone: '040 765 4321' }));
        await go(person, 'customers', '/duplicates');
        const group = page.locator('main section.card').filter({ hasText: mark });
        check((await group.count()) === 1, `${await group.count()} groups of duplicates have the customer, not one`);
        check(/Y-tunnus|business ID/.test(await group.locator('h2').innerText()), 'The two customers are not told to have the same business ID');
        await group.locator('a[href*="/merge/"]').click();
        await page.waitForURL(/\/merge\/\d+$/);
        const [, kept, other] = new URL(page.url()).pathname.match(/\/customers\/(\d+)\/merge\/(\d+)$/);
        check(kept === customer.split('/').pop() && other === made[1].split('/').pop(), 'The comparison has other customers');
        check(await page.locator('[name="take[phone]"][value=other]').isChecked(), 'The phone number, which only the second one has, is not suggested');
        await page.locator('[name="take[name]"][value=own]').check();
        await page.locator('[name=confirmed]').check();
        await send(person, person.button(/^(Yhdistä|Merge)$/));
        check(new URL(page.url()).pathname === customer, 'The merge did not open the customer that remains');
        check((await main.innerText()).includes('040 765 4321'), 'The phone number did not come to the customer that remains');
        check((await page.getByRole('heading', { level: 1 }).innerText()).trim() === name, 'The customer that remains has another name');
        await go(person, 'customers', made[1]);
        check(new URL(page.url()).pathname === customer, 'The address of the merged customer does not lead to the one that remains');
        check((await customersFound(person, mark, 'all')) === 1, 'The list still has both customers');
        await go(person, 'customers', '/duplicates');
        check(!(await group.count()), 'The merged customers are still told to be duplicates');
        await person.step('The same company added again was found as a duplicate and merged: one customer, with the phone number of the other');

        // Contract Reminder asks the register for a new partner.
        const offered = async () => {
          await go(person, 'contracts', `/partners/create?lookup=${encodeURIComponent(mark)}`);
          check(!(await page.locator('[data-directory-lookup] .alert-warning').count()), 'Contract Reminder did not get the customers');
          return page.locator('[data-directory-entry]').filter({ hasText: name }).count();
        };
        check((await offered()) === 1, 'Contract Reminder does not find the customer');
        await go(person, 'customers', customer);
        await send(person, person.button(/^(Arkistoi|Archive)$/));
        check(await page.locator('main .alert-warning').count(), 'The customer is not told to be in the archive');
        const found = [await customersFound(person, mark), await customersFound(person, mark, 'archived')].join(' and ');
        check(found === '0 and 1', `The lists of customers and of the archive have ${found} of the archived customer`);
        check((await offered()) === 0, 'Contract Reminder still offers the archived customer');
        await go(person, 'customers', customer);
        await send(person, person.button(/^(Ota takaisin käyttöön|Take back into use)$/));
        check((await customersFound(person, mark)) === 1 && (await offered()) === 1, 'The restored customer is not found');
        await person.step('In the archive it left the list and the search of Contract Reminder, and it came back to both');

        await go(employee, 'customers', customer);
        check((await employee.page.getByRole('heading', { level: 1 }).innerText()).trim() === name, 'An employee does not see the customer');
        const changing = employee.page.locator('main form, main a[href$="/edit"], main a[href$="/create"]');
        check(!(await changing.count()), 'An employee is offered to change the customer');
        const origin = new URL(employee.page.url()).origin;
        await closed(employee, `${origin}${customer}/edit`, mark);
        await closed(person, `${origin}${customer}/delete`, mark);
        await person.step('An employee only reads it, and only an administrator may delete it');
      }, async () => {
        await go(admin, 'customers', `${customer}/delete`);
        await admin.page.locator('[name=confirm_name]').fill(mark);
        await admin.page.locator('[name=understood]').check();
        await send(admin, admin.page.locator('form:has([name=confirm_name]) button[type=submit]'));
        check(await admin.page.locator('[name=confirm_name][aria-invalid=true]').count(), 'The customer was deleted with a wrong name');
        for (const path of made) {
          const response = await admin.page.goto(`${await admin.app('customers')}${path}`);
          if (response.status() === 404) continue; // merged into the one that is gone
          await deleteCustomer(admin, path, (await admin.page.getByRole('heading', { level: 1 }).innerText()).trim());
        }
      }, `The customer "${name}" is left: an administrator deletes it in Customer Management`);
      check((await customersFound(admin, mark, 'all')) === 0, 'The deleted customer is still found');
      await admin.step('The administrator wrote its name and deleted it');
    },
  },

  import: {
    who: ['finance', 'admin', 'employee'],
    writes: true,
    async run({ finance: person, admin, employee }) {
      const { page } = person;
      const mark = newMark();
      const name = `${mark} Oy`;
      const id = businessId();
      // Customers with the same address are told to look alike too.
      const email = `${mark.toLowerCase().replace(' ', '.')}@example.com`;
      const origin = await person.app('customers');
      const imports = [];
      let partner = null;
      let quoting = false;
      // Chooses the customer of an app in the search, and comes to the preview.
      const choose = async (app) => {
        await go(person, 'customers', '/imports');
        await page.locator('a[href$="/imports/directory"]').click();
        await page.waitForURL(/\/imports\/directory/);
        await page.locator('[name=q]').fill(mark);
        await send(person, page.locator('form:has([name=q]) button[type=submit]').first());
        const part = page.locator(`[data-directory-app="${app}"]`);
        const entry = part.getByRole('checkbox', { name: new RegExp(escape(name)) });
        check((await entry.count()) === 1, `${app} offers ${await entry.count()} customers "${name}"`);
        await entry.check();
        await part.getByRole('button', { name: /^(Jatka valituilla|Continue with the chosen ones)$/ }).click();
        await page.waitForURL(/\/imports\/\d+$/);
        imports.push(new URL(page.url()).pathname);
        check((await page.locator('[data-row]').count()) === 1, 'The preview has other customers too');
        return page.locator('[data-row]');
      };
      const next = async () => {
        await person.button(/^(Jatka|Continue)$/).click();
        await page.waitForURL(/\/imports\/\d+\/confirm/);
      };
      const run = async (outcome) => {
        await next();
        await send(person, person.button(/^(Tuo nyt|Import now)$/));
        const row = page.locator('main tbody tr');
        check((await row.count()) === 1 && outcome.test(await row.locator('td').nth(1).innerText()), `The import says: ${await row.allInnerTexts()}`);
        return new URL(await row.locator('a[href*="/customers/"]').getAttribute('href')).pathname;
      };
      let customer = null;
      await tidily(person, async () => {
        await go(person, 'quotes', '/customers');
        await page.waitForTimeout(1500);
        await person.button(/^(Uusi asiakas|New customer)$/).click();
        for (const [field, value] of [['name', name], ['bid', id], ['email', email]]) await page.locator(`#c-${field}`).fill(value);
        quoting = true;
        await page.locator('form:has(#c-name) button[type=submit]').click();
        await until(person, () => page.locator('#c-name').count(), 0, 'The open forms of a customer in Quotation Calculator');
        await go(person, 'contracts', '/partners/create');
        for (const [field, value] of [['name', name], ['business_id', id], ['phone', '040 123 9876']]) await page.locator(`[name=${field}]`).fill(value);
        await page.locator('form:has([name=name]) button[type=submit]').click();
        await page.waitForURL(/\/partners\/\d+$/, { timeout: 12_000 }).catch(() => { throw new Failure('The partner was not saved'); });
        partner = new URL(page.url()).pathname;

        let row = await choose('quotation-calculator');
        check((await row.locator('select').inputValue()) === 'create', 'A new customer is not suggested to be added');
        customer = await run(/^(Lisätty|Added)$/);
        row = await choose('contract-reminder');
        check(/Y-tunnus|business ID/.test(await row.innerText()), 'The partner is not told to have the business ID of a customer');
        check((await row.locator('select').inputValue()) === 'skip', 'The partner with the same business ID is not left out');
        await row.locator('select').selectOption('complete');
        check((await run(/^(Täydennetty|Completed)$/)) === customer, 'The partner completed another customer');
        await go(person, 'customers', customer);
        const text = await page.locator('main').innerText();
        check([email, '040 123 9876', id].every((part) => text.includes(part)), 'The customer does not have the details of both apps');
        check((await page.locator('#references li').count()) === 2, 'The customer does not refer to both apps');
        await person.step('A customer of Quotation Calculator was imported, and the same company of Contract Reminder completed it');

        for (const app of ['quotation-calculator', 'contract-reminder']) {
          row = await choose(app);
          check(/Tuotu jo tänne|Already here|already/i.test(await row.innerText()), `The second import from ${app} does not know the customer`);
          check(!(await row.locator('option[value=create]').count()), `The second import from ${app} offers to add the customer again`);
          await next();
          check(await person.button(/^(Tuo nyt|Import now)$/).isDisabled(), `The second import from ${app} has something to add`);
        }
        check((await customersFound(person, mark, 'all')) === 1, 'The second import made a double');
        await closed(employee, `${origin}/auth/oidc/login?next=${encodeURIComponent('/imports')}`, mark);
        await person.step('A second import from both knew the customer and added nothing, and an employee has no import');
      }, async () => {
        for (const path of imports) {
          await go(person, 'customers', path);
          await send(person, person.button(/^(Peruuta tuonti|Poista tämä tuonti nyt|Cancel the import|Remove this import now)$/));
        }
        if (customer) await deleteCustomer(admin, customer, name);
        if (partner) {
          await go(admin, 'contracts', partner);
          await send(admin, admin.button(/^(Poista kumppani|Delete partner)$/));
        }
        if (quoting) {
          await go(person, 'quotes', '/customers');
          await page.waitForTimeout(1500);
          await page.locator('#search').fill(mark);
          const own = page.locator('main tbody tr').filter({ hasText: name });
          await until(person, () => own.count(), 1, 'The customers found in Quotation Calculator');
          await own.getByRole('button', { name: /^(Poista asiakas|Delete) / }).click();
          await own.getByRole('button', { name: /^(Vahvista poisto|Confirm delete)$/ }).click();
          await until(person, () => own.count(), 0, 'The customers left in Quotation Calculator');
        }
      }, `The customer "${name}" is left in Customer Management, Quotation Calculator or Contract Reminder: delete it there`);
      await person.step('The imports and the customer were removed from all three apps');
    },
  },

  tables: {
    who: ['finance', 'admin', 'employee'],
    writes: true,
    async run({ finance: person, admin, employee }) {
      const { page } = person;
      const mark = newMark();
      const dialog = page.getByRole('dialog');
      // A file as CSV and Excel Toolbox writes it for a Finnish app. A cell that a spreadsheet would run as a formula has an apostrophe.
      const file = (...lines) => `\uFEFF${lines.join('\r\n')}\r\n`;
      const bring = dialog.locator('.button-primary');
      const take = async () => {
        await until(person, () => bring.isEnabled(), true, 'The button that imports the rows');
        await bring.click();
        await until(person, () => dialog.count(), 0, 'The open windows');
      };
      const importCsv = /^(Tuo CSV|Import CSV)$/;
      let list = null;
      // The actual payments: the page also compares them with the plan in a table of its own.
      const entries = page.locator('main table tbody tr').filter({ hasText: mark }).filter({ has: page.getByRole('button', { name: /^(Poista|Delete): / }) });

      // Equipment Checkout checks the whole file first, and saves only what the person accepts.
      const upload = async (kind, content) => {
        await admin.open('equipment', `/import?kind=${kind}`);
        await admin.page.locator('input[type=file][name=file]').setInputFiles({ name: `${kind}.csv`, mimeType: 'text/csv', buffer: Buffer.from(content) });
        await admin.button(/^(Tarkista tiedosto|Check the file)$/).click();
      };
      const says = (text) => admin.see(admin.page.getByText(text), `the text ${text}`);
      const accept = async (result) => {
        await (await admin.see(admin.button(/^(Tallenna tuonti|Save the import)$/), 'the button to save the import')).click();
        await says(result);
      };
      const found = async (kind, text) => {
        await admin.open('equipment', `/${kind}?q=${encodeURIComponent(text)}`);
        const links = admin.page.locator(`main table tbody a[href^="/${kind}/"]`).filter({ hasText: text });
        return [...new Set(await links.evaluateAll((all) => all.map((a) => a.getAttribute('href').split(/[?#]/)[0])))];
      };
      const deleteAll = async (kind, button) => {
        for (const path of await found(kind, mark)) {
          await admin.open('equipment', path);
          await admin.button(button).click();
          await admin.page.waitForURL((u) => u.pathname === `/${kind}`, { timeout: 8000 });
        }
      };

      await tidily(person, async () => {
        list = await makePriceList(person, mark, 10);
        const prices = (...rows) => file('Kategoria;Nimi;Kuvaus;Yksikkö;Hinta alv 0;Hinta sis. alv;Alv;Alkaen', ...rows);
        const names = () => page.locator('.row-name').evaluateAll((all) => all.map((i) => i.value).sort().join(' | '));
        await person.button(importCsv).first().click();
        await importFile(person, importCsv, 'rows.csv', file('Kategoria;Kuvaus', `${mark};ei nimeä`));
        await person.see(dialog.getByText(/ei ole Nimi-saraketta|no Name column/i), 'the refusal of a file without names');
        check(await bring.isDisabled(), 'A file without names can be imported');
        await importFile(person, importCsv, 'rows.csv', prices(`${mark};${mark} väärä;;h;;ei hintaa;25,5;`, `${mark};${mark} kanta;;h;10,00;19,90;99;`, `${mark};${mark} pesu;"Lattiat; kerran viikossa";h;32,00;40,16;25,5;`, `${mark} muut;${mark} kurssi;'-10 % ryhmille;hlö;100,00;125,50;25,5;kyllä`));
        await until(person, () => dialog.locator('.error-list li').count(), 2, 'The rows with a mistake');
        await savedList(person, take, `${mark} kurssi`);
        await until(person, names, [mark, `${mark} kurssi`, `${mark} pesu`].sort().join(' | '), 'The rows of the price list');
        const price = async (name) => {
          const row = page.locator('[data-testid=row-editor]').filter({ has: page.locator(`.row-name[value="${name}"]`) });
          return [amount(await row.locator('.row-price input').inputValue()), await row.locator('.row-description').inputValue()];
        };
        check((await price(`${mark} pesu`)).join() === '40.16,Lattiat; kerran viikossa', `The row of cleaning is ${await price(`${mark} pesu`)}`);
        check((await price(`${mark} kurssi`)).join() === '125.5,-10 % ryhmille', `The row of the course is ${await price(`${mark} kurssi`)}`);
        await go(employee, 'pricelists', list);
        await employee.settle();
        check(!(await employee.button(importCsv).count()), 'An employee is offered the import of price list rows');
        await person.step('Two rows of a table came to a price list with their prices, and two with a mistake were left out and told');

        await go(person, 'cashflow', '/#/plan');
        await person.button(importCsv).click();
        await importFile(person, importCsv, 'plan.csv', file('Nimi;Suunta;Summa;Päivä;Toisto;Välein;Päättyy;Viikonloppu;Skenaario',
          `${mark} vuokra;meno;2150,00;${inDays(5)};kuukausittain;1;;edellinen arkipäivä;`,
          `${mark} erä;tulo;18000,00;${inDays(20)};kerran;;;;`,
          `${mark} väärä;meno;5,00;${inDays(20)};kerran;;;;${mark}`));
        await until(person, () => dialog.locator('.import-problems li').count(), 1, 'The row with a scenario that the plan does not have');
        await take();
        await until(person, () => planRow(page, mark).count(), 2, 'The planned payments of the file');
        check(amount(await planRow(page, `${mark} vuokra`).locator('td.num').innerText()) === 2150, 'The planned rent has another amount');
        await person.settle();

        await go(person, 'cashflow', '/#/actuals');
        await person.button(importCsv).click();
        await importFile(person, importCsv, 'bank.csv', file('Päivä;Summa', `${inDays(0)};ei summaa`));
        await until(person, () => bring.isDisabled(), true, 'The import of a file whose only row has a mistake');
        await importFile(person, importCsv, 'bank.csv', file('Päivä;Nimi;Summa;Muistiinpanot', `${inDays(-2)};${mark} vuokra;-2150,00;Vuokra`, `${inDays(-1)};${mark} asiakas;18000,00;"1. erä, ""ovet"""`));
        await take();
        await until(person, () => entries.count(), 2, 'The actual payments of the file');
        const rent = await entries.filter({ hasText: `${mark} vuokra` }).locator('td.num').innerText();
        check(amount(rent) === 2150 && /[-−]/.test(rent), `The rent of the bank statement is ${rent}`);
        await person.settle();
        await closed(employee, `${await person.app('cashflow')}/#/actuals`, mark);
        await person.step('Planned payments and a bank statement came to Cashflow Planner, and a row with a mistake was left out of each');

        const head = 'Välinetunnus;Nimi;Luokka;Sarjanumero;Säilytyspaikka;Kunto;Käyttötila;Kuvaus;Tarkastuspäivä';
        const drill = `${mark} A;${mark} pora;${mark};000123;Verstas;Tyydyttävä;Huollossa;"Istukka; 13 mm";${inDays(60)}`;
        await upload('equipment', file(head, drill, `${mark} A;${mark} sama tunnus;;;;Uusi;Käytössä;;`, `${mark} B;${mark} tikkaat;;;;Ihan ok;Käytössä;;`));
        await says(/Mitään ei tallennettu|Nothing was saved/);
        check(!(await admin.button(/^(Tallenna tuonti|Save the import)$/).count()), 'A file with mistakes can be saved');
        check(!(await found('equipment', mark)).length, 'A file with mistakes added an item');
        const items = file(head, drill, `${mark} B;${mark} tikkaat;;;Verstas;Uusi;Käytössä;'=mitattu;`);
        await upload('equipment', items);
        await says(/^\s*(2 lisättävää, 0 päivitettävää, 0 virheellistä|2 to add, 0 to update, 0 with errors)/);
        await accept(/2 lisätty, 0 päivitetty|2 added, 0 updated/);
        const paths = await found('equipment', mark);
        check(paths.length === 2, `The register has ${paths.length} items of the file, not 2`);
        await upload('equipment', items.replace('tikkaat', 'tikkaat 6 m'));
        await accept(/0 lisätty, 1 päivitetty, 1 ennallaan|0 added, 1 updated, 1 unchanged/);
        const [ladder] = await found('equipment', `${mark} tikkaat 6 m`);
        check(ladder && (await found('equipment', mark)).length === 2, 'The same file again did not update the item');
        await admin.open('equipment', ladder);
        await says(/^\s*=mitattu\s*$/);
        await admin.step('A file with mistakes saved nothing. The corrected one added two items, and again it updated one of them');

        await upload('borrowers', file('Nimi;Viite;Ryhmä;Sähköposti;Aktiivinen;Muistiinpanot', `${mark} henkilö;${mark};Asennus, pohjoinen;henkilo@example.com;Kyllä;"Avain 12; ""varasto"""`, `${mark} kesä;;;;Ei;`));
        await accept(/2 lisätty, 0 päivitetty|2 added, 0 updated/);
        check((await found('borrowers', `${mark} henkilö`)).length === 1, 'The register does not have the borrower of the file');
        await closed(employee, `${await admin.app('equipment')}/import`, mark);
        await admin.step('Borrowers came from a file, and the import is closed to an employee');
      }, async () => {
        await deleteAll('equipment', /^(Poista väline|Delete item)$/);
        for (const query of [`${mark} henkilö`, `${mark} kesä`]) {
          for (const path of await found('borrowers', query)) {
            await admin.open('equipment', path);
            await admin.button(/^(Poista lainaaja|Delete borrower)$/).click();
            await admin.page.waitForURL((u) => u.pathname === '/borrowers', { timeout: 8000 });
          }
        }
        await admin.open('equipment', '/categories');
        const category = admin.page.locator('main tbody tr').filter({ hasText: mark });
        if (await category.count()) {
          await category.locator('a[href$="/edit"]').click();
          await admin.button(/^(Poista luokka|Delete category)$/).click();
          await until(admin, () => category.count(), 0, 'The category of the journey');
        }
        await go(person, 'cashflow', '/#/plan');
        await person.see(person.button(importCsv), 'the plan');
        await deletePlanned(person, mark);
        await go(person, 'cashflow', '/#/actuals');
        await person.see(person.button(importCsv), 'the actual payments');
        for (let left = await entries.count(); left > 0; left--) {
          await entries.first().getByRole('button', { name: /^(Poista|Delete): / }).click();
          await dialog.getByRole('button', { name: /^(Poista|Delete)$/ }).click();
          await until(person, () => entries.count(), left - 1, 'The actual payments of the journey');
        }
        await person.settle();
        if (list) await deletePriceList(person, mark);
      }, `Records "${mark}" are left in Price List Builder, Cashflow Planner or Equipment Checkout: delete them there`);
      await person.step('Everything the files brought was deleted');
    },
  },

  pricing: {
    who: ['finance', 'employee'],
    writes: true,
    async run({ finance: person, employee }) {
      const { page } = person;
      const mark = newMark();
      let quote = null;
      const list = await makePriceList(person, mark, 125.5);
      const price = page.locator('#l0-value');
      const total = () => detail(page.locator('dl.totals'), grossTotal);
      const change = async (to) => {
        await go(person, 'pricelists', list);
        await person.see(page.locator('.row-price input'), 'the product in the price list');
        await setPrice(person, to);
      };
      const hint = page.locator('.line-catalog');
      await tidily(person, async () => {
        await quoteProduct(person, mark);
        check((await price.inputValue()).replace(',', '.') === '100', `The quotation has the price ${await price.inputValue()}, not 100 without VAT`);
        quote = await saveQuotation(person);
        await until(person, total, 125.5, 'The total of the first quotation');
        await person.step('A quotation was saved with the price of the price list, 125.50 € with VAT');

        await change(251);
        await quoteProduct(person, mark);
        check((await price.inputValue()).replace(',', '.') === '200', `A new quotation has the price ${await price.inputValue()}, not the new 200 without VAT`);
        await until(person, total, 251, 'The total of a new quotation');
        await openQuotation(person, quote);
        check((await price.inputValue()).replace(',', '.') === '100' && (await total()) === 125.5, 'The saved quotation does not keep its price');
        const text = await (await person.see(hint, 'that the price in the price list has changed')).innerText();
        check(/251[.,]00/.test(text) && /125[.,]50/.test(text), `The notice has other prices: ${text}`);
        await hint.getByRole('button').click();
        await until(person, total, 251, 'The total with the new price taken');
        await person.step('The price was doubled: a new quotation gets it, and the saved one keeps the old and offers the new');

        // The new price was not saved, so the quotation is as it was, and with the old price back there is nothing to tell.
        await go(employee, 'pricelists', list);
        const theirs = employee.page.locator('.row-price input');
        await employee.see(theirs, 'the price list as an employee sees it');
        check((await theirs.inputValue()).replace(',', '.') === '251.00', `An employee sees the price ${await theirs.inputValue()}`);
        check(await theirs.isDisabled(), 'An employee can change the price');
        await change(125.5);
        await openQuotation(person, quote);
        check((await total()) === 125.5, 'The quotation changed without saving');
        check(!(await shown(hint)), 'The quotation still tells of another price');
        await person.step('The price was put back, and nothing differs any more. An employee can only read the price list');
      }, async () => {
        if (quote) await deleteQuotation(person, quote);
        await deletePriceList(person, mark);
      }, `The price list "${mark}" or its quotation is left: delete them in their apps`);
      await person.step('The quotation and the price list were deleted');
    },
  },

  proposal: {
    who: ['finance'],
    writes: true,
    async run({ finance: person }) {
      const { page } = person;
      const mark = newMark();
      const deadline = inDays(40);
      // The file as AI Workflow Toolkit writes it: quotation-calculator/docs/quotation-draft-file.md.
      const good = {
        format: 'business-suite/quotation-draft', version: 1, source: 'ai-workflow-toolkit', exportedAt: new Date().toISOString().replace(/\.\d+Z/, 'Z'),
        id: randomUUID(), title: mark, customer: '', description: `${mark} introduction`, deadline,
        rows: [
          { description: `${mark} design`, kind: 'hour', quantity: '40', unit: 'h' },
          { description: `${mark} training`, kind: 'hour', quantity: '2.5', unit: 'h' },
          { description: `${mark} not asked for`, kind: 'unit', quantity: '1', unit: 'kpl' },
        ],
      };
      const open = async () => {
        await go(person, 'quotes', '/quotes');
        await (await person.see(page.getByRole('link', { name: /(Avaa luonnostiedosto|Open a draft file)$/ }), 'the link to open a draft file')).click();
        await person.see(page.locator('#draft-file'), 'the field for the file');
        // The page is drawn by the server and takes the file only after its connection is up.
        await page.waitForTimeout(1500);
      };
      const give = (content) => page.locator('#draft-file')
        .setInputFiles({ name: `${mark}.json`, mimeType: 'application/json', buffer: Buffer.from(JSON.stringify(content, null, 2)) });
      const problem = (words, what) => until(person, async () => words.test(await page.locator('#draft-file-error').innerText()), true, what);
      const make = page.locator('.draft-preview .button-row button.primary');
      const number = async (locator) => Number((await locator.inputValue()).replace(',', '.'));
      const quotes = [];

      await tidily(person, async () => {
        await go(person, 'quotes', '/quotes/new');
        await page.waitForTimeout(1500);
        good.customer = (await page.locator('#customer option').nth(1).textContent()).trim();

        await open();
        await give({ ...good, format: 'business-suite/meeting-minutes-draft' });
        await problem(/ei ole Tekoälytyönkulut-sovelluksessa tehty tarjouksen luonnos|not a draft of a quotation/, 'The refusal of another kind of file');
        await give({ ...good, version: 2 });
        await problem(/ei tunne tiedoston versiota|does not know the version/, 'The refusal of a file of a newer version');
        await give({ ...good, rows: [good.rows[0], { ...good.rows[1], quantity: '-2' }] });
        await problem(/(Kohta|The place): .*rows.*quantity/, 'What is wrong with a changed file, and where');
        check(!(await make.count()), 'A quotation is offered from a file that was refused');
        await person.step('Another kind of file, a file of a newer version and a changed file were refused as a whole');

        await give(good);
        await person.see(make, 'the draft to check');
        check((await page.locator('#draft-customer').inputValue()) === '', 'The customer was chosen without the person');
        await person.button(new RegExp(`^(Valitse|Choose) ${escape(good.customer)}$`)).click();
        await until(person, async () => (await page.locator('#draft-customer').inputValue()) !== '', true, 'The chosen customer');
        await page.locator('#d1-qty').fill('3.5');
        await page.locator('#d2-include').uncheck();
        await until(person, async () => /\(2 (riviä|rows)\)/.test(await make.innerText()), true, 'The number of the chosen rows');
        await person.step('The draft was corrected: the customer with the same name was chosen, a quantity changed and a row left out');

        await make.click();
        await page.waitForURL(/\/quotes\/\d+$/, { timeout: 12_000 }).catch(() => { throw new Failure('The quotation was not made'); });
        quotes.push(page.url());
        await openQuotation(person, quotes[0]);
        check((await page.locator('#title').inputValue()) === mark, 'The quotation does not have the title of the draft');
        check(/^(Luonnos|Draft)$/.test((await page.locator('#status option:checked').innerText()).trim()), 'The quotation is not a draft');
        await until(person, () => page.locator('li.line-item').count(), 2, 'The rows of the quotation');
        check((await number(page.locator('#l0-qty'))) === 40 && (await number(page.locator('#l1-qty'))) === 3.5, 'The quantities are not those that were left');
        check((await number(page.locator('#l0-cost'))) === 0, 'The file brought a cost');
        const unpriced = page.locator('[data-unpriced]');
        await until(person, async () => (await unpriced.innerText()).startsWith('2 '), true, 'The two rows without a price');
        for (const i of [0, 1]) {
          await page.locator(`#l${i}-pricing`).selectOption('FixedPrice');
          await page.locator(`#l${i}-value`).fill('90');
          await page.locator(`#l${i}-value`).press('Tab');
        }
        await until(person, () => unpriced.count(), 0, 'The notice of the rows without a price, after the prices');
        await saveQuotation(person);
        await openQuotation(person, quotes[0]);
        check((await number(page.locator('#l1-value'))) === 90, 'The price was not saved');
        await person.step('A draft quotation was made without prices, and it told so until the prices were filled in');

        await open();
        await give({ ...good, title: `${mark} again` });
        await person.see(page.locator(`.draft-preview a[href$="quotes/${quotes[0].split('/').at(-1)}"]`), 'the quotation that was made of the draft');
        check(await make.isDisabled(), 'The same draft can be used again without asking');
        await page.locator('#draft-another').check();
        await until(person, () => make.isEnabled(), true, 'Another quotation from the same draft when the person wants it');
        await make.click();
        await page.waitForURL((u) => /\/quotes\/\d+$/.test(u.pathname), { timeout: 12_000 }).catch(() => { throw new Failure('The second quotation was not made'); });
        quotes.push(page.url());
        check(quotes[1] !== quotes[0], 'The second quotation replaced the first one');
        await person.step('The same draft showed what had been made of it, and made another one only when the person wanted it');
      }, async () => {
        for (const url of quotes) await deleteQuotation(person, url);
      }, `The quotations "${mark}" are left in Quotation Calculator: delete them there`);
      await person.step('The quotations were deleted. Nothing stays');
    },
  },

  forecast: {
    who: ['finance', 'admin', 'employee'],
    writes: true,
    async run({ finance: person, admin, employee }) {
      const { page } = person;
      const mark = newMark();
      const [byHand, cost] = [`${mark} by hand`, `${mark} rent`];
      const dialog = page.getByRole('dialog');
      const quotes = [];
      const row = (text) => planRow(page, text);
      const planned = async (text) => amount(await row(text).locator('td.num').innerText());
      await tidily(person, async () => {
        await go(person, 'cashflow', '/#/plan');
        await (await person.see(person.button(/^(Lisää meno|Add payment)$/), 'the button for a payment')).click();
        const save = dialog.getByRole('button', { name: /^(Tallenna|Save)$/ });
        await dialog.getByLabel(/^(Nimi|Name)$/).fill(byHand);
        await save.click();
        check(await dialog.locator('[aria-invalid=true]').count(), 'A payment without an amount was saved');
        await dialog.getByLabel(/^(Summa|Amount) \(/).fill('12,34');
        await dialog.locator('input[type=date]').first().fill(inDays(10));
        await save.click();
        await person.see(row(byHand), 'the payment in the plan');
        check((await planned(byHand)) === 12.34, 'The plan has another amount');
        await row(byHand).getByRole('button', { name: /^(Muokkaa|Edit): / }).click();
        await dialog.getByLabel(/^(Summa|Amount) \(/).fill('1234,56');
        await save.click();
        await until(person, () => planned(byHand), 1234.56, 'The changed amount');
        await person.settle();
        await go(person, 'cashflow', '/#/forecast');
        const flow = page.locator('#period-details li').filter({ hasText: byHand });
        const periods = page.locator('.forecast-table tbody th button');
        await person.see(periods, 'the periods of the forecast');
        for (let i = 0; !(await flow.count()) && i < (await periods.count()); i++) await periods.nth(i).click();
        check((await flow.count()) === 1 && amount(await flow.locator('.flow-amount').innerText()) === 1234.56, 'The forecast does not have the payment');
        await closed(employee, `${await person.app('cashflow')}/#/plan`, mark);
        await person.step('A payment was added by hand, changed and found in the forecast, which is closed to an employee');

        // The CSV file as Expense Calculator writes it.
        const expenses = (sum) => ['Nimi;Kategoria;Tyyppi;Summa;Jakso;Maksukuukausi;Alv %;Summa sisältää alv:n;Prosenttia myynnistä;Mukana;Muistiinpanot',
          `${cost};;Kiinteä;${sum};Kuukausittain;;25,5;Ei;;Kyllä;`].join('\r\n');
        const fromExpenses = /^(Kululaskurista|From Expense Calculator)$/;
        const bring = dialog.locator('.modal-foot button.button-primary');
        await go(person, 'cashflow', '/#/plan');
        for (const [sum, paid] of [['100,00', 125.5], ['200,00', 251]]) {
          await importFile(person, fromExpenses, 'expenses.csv', expenses(sum));
          await until(person, () => bring.isEnabled(), true, 'The import of the running costs');
          await bring.click();
          await until(person, () => dialog.count(), 0, 'The open windows');
          await until(person, () => row(cost).count(), 1, 'The payments of the running cost');
          await until(person, () => planned(cost), paid, 'The running cost with VAT');
        }
        await importFile(person, fromExpenses, 'expenses.csv', expenses('200,00'));
        await person.see(dialog.locator('.badge').getByText(/^(Ennallaan|Unchanged)$/), 'that the running cost is unchanged');
        check(await bring.isDisabled(), 'The same file can be imported again');
        await page.keyboard.press('Escape');
        await person.step('A running cost came from a file of Expense Calculator, a newer file updated it, and the same file again changed nothing');

        quotes.push(await makeQuotation(person, `${mark} sale`, { quantity: '3', cost: '40', price: '100' }, accepted));
        const gross = await detail(page.locator('dl.totals'), grossTotal);
        const number = (await page.getByRole('heading', { level: 1 }).innerText()).match(/[A-Z][A-Z0-9-]*\d/)[0];
        await closed(employee, `${await person.app('quotes')}/settings`, 'settings/export');
        await closed(employee, `${await person.app('quotes')}/settings/export`, 'settings/export');
        await admin.open('quotes', '/settings');
        const [download] = await Promise.all([admin.page.waitForEvent('download'), admin.page.locator('a[href="settings/export"]').click()]);
        check(/^quotation-calculator-\d{4}-\d\d-\d\d\.json$/.test(download.suggestedFilename()), `The file is named ${download.suggestedFilename()}`);
        const file = JSON.parse(await readFile(await download.path(), 'utf8'));
        // Cashflow Planner takes every accepted quotation of the file, so the other ones that are accepted are left out of it here.
        file.data.quotations = file.data.quotations.filter((q) => q.number === number || q.status === 'draft');
        check(file.data.quotations.some((q) => q.number === number), 'The downloaded file does not have the new quotation');
        const fromQuotations = /^(Tarjouslaskurista|From Quotation Calculator)$/;
        await go(person, 'cashflow', '/#/plan');
        await importFile(person, fromQuotations, 'quotations.json', '{"format": "something else"}');
        await person.see(dialog.getByRole('alert'), 'that the file is not of Quotation Calculator');
        check(await bring.isDisabled(), 'A wrong file can be imported');
        await importFile(person, fromQuotations, 'quotations.json', JSON.stringify(file));
        const offered = dialog.locator('.import-list li');
        await person.see(offered, 'the quotation of the file');
        check((await offered.count()) === 1 && (await offered.innerText()).includes(number), 'The file offers other quotations than the accepted one');
        await bring.click();
        await until(person, () => row(number).count(), 1, 'The payments of the quotation');
        check((await planned(number)) === gross, `The plan has ${await planned(number)} € for the quotation of ${gross} €`);
        await importFile(person, fromQuotations, 'quotations.json', JSON.stringify(file));
        await person.see(dialog.getByText(/on jo suunnitelmassa|already in the plan/), 'that the quotation is in the plan already');
        check(await bring.isDisabled(), 'The same quotation can be imported twice');
        await page.keyboard.press('Escape');
        await person.step('An administrator downloaded the data of Quotation Calculator, and the quotation came from the file to the plan, once');

        quotes.push(await makeQuotation(person, `${mark} costs`, { quantity: '1', cost: '10', price: '100' }));
        const unit = (id, unitName, kind, unitCost) => ({
          id: `${mark.replace(' ', '-')}-${id}`, name: `${mark} ${id}`, kind, unit: unitName, unitCost, tax: { vatIncluded: false, vatRatePercent: null },
          calculation: { method: 'monthlyCostPerUnit', monthlyCost: '4670.00', unitsPerMonth: '140', expectedMonthlyRevenue: null, expenses: ['Salary'] },
        });
        const costs = {
          format: 'expense-calculator-unit-costs', formatVersion: 1, exportedAt: new Date().toISOString(),
          source: { app: 'expense-calculator', appVersion: '0.2.0', scenario: mark }, currency: 'EUR',
          costs: [unit('hour', 'h', 'hour', '33.3571'), unit('parcel', 'kpl', 'unit', '1.1357')],
        };
        const read = async (content) => {
          if (!(await page.locator('#costs-file').count())) await person.button(/^(Tuo kustannuksia|Import costs)$/).click();
          await (await person.see(page.locator('#costs-file'), 'the field for the file of costs'))
            .setInputFiles({ name: 'unit-costs.json', mimeType: 'application/json', buffer: Buffer.from(JSON.stringify(content)) });
        };
        const confirm = page.locator('.cost-import .button-row button.primary');
        await openQuotation(person, quotes[1]);
        await read({ ...costs, format: 'something else' });
        await until(person, async () => (await page.locator('#costs-file-error').innerText()).length > 0, true, 'The notice of a wrong file');
        check(!(await confirm.count()), 'A wrong file of costs can be imported');
        await read(costs);
        await person.see(page.locator('#cost-0'), 'the costs of the file');
        // The hour is the cost of the row that is there, and the parcel becomes a row of its own.
        await page.locator('#cost-0').selectOption(await page.locator('#cost-0 option').nth(2).getAttribute('value'));
        await page.locator('#cost-1').selectOption('new');
        await confirm.click();
        await until(person, () => page.locator('li.line-item').count(), 2, 'The rows after the import of costs');
        await openQuotation(person, quotes[1]);
        const costOf = async (i) => Number((await page.locator(`#l${i}-cost`).inputValue()).replace(',', '.'));
        check((await costOf(0)) === 33.3571 && (await costOf(1)) === 1.1357, `The rows cost ${await costOf(0)} and ${await costOf(1)}`);
        check((await page.locator('#l0-value').inputValue()).replace(',', '.') === '100', 'The fixed price of the row changed with its cost');
        await read(costs);
        await person.see(page.locator('#cost-0'), 'the costs of the same file');
        await until(person, () => confirm.isDisabled(), true, 'The same costs are left out');
        await person.step('Unit costs of Expense Calculator came from a file to a row and to a new row of a quotation, and not twice');
      }, async () => {
        await go(person, 'cashflow', '/#/plan');
        await person.see(person.button(/^(Lisää meno|Add payment)$/), 'the plan');
        await deletePlanned(person, mark);
        for (const url of quotes) await deleteQuotation(person, url);
      }, `The payments "${mark}" in the plan of Cashflow Planner or the quotations are left: delete them`);
      await go(person, 'cashflow', '/#/plan');
      await person.see(person.button(/^(Lisää meno|Add payment)$/), 'the plan');
      check(!(await row(mark).count()), 'The deleted payments came back to the plan');
      await person.step('The payments and the quotations were deleted');
    },
  },
};
