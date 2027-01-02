// Journeys: the office, the equipment and the files. Each has the form that scripts/journeys.mjs runs.
import { randomBytes, randomUUID } from 'node:crypto';
import { readFile } from 'node:fs/promises';
import { inflateSync } from 'node:zlib';
import { check, deleteProject, escape, Failure, tidily } from './tools.mjs';
import { newProject } from './work.mjs';

const newMark = () => `Journey ${Date.now().toString(36)}`;

// A day from today as a date field takes it, in the time zone of this computer, which the browsers have too.
function dayFromNow(days) {
  const day = new Date();
  day.setDate(day.getDate() + days);
  return [day.getFullYear(), day.getMonth() + 1, day.getDate()].map((n) => String(n).padStart(2, '0')).join('-');
}

// The same day as the apps write it: 4.1.2027 or 4. tammikuuta 2027 in Finnish and 4 Jan 2027, 4 January 2027 or 04/01/2027 in English.
function written(date, { year = true } = {}) {
  const [y, m, d] = date.split('-');
  const month = (locale) => new Intl.DateTimeFormat(locale, { day: 'numeric', month: 'long', timeZone: 'UTC' })
    .formatToParts(new Date(`${date}T12:00:00Z`)).find((p) => p.type === 'month').value;
  const fi = `${+d}\\.(${+m}\\.|\\s${month('fi')}\\s)${year ? y : ''}`;
  return new RegExp(`(?<!\\d)(${fi}|0?${+d}\\s${month('en-GB').slice(0, 3)}[a-z]*${year ? `\\s${y}` : ''}${year ? `|${d}/${m}/${y}|${date}` : ''})(?!\\d)`);
}

// Gives a page the content as the file that another application has saved.
const giver = (page, name) => (content) => page.locator('input[type=file]').setInputFiles({
  name: `${name}.json`, mimeType: 'application/json', buffer: Buffer.from(JSON.stringify(content, null, 2)),
});
const exportedNow = () => new Date().toISOString().replace(/\.\d+Z/, 'Z');

// The value beside a name in a list of details.
const fact = (page, name) => page.locator('dt').filter({ hasText: name }).first().locator('xpath=following-sibling::dd[1]');

async function shows(person, locator, pattern, what) {
  await person.see(locator.filter({ hasText: pattern }), what).catch(async (e) => {
    const text = await locator.first().innerText({ timeout: 500 }).catch(() => null);
    throw text === null ? e : new Failure(`${what}: the page ${locator.page().url()} says "${text.replace(/\s+/g, ' ').trim().slice(0, 200)}"`);
  });
}

// The person's row of Today. The dashboard keeps an app's answer for half a minute, so a fresh row may take that long.
async function onToday(person, title, accept, what) {
  const row = person.page.locator('section.today .feed-item').filter({ hasText: title });
  let found = '';
  for (const until = Date.now() + 45_000; Date.now() < until; await person.page.waitForTimeout(4000)) {
    await person.dashboard();
    await person.page.locator('section.today .feed-group').first().waitFor({ timeout: 8000 }).catch(() => {});
    found = (await row.allTextContents()).map((t) => t.replace(/\s+/g, ' ').trim()).join(' | ');
    if (accept(found)) return;
  }
  throw new Failure(`Today ${what}: ${found ? `it says "${found}"` : 'no row'}`);
}

// A page of the open app that the person's role does not open, although its address is known.
async function refused(person, path) {
  const response = await person.page.goto(new URL(path, person.page.url()).href);
  check(response.status() === 403, `${person.page.url()} answered ${response.status()} to a person without the role, not 403`);
  await person.see(person.page.getByRole('heading', { level: 1, name: /^(Ei käyttöoikeutta|No access|Ei sallittu|Not allowed)$/ }),
    'the words that the role does not allow it');
}

// The name that the apps show of the person, from the dashboard's greeting.
async function nameOf(person) {
  await person.dashboard();
  return (await person.page.getByRole('heading', { level: 1 }).innerText()).replace(/^[^,]*, /, '').trim();
}

// Opens a page that the server draws and keeps alive over a connection. What is pressed or written before the
// connection is up is lost.
async function openLive(person, app, path) {
  await person.app(app);
  const connected = person.page.waitForEvent('websocket', { timeout: 15_000 });
  connected.catch(() => {});
  await person.open(app, path);
  await connected.catch(() => { throw new Failure(`${person.page.url()} got no connection to its server`); });
  await person.page.waitForTimeout(1000);
}

// The words of a PDF that uses the fonts of the reader: packed page by page, and each piece of a line as hex codes.
function pdfWords(pdf) {
  const file = pdf.toString('latin1');
  check(file.startsWith('%PDF-') && file.trimEnd().endsWith('%%EOF'), `The PDF is not whole: ${pdf.length} bytes`);
  return [...file.matchAll(/FlateDecode[^]*?stream\r?\n([^]*?)\r?\nendstream/g)].map(([, packed]) =>
    [...inflateSync(Buffer.from(packed, 'latin1')).toString('latin1').matchAll(/<([0-9a-f]+)>/g)]
      .map(([, hex]) => Buffer.from(hex, 'hex').toString('latin1')).join(''),
  ).join('\n');
}

const checklists = /^(Tarkistuslistat|Business Checklists)$/;

// Does a task that came to Business Checklists from another app, in a tab of its own.
async function doTask(person, link, { title, due, source }) {
  const tab = await person.newTab(link);
  await person.arrived(new URL(tab.url()).origin, null, tab);
  await shows(person, tab.getByRole('heading', { level: 1 }), title, 'the task in Business Checklists');
  await shows(person, tab.locator('.run-header__facts'), written(due), `the due date ${due} of the task`);
  const from = await (await person.see(tab.locator('.run-header__source a'), 'the link to where the task came from')).getAttribute('href');
  check(from.includes(source), `The task links back to ${from}, not to ${source}`);
  const complete = tab.getByRole('button', { name: /^(Kuittaa valmiiksi|Complete checklist)$/ });
  check(await complete.isDisabled(), 'The task can be completed before its item is done');
  await tab.locator('main').getByRole('checkbox').first().click();
  await complete.click();
  await person.see(tab.getByText(/^(Valmistui|Completed) /), 'the completed task');
  await tab.close();
}

// Only an administrator deletes a checklist, also one that is done.
async function deleteChecklist(admin, path) {
  await admin.open('checklists', path);
  await (await admin.see(admin.button(/^(Poista|Delete)$/), 'the button to delete the checklist')).click();
  await admin.page.waitForURL((u) => u.pathname === '/checklists', { timeout: 8000 });
}

// Opens the wheel of the year of a day in Business Calendar.
async function openYear(person, date) {
  await person.open('calendar', '/#/');
  await person.see(person.page.locator('svg .wheel-marker, .wheel-layer-marker, [role=tabpanel]'), 'the calendar');
  for (let year = new Date().getFullYear(); year < Number(date.slice(0, 4)); year++) await person.button(/^(Seuraava|Next)$/).click();
  await shows(person, person.page.getByRole('heading', { level: 1 }), date.slice(0, 4), `the year of ${date}`);
}

export default {
  loan: {
    who: ['admin', 'supervisor', 'employee'],
    writes: true,
    async run({ admin, supervisor, employee }) {
      const mark = newMark();
      const first = dayFromNow(2);
      const later = dayFromNow(5);
      const save = /^(Tallenna|Save)$/;
      const lend = /^(Lainaa|Check out)$/;
      const giveBack = /^(Palauta|Return)$/;
      const remove = /^(Poista väline|Delete item)$/;

      const add = async (tag) => {
        await admin.open('equipment', '/equipment/new');
        await admin.page.locator('[name=asset_tag]').fill(tag);
        await admin.page.locator('[name=name]').fill(`${mark} projector`);
        await admin.button(save).click();
      };
      await add(mark);
      await admin.see(admin.page.getByRole('heading', { level: 1, name: `${mark} projector` }), 'the new item');
      const item = new URL(admin.page.url()).pathname;
      let borrower = null;
      await admin.step('A new item was added to Equipment Checkout');

      const status = (person) => person.page.locator('.page-head .badge').first();
      await tidily(supervisor, async () => {
        await add(mark);
        await admin.see(admin.page.getByText(/Toisella välineellä on jo tämä tunnus|Another item has this asset tag/), 'the refusal of a tag that is in use');
        await admin.page.locator('[name=asset_tag]').fill(`${mark} B`);
        await admin.button(save).click();
        await (await admin.see(admin.button(remove), 'the button to delete an item that was never lent')).click();
        await admin.page.waitForURL((u) => u.pathname === '/equipment', { timeout: 8000 });
        await admin.page.locator('input[name=q]').fill(mark);
        const rows = admin.page.locator('#results tbody tr');
        await admin.see(admin.page.locator('#results .list-meta').filter({ hasText: /^\s*1 / }), 'only the one item that is left');
        check((await rows.count()) === 1, `The list has ${await rows.count()} items of the journey`);
        await admin.step('The same tag was refused to a second item, and the spare item was deleted');

        // The employee may lend but not change the register. The page stays open with its form for lending.
        await employee.open('equipment', item);
        await refused(employee, '/equipment/new');
        await employee.page.goBack();
        await employee.see(employee.button(lend), 'the form for lending');
        const office = employee.page.getByRole('button', { name: /^(Muokkaa|Edit)$/ }).or(employee.button(remove));
        check(!(await office.count()), 'An employee is offered to change or delete an item');
        await employee.step('An employee may lend the item but not add, change or delete one');

        await supervisor.open('equipment', item);
        const { page } = supervisor;
        await page.getByRole('link', { name: /^(Lisää uusi lainaaja|Add a new borrower)$/ }).click();
        await page.locator('[name=name]').fill(`${mark} person`);
        await supervisor.button(/^(Tallenna ja jatka lainausta|Save and continue the checkout)$/).click();
        await supervisor.see(supervisor.button(lend), 'the lending after adding the borrower');
        check(new URL(page.url()).pathname === item, `Adding a borrower led to ${page.url()}, not back to the item`);
        check((await page.locator('#borrower_id option:checked').innerText()).includes(mark), 'The new borrower is not chosen for the loan');
        await page.locator('#checkout [name=due_date]').fill(first);
        await supervisor.button(lend).click();
        await shows(supervisor, status(supervisor), /^(Lainassa|On loan)$/, 'the item on loan');
        await shows(supervisor, page.locator('#return'), written(first), `the due date ${first}`);
        borrower = await page.locator('#return a[href^="/borrowers/"]').getAttribute('href');
        await supervisor.step(`It was lent to a new borrower until ${first}`);

        // The employee's page is from before the loan, as when two people serve at the same desk.
        await employee.page.locator('#borrower_id').selectOption({ index: 1 });
        await employee.page.locator('#checkout [name=due_date]').fill(later);
        await employee.button(lend).click();
        await employee.see(employee.page.getByText(/Joku lainasi tämän välineen juuri|Someone checked this item out a moment ago/),
          'the refusal of a second loan');
        check((await employee.page.locator('table.records tbody tr').count()) === 1, 'The item has two loans at the same time');
        await employee.step('A second loan of the same item was refused');

        await page.getByRole('link', { name: /^(Jatka lainaa|Extend)$/ }).click();
        const loan = new URL(page.url()).pathname;
        const extend = page.locator('#extend');
        await extend.locator('[name=due_date]').fill(dayFromNow(-1));
        await extend.getByRole('button').click();
        await supervisor.see(extend.getByText(/Valitse eräpäivä|Choose a due date/), 'the refusal of a due date that has passed');
        await extend.locator('[name=due_date]').fill(later);
        await extend.getByRole('button').click();
        await shows(supervisor, fact(page, /^(Eräpäivä|Due date)$/), written(later), `the new due date ${later}`);
        await supervisor.step(`The loan was extended to ${later}, and a day that has passed was refused`);

        await onToday(supervisor, mark, (text) => /^\D*\d/.test(text) && written(later, { year: false }).test(text)
          && !written(first, { year: false }).test(text),
          `does not show the loan on ${later}`);
        await supervisor.step('Today shows the loan on its new day');

        await employee.open('equipment', loan);
        await employee.page.locator('#return [name=condition]').selectOption('fair');
        await employee.page.locator('#return [name=note]').fill('Lens cap is missing');
        await employee.button(giveBack).click();
        await shows(employee, fact(employee.page, /^(Kunto palautettaessa|Condition on return)$/), /Tyydyttävä|Fair/, 'the condition on return');
        await shows(employee, fact(employee.page, /^(Huomautus palautuksessa|Note on return)$/), 'Lens cap is missing', 'the note on return');
        check(!(await employee.button(giveBack).count()), 'A returned loan can be returned again');

        await supervisor.open('equipment', item);
        await shows(supervisor, status(supervisor), /^(Vapaana|Available)$/, 'the returned item as available');
        await shows(supervisor, page.locator('.page-head'), /Tyydyttävä|Fair/, 'the condition that the item was returned in');
        const history = page.locator('table.records tbody tr');
        check((await history.count()) === 1, `The history has ${await history.count()} loans, not one`);
        const row = (await history.innerText()).replace(/\s+/g, ' ');
        check(row.includes(`${mark} person`) && written(later).test(row) && /Palautettu|Returned/.test(row), `The history says "${row}"`);
        await supervisor.step('The employee returned it with a note, and the history of the item shows the loan');
      }, async () => {
        const { page } = admin;
        await admin.open('equipment', item);
        if (await admin.button(giveBack).count()) {
          await admin.button(giveBack).click();
          await admin.see(admin.button(lend), 'the returned item');
        }
        if (await admin.button(remove).count()) {
          await admin.button(remove).click();
          await page.waitForURL((u) => u.pathname === '/equipment', { timeout: 8000 });
        } else {
          await admin.see(page.getByText(/Välineellä on lainahistoriaa, joten sitä ei voi poistaa|This item has a lending history, so it cannot be deleted/),
            'why an item that has been lent cannot be deleted');
          await page.goto(new URL(`${item}/edit`, page.url()).href);
          await page.locator('[name=status]').selectOption('retired');
          await admin.button(save).click();
          await shows(admin, status(admin), /^(Poistettu käytöstä|Retired)$/, 'the retired item');
          check(!(await admin.button(lend).count()), 'A retired item can be lent');
        }
        if (!borrower) return;
        await page.goto(new URL(borrower, page.url()).href);
        await admin.button(/^(Anonymisoi lainaaja|Anonymise borrower)$/).click();
        await admin.see(page.getByText(/Tämän lainaajan henkilötiedot on poistettu|This borrower's personal data was removed/), 'the anonymised borrower');
        check(!(await page.locator('main').innerText()).includes(`${mark} person`), "The borrower's name is still on the page");
      }, `The item "${mark}" is left in Equipment Checkout: return it and set it to retired there`);
      await admin.step('An item that has been lent cannot be deleted: it was retired and the borrower anonymised. They stay with the loan');
    },
  },

  problem: {
    who: ['supervisor', 'employee', 'admin'],
    writes: true,
    async run({ supervisor, employee, admin }) {
      const mark = newMark();
      const team = 'Journey team';
      const due = dayFromNow(1);
      const situation = `${mark}: the lift stops between the floors`;
      const save = /^(Tallenna|Save)$/;
      const { page } = supervisor;
      const names = { supervisor: await nameOf(supervisor), employee: await nameOf(employee) };

      await admin.open('equipment', '/equipment/new');
      await admin.page.locator('[name=asset_tag]').fill(mark);
      await admin.page.locator('[name=name]').fill(`${mark} lift`);
      await admin.button(save).click();
      await admin.see(admin.page.getByRole('heading', { level: 1, name: `${mark} lift` }), 'the new item');
      const item = new URL(admin.page.url()).pathname;
      let handover = null;

      // The team of the handover. It is the same one in every run, because a team with handovers cannot be deleted.
      const saveTeam = async (active) => {
        await openLive(supervisor, 'handovers', '/admin/teams');
        const link = page.getByRole('link', { name: team, exact: true });
        await supervisor.see(page.locator('main table'), 'the teams');
        if (await link.count()) await link.click();
        else await page.getByRole('link', { name: /(Uusi tiimi|New team)$/ }).click();
        await (await supervisor.see(page.locator('#t-name'), 'the form of a team')).fill(team);
        const members = page.getByRole('group', { name: /^(Jäsenet|Members)$/ });
        for (const name of Object.values(names)) await members.getByRole('checkbox', { name, exact: true }).setChecked(active);
        await page.getByRole('checkbox', { name: /^(Käytössä|Active)/ }).last().setChecked(active);
        await supervisor.button(save).click();
        await page.waitForURL((u) => u.pathname === '/admin/teams', { timeout: 8000 });
        const row = page.getByRole('row').filter({ hasText: team });
        await shows(supervisor, row, active ? /Käytössä|Active/ : /Ei käytössä|Inactive/, `the team as ${active ? 'active' : 'inactive'}`);
      };

      await tidily(supervisor, async () => {
        // Handover Log knows a person who has opened it.
        await openLive(employee, 'handovers', '/');
        await saveTeam(true);

        await openLive(supervisor, 'handovers', '/handovers/new');
        await page.locator('#team').selectOption({ label: team });
        const recipient = page.locator('#recipient');
        await recipient.locator('option').filter({ hasText: names.employee }).waitFor({ state: 'attached', timeout: 8000 })
          .catch(() => { throw new Failure(`${names.employee} cannot be chosen as the recipient in their own team`); });
        await recipient.selectOption({ label: names.employee });
        await page.locator('#title').fill(mark);
        await page.locator('#summary').fill(`Summary of ${mark}`);
        await supervisor.button(/(Lisää jatkotoimenpide|Add a follow-up)$/).click();
        await page.locator('#fu-title-0').fill(`${mark} call the service`);
        await page.locator('#fu-assignee-0').selectOption({ label: names.employee });
        await page.locator('#fu-due-0').fill(due);
        const submit = supervisor.button(/^(Lähetä kuitattavaksi|Submit for acknowledgement)$/);
        await submit.click();
        await supervisor.see(page.getByRole('alert').filter({ hasText: /Täytä pakollinen osio|required section/i }),
          'the refusal of an empty required section');
        await page.locator('.section-edit').filter({ has: page.locator('.badge-warn') }).locator('textarea').first().fill(situation);
        await supervisor.button(/^(Tallenna luonnos|Save draft)$/).click();
        await page.waitForURL(/\/handovers\/\d+\/edit$/, { timeout: 10_000 });
        handover = new URL(page.url()).pathname.replace('/edit', '');
        await openLive(employee, 'handovers', handover);
        await employee.see(employee.page.getByRole('heading', { level: 1, name: /^(Sivua ei löydy|Page not found)$/ }),
          'the refusal to show a draft to another person');
        await openLive(supervisor, 'handovers', `${handover}/edit`);
        check((await page.locator('#fu-due-0').inputValue()) === due, `The draft has the due date ${await page.locator('#fu-due-0').inputValue()}, not ${due}`);
        await submit.click();
        await page.waitForURL((u) => u.pathname === handover, { timeout: 10_000 });
        const state = page.locator('.page-head .badge').first();
        await shows(supervisor, state, /^(Odottaa kuittausta|Awaiting acknowledgement)$/, 'the submitted handover');
        check(!(await supervisor.button(/(Olen lukenut ja otan vastuun|I have read it and take over)$/).count()),
          'The writer may acknowledge their own handover');
        await supervisor.step('A handover for the employee was saved as a draft that only its writer sees, and then submitted');

        const card = page.locator('#equipment');
        const send = card.getByRole('button', { name: /^(Ilmoita|Report)$/ });
        const choose = async (kind) => {
          await card.locator('#equipment-query').fill(mark);
          await card.getByRole('button', { name: /^(Hae|Search)$/ }).click();
          await (await supervisor.see(card.getByRole('group', { name: /^(Väline|Item)$/ }).getByRole('radio'), 'the item of Equipment Checkout')).check();
          await card.locator(`#equipment-kind-${kind}`).check();
        };
        const sent = card.getByText(/Ongelma ilmoitettiin Lainausrekisteriin|The problem was reported to Equipment Checkout/);
        await choose('broken');
        await card.locator('#equipment-note').fill(situation);
        await card.locator('#equipment-take-out').check();
        await send.click();
        await supervisor.see(sent, 'the sent report');
        check(await send.isDisabled(), 'The report that was sent can be sent again');
        const problems = card.locator('.card-list > li');
        check((await problems.count()) === 1, `The handover has ${await problems.count()} problems, not one`);
        await shows(supervisor, problems, /Väline on nyt huollossa|The item is now in maintenance/, 'the item taken out of use');
        await supervisor.step('The broken lift was reported to Equipment Checkout from the handover');

        await card.getByRole('link', { name: /^(Avaa ilmoitus Lainausrekisterissä|Open the report in Equipment Checkout)$/ }).click();
        await supervisor.settle();
        const report = page.locator('.problems li');
        await shows(supervisor, report, /^\s*(Rikki|Broken)\s+(Avoin|Open)\s/, 'the open report');
        check((await report.count()) === 1, `Equipment Checkout has ${await report.count()} reports of the same problem`);
        await shows(supervisor, report, situation, 'the note of the report');
        const source = report.getByRole('link', { name: mark });
        check(new URL(await source.getAttribute('href')).pathname === handover,
          `The report links to ${await source.getAttribute('href')}, not to the handover`);
        const available = (person) => person.page.locator('.page-head .badge').first();
        await shows(supervisor, available(supervisor), /^(Huollossa|In maintenance)$/, 'the item in maintenance');
        check(!(await supervisor.button(/^(Lainaa|Check out)$/).count()), 'A broken item can be lent');
        const resolve = /^(Merkitse ratkaistuksi|Mark resolved)$/;
        check(!(await supervisor.button(resolve).count()), 'A person who is not an administrator may mark the problem resolved');
        await supervisor.step('Equipment Checkout shows the problem once with a link to the handover, and does not lend the item');

        await admin.open('equipment', item);
        await admin.button(resolve).click();
        const solved = admin.page.locator('.problems li');
        await shows(admin, solved, /^\s*(Rikki|Broken)\s+(Ratkaistu|Resolved)\s/, 'the resolved problem');
        await admin.page.goto(new URL(`${item}/edit`, admin.page.url()).href);
        await admin.page.locator('[name=status]').selectOption('active');
        await admin.button(save).click();
        await shows(admin, available(admin), /^(Vapaana|Available)$/, 'the repaired item as available');
        await admin.step('The administrator marked the problem resolved and put the item back in use');

        await openLive(employee, 'handovers', '/');
        const waiting = employee.page.getByRole('region', { name: /^(Kuitattavat|To acknowledge)$/ });
        await (await employee.see(waiting.getByRole('link', { name: mark, exact: true }), 'the handover among those to acknowledge')).click();
        const main = employee.page.locator('main');
        for (const text of [`Summary of ${mark}`, situation, `${mark} call the service`, `${mark} lift`]) await employee.see(main.getByText(text), `"${text}"`);
        const followUp = employee.page.getByRole('region', { name: /^(Jatkotoimenpiteet|Follow-ups)$/ }).getByRole('listitem').filter({ hasText: mark });
        await shows(employee, followUp, written(due), `the due date ${due} of the follow-up`);
        await followUp.getByRole('button', { name: /(Tehty|Done)$/ }).click();
        await followUp.getByRole('button', { name: /^(Merkitse tehdyksi|Mark done)$/ }).click();
        await employee.see(followUp.getByRole('button', { name: /^(Avaa uudelleen|Reopen)$/ }), 'the follow-up as done');
        await employee.page.locator('#ack-note').fill(`${mark} read`);
        const acknowledge = employee.button(/(Olen lukenut ja otan vastuun|I have read it and take over)$/);
        await acknowledge.click();
        await employee.see(main.getByText(/Kuitattu\. Vuoronvaihto on nyt lukittu|Acknowledged\. The handover is now locked/), 'the acknowledgement');
        check(!(await acknowledge.count()), 'The same handover can be acknowledged again');
        await employee.step('The employee read the handover, did its follow-up and acknowledged it');

        await openLive(supervisor, 'handovers', '/history');
        await page.getByRole('searchbox', { name: /^(Hakusanat|Search words)$/ }).fill(mark);
        await supervisor.button(/^(Hae|Search)$/).click();
        const row = page.locator('.ho-item').filter({ hasText: mark });
        await shows(supervisor, row, /Kuitattu|Acknowledged/, 'the handover as acknowledged in the history');
        check(!/avointa|open/.test(await row.innerText()), `The history says "${(await row.innerText()).replace(/\s+/g,
          ' ')}", although the follow-up is done`);
        await row.getByRole('link').click();
        await shows(supervisor, fact(page, /^(Kuitattu|Acknowledged)$/), names.employee, 'who has acknowledged the handover');
        await shows(supervisor, fact(page, /^(Kuittauksen huomautus|Acknowledgement note)$/), `${mark} read`, 'the note of the acknowledgement');
        check(!(await page.locator(`a[href="${handover}/edit"]`).count()), 'An acknowledged handover can still be changed');
        await page.waitForTimeout(500);
        await page.locator('#amend-reason').fill(`${mark} correction`);
        await page.locator('#amend-text').fill('The lift works again.');
        await supervisor.button(/^(Tallenna korjaus|Save the amendment)$/).click();
        const amendment = (person) => person.page.locator('#amendments .amendment');
        await shows(supervisor, amendment(supervisor), /Odottaa kuittausta|Awaiting acknowledgement/, 'the new amendment');
        await (await employee.see(employee.button(/(Kuittaa korjaus|Acknowledge the amendment)$/), 'the amendment without loading the page again')).click();
        await shows(supervisor, amendment(supervisor), names.employee, 'who has acknowledged the amendment');
        await supervisor.step('The supervisor sees who has acknowledged it. A correction was added, and the employee acknowledged that too');

        // An impatient person presses twice before the answer has come.
        await choose('missing');
        await send.dblclick();
        await supervisor.see(sent, 'the second report');
        await page.waitForTimeout(1500);
        check((await problems.count()) === 2, `Pressing Report twice made ${(await problems.count()) - 1} reports of one problem`);
        await supervisor.step('Pressing Report twice sent the next problem only once');
      }, async () => {
        await admin.open('equipment', item);
        await admin.button(/^(Poista väline|Delete item)$/).click();
        await admin.page.waitForURL((u) => u.pathname === '/equipment', { timeout: 8000 });
        await saveTeam(false);
        if (!handover) return;
        await openLive(employee, 'handovers', handover);
        check(!(await employee.page.locator('main').innerText()).includes(mark),
          'The employee still sees the handover of a team that they no longer belong to');
      }, `The item "${mark}" is left in Equipment Checkout, or the team "${team}" is still active in Handover Log`);
      await supervisor.step(`The item was deleted. The handover "${mark}" stays in the history of the team "${team}", which is not in use`);
    },
  },

  document: {
    who: ['supervisor', 'employee', 'admin'],
    writes: true,
    async run({ supervisor: person, employee, admin }) {
      const { page } = person;
      const mark = newMark();
      const expiry = dayFromNow(45);
      const next = dayFromNow(400);
      const save = /^(Tallenna|Save)$/;
      const send = page.getByRole('button', { name: /^(Lähetä uusiminen tehtäväksi|Send the renewal as a task)$/ });
      const status = page.locator('.page-head .badge').first();

      await person.open('documents', '/documents');
      const origin = new URL(page.url()).origin;
      await person.visit(`${origin}/documents/new`);
      await page.locator('[name=title]').fill(mark);
      await page.locator('[name=identifier]').fill('J-1');
      await page.locator('[name=expiry_date]').fill(expiry);
      await page.locator('[name=reminder_mode][value=own]').check();
      await page.locator('[name=reminder_days]').fill('60, soon');
      await person.button(save).click();
      await person.see(page.getByText(/Anna kokonaisia päiviä väliltä|Enter whole days from/), 'the refusal of reminder days that are not numbers');
      await page.locator('[name=reminder_days]').fill('60, 7');
      await person.button(save).click();
      await person.see(page.getByRole('heading', { level: 1, name: mark }), 'the new document');
      const document = new URL(page.url()).pathname;
      let checklist = null;
      await tidily(person, async () => {
        // Only a renewal that is near, by the longest reminder, can be sent as a task.
        await shows(person, status, /^(Vanhenemassa|Expiring soon)$/, 'the document as expiring');
        await shows(person, fact(page, /^(Päättyy|Expiry date)$/), written(expiry), `the expiry date ${expiry}`);
        await shows(person, fact(page, /^(Seuraava muistutus|Next reminder)$/), written(dayFromNow(38)), 'the next reminder 7 days before the expiry');
        await person.step(`A document that expires on ${expiry} was added, with reminders 60 and 7 days before`);

        await send.click();
        const group = page.getByRole('group', { name: checklists });
        const due = page.locator('[name=due]');
        await person.see(group, 'Business Checklists as a target');
        check((await due.inputValue()) === expiry, `The task is offered with the due date ${await due.inputValue()}, not ${expiry}`);
        const confirm = person.button(/^(Lähetä|Send)$/);
        await confirm.click();
        await person.see(page.getByText(/^\s*(Valitse, minne tehtävä menee|Choose where the task goes)\.\s*$/), 'the refusal to send a task nowhere');
        await group.getByRole('radio').first().check();
        await confirm.click();
        const sent = page.locator('#sent-tasks li');
        const sentAt = Date.now();
        await shows(person, sent, /Ei vielä tehty|Not done yet/, 'the sent task as not done');
        const link = await sent.getByRole('link').getAttribute('href');
        await send.click();
        await shows(person, group, /Lähetetty jo tänne|Already sent here/, 'that the task has been sent here already');
        await group.getByRole('radio').first().check();
        await confirm.click();
        await person.see(sent, 'the sent task');
        check((await sent.count()) === 1, `Sending the same renewal again made ${await sent.count()} tasks`);
        check((await sent.getByRole('link').getAttribute('href')) === link, 'Sending the same renewal again made another task');
        await person.step('The renewal was sent to Business Checklists, and a second sending gave the same task');
        checklist = new URL(link).pathname;
        await doTask(person, sent.getByRole('link'), { title: mark, due: expiry, source: document });
        await person.step('The task was done in Business Checklists');

        await openYear(person, expiry);
        const label = new RegExp(`(Päättyy|Expires): ${escape(mark)}`);
        const marker = page.locator('.wheel-layer').getByRole('button', { name: label });
        const day = await (await person.see(marker, `the expiry of "${mark}" in Business Calendar`)).getAttribute('aria-label');
        check((await marker.count()) === 1 && written(expiry).test(day), `Business Calendar has the expiry on ${await marker.count()} days, such as "${day}"`);
        const reminder = page.locator('.wheel-layer').getByRole('button', { name: new RegExp(`(Muistutus|Reminder): ${escape(mark)}`) });
        await person.see(reminder.filter({ hasText: written(dayFromNow(38)) }), 'the reminder 7 days before it in Business Calendar');
        await person.step('Business Calendar shows the expiry and its reminder on their days');

        // The employee reads the documents that are not confidential, and changes none.
        await employee.open('documents', document);
        await shows(employee, employee.page.getByRole('heading', { level: 1 }), mark, 'the document to the employee');
        const change = employee.page.locator('main').getByRole('button');
        check(!(await change.count()), `An employee is offered "${await change.allInnerTexts()}" on a document`);
        await refused(employee, '/documents/new');
        await person.visit(`${origin}${document}/edit`);
        await page.locator('[name=confidential]').check();
        await person.button(save).click();
        await shows(person, page.locator('.page-head .tag'), /Luottamuksellinen|Confidential/, 'the document as confidential');
        const hidden = await employee.page.goto(`${origin}${document}`);
        check(hidden.status() === 404, `A confidential document of another person answered ${hidden.status()} to the employee, not 404`);
        await employee.step('An employee can read the document but not change it, and cannot see it when it is confidential');

        // Document Expiry Tracker asks for the status of a task at most once a minute.
        await page.waitForTimeout(Math.max(0, 62_000 - (Date.now() - sentAt)));
        await person.visit(`${origin}${document}`);
        await shows(person, sent, /(Tehty|Done) \d/, 'the sent task as done');
        await person.see(sent.getByText(/Kirjaa uusiminen alla|Record the renewal below/), 'the advice to record the renewal');
        const renewal = page.locator('#renewal');
        const renew = async (date) => {
          if (!(await renewal.locator('details').evaluate((d) => d.open))) await renewal.locator('summary').click();
          await renewal.locator('[name=expiry_date]').fill(date);
          await renewal.locator('[name=note]').fill(`${mark} renewed`);
          await person.button(/^(Tallenna uusiminen|Save renewal)$/).click();
        };
        await renew(dayFromNow(40));
        await person.see(renewal.getByText(/Uuden päättymispäivän on oltava nykyisen jälkeen|The new expiry date must be after the current one/),
          'the refusal of an earlier expiry date');
        await renew(next);
        await shows(person, fact(page, /^(Päättyy|Expiry date)$/), written(next), `the new expiry date ${next}`);
        const row = renewal.locator('tbody tr');
        check((await row.count()) === 1, `The history has ${await row.count()} renewals, not one`);
        const history = (await row.innerText()).replace(/\s+/g, ' ');
        check(written(expiry).test(history) && written(next).test(history) && history.includes(`${mark} renewed`), `The renewal says "${history}"`);
        await shows(person, sent, written(expiry), 'which expiry date the sent task was for');
        await person.step(`The tracker shows the task as done. The document was renewed until ${next}, and the old date is in its history`);

        const listed = async (query) => {
          await person.visit(`${origin}/documents?q=${encodeURIComponent(mark)}${query}`);
          return page.locator('main tbody tr').filter({ hasText: mark }).count();
        };
        await person.button(/^(Arkistoi|Archive)$/).click();
        await person.see(page.getByText(/Asiakirja on arkistoitu|This document is archived/), 'the archived document');
        check((await listed('')) === 0, 'An archived document is still among the documents');
        check((await listed('&archived=1')) === 1, 'The archived document is not among the archived ones');
        await page.getByRole('link', { name: mark }).click();
        await person.button(/^(Palauta|Restore)$/).click();
        await shows(person, status, /^(Voimassa|Valid)$/, 'the restored document as valid');
        check((await listed('')) === 1, 'The restored document is not among the documents');
        await person.step('The document was archived and restored');
      }, async () => {
        await admin.open('documents', document);
        await admin.button(/^(Poista|Delete)$/).click();
        await admin.page.waitForURL((u) => u.pathname === '/documents', { timeout: 8000 });
        if (checklist) await deleteChecklist(admin, checklist);
      }, `The document "${mark}" is left in Document Expiry Tracker, or its task in Business Checklists: delete them there`);
      const gone = await page.goto(`${origin}${document}`);
      check(gone.status() === 404, `The deleted document answered ${gone.status()}, not 404`);
      await admin.step('The administrator deleted the document and the checklist. Nothing stays');
    },
  },

  yearplan: {
    who: ['supervisor', 'employee', 'admin'],
    writes: true,
    async run({ supervisor: person, employee, admin }) {
      const { page } = person;
      const mark = newMark();
      const first = dayFromNow(20);
      const date = dayFromNow(24);
      const save = /^(Tallenna|Save)$/;
      const add = /^(Uusi tehtävä|New activity)$/;
      const remove = /^(Poista|Delete)$/;
      const dialog = (who = person) => who.page.getByRole('dialog');
      const marker = (who = person) => who.page.locator('.wheel-markers').getByRole('button', { name: mark });
      const says = async (who, pattern, what) => {
        const label = await (await who.see(marker(who), `"${mark}" in Business Calendar`)).getAttribute('aria-label');
        check(pattern.test(label), `${what}: Business Calendar says "${label}"`);
        return label;
      };

      await openYear(person, first);
      await person.button(add).click();
      await dialog().getByRole('button', { name: save }).click();
      await person.see(dialog().getByText(/^(Kirjoita otsikko|Enter a title)\.$/), 'the refusal of an activity without a title');
      await page.locator('#activity-title').fill(mark);
      await dialog().locator('textarea').fill(`Description of ${mark}`);
      await page.locator('#activity-date').fill(first);
      await dialog().getByRole('checkbox', { name: /^(Tämä on määräpäivä|This is a deadline)/ }).check();
      await dialog().getByRole('button', { name: save }).click();
      await dialog().waitFor({ state: 'detached', timeout: 8000 });
      let checklist = null;
      await tidily(person, async () => {
        const made = await says(person, written(first), `The activity of ${first}`);
        check(/Määräpäivä|Deadline/.test(made) && /(Avoin|Open)$/.test(made), `The new activity is not an open deadline: "${made}"`);
        await marker().click();
        await page.locator('#activity-date').fill(date);
        await dialog().getByRole('button', { name: save }).click();
        await dialog().waitFor({ state: 'detached', timeout: 8000 });
        await says(person, written(date), `The activity was moved to ${date}`);
        await person.see(page.getByText(/^(Tallennettu|Saved)$/), 'that the plan is saved');
        await person.step(`A deadline was added to Business Calendar and moved from ${first} to ${date}`);

        // The employee reads the plan that everyone shares.
        await openYear(employee, date);
        await says(employee, written(date), 'The employee sees the activity on another day');
        check(!(await employee.button(add).count()), 'A person who may only read the plan is offered to add an activity');
        await marker(employee).click();
        await employee.see(dialog(employee).getByText(date.slice(0, 4)).or(employee.page.locator('#activity-title')), 'the activity');
        check((await employee.page.locator('#activity-title').getAttribute('readonly')) !== null, 'The employee can write in the activity');
        const change = dialog(employee).getByRole('button', { name: /^(Tallenna|Save|Poista|Delete|Lähetä tehtäväksi|Send as a task)$/ });
        check(!(await change.count()), `The employee is offered "${await change.allInnerTexts()}"`);
        await employee.step('The employee sees the activity but cannot change, send or delete it');

        const sent = dialog().locator('.sent-task');
        const send = async () => {
          await dialog().getByRole('button', { name: /^(Lähetä tehtäväksi|Send as a task)$/ }).click();
          const group = dialog().last().getByRole('group', { name: checklists });
          await (await person.see(group.getByRole('radio'), 'Business Checklists as a target')).check();
          const known = await group.getByText(/Lähetetty jo tänne|Already sent here/).count();
          await dialog().last().getByRole('button', { name: /^(Lähetä|Send)$/ }).click();
          await dialog().nth(1).waitFor({ state: 'detached', timeout: 12_000 }).catch(() => { throw new Failure('The task was not sent'); });
          await person.see(sent, 'the sent task');
          return known;
        };
        await marker().click();
        check((await send()) === 0, 'A new activity is said to have been sent already');
        const sentAt = Date.now();
        check(!/Tehty|Done/.test(await sent.innerText()), 'The task is said to be done when it has just been sent');
        const link = await sent.getByRole('link').getAttribute('href');
        check((await send()) === 1, 'The second sending does not tell that the task has been sent already');
        check((await sent.count()) === 1 && (await sent.getByRole('link').getAttribute('href')) === link, 'The second sending made another task');
        await person.step('The activity was sent to Business Checklists, and a second sending gave the same task');
        checklist = new URL(link).pathname;
        await doTask(person, sent.getByRole('link'), { title: mark, due: date, source: new URL(page.url()).host });
        await person.step('The task was done in Business Checklists');
        await page.keyboard.press('Escape');

        // The file that Outlook and other calendars open.
        const [file] = await Promise.all([page.waitForEvent('download'), person.button(/^iCalendar$/).click()]);
        const ours = new RegExp(`^SUMMARY:.*${mark}\\s*$`, 'm');
        const events = (await readFile(await file.path(), 'utf8')).replace(/\r?\n[ \t]/g, '').split('BEGIN:VEVENT').filter((e) => ours.test(e));
        check(events.length === 1, `The calendar file has the activity ${events.length} times`);
        check(new RegExp(`DTSTART[^:]*:${date.replaceAll('-', '')}`).test(events[0]),
          `The calendar file has the activity on another day: ${events[0].match(/DTSTART.*/)}`);
        await person.step('The calendar file has the activity on its day');

        // Business Calendar asks for the status of a task at most once a minute.
        await page.waitForTimeout(Math.max(0, 62_000 - (Date.now() - sentAt)));
        await openYear(person, date);
        await person.see(page.locator('.wheel-marker.done').and(marker()), 'the activity as done after its task was done');
        await says(person, /(Tehty|Done)$/, 'The task is done');
        await marker().click();
        await shows(person, sent, /(Tehty|Done) \d/, 'when the task was done');
        check(await dialog().locator('.occurrence-done input').isChecked(), 'The activity is not ticked as done, although its task is');
        await page.keyboard.press('Escape');
        await person.step('Business Calendar shows the activity as done');
      }, async () => {
        await openYear(person, date);
        await (await person.see(marker(), 'the activity to delete')).click();
        await dialog().getByRole('button', { name: remove }).click();
        await dialog().last().getByRole('button', { name: remove }).click();
        await marker().waitFor({ state: 'detached', timeout: 8000 });
        await person.see(page.getByText(/^(Tallennettu|Saved)$/), 'that the plan is saved');
        if (checklist) await deleteChecklist(admin, checklist);
      }, `The activity "${mark}" is left in Business Calendar, or its task in Business Checklists: delete them there`);
      await openYear(employee, date);
      check(!(await marker(employee).count()), 'The deleted activity is still in the plan of others');
      await person.step('The activity was deleted, and an administrator deleted the checklist. Nothing stays');
    },
  },

  discrepancies: {
    who: ['supervisor', 'employee', 'admin'],
    writes: true,
    async run({ supervisor, employee, admin }) {
      const { page } = supervisor;
      const mark = newMark();
      const due = dayFromNow(3);
      const count = randomBytes(16).toString('hex');
      // The file as Stock Counter writes it: business-checklists/docs/discrepancy-tasks.md.
      const product = (n, name, expected, counted, difference) => ({
        sourceId: `stock-counter:discrepancy:${count}-${n}`,
        product: { sku: `J-${n}`, name: `${mark} ${name}`, location: 'Shelf A', unit: 'kg' }, expected, counted, difference,
      });
      const good = {
        format: 'stock-counter-discrepancy-tasks', formatVersion: 1,
        count: { name: mark, completedAt: new Date(Date.now() - 3_600_000).toISOString().replace(/\.\d+Z/, 'Z') },
        tasks: [product(1, 'gloves', '20', '17.75', '-2.25'), product(2, 'tape', '3', '5', '2'), product(3, 'rope', null, '1', '1')],
      };
      const give = async (person, content) => {
        const buffer = Buffer.from(typeof content === 'string' ? content : JSON.stringify(content, null, 2));
        await person.page.locator('input[type=file]').setInputFiles({ name: `${mark}.json`, mimeType: 'application/json', buffer });
      };
      const include = (person) => person.page.locator('.editor-item').getByRole('checkbox');
      const create = (person) => person.button(/^(Luo|Create) \d+ (tehtävää|tehtävä|tasks?)$/);
      const wait = (person, text, what) => person.see(person.page.getByText(text), what);
      const open = async (person) => {
        await person.open('checklists', '/checklists');
        await person.page.getByRole('link', { name: /^(Tuo tehtäviä|Import tasks)$/ }).click();
        await person.see(person.page.locator('input[type=file]'), 'the field for the file');
      };

      const name = await nameOf(employee);
      await open(supervisor);
      const broken = [
        ['{"format": "stock-counter', /Tiedostoa ei voitu lukea|The file could not be read/, 'a file that is cut off'],
        [{ ...good, format: 'something-else' },
          /Tämä ei ole Inventaariolaskurin( eikä Tietoturvakatselmuksen)? tehtävätiedosto|This is not a task file from Stock Counter/, 'another kind of file'],
        [{ ...good, formatVersion: 2 }, /uudemmalla versiolla|newer version of Stock Counter/, 'a file of a newer version'],
        [{ ...good, tasks: [good.tasks[0], { ...good.tasks[1], difference: '4' }] }
          , /Tiedosto on vioittunut|The file is damaged/, 'a file whose numbers have been changed'],
      ];
      for (const [content, text, what] of broken) {
        await give(supervisor, content);
        await wait(supervisor, text, `the refusal of ${what}`);
        check(!(await include(supervisor).count()), `Tasks are offered from ${what}`);
      }
      await supervisor.step(`${broken.length} broken files of a stock count were refused`);

      // Two people get the same file, and both look at it before either imports it.
      await open(employee);
      await give(employee, good);
      await wait(employee, /^\s*.*(3 poikkeamaa|3 discrepancies)/, 'the differences in the file of the employee');
      await give(supervisor, good);
      const proposed = page.locator('.editor-item');
      await supervisor.see(proposed, 'the proposed tasks');
      const facts = (await proposed.allInnerTexts()).map((t) => t.replace(/\s+/g, ' '));
      const expected = [
        [/Tavaraa puuttuu|Missing stock/, /: 20 /, /: 17[.,]75 /, /: [-−]2[.,]25/],
        [/Enemmän kuin odotettiin|More than expected/, /: 3 /, /: 5 /, /: \+?2/],
        [/Ei tämän sijainnin tuotelistalla|Not on the list for this location/, /ei listalla|not on the list/, /: 1 /, /: \+?1/],
      ];
      check(facts.length === 3, `The file of 3 differences shows ${facts.length}`);
      expected.forEach((all, i) => all.forEach((pattern) => check(pattern.test(facts[i]), `The difference ${i + 1} does not say ${pattern}: "${facts[i]}"`)));
      const text = proposed.nth(0).getByRole('textbox');
      check(/^(Selvitä puuttuva tavara|Investigate missing stock): /.test(await text.first().inputValue()),
        `The task is proposed as "${await text.first().inputValue()}"`);
      await supervisor.step('The preview shows the three differences and the tasks proposed of them');

      let checklist = null;
      await tidily(supervisor, async () => {
        await include(supervisor).nth(2).uncheck();
        await text.first().fill(`${mark} find the gloves`);
        check((await page.getByRole('textbox', { name: /^(Otsikko|Title)/ }).inputValue()).includes(mark), 'The new checklist is not named after the count');
        await page.locator('input[type=date]').fill(due);
        await page.getByRole('combobox', { name: /^(Vastuuhenkilö|Responsible person)/ }).selectOption({ label: name });
        await create(supervisor).click();
        await wait(supervisor, /^(2 tehtävää luotiin|2 tasks were created)\.$/, 'that two tasks were created');
        await page.getByRole('link', { name: /^(Avaa tarkistuslista|Open the checklist)$/ }).click();
        await supervisor.see(page.locator('.run-header__facts'), 'the new checklist');
        checklist = new URL(page.url()).pathname;
        const items = page.locator('.check-item');
        check((await items.count()) === 2, `The checklist has ${await items.count()} tasks, not 2`);
        await shows(supervisor, items, `${mark} find the gloves`, 'the task with its changed name');
        await shows(supervisor, page.locator('.run-header__facts'), written(due), `the due date ${due}`);
        await shows(supervisor, page.locator('.run-header__facts'), name, 'the responsible person');
        await shows(supervisor, page.locator('.run-header__source'), /Inventaariolaskuri|Stock Counter/, 'where the tasks came from');
        await items.first().locator('summary').click();
        await shows(supervisor, items.first().locator('details'), /(Erotus|Difference): −2[.,]25 kg/, 'the difference in the instructions of the task');
        await supervisor.step('Two of them were made into a checklist for the employee');

        // The employee's page still offers all three.
        await include(employee).nth(2).uncheck();
        await create(employee).click();
        await wait(employee, /^(2 tehtävää oli jo sovelluksessa|2 tasks were already in the app)/, 'that both tasks were in the app already');
        check(!(await employee.page.getByText(/luotiin\.$|created\.$/).count()), 'The second import of the same tasks created something');
        await employee.step('The same tasks from the same file were not made again for another person');

        await open(supervisor);
        await give(supervisor, good);
        await wait(supervisor, /^(Aiemmin tuodut|Imported earlier)$/, 'the tasks that were imported earlier');
        check((await page.locator('.compact-list li').count()) === 2 && (await proposed.count()) === 1,
          'The file that was imported is not shown with two known tasks and a new one');
        await page.getByRole('radio', { name: /^(Avoin tarkistuslista|An open checklist)/ }).check();
        await page.getByRole('combobox', { name: /^(Tarkistuslista|Checklist)/ }).selectOption(checklist.match(/\d+$/)[0]);
        await create(supervisor).click();
        await wait(supervisor, /^(1 tehtävä luotiin|1 task was created)\.$/, 'that the third task was created');
        await supervisor.button(/^(Tuo toinen tiedosto|Import another file)$/).click();
        await give(supervisor, good);
        await wait(supervisor, /^(Aiemmin tuodut|Imported earlier)$/, 'the tasks that were imported earlier');
        check((await page.locator('.compact-list li').count()) === 3, 'The file does not show all three tasks as imported');
        check(!(await create(supervisor).count()), 'A file whose tasks are all in the app can be imported again');
        await supervisor.step('The third was added to the same checklist, and after that the file had nothing to import');

        await employee.open('checklists', checklist);
        const own = employee.page.locator('.check-item');
        check((await own.count()) === 3, `The employee sees ${await own.count()} tasks, not 3`);
        for (let i = 0; i < 3; i++) {
          await own.nth(i).getByRole('checkbox').click();
          await employee.see(own.nth(i).locator('input:checked'), `the task ${i + 1} as done`);
        }
        await employee.page.getByRole('textbox', { name: /^(Kuittausmerkintä|Completion note)/ }).fill('The gloves were on shelf B.');
        await employee.button(/^(Kuittaa valmiiksi|Complete checklist)$/).click();
        await shows(employee, employee.page.locator('main'), /(Valmistui|Completed) .*(The gloves were on shelf B)/s, 'the completed checklist with its note');
        check(!(await employee.button(/^(Poista|Delete|Avaa uudelleen|Reopen)$/).count()), 'An employee may delete or reopen a completed checklist');
        await employee.step('The employee did the tasks and completed the checklist');
      }, async () => {
        if (checklist) await deleteChecklist(admin, checklist);
      }, `The checklist of "${mark}" is left in Business Checklists: delete it there`);
      await admin.step('The administrator deleted the checklist. Nothing stays');
    },
  },

  corrections: {
    who: ['supervisor', 'admin'],
    writes: true,
    async run({ supervisor, admin }) {
      const { page } = supervisor;
      const mark = newMark();
      const due = dayFromNow(5);
      const action = (id, title, severity, dueOn, number) => ({
        id, title: `${mark} ${title}`, instructions: 'Try it with one person first.', dueOn, severity,
        risk: { number, title: `${mark} risk ${number}` }, url: `https://audit.example.com/o/1/risks/${number}`,
      });
      // The file as Security Audit Toolkit writes it: business-checklists/docs/corrective-actions.md.
      const good = {
        format: 'business-suite/corrective-actions', version: 1, source: 'security-audit-toolkit',
        exportedAt: new Date(Date.now() - 3_600_000).toISOString().replace(/\.\d+Z/, 'Z'),
        actions: [
          action(randomUUID(), 'two-step sign-in', 'critical', due, 12),
          action(randomUUID(), 'keys to the server room', 'low', null, 15),
        ],
      };
      const give = (content) => page.locator('input[type=file]').setInputFiles({
        name: `${mark}.json`, mimeType: 'application/json', buffer: Buffer.from(JSON.stringify(content, null, 2)),
      });
      const proposed = page.locator('.editor-item');
      const create = supervisor.button(/^(Luo|Create) \d+ (tehtävää|tehtävä|tasks?)$/);
      const open = async () => {
        await supervisor.open('checklists', '/checklists');
        await page.getByRole('link', { name: /^(Tuo tehtäviä|Import tasks)$/ }).click();
        await supervisor.see(page.locator('input[type=file]'), 'the field for the file');
      };

      await open();
      await give({ ...good, version: 2 });
      await supervisor.see(page.getByText(/uudemmalla versiolla|newer version of Security Audit Toolkit/), 'the refusal of a file of a newer version');
      await give({ ...good, actions: [good.actions[0], { ...good.actions[1], severity: 'terrible' }] });
      await supervisor.see(page.getByText(/Mitään ei tuotu|Nothing was imported/), 'the refusal of a file that has been changed');
      check(!(await proposed.count()), 'Tasks are offered from a file that was refused');
      await supervisor.step('A file of a newer version and a changed file were refused as a whole');

      await give(good);
      await supervisor.see(proposed, 'the proposed tasks');
      check((await proposed.count()) === 2, `The file of 2 actions shows ${await proposed.count()}`);
      await shows(supervisor, proposed.nth(0), /(Vakavuus: kriittinen|Severity: critical)/, 'the severity of the action');
      await shows(supervisor, proposed.nth(0), /(Riski|Risk) R-12/, 'the risk of the action');
      check((await page.locator('input[type=date]').inputValue()) === due, 'The due date of the action is not proposed for the checklist');
      await supervisor.step('The preview shows the two actions with their severity, risk and due date');

      let checklist = null;
      await tidily(supervisor, async () => {
        await create.click();
        await supervisor.see(page.getByText(/^(2 tehtävää luotiin|2 tasks were created)\.$/), 'that two tasks were created');
        await page.getByRole('link', { name: /^(Avaa tarkistuslista|Open the checklist)$/ }).click();
        await supervisor.see(page.locator('.run-header__facts'), 'the new checklist');
        checklist = new URL(page.url()).pathname;
        const items = page.locator('.check-item');
        check((await items.count()) === 2, `The checklist has ${await items.count()} tasks, not 2`);
        await shows(supervisor, page.locator('.run-header__facts'), written(due), `the due date ${due}`);
        await items.first().locator('summary').click();
        const back = items.first().locator('a[href="https://audit.example.com/o/1/risks/12"]');
        await supervisor.see(back, 'the link to the risk');
        check(/noopener/.test((await back.getAttribute('rel')) ?? ''), 'The link to the risk gives the other page a hold of this one');
        await supervisor.step('They were made into a checklist, and a task has a link to its risk');

        await open();
        await give(good);
        await supervisor.see(page.getByText(/^(Aiemmin tuodut|Imported earlier)$/), 'the actions that were imported earlier');
        check((await page.locator('.compact-list li').count()) === 2, 'The file does not show both actions as imported');
        check(!(await create.count()), 'A file whose actions are all in the app can be imported again');
        await supervisor.step('The same file had nothing to import the second time');
      }, async () => {
        if (checklist) await deleteChecklist(admin, checklist);
      }, `The checklist of "${mark}" is left in Business Checklists: delete it there`);
      await admin.step('The administrator deleted the checklist. Nothing stays');
    },
  },

  remediation: {
    who: ['supervisor', 'employee', 'admin'],
    writes: true,
    async run({ supervisor, employee, admin }) {
      const { page } = supervisor;
      const mark = newMark();
      const due = dayFromNow(30);
      const later = dayFromNow(45);
      const action = (title, severity, dueOn, number, url = `https://audit.example.com/o/1/risks/${number}`) => ({
        id: randomUUID(), title: `${mark} ${title}`, instructions: 'Agree on the cost first.', dueOn, severity,
        risk: { number, title: `${mark} risk ${number}` }, url,
      });
      // The file as Security Audit Toolkit writes it: project-management/docs/corrective-actions.md.
      const good = {
        format: 'business-suite/corrective-actions', version: 1, source: 'security-audit-toolkit', exportedAt: exportedNow(),
        actions: [action('backups elsewhere', 'critical', due, 12), action('new firewall', 'high', null, 15, null), action('old accounts', 'low', due, 16)],
      };
      const give = giver(page, mark);
      const main = page.locator('main');
      const offered = main.locator('form .task-list > li');
      const create = supervisor.button(/^(Luo projekti|Create project)$/);
      const open = async () => {
        await supervisor.open('projects', '/projects');
        await (await supervisor.see(page.getByRole('link', { name: /(Tuo korjaavat toimenpiteet|Import corrective actions)$/ }), 'the link to import corrective actions')).click();
        await supervisor.see(page.locator('input[type=file]'), 'the field for the file');
      };
      const tasks = main.locator('.task-list > li');
      const made = (title) => tasks.filter({ hasText: title });
      let project = null;

      await tidily(supervisor, async () => {
        await open();
        await give({ ...good, format: 'business-suite/stock-discrepancies' });
        await supervisor.see(main.getByRole('alert'), 'the refusal of another kind of file');
        await give({ ...good, version: 2 });
        await supervisor.see(main.getByRole('alert').filter({ hasText: /uudem|newer/ }), 'the refusal of a file of a newer version');
        await give({ ...good, actions: [good.actions[0], { ...good.actions[1], severity: 'terrible' }] });
        await supervisor.see(main.getByText(/(Toimenpide|Action) 2: .*critical, high, medium/), 'what is wrong with a changed file, and where');
        check(!(await create.count()), 'A project is offered from a file that was refused');
        await supervisor.step('Another kind of file, a file of a newer version and a changed file were refused as a whole');

        await give(good);
        await supervisor.see(offered, 'the actions of the file');
        check((await offered.count()) === 3, `The file of 3 actions shows ${await offered.count()}`);
        await shows(supervisor, offered.nth(0), /(Vakavuus: kriittinen|Severity: critical)/, 'the severity of the action');
        await shows(supervisor, offered.nth(0), /(Riski|Risk) R-12/, 'the risk of the action');
        await offered.nth(1).getByLabel(/^(Tehtävän 2 otsikko|Title of task 2)/).fill(`${mark} firewall of the office`);
        await offered.nth(1).getByLabel(/^(Tehtävän 2 määräpäivä|Due date of task 2)/).fill(later);
        await offered.nth(2).getByRole('checkbox').uncheck();
        await main.getByLabel(/^(Nimi|Name)/).fill(mark);
        await supervisor.see(main.getByText(new RegExp(`(tulee 2 tehtävää|^2 tasks in the new project .${mark})`)), 'what will be made');
        await supervisor.step('The actions show their severity, risk and due date. One was corrected and one left out');

        await create.click();
        await page.waitForURL(/\/projects\/\d+$/, { timeout: 12_000 }).catch(() => { throw new Failure('The project was not made'); });
        project = new URL(page.url()).pathname;
        await shows(supervisor, page.getByRole('heading', { level: 1 }), mark, 'the new project');
        await supervisor.see(made('backups elsewhere'), 'the first task');
        check((await tasks.count()) === 2, `The project has ${await tasks.count()} tasks, not 2`);
        await shows(supervisor, made('backups elsewhere'), written(due), `the due date ${due}`);
        await shows(supervisor, made('firewall of the office'), written(later), `the corrected due date ${later}`);
        const back = made('backups elsewhere').locator('a[href="https://audit.example.com/o/1/risks/12"]');
        await supervisor.see(back, 'the link to the risk');
        check(/noopener/.test((await back.getAttribute('rel')) ?? ''), 'The link to the risk gives the other page a hold of this one');
        await shows(supervisor, made('firewall of the office'), 'R-15', 'the risk without an address');
        check(!(await made('firewall of the office').locator('a[href^="https://audit"]').count()), 'A risk without an address has a link');
        await supervisor.step('A planned project was made with two tasks, and a task links to its risk');

        await open();
        await give(good);
        const before = main.locator('.task-list > li').filter({ has: page.locator(`a[href="${project}"]`) });
        await supervisor.see(before, 'the actions that are tasks already');
        check((await before.count()) === 2, `The file shows ${await before.count()} actions as tasks already, not 2`);
        check((await offered.count()) === 1, `The file offers ${await offered.count()} actions again, not only the one that was left out`);
        const where = main.getByLabel(/^(Projekti|Project)$/);
        await where.selectOption(project.split('/').at(-1));
        await supervisor.button(/^(Lisää projektiin|Add to the project)$/).click();
        await page.waitForURL((u) => u.pathname === project, { timeout: 12_000 }).catch(() => { throw new Failure('The task was not added to the project'); });
        await supervisor.see(made('old accounts'), 'the third task');
        check((await tasks.count()) === 3, `The project has ${await tasks.count()} tasks, not 3`);
        await open();
        await give(good);
        await supervisor.see(before, 'the actions that are tasks already');
        check(!(await offered.count()), 'A file whose actions are all tasks can be imported again');
        await supervisor.step('The one that was left out was added to the same project. After that the file had nothing to import');

        await employee.open('projects', '/projects');
        check(!(await employee.page.locator('a[href="/projects/import"]').count()), 'A person who cannot make projects is offered the import');
        check(!(await employee.page.getByText(mark).count()), 'A person outside the project sees it in the list');
        await employee.step('An employee outside the project sees neither the project nor the import');
      }, async () => {
        if (project) await deleteProject(admin, project);
      }, `The project "${mark}" is left in Project Management: delete it there`);
      await admin.step('The administrator deleted the project. Nothing stays');
    },
  },

  transcript: {
    who: ['supervisor', 'employee', 'admin'],
    writes: true,
    async run({ supervisor, employee, admin }) {
      const { page } = supervisor;
      const mark = newMark();
      const day = dayFromNow(-1);
      const due = dayFromNow(6);
      const name = await nameOf(employee);
      // The file as AI Workflow Toolkit writes it: meeting-minutes/docs/minutes-draft.md.
      const good = {
        format: 'business-suite/meeting-minutes-draft', version: 1, source: 'ai-workflow-toolkit', exportedAt: exportedNow(), id: randomUUID(),
        title: mark, date: null, summary: `${mark} summary`, participants: [name, `${mark} guest`],
        topics: [{ title: `${mark} line`, notes: 'It handled 1,200 parcels.' }, { title: `${mark} shift`, notes: '' }],
        decisions: [`${mark} the shift is decided next week`, `${mark} never said`],
        actions: [{ title: `${mark} order numbers`, assignee: name, dueOn: due }, { title: `${mark} sensor`, assignee: `${mark} guest`, dueOn: null }],
      };
      const give = giver(page, mark);
      const main = page.locator('main');
      const panel = page.getByRole('tabpanel');
      const create = supervisor.button(/^(Luo kokous|Create the meeting)$/);
      const row = (words) => main.locator('.editor-item').filter({ has: page.getByRole('checkbox', { name: words }) });
      const open = async () => {
        await supervisor.open('meetings', '/meetings');
        await (await supervisor.see(page.getByRole('link', { name: /(Tuo luonnos|Import a draft)$/ }), 'the link to import a draft')).click();
        await supervisor.see(page.locator('input[type=file]'), 'the field for the file');
      };
      let meeting = null;

      await tidily(supervisor, async () => {
        await open();
        await give({ ...good, version: 2 });
        await supervisor.see(main.getByText(/uudemmasta Tekoälytyönkulut-sovelluksen versiosta|newer version of AI Workflow Toolkit/), 'the refusal of a file of a newer version');
        await give({ ...good, actions: [{ ...good.actions[0], dueOn: '2027-02-30' }] });
        await supervisor.see(main.getByText(/(Toimenpide|Action item) 1:/), 'what is wrong with a changed file, and where');
        check(!(await create.count()), 'A meeting is offered from a file that was refused');
        await supervisor.step('A file of a newer version and a file with an impossible day were refused as a whole');

        await give(good);
        await supervisor.see(main.getByText(/Luonnoksen on kirjoittanut kielimalli|A language model has written the draft/), 'that a language model has written the draft');
        check(await create.isDisabled(), 'A meeting can be made without its day');
        await main.getByLabel(/^(Päivämäärä|Date)/).fill(day);
        await row(/^(Päätös 2|Decision 2)$/).getByRole('checkbox').uncheck();
        await row(/^(Asiakohta 2|Topic 2)$/).getByRole('textbox').nth(1).fill(`${mark} one more person`);
        await supervisor.see(main.getByText(/(yhdistettyjä nimiä|connected to people of the app): 0\./), 'that no name was connected by itself');
        await supervisor.button(new RegExp(`^(Yhdistä:|Connect to) ${escape(name)}$`)).click();
        await supervisor.see(main.getByText(/(päätöksiä|decisions): 1, .*(yhdistettyjä nimiä|connected to people of the app): 1\./), 'what will be made');
        await supervisor.step('The draft was corrected: a day, a note, one decision left out, and one name connected to a person');

        await create.click();
        await page.waitForURL((u) => /^\/meetings\/\d+$/.test(u.pathname), { timeout: 12_000 }).catch(() => { throw new Failure('The meeting was not made'); });
        meeting = new URL(page.url()).pathname;
        await shows(supervisor, page.locator('.meeting-header__facts'), written(day), `the day ${day} of the meeting`);
        const tab = (words) => page.getByRole('tab', { name: words }).click();
        await tab(/^(Esityslista|Agenda)/);
        const topics = panel.locator('.editor-item');
        await supervisor.see(topics, 'the topics of the meeting');
        check((await topics.count()) === 2, `The meeting has ${await topics.count()} topics, not 2`);
        check((await topics.nth(1).getByLabel(/^(Muistiinpanot|Minutes)/).inputValue()) === `${mark} one more person`, 'The corrected note is not in the meeting');
        await tab(/^(Päätökset|Decisions)/);
        await supervisor.see(panel.getByLabel(/^(Päätös 1|Decision 1)/), 'the decision of the meeting');
        check((await panel.locator('.editor-item').count()) === 1, 'The decision that was left out is in the meeting');
        await tab(/^(Toimenpiteet|Action items)/);
        await shows(supervisor, panel.locator('.action-card').filter({ hasText: 'order numbers' }), name, 'the responsible person of the action');
        await supervisor.step('The meeting has the topics, the decision and the actions as they were left');

        await employee.open('meetings', '/actions?mine=1');
        const mine = employee.page.locator('.action-card').filter({ hasText: mark });
        await shows(employee, mine, written(due), "the action among the employee's own");
        check((await mine.count()) === 1, `The employee has ${await mine.count()} actions of the meeting, not the one with their name`);
        await employee.step('The connected employee has the action among their own');

        await open();
        await give({ ...good, exportedAt: exportedNow(), title: `${mark} again` });
        await supervisor.see(main.locator(`a[href="${meeting}"]`), 'the meeting that was made of the draft');
        check(!(await create.count()), 'The same draft can be imported again');
        await supervisor.step('The same draft, saved again with another title, showed the meeting and made nothing');
      }, async () => {
        if (!meeting) return;
        await admin.open('meetings', meeting);
        await admin.button(/^(Poista kokous|Delete meeting)$/).click();
        await admin.page.waitForURL((u) => u.pathname === '/meetings', { timeout: 8000 });
      }, `The meeting "${mark}" is left in Meeting Minutes: delete it there`);
      await admin.step('The administrator deleted the meeting. Nothing stays');
    },
  },

  notices: {
    who: ['admin', 'supervisor', 'employee'],
    writes: true,
    // Everyone in the suite sees the message while this runs.
    alone: true,
    async run({ admin, supervisor, employee }) {
      const mark = newMark();
      const fi = `${mark}: huoltokatko tänään`;
      const en = `${mark}: a service break today`;
      const name = await nameOf(employee);
      const save = /^(Tallenna tiedote|Save the message)$/;
      // Some apps have a bell for a narrow window too, which is not seen in a wide one.
      const bell = employee.page.locator('a.suite-bell, #suite-bell').filter({ visible: true });
      const banner = (page) => page.locator('.banner, .suite-banner, .suite-message').filter({ hasText: mark });
      const row = admin.page.locator('.message-row').filter({ hasText: mark });
      const action = (verb) => row.getByRole('button', { name: verb });
      let checklist = null;

      const portal = new URL(employee.page.url()).origin;
      const messages = await employee.page.goto(`${portal}/messages`);
      check(messages.status() === 403, `The messages answered ${messages.status()} to a person who is not an administrator, not 403`);
      await employee.see(employee.page.getByText(/Vain suiten ylläpitäjät voivat hallita|Only suite administrators can manage/),
        'why the messages do not open');
      await employee.step('A person who is not an administrator cannot write messages');

      await tidily(supervisor, async () => {
        const { page } = admin;
        await admin.dashboard();
        await page.locator('a[href="/messages"]').first().click();
        await (await admin.see(admin.button(save), 'the form of a message')).click();
        await admin.see(page.getByText(/Kirjoita tiedote ainakin yhdellä kielellä|Write the message in at least one language/),
          'the refusal of a message without words');
        await page.locator('#text-fi').fill(fi);
        await page.locator('#text-en').fill(en);
        const [starts, ends] = [await page.locator('#starts').inputValue(), await page.locator('#ends').inputValue()];
        await page.locator('#ends').fill(`${dayFromNow(-1)}T12:00`);
        await admin.button(save).click();
        await admin.see(page.getByText(/Päättymisen on oltava alkamisen jälkeen|The end must be after the start/),
          'the refusal of a message that ends before it starts');
        check(!(await row.count()), 'A refused message is in the list');
        check((await page.locator('#text-fi').inputValue()) === fi && (await page.locator('#starts').inputValue()) === starts,
          'The refusal lost what was written');
        await page.locator('#ends').fill(ends);
        await admin.button(save).click();
        await shows(admin, row, /Näkyy nyt|Shown now/, 'the message in the list as shown now');
        await admin.step('The administrator wrote a message in two languages. One without words and one that ends before it starts were refused');

        await employee.dashboard();
        await shows(employee, banner(employee.page), /^\s*(Tiedote: .*huoltokatko tänään|Notice: .*service break today)/, 'the message on the dashboard');
        for (const app of ['meetings', 'handovers', 'equipment']) {
          await employee.open(app);
          await shows(employee, banner(employee.page), new RegExp(`${mark}: (huoltokatko|a service)`), `the message in the bar of ${app}`);
        }
        await admin.dashboard();
        await shows(admin, banner(page), en, 'the English message to the administrator, who uses English');
        await employee.step('An employee sees it on the dashboard, in Meeting Minutes, Handover Log and Equipment Checkout');

        await banner(employee.page).getByRole('button', { name: /^(Sulje|Dismiss)$/ }).click();
        await banner(employee.page).waitFor({ state: 'detached', timeout: 5000 });
        await employee.dashboard();
        check(!(await banner(employee.page).count()), 'The message that was closed in an app is still on the dashboard');
        for (const app of ['equipment', 'meetings', 'handovers', 'documents']) {
          // The bell comes with the same answer as the messages.
          await employee.open(app);
          await employee.see(bell, `the bell in ${app}`);
          check(!(await banner(employee.page).count()), `The message that was closed in another app is still in ${app}`);
        }
        await supervisor.dashboard();
        await supervisor.see(banner(supervisor.page), 'the message that someone else closed');
        await employee.step('It was closed in one app and is gone from the dashboard and the other apps. Others still see it');

        await admin.visit(`${portal}/messages`);
        await row.getByRole('link', { name: /^(Muuta|Change)/ }).click();
        await page.locator('[name=severity][value=warning]').check();
        await admin.button(save).click();
        await admin.see(page.getByText(/^(Tiedote tallennettiin|The message was saved)/), 'that the change was saved');
        check((await row.count()) === 1, `Changing the message made ${await row.count()} of it`);
        await employee.dashboard();
        await shows(employee, banner(employee.page), /^\s*(Varoitus|Warning): /, 'the changed message, now a warning, also to the one who closed the earlier');
        await admin.step('Changed to a warning it is shown again, also to the employee');

        await action(/^(Päätä nyt|End now)/).click();
        await shows(admin, row, /Päättynyt|Ended/, 'the message as ended');
        for (const person of [employee, supervisor]) {
          await person.dashboard();
          check(!(await banner(person.page).count()), 'The message that was ended is still on the dashboard');
        }
        await admin.step('The administrator ended it, and nobody sees it any more');

        // Something for the bell: a checklist that someone else gives to the employee.
        await supervisor.open('checklists', '/checklists/new');
        const template = supervisor.page.locator('label').filter({ has: supervisor.page.getByRole('radio') });
        await (await supervisor.see(template, 'the templates of the checklists')).click();
        await supervisor.page.getByLabel(/^(Vastuuhenkilö|Responsible)/).selectOption({ label: name });
        await supervisor.page.getByLabel(/^(Määräpäivä|Due date)/).fill(dayFromNow(3));
        await supervisor.page.getByLabel(/^(Otsikko|Title)/).fill(mark);
        await supervisor.button(/^(Aloita tarkistuslista|Start checklist)$/).click();
        await supervisor.page.waitForURL((u) => /^\/checklists\/\d+$/.test(u.pathname), { timeout: 8000 });
        checklist = new URL(supervisor.page.url()).pathname;

        const notice = employee.page.locator('.notice-item').filter({ hasText: mark });
        const unread = employee.page.locator('.notice-item.is-new');
        for (const until = Date.now() + 45_000; Date.now() < until; await employee.page.waitForTimeout(4000)) {
          await employee.visit(`${portal}/notifications`);
          if (await notice.count()) break;
        }
        const count = async (where) => Number((await where.count()) ? await where.innerText() : 0);
        const ownBell = employee.page.locator('a.bell [data-n]');
        const agree = async (what) => {
          const n = await unread.count();
          const words = (await employee.page.locator('h2 .count').innerText()).trim();
          check((await count(ownBell)) === n && (parseInt(words, 10) || 0) === n,
            `${what} the bell says ${await count(ownBell)} and the heading "${words}", but the list has ${n} unread`);
          return n;
        };
        await employee.see(notice, 'the notification of a checklist that someone else gave');
        check(await notice.evaluate((e) => e.classList.contains('is-new')), 'The new notification is not marked as new');
        const before = await agree('With a new notification');
        await employee.step(`The bell counts ${before}, as many as the list has unread, and one is the checklist that the supervisor gave`);

        await employee.open('meetings');
        await employee.see(bell, 'the bell in Meeting Minutes');
        check((await count(bell.locator('.suite-bell__badge'))) === before,
          `The bell of Meeting Minutes says ${await count(bell.locator('.suite-bell__badge'))}, not ${before}`);
        await bell.click();
        await (await employee.see(notice, 'the notification by the bell of an app')).getByRole('button', { name: /^(Merkitse luetuksi|Mark as read)/ }).click();
        await employee.see(employee.page.locator('.notice-item:not(.is-new)').filter({ hasText: mark }), 'the notification as read');
        check((await agree('After reading one')) === before - 1, `The bell did not go down by one from ${before}`);
        await notice.getByRole('link').click();
        await employee.arrived(new URL(employee.page.url()).origin);
        check(new URL(employee.page.url()).pathname === checklist, `The notification led to ${employee.page.url()}, not to the checklist`);
        await employee.visit(`${portal}/notifications`);
        await notice.getByRole('button', { name: /^(Poista näkyvistä|Dismiss|Remove)/ }).click();
        await notice.waitFor({ state: 'detached', timeout: 8000 });
        check((await agree('After removing one')) === before - 1, 'Removing a notification that was read changed the count of the bell');
        await employee.step('The bell of an app has the same count. Read, it is one less. It opens the checklist, and it can be removed from the list');
      }, async () => {
        await admin.visit(`${portal}/messages`);
        if (await row.count()) {
          await action(/^(Poista|Delete)/).click();
          await row.waitFor({ state: 'detached', timeout: 8000 });
        }
        if (checklist) await deleteChecklist(admin, checklist);
      }, `The message "${mark}" is left in the dashboard's messages or its checklist in Business Checklists: delete them there`);
      await admin.step('The message and the checklist were deleted');
    },
  },

  minutes: {
    who: ['supervisor', 'employee', 'admin'],
    writes: true,
    async run({ supervisor, employee, admin }) {
      const mark = newMark();
      const day = dayFromNow(7);
      const due = dayFromNow(10);
      const decision = `${mark}: the work begins in May`;
      const { page } = supervisor;
      const name = await nameOf(employee);
      // The other tabs of a meeting are on the page too, but not shown.
      const panel = page.getByRole('tabpanel');
      const dialog = page.getByRole('dialog');
      const tab = (words) => page.getByRole('tab', { name: words });
      const save = async (what) => {
        await panel.getByRole('button', { name: /^(Tallenna|Save)$/ }).click();
        await supervisor.see(panel.locator('.flash').filter({ hasText: /Tallennettu|Saved/ }), `that ${what} saved`);
      };
      const heading = page.locator('.meeting-header__facts');
      // Other journeys have records of their own in the apps at the same time.
      const notOurs = { hasNotText: /Journey/ };
      let meeting = null;
      let project = null;

      await tidily(supervisor, async () => {
        await supervisor.open('meetings', '/meetings/new');
        const create = supervisor.button(/^(Luo kokous|Create meeting)$/);
        await supervisor.see(create, 'the form of a new meeting');
        await page.getByText('Customer project steering group').click();
        await page.getByLabel(/^(Otsikko|Title)/).fill(mark);
        await page.getByLabel(/^(Päivämäärä|Date)/).fill(day);
        await page.getByLabel(/^(Alkaa|Start time)/).fill('13:00');
        await page.getByLabel(/^(Päättyy|End time)/).fill('12:00');
        await create.click();
        await supervisor.see(page.locator('main [role=alert], main .field__error'), 'the refusal of a meeting that ends before it starts');
        check(new URL(page.url()).pathname === '/meetings/new', 'A meeting that ends before it starts was created');
        await page.getByLabel(/^(Päättyy|End time)/).fill('14:30');
        await create.click();
        await page.waitForURL((u) => /^\/meetings\/\d+$/.test(u.pathname), { timeout: 8000 });
        meeting = new URL(page.url()).pathname;
        await shows(supervisor, heading, written(day), `the day ${day} of the meeting`);
        await shows(supervisor, heading, /13[:.]00.*14[:.]30/, 'the time of the meeting');
        await tab(/^(Esityslista|Agenda)/).click();
        const items = panel.locator('.editor-item');
        await supervisor.see(panel.getByText(/(Kesto yhteensä|Total duration) 60 min/), 'the 60 minutes of the template');
        check((await items.count()) === 4, `The template has 4 topics, the meeting ${await items.count()}`);
        await supervisor.step('A meeting was made from a template with its 4 topics. One that ends before it starts was refused');

        await tab(/^(Osallistujat|Participants)/).click();
        await panel.getByRole('combobox', { name: /^(Lisää käyttäjä|Add a user)/ }).selectOption({ label: name });
        await panel.getByRole('button', { name: /^(Lisää osallistuja|Add participant)$/ }).click();
        const people = panel.locator('.editor-item');
        await people.nth(1).getByLabel(/^(Nimi|Name)/).fill(`${mark} guest`);
        await people.nth(1).getByLabel(/^(Rooli|Role)/).fill('Customer');
        await people.nth(0).getByLabel(/^(Läsnäolo|Attendance)/).selectOption('present');
        await people.nth(1).getByLabel(/^(Läsnäolo|Attendance)/).selectOption('excused');
        await save('the participants were');
        await supervisor.see(panel.getByText(/^1 (läsnä|present), 1 (poissa|absent)$/), 'one present of the two');

        // The same topic is chosen in two windows, as when two people prepare the meeting.
        await tab(/^(Esityslista|Agenda)/).click();
        const other = await page.context().newPage();
        await other.goto(page.url());
        const pick = async (at) => {
          await at.getByRole('tabpanel').getByRole('button', { name: /(Lisää muista sovelluksista|Add from other apps)$/ }).click();
          const groups = at.getByRole('dialog').locator('fieldset').filter({ has: at.locator('label').filter(notOurs) });
          await supervisor.see(groups, 'topics from the other apps');
          return groups;
        };
        const add = (at) => at.getByRole('dialog').getByRole('button', { name: /^\s*(Lisää esityslistalle|Add to the agenda)/ }).click();
        const groups = await pick(page);
        check((await groups.count()) > 1, 'Only one app offers topics');
        const topics = [];
        for (const group of [groups.first(), groups.last()]) {
          const choice = group.locator('label').filter(notOurs).filter({ has: page.locator('input:enabled') }).first();
          topics.push({ app: (await group.locator('legend').innerText()).trim(), title: (await choice.locator('.task-target__title').innerText()).trim() });
          await choice.getByRole('checkbox').check();
        }
        const again = (await pick(other)).first().locator('label').filter(notOurs).filter({ has: other.locator('input:enabled') }).first();
        check((await again.locator('.task-target__title').innerText()).trim() === topics[0].title, 'The two windows offer different topics');
        await again.getByRole('checkbox').check();
        await add(page);
        await supervisor.see(page.getByText(/^(Esityslistalle lisätyt asiakohdat|Topics added to the agenda): 2$/), 'that two topics were added');
        check((await items.count()) === 6, `The agenda has ${await items.count()} topics, not 4 and 2`);
        for (const [i, topic] of topics.entries()) {
          const item = items.nth(4 + i);
          const title = await item.getByLabel(/^(Aihe|Topic)/).inputValue();
          check(title === topic.title, `The topic "${topic.title}" became "${title}"`);
          check((await item.locator('.agenda-source').innerText()).includes(topic.app),
            `The topic "${topic.title}" does not tell that it is from ${topic.app}`);
        }
        await add(other);
        await supervisor.see(other.getByText(/^(Valitut asiat olivat jo esityslistalla|The chosen items were on the agenda already)\.$/),
          'that the topic was there already');
        check((await other.getByRole('tabpanel').locator('.editor-item').count()) === 6, 'The same topic is on the agenda twice');
        await other.close();
        const from = items.nth(5).locator('.agenda-source a');
        const opened = new URL(await from.getAttribute('href'));
        const source = await supervisor.newTab(from);
        await supervisor.arrived(opened.origin, null, source);
        await source.close();
        await items.nth(0).getByLabel(/^(Muistiinpanot|Minutes)/).fill(`${mark} discussion`);
        await save('the agenda was');
        await supervisor.step(`Participants were added, and topics from ${topics.map((t) => t.app).join(' and ')}. The same topic did not come twice`);

        // A project of its own: the supervisor sees only the projects they are in, and there may be none.
        project = new URL(await newProject(supervisor, mark, {})).pathname;
        await supervisor.open('meetings', `${meeting}?tab=details`);
        const chosen = {};
        for (const [kind, app, open] of [
          ['project', 'projects', /^(Valitse projekti|Choose a project)/],
          ['customer', 'customers', /^(Valitse asiakas|Choose a customer)/],
        ]) {
          await panel.getByRole('button', { name: open }).click();
          const option = dialog.locator('.reference-results').first().locator('li').filter(kind === 'project' ? { hasText: mark } : notOurs).first();
          await supervisor.see(option, `a ${kind} to choose`);
          chosen[kind] = (await option.locator('.task-target__title').innerText()).trim();
          await dialog.getByRole('searchbox').fill(chosen[kind]);
          await dialog.getByRole('button', { name: /(Hae|Search)$/ }).click();
          const found = dialog.locator('.reference-results li').filter({ has: page.locator('.task-target__title').getByText(chosen[kind], { exact: true }) });
          await (await supervisor.see(found, `the ${kind} by its name`)).getByRole('button').click();
          const link = heading.getByRole('link', { name: chosen[kind] });
          await supervisor.see(link, `the ${kind} in the heading of the meeting`);
          const record = await supervisor.newTab(link);
          await supervisor.arrived(await supervisor.app(app), null, record);
          await shows(supervisor, record.getByRole('heading', { level: 1 }), chosen[kind], `the page of the ${kind}`);
          await record.close();
        }
        await panel.getByLabel(/^(Tila|Status)/).selectOption('held');
        await save('the details were');
        await shows(supervisor, heading, /Pidetty|Held/, 'the meeting as held');
        await supervisor.step(`The project "${chosen.project}" and the customer "${chosen.customer}" were picked and open in their apps`);

        await tab(/^(Päätökset|Decisions)/).click();
        await panel.getByRole('button', { name: /(Lisää päätös|Add decision)$/ }).click();
        await panel.getByLabel(/^(Päätös 1|Decision 1)/).fill(decision);
        await panel.getByLabel(/^(Asiakohta|Agenda item)/).selectOption({ index: 1 });
        await save('the decision was');
        await tab(/^(Toimenpiteet|Action items)/).click();
        await panel.getByLabel(/^(Mitä pitää tehdä|What needs to be done)/).fill(`${mark} action`);
        await panel.getByLabel(/^(Vastuuhenkilö|Responsible person)/).selectOption({ label: name });
        await panel.getByLabel(/^(Määräpäivä|Deadline)/).fill(due);
        await panel.getByRole('button', { name: /^(Lisää toimenpide|Add action item)$/ }).click();
        await shows(supervisor, panel.locator('.action-card'), written(due), `the action due ${due}`);

        await employee.open('meetings', '/actions?mine=1');
        const mine = employee.page.locator('.action-card').filter({ hasText: mark });
        await shows(employee, mine, written(due), "the action among the employee's own");
        await mine.getByRole('checkbox').click();
        await mine.waitFor({ state: 'detached', timeout: 8000 });
        await employee.step('A decision and an action were written. The employee found the action among their own and marked it done');

        await employee.visit(new URL(meeting, employee.page.url()).href);
        await employee.page.locator('#export-lang').selectOption('fi');
        const file = async (link) => {
          const [download] = await Promise.all([employee.page.waitForEvent('download'), employee.page.getByRole('link', { name: link }).click()]);
          check(download.suggestedFilename().startsWith(day), `The file is called ${download.suggestedFilename()}`);
          return readFile(await download.path());
        };
        const text = (await file('Markdown')).toString('utf8').replace(/\\/g, '');
        const topic = text.slice(text.indexOf('### 1.'), text.indexOf('### 2.'));
        for (const [what, there] of [
          ['the title', text.startsWith(`# Kokouspöytäkirja: ${mark}\n`)],
          ['the day', written(day).test(text)],
          ['the project', text.includes(`| **Projekti** | ${chosen.project} |`)],
          ['the customer', text.includes(`| **Asiakas** | ${chosen.customer} |`)],
          ['that the employee was present', text.includes(`- ${name} (läsnä)`)],
          ['that the guest was excused', text.includes(`- ${mark} guest, Customer (estynyt)`)],
          ['the discussion and the decision under the first topic', topic.includes(`${mark} discussion`) && topic.includes(`> **Päätös:** ${decision}`)],
          ['the topics of the other apps', topics.every((t, i) => text.includes(`### ${5 + i}. ${t.title}`))],
          ['the action as done', new RegExp(`\\| ${mark} action \\| ${escape(name)} \\| ${written(due).source} \\| Valmis \\|`).test(text)],
        ]) check(there, `The minutes do not have ${what}:\n${text.slice(0, 1500)}`);
        const pdf = pdfWords(await file('PDF'));
        for (const words of [mark, `${mark} guest`, `${mark} discussion`, decision, `${mark} action`, chosen.project, chosen.customer]) {
          check(pdf.includes(words), `The PDF does not have "${words}": ${pdf.slice(0, 600)}`);
        }
        const remove = (person) => person.button(/^(Poista kokous|Delete meeting)$/);
        check(!(await remove(employee).count()), 'A person who is not an administrator is offered to delete the meeting');
        await employee.step('The minutes as Markdown and as a PDF have everything that was written. An employee cannot delete them');

        await supervisor.button(/^\s*(Arkistoi|Archive)$/).click();
        await shows(supervisor, heading, /Arkistoitu|Archived/, 'the meeting as archived');
        const find = async () => {
          await page.getByRole('searchbox').fill(mark);
          await page.getByRole('search').getByRole('button').click();
        };
        await page.getByRole('navigation').getByRole('link', { name: /^(Kokoukset|Meetings)$/ }).first().click();
        await supervisor.see(page.getByRole('searchbox'), 'the list of the meetings');
        await find();
        await supervisor.see(page.getByText(/^(Hakuehtoja vastaavia kokouksia ei löytynyt|No meetings match your filters)\.$/),
          'that the archived meeting is not in the list');
        await page.getByLabel(/^(Arkisto|Archive)$/).selectOption({ index: 2 });
        const row = page.locator('main table tbody tr');
        await shows(supervisor, row, mark, 'the meeting among the archived');
        check((await row.count()) === 1, `The search of the archived found ${await row.count()} meetings`);
        await supervisor.step('It was archived: gone from the list, and found among the archived');
      }, async () => {
        if (project) await deleteProject(admin, project);
        if (!meeting) return;
        await admin.open('meetings', meeting);
        await admin.button(/^(Poista kokous|Delete meeting)$/).click();
        await admin.page.waitForURL((u) => u.pathname === '/meetings', { timeout: 8000 });
        await admin.page.goto(new URL(meeting, admin.page.url()).href);
        await admin.see(admin.page.getByText(/Kohdetta ei löytynyt|This item was not found/), 'that the meeting is not there any more');
      }, `The meeting "${mark}" is left in Meeting Minutes or the project in Project Management: delete them there`);
      await admin.step('The administrator deleted the meeting and the project');
    },
  },
};
