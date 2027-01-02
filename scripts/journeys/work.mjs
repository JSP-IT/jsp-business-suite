// Journeys: the work, the hours and the people. Each has the form that scripts/journeys.mjs runs.
import { readFile } from 'node:fs/promises';
import { amount, check, deleteProject, escape, Failure, tidily } from './tools.mjs';

const DAY = 86_400_000;

// A mark of the journey's own. The letter keeps apart the journeys that start at the same moment.
const newMark = (letter) => `Journey ${Date.now().toString(36)}${letter}`;

const iso = (date) => date.toISOString().slice(0, 10);
const inDays = (n) => new Date(Date.now() + n * DAY);
// The ISO week of a day, as Timesheet has it in its addresses, and its Monday.
function isoWeek(date) {
  const monday = new Date(Date.parse(iso(date)) - ((date.getUTCDay() + 6) % 7) * DAY);
  const thursday = new Date(monday.getTime() + 3 * DAY);
  const number = 1 + Math.floor((thursday - Date.UTC(thursday.getUTCFullYear(), 0, 1)) / (7 * DAY));
  return { id: `${thursday.getUTCFullYear()}-W${String(number).padStart(2, '0')}`, monday };
}
// The apps write a day as 3.1.2027 or 3 Jan 2027, so a day is looked for in either form. Some keep it on one line with no-break spaces.
const shownDay = (date) => {
  const [day, month, year] = [date.getUTCDate(), date.getUTCMonth() + 1, date.getUTCFullYear()];
  const name = date.toLocaleDateString('en-GB', { month: 'short', timeZone: 'UTC' }).slice(0, 3);
  return new RegExp(`(?<!\\d)(${day}\\.${month}\\.${year}|${day}\\s${name}\\w*\\s${year})`);
};

// What Project Management and Business Checklists tell of a record that is not for the person.
const nothing = /^(Ei löytynyt|Not found)\.$/;

// The field by its label. The labels of fields that may be left empty tell so at the end.
const field = (at, names) => at.getByLabel(new RegExp(`^(${names})( \\((valinnainen|optional)\\))?$`)).first();

// Reads until the value is the wanted one: what was pressed shows a moment later.
async function until(page, read, wanted, what, tries = 40) {
  let value;
  for (let i = 0; i < tries; i++) {
    value = await read();
    if (value === wanted) return;
    await page.waitForTimeout(200);
  }
  throw new Failure(`${what}: expected ${wanted}, got ${value} on ${page.url()}`);
}

// Waits until the record has left the page. `what` tells what went wrong when it does not.
const gone = (locator, what) => locator.first().waitFor({ state: 'detached', timeout: 8000 })
  .catch(() => { throw new Failure(`${what} on ${locator.page().url()}`); });

// For tidily: when the work fails, pictures are taken of the pages of everyone who was in it.
const all = (people) => ({
  journey: Object.values(people)[0].journey,
  note: (text) => Object.values(people)[0].note(text),
  pictures: async (name) => (await Promise.all(Object.entries(people).map(([role, person]) => person.pictures(`${name}-${role}`)))).flat(),
});

// Another open page of the same record, to be used when the record has changed. It stays behind, because the browser
// slows down the page that is not in front.
async function olderPage(person, url) {
  const page = await person.context.newPage();
  await person.visit(url, undefined, page);
  await person.page.bringToFront();
  return page;
}

// Opens a page that refuses the person. It must tell so and show nothing of the record.
async function refused(person, url, says, mark) {
  const { page } = person;
  await page.goto(url);
  await person.see(page.getByText(says), `the refusal ${says}`);
  await person.settle();
  const text = await page.locator('body').innerText();
  check(!mark || !text.includes(mark), `${url} refuses and still shows "${mark}"`);
}

// Who the person is in Staff Manager, from the person's own page there.
async function whoIs(person) {
  const { page } = person;
  await person.open('staff', '/');
  const own = await person.see(page.locator('main a[href^="/employees/"][href$="/edit"]'),
    'the link to the own details (is the account linked to a person in Staff Manager?)');
  const path = (await own.getAttribute('href')).replace(/\/edit$/, '');
  await person.open('staff', path);
  const name = (await (await person.see(page.getByRole('heading', { level: 1 }), 'the name of the person')).innerText()).trim();
  const email = (await (await person.see(page.locator('main a[href^="mailto:"]'), 'the work email')).getAttribute('href')).slice('mailto:'.length);
  return { path, name, email };
}

// Downloads the file that the button or link gives, and returns its text.
async function download(page, locator) {
  const [file] = await Promise.all([page.waitForEvent('download', { timeout: 12_000 }), locator.click()])
    .catch(() => { throw new Failure(`No file came from ${page.url()}`); });
  return readFile(await file.path(), 'utf8');
}

// --- Project Management

// A card of a page by its heading.
const card = (page, names) => page.getByRole('region', { name: new RegExp(`^(${names})$`) });
const tasksOf = (page) => card(page, 'Tehtävät|Tasks');
const membersOf = (page) => card(page, 'Jäsenet|Members');

// The value beside a name in a list of facts.
async function fact(at, names) {
  const name = at.locator('dt').filter({ hasText: new RegExp(`^(${names})$`) });
  return (await name.locator('xpath=following-sibling::dd[1]').first().innerText()).trim();
}
// The number of a fact, in hours or in money, such as 1,5 h or 879,50 €.
const figure = (text) => amount(text) ?? Number(text.match(/\d+(?:[.,]\d+)?/)?.[0].replace(',', '.') ?? NaN);

// Opens the form of a card, fills it in and saves it.
async function inDialog(person, button, fill, submit) {
  const { page } = person;
  await (await person.see(button, 'the button that opens the form')).click();
  const dialog = page.getByRole('dialog');
  await person.see(dialog, 'the form');
  await fill(dialog);
  await dialog.getByRole('button', { name: submit }).click();
  await gone(dialog, 'The form was not saved');
}

// Makes a project under way and returns its address. The code is given, because a code that Timesheet has kept from a
// deleted project would not be free there.
export async function newProject(person, name, { budget, rate, planned, customer, billable = false }) {
  const { page } = person;
  await person.open('projects', '/projects/new');
  await (await person.see(field(page, 'Nimi|Name'), 'the form for a project')).fill(name);
  await field(page, 'Tunnus|Code').fill(name.split(' ').at(-1).toUpperCase());
  await field(page, 'Tila|Status').selectOption('active');
  await field(page, 'Alkamispäivä|Start date').fill(iso(inDays(0)));
  if (planned) await field(page, 'Suunnitellut tunnit|Planned hours').fill(String(planned));
  await page.getByRole('button', { name: customer ? /^(Asiakasprojekti|Customer project)$/ : /^(Sisäinen projekti|Internal project)$/ }).click();
  if (customer) await customer(card(page, 'Asiakas|Customer'));
  if (customer) await page.getByRole('checkbox', { name: /^(Tunnit laskutetaan asiakkaalta|The hours are billable to the customer)$/ }).setChecked(billable);
  if (budget) await field(page, 'Budjetti|Budget').fill(String(budget));
  if (rate) await field(page, 'Tuntihinta|Hourly rate').fill(String(rate));
  await person.button(/^(Luo projekti|Create project)$/).click();
  await page.waitForURL(/\/projects\/\d+$/, { timeout: 12_000 }).catch(() => { throw new Failure('The project was not saved'); });
  await person.see(tasksOf(page), 'the page of the project');
  return page.url();
}

// --- Business Checklists

const ticked = (page) => page.locator('.progress__text').first();
const complete = /^(Kuittaa valmiiksi|Complete checklist)$/;
// How many of how many are done: 1/3 tehty or 1 of 3 done.
const counts = (text) => (text.match(/\d+/g) ?? []).slice(0, 2).join('/');

// Only an administrator deletes a checklist.
async function deleteChecklist(admin, path) {
  const { page } = admin;
  await admin.open('checklists', path);
  await (await admin.see(admin.button(/^(Poista|Delete)$/), 'the button to delete the checklist')).click();
  await page.waitForURL((u) => u.pathname === '/checklists', { timeout: 8000 }).catch(() => { throw new Failure('The checklist was not deleted'); });
}

// --- Timesheet

// Its fields can be used only when the page is connected to the server, and Playwright waits for that by itself.
const rowOf = (page, name) => page.locator('tbody tr').filter({ hasText: name });

// An administrator opens a project of Project Management in Timesheet. Without the customer: one that Timesheet adds
// with a project can never be removed from it.
async function takeIntoTimesheet(admin, mark) {
  const { page } = admin;
  const search = async () => {
    await admin.open('timesheet', '/admin/projects');
    await page.locator('#m-find').fill(mark);
    await page.locator('#m-search').click();
    return admin.see(page.locator('#m-found li').filter({ hasText: mark }), 'the project of Project Management in Timesheet');
  };
  await (await search()).getByRole('button').click();
  await until(page, () => page.locator('#p-name').inputValue(), mark, 'The name of the project');
  const offered = { customer: await page.locator('#p-customer').inputValue(), billable: await page.locator('#p-billable').isChecked() };
  await page.locator('#p-customer').fill('');
  await admin.button(/^(Tallenna|Save)$/).click();
  await admin.see(rowOf(page, mark).filter({ hasText: /Käytössä|Active/ }), 'the project in Timesheet');
  // The same project again.
  check(!(await (await search()).getByRole('button').count()), 'A project that is in Timesheet already can be taken there again');
  return offered;
}

// A project is never deleted in Timesheet, only closed. The link goes first, so that nothing points to a deleted project.
async function closeInTimesheet(admin, mark) {
  const { page } = admin;
  await admin.open('timesheet', '/admin/projects');
  await admin.see(page.locator('#m-find'), 'the projects of Timesheet');
  const row = rowOf(page, mark);
  if (!(await row.count())) return;
  await row.getByRole('button', { name: /^(Muokkaa|Edit)$/ }).click();
  const unlink = page.locator('#p-link').getByRole('button', { name: /^(Poista linkitys|Remove the link)$/ });
  await unlink.click();
  await gone(unlink, 'The link to the project was not removed');
  await page.getByRole('checkbox', { name: /^(Käytössä|Active)$/ }).uncheck();
  await admin.button(/^(Tallenna|Save)$/).click();
  await admin.see(row.filter({ hasText: /Ei käytössä|Inactive/ }), 'the closed project in Timesheet');
}

// The journeys' team, in which the supervisor approves the employee's weeks. A team cannot be deleted either, so there is
// only one, which is out of use between the journeys.
async function setTeam(admin, member, lead, active) {
  const { page } = admin;
  await admin.open('timesheet', '/admin/teams');
  await admin.see(page.locator('#t-name'), 'the teams of Timesheet');
  const team = page.locator('tbody tr').filter({ has: page.getByRole('cell', { name: 'Journey', exact: true }) });
  if (await team.count()) await team.getByRole('button', { name: /^(Muokkaa|Edit)$/ }).click();
  else if (active) await page.locator('#t-name').fill('Journey');
  else return;
  await until(page, () => page.locator('#t-name').inputValue(), 'Journey', 'The name of the team');
  await page.getByRole('group', { name: /^(Jäsenet|Members)$/ }).getByRole('checkbox', { name: member, exact: true }).check();
  await page.getByRole('group', { name: /^(Hyväksyjät|Approvers)$/ }).getByRole('checkbox', { name: lead, exact: true }).check();
  await page.getByRole('checkbox', { name: /^(Käytössä|Active)$/ }).setChecked(active);
  await admin.button(/^(Tallenna|Save)$/).click();
  await admin.see(team.filter({ hasText: active ? /Käytössä|Active/ : /Ei käytössä|Inactive/ }).filter({ hasText: member }),
    `the team as ${active ? 'active' : 'inactive'}`);
}

// --- The project reference file for Mileage Tracker, as docs/integration.md tells it

const onlyKeys = (object, keys, what) => check(JSON.stringify(Object.keys(object).sort()) === JSON.stringify([...keys].sort()),
  `${what} has the fields ${Object.keys(object).join(', ')}, and the format has ${keys.join(', ')}`);

// Reads the file of an app and checks its form. `secrets` are the contact details and prices that must not be in it.
function references(text, app, secrets = []) {
  let file;
  try {
    file = JSON.parse(text);
  } catch {
    throw new Failure(`The file of ${app} is not JSON: ${text.slice(0, 80)}`);
  }
  onlyKeys(file, ['format', 'version', 'app', 'exportedAt', 'customers', 'projects'], `The file of ${app}`);
  check(file.format === 'business-suite/project-references' && file.version === 1 && file.app === app,
    `The file of ${app} tells ${file.format}, version ${file.version}, from ${file.app}`);
  check(/^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d(\.\d+)?Z$/.test(file.exportedAt) && Math.abs(Date.now() - Date.parse(file.exportedAt)) < 5 * 60_000,
    `The file of ${app} was made at ${file.exportedAt}`);
  for (const [kind, keys] of [['customers', ['app', 'id', 'name']], ['projects', ['app', 'id', 'code', 'name', 'customer']]]) {
    check(Array.isArray(file[kind]), `The file of ${app} has no list of ${kind}`);
    const ids = new Set();
    for (const one of file[kind]) {
      onlyKeys(one, keys, `One of the ${kind} of ${app}`);
      check(one.name && /^[a-z]+:\w+$/.test(one.id) && /^[a-z-]+$/.test(one.app), `One of the ${kind} of ${app} is ${JSON.stringify(one)}`);
      ids.add(`${one.app} ${one.id}`);
    }
    check(ids.size === file[kind].length, `The file of ${app} has the same one twice among its ${kind}`);
  }
  for (const { name, customer } of file.projects) {
    if (customer === null) continue;
    onlyKeys(customer, ['app', 'id'], `The customer of the project ${name}`);
    check(file.customers.some((c) => c.app === customer.app && c.id === customer.id),
      `The customer of the project "${name}" is not among the customers of the file of ${app}`);
  }
  for (const secret of secrets) check(!text.includes(secret), `The file of ${app} has "${secret}"`);
  return file;
}

// --- Employee Onboarding

// Presses a button whose form loads a page again. The pages are drawn on the server, so they are ready when loaded.
async function send(person, button) {
  await Promise.all([person.page.waitForEvent('load', { timeout: 15_000 }), button.click()]);
}

const planTask = (page, name) => page.locator('li.task-item').filter({ has: page.getByText(name) });
const planProgress = async (page) => counts(await page.getByText(/^\d+ (\/ \d+ tehtävää valmiina|of \d+ tasks finished)$/).first().innerText());
const markDone = /^✓ (Merkitse tehdyksi|Mark done)$/;

export default {
  project: {
    who: ['supervisor', 'employee', 'admin'],
    writes: true,
    async run({ supervisor, employee, admin }) {
      const { page } = supervisor;
      const own = employee.page;
      const mark = newMark('p');
      const member = await whoIs(employee);
      // Their accounts are made in an app when they open it first.
      await employee.open('projects', '/projects');
      await employee.see(own.getByRole('heading', { level: 1 }), 'the list of projects');
      check(!(await own.getByRole('link', { name: /^(Uusi projekti|New project)$/ }).count()), 'An employee is offered a new project');
      await own.goto(`${new URL(own.url()).origin}/projects/new`);
      await own.waitForURL((u) => u.pathname === '/projects', { timeout: 8000 })
        .catch(() => { throw new Failure('The form for a project opened to an employee'); });

      const url = await newProject(supervisor, mark, { budget: 1000, planned: 12 });
      const { pathname: path } = new URL(url);
      let checklist;
      let archived = false;
      await supervisor.step('The supervisor made an internal project with a budget of 1000');
      await tidily(all({ supervisor, employee, admin }), async () => {
        await refused(employee, url, nothing, mark);
        await employee.step('An employee who is not a member does not see it');

        // Members: picked from Staff Manager.
        const members = membersOf(page);
        const add = members.getByRole('button', { name: /^(Lisää jäsen|Add member)$/ });
        const pick = async (dialog) => {
          await dialog.getByRole('searchbox').fill(member.name);
          await (await supervisor.see(dialog.locator('.lookup__item').filter({ hasText: member.email }), `${member.name} in the staff directory`)).click();
        };
        await inDialog(supervisor, add, async (dialog) => {
          await pick(dialog);
          const account = field(dialog, 'Henkilö|Person');
          await until(page, () => account.locator('option:checked').innerText().then((t) => t.includes(member.email)), true,
            'The account of the person who was picked from Staff Manager');
          await field(dialog, 'Vastuu|Responsibility').fill('Painting');
        }, /^(Lisää|Add)$/);
        const row = members.getByRole('listitem').filter({ hasText: 'Painting' });
        await supervisor.see(row.filter({ hasText: member.name }), 'the new member');
        check(!(await row.locator('.tag').count()), `${member.name} was added without an account`);
        check((await row.getByRole('link').getAttribute('href')).endsWith(member.path), 'The member is not linked to the person in Staff Manager');

        // A task for the member. It is sent early, because its status can be asked only a minute later.
        const tasks = tasksOf(page);
        const addTask = (name, fill = async () => {}) => inDialog(supervisor, tasks.getByRole('button', { name: /^(Lisää tehtävä|Add task)$/ }), async (d) => {
          await field(d, 'Otsikko|Title').fill(`${mark} ${name}`);
          await field(d, 'Tekijä|Assignee').selectOption({ label: member.name });
          await field(d, 'Määräpäivä|Due date').fill(iso(inDays(10)));
          await fill(d);
        }, /^(Tallenna|Save)$/);
        await addTask('sent');
        const sentTask = tasks.getByRole('listitem').filter({ hasText: `${mark} sent` });
        await supervisor.see(sentTask.filter({ hasText: member.name }).filter({ hasText: shownDay(inDays(10)) }), 'the task with its assignee and due date');

        // The same task is sent from two open pages: the second send must not make another checklist.
        const second = await olderPage(supervisor, url);
        const links = [];
        for (const at of [page, second]) {
          await tasksOf(at).getByRole('button', { name: /^(Lähetä toiseen sovellukseen|Send to another app)$/ }).click();
          const send = at.getByRole('dialog');
          const target = await supervisor.see(field(send, 'Kohde|Where to'), 'the apps that take tasks');
          await target.selectOption(await target.locator('option[value^="business-checklists "]').first().getAttribute('value'));
          await send.getByRole('checkbox', { name: `${mark} sent` }).check();
        }
        for (const at of [page, second]) {
          await at.getByRole('dialog').getByRole('button', { name: /^(Lähetä|Send) \(1\)$/ }).click();
          const link = await supervisor.see(tasksOf(at).getByRole('listitem').filter({ hasText: `${mark} sent` }).locator('a.task__sent'),
            'the link to the sent task');
          links.push(await link.getAttribute('href'));
          checklist = new URL(links[0]).pathname;
        }
        const sent = Date.now();
        await second.close();
        check(links[0] === links[1], `The task was sent twice: ${links.join(' and ')}`);
        await supervisor.open('checklists', `/checklists?status=all&q=${encodeURIComponent(mark)}`);
        await supervisor.see(page.locator('li.checklist-card'), 'the sent task in Business Checklists');
        check(await page.locator('li.checklist-card').count() === 1,
          `Business Checklists has ${await page.locator('li.checklist-card').count()} checklists of the one task`);
        await supervisor.visit(url);
        await supervisor.step('One task was sent to Business Checklists, from two open pages, and made one checklist');

        // The same person again is refused.
        await add.click();
        const dialog = page.getByRole('dialog');
        await pick(dialog);
        await dialog.getByRole('button', { name: /^(Lisää|Add)$/ }).click();
        await supervisor.see(dialog.getByText(/^(Henkilö on jo projektissa|The person is in the project already)\.$/),
          'the notice that the person is a member already');
        await dialog.getByRole('button', { name: /^(Peruuta|Cancel)$/ }).click();
        await until(page, () => row.count(), 1, 'The members with the same name');
        await supervisor.step(`${member.name} was picked from Staff Manager as a member, and only once`);

        const milestones = card(page, 'Välitavoitteet|Milestones');
        await inDialog(supervisor, milestones.getByRole('button', { name: /^(Lisää välitavoite|Add milestone)$/ }), async (d) => {
          await field(d, 'Nimi|Name').fill(`${mark} ready`);
          await field(d, 'Määräpäivä|Due date').fill(iso(inDays(20)));
        }, /^(Tallenna|Save)$/);
        await supervisor.see(milestones.getByText(`${mark} ready`), 'the milestone');
        await addTask('own', async (d) => {
          await field(d, 'Välitavoite|Milestone').selectOption({ label: `${mark} ready` });
          await field(d, 'Arvioidut tunnit|Estimated hours').fill('2');
        });
        await supervisor.see(tasks.getByRole('listitem').filter({ hasText: `${mark} own` }).filter({ hasText: `${mark} ready` }), 'the task of the milestone');
        await supervisor.step('A milestone and another task were added');

        // The money and a note.
        const money = card(page, 'Budjetti ja kustannukset|Budget and costs');
        await inDialog(supervisor, money.getByRole('button', { name: /^(Lisää kustannus|Add cost)$/ }), async (d) => {
          await field(d, 'Kuvaus|Description').fill(`${mark} paint`);
          await field(d, 'Summa \\(EUR\\)|Amount \\(EUR\\)').fill('120,50');
        }, /^(Lisää|Add)$/);
        await until(page, async () => figure(await fact(money, 'Kustannukset|Costs')), 120.5, 'The costs');
        const left = figure(await fact(money, 'Budjetista jäljellä|Left of the budget'));
        check(left === 879.5, `Of the budget of 1000 there is ${left} left after a cost of 120.50`);
        const notes = card(page, 'Muistiinpanot|Notes');
        await notes.getByRole('textbox').fill(`${mark} note`);
        await notes.getByRole('button', { name: /^(Lisää muistiinpano|Add note)$/ }).click();
        await supervisor.see(notes.getByRole('listitem').filter({ hasText: `${mark} note` }), 'the note');
        await supervisor.step('A cost of 120.50 leaves 879.50 of the budget, and a note was written');

        // What the member sees and may do.
        await employee.open('projects', path);
        await employee.see(tasksOf(own).getByText(`${mark} own`), 'the tasks of the project');
        await employee.see(card(own, 'Muistiinpanot|Notes').getByText(`${mark} note`), 'the note');
        const text = await own.locator('main').innerText();
        check(!/Budjetti|Budget|120[.,]50|1[\s\u00a0,.]?000[.,]00/.test(text), 'A member sees the money of the project');
        for (const name of [/^(Arkistoi|Archive)$/, /^(Lisää jäsen|Add member)$/, /^(Lisää tehtävä|Add task)$/,
          /^(Lähetä toiseen sovellukseen|Send to another app)$/]) {
          check(!(await own.getByRole('button', { name }).count()), `A member is offered ${name}`);
        }
        await own.getByRole('combobox', { name: new RegExp(`^(Tila|State): ${escape(mark)} own$`) }).selectOption('done');
        await employee.see(own.getByText(/^(1\/2 tehtävää valmiina|1 of 2 tasks done)$/), 'one of the two tasks as done');
        await employee.step('The member sees the project without the money and did one task');

        await tasksOf(own).locator('a.task__sent').click();
        await own.waitForURL(links[0], { timeout: 12_000 }).catch(() => { throw new Failure(`The link to the sent task led to ${own.url()}`); });
        await employee.see(own.getByRole('heading', { level: 1 }).filter({ hasText: `${mark} sent` }), 'the sent task in Business Checklists');
        await own.locator('main').getByRole('checkbox').first().click();
        await until(own, async () => counts(await ticked(own).innerText()), '1/1', 'The items done');
        await employee.button(complete).click();
        await employee.see(own.getByText(/^(Valmistui|Completed) /), 'the completed checklist');
        await employee.step('The member did the sent task in Business Checklists');

        await supervisor.button(/^(Arkistoi|Archive)$/).click();
        await supervisor.see(supervisor.button(/^(Palauta|Restore)$/), 'the button to restore the project');
        archived = true;
        check(!(await supervisor.button(/^(Poista pysyvästi|Delete for good)$/).count()), 'A project manager is offered to delete the project for good');
        check(!(await tasks.getByRole('combobox').count()), 'The tasks of an archived project can be changed');
        await supervisor.button(/^(Palauta|Restore)$/).click();
        await supervisor.see(supervisor.button(/^(Arkistoi|Archive)$/), 'the button to archive the restored project');
        archived = false;
        await supervisor.step('The project was archived and restored');

        // Project Management asks for the status at most once a minute.
        await page.waitForTimeout(Math.max(0, 62_000 - (Date.now() - sent)));
        await supervisor.visit(url);
        await supervisor.see(sentTask.getByText(/^(Valmis: |Done in )/), 'the sent task as done in Project Management', 15_000);
        const state = await sentTask.getByRole('combobox').inputValue();
        check(state === 'done', `The task that was done in Business Checklists is "${state}" in Project Management`);
        await supervisor.see(page.getByText(/^(2\/2 tehtävää valmiina|2 of 2 tasks done)$/), 'both tasks as done');
        await milestones.getByRole('checkbox', { name: new RegExp(`^(Valmis|Done): ${escape(mark)} ready$`) }).click();
        await supervisor.see(milestones.getByText(/^(Valmis|Done) \d/), 'the milestone as done');
        await supervisor.step('Project Management shows both tasks and the milestone as done');

        await members.getByRole('button', { name: new RegExp(`^(Poista|Remove): ${escape(member.name)}$`) }).click();
        await gone(row, 'The member was not removed');
        await refused(employee, url, nothing, mark);
        await supervisor.step('The member was removed and no longer sees the project');
      }, async () => {
        if (checklist) await deleteChecklist(admin, checklist);
        if (archived) await supervisor.button(/^(Palauta|Restore)$/).click().catch(() => {});
        await deleteProject(admin, path);
      }, `The project "${mark}" or its checklist is left: delete them in Project Management and in Business Checklists`);
      await admin.step('The administrator deleted the project and the checklist');
    },
  },

  checklist: {
    who: ['supervisor', 'employee', 'admin'],
    writes: true,
    async run({ supervisor, employee, admin }) {
      const { page } = supervisor;
      const own = employee.page;
      const mark = newMark('c');
      const items = (at) => at.locator('li.check-item').getByRole('checkbox');
      const progress = (at) => async () => counts(await ticked(at).innerText());
      const [{ name: worker }, { name: starter }] = await Promise.all([whoIs(employee), whoIs(supervisor)]);
      await employee.open('checklists', '/');

      await supervisor.open('checklists', '/templates');
      const template = await supervisor.see(page.locator('li.template-card').filter({ has: page.getByRole('link', { name: /^(Aloita nyt|Start now)$/ }) })
        .filter({ hasText: /\b[3-9] (tehtävää|items)/ }), 'a template of a few items');
      const templatePath = await template.getByRole('link', { name: /^(Avaa|Open)$/ }).getAttribute('href');
      await template.getByRole('link', { name: /^(Aloita nyt|Start now)$/ }).click();
      await field(page, 'Määräpäivä|Due date').fill(iso(inDays(3)));
      await field(page, 'Vastuuhenkilö|Responsible person').selectOption({ label: starter });
      await field(page, 'Otsikko|Title').fill(mark);
      await supervisor.button(/^(Aloita tarkistuslista|Start checklist)$/).click();
      await page.waitForURL(/\/checklists\/\d+$/, { timeout: 12_000 }).catch(() => { throw new Failure('The checklist was not started'); });
      const url = page.url();
      const { pathname: path } = new URL(url);
      let schedule = null;
      const schedules = card(page, 'Aikataulut|Schedules');
      await tidily(all({ supervisor, employee, admin }), async () => {
        await supervisor.see(items(page), 'the items of the checklist');
        const total = await items(page).count();
        check(counts(await ticked(page).innerText()) === `0/${total}`, `A new checklist of ${total} items tells ${await ticked(page).innerText()}`);
        check(await supervisor.button(complete).isDisabled(), 'A checklist with open items can be completed');
        await supervisor.step(`The supervisor started a checklist of ${total} items from a template`);

        // Employees see only their own checklists and the shared ones.
        await refused(employee, url, nothing, mark);
        const details = card(page, 'Muokkaa tietoja|Edit details');
        await field(details, 'Vastuuhenkilö|Responsible person').selectOption({ label: worker });
        await details.getByRole('button', { name: /^(Tallenna|Save)$/ }).click();
        await supervisor.see(page.locator('.run-header__facts').getByText(worker), 'the new responsible person');
        await supervisor.step(`An employee did not see it until it was given to ${worker}`);

        await employee.visit(url);
        await employee.see(employee.button(complete), 'the button to complete the checklist');
        const stale = await olderPage(employee, url);
        await own.getByRole('button', { name: /^(Lisää huomio|Add note): / }).first().click();
        await own.locator('.check-item__note-form textarea').fill(`${mark} note`);
        await own.getByRole('button', { name: /^(Tallenna huomio|Save note)$/ }).click();
        await employee.see(own.locator('.check-item__note').getByText(`${mark} note`), 'the note of the item');
        for (let n = 0; n < total; n++) {
          const open = await own.getByText(/^(Pakollisia tehtäviä on vielä \d|\d+ pakollinen|\d+ required)/).count();
          check(await employee.button(complete).isDisabled() === open > 0,
            `With ${n} of ${total} items done the button to complete does not agree with the required items`);
          await items(own).nth(n).click();
          await until(own, progress(own), `${n + 1}/${total}`, 'The items done');
        }
        // A tick made by mistake can be taken away.
        await items(own).last().click();
        await until(own, progress(own), `${total - 1}/${total}`, 'The items done after one was unticked');
        await items(own).last().click();
        await until(own, progress(own), `${total}/${total}`, 'The items done');
        await own.locator('#new-comment').fill(`${mark} comment`);
        await own.getByRole('button', { name: /^(Lähetä kommentti|Post comment)$/ }).click();
        await employee.see(own.locator('.comments li').filter({ hasText: `${mark} comment` }).filter({ hasText: worker }), 'the comment with its writer');
        await field(own, 'Kuittausmerkintä|Completion note').fill(`${mark} ready`);
        await employee.button(complete).click();
        await employee.see(own.getByText(/^(Valmistui|Completed) /), 'the completed checklist');
        check(!(await own.locator('li.check-item').getByRole('checkbox', { disabled: false }).count()), 'The items of a completed checklist can be changed');
        check(!(await own.getByRole('button', { name: /^(Avaa uudelleen|Reopen)$/ }).count()), 'An employee is offered to reopen a completed checklist');
        await employee.step('The employee ticked it item by item with a note and a comment, and completed it');

        // The other page still shows the checklist open: what is done there must not change the completed one.
        await items(stale).first().click();
        await employee.see(stale.locator('.notice--error'), 'the notice that the checklist is no longer open');
        await stale.close();
        await supervisor.open('checklists', `/history?q=${encodeURIComponent(mark)}`);
        await supervisor.see(page.locator('main').getByRole('link', { name: new RegExp(escape(mark)) }), 'the completed checklist in the history');
        await supervisor.visit(url);
        await supervisor.see(page.getByText(`${mark} ready`), 'the completion note');
        check(counts(await ticked(page).innerText()) === `${total}/${total}`, `The completed checklist tells ${await ticked(page).innerText()}`);
        const csv = await download(page, page.locator('a[href*="/export.csv"]'));
        check(csv.includes(`${mark} note`), 'The CSV file of the checklist does not have the note');
        await supervisor.step('The supervisor sees it in the history, and an older open page could not change it');

        await supervisor.button(/^(Avaa uudelleen|Reopen)$/).click();
        await supervisor.see(supervisor.button(complete), 'the reopened checklist');
        check(!(await supervisor.button(/^(Poista|Delete)$/).count()), 'A manager is offered to delete a checklist');
        await employee.visit(url);
        check(counts(await ticked(own).innerText()) === `${total}/${total}`, 'Reopening lost the ticks');
        await items(own).first().click();
        await until(own, progress(own), `${total - 1}/${total}`, 'The items done after reopening');
        await supervisor.step('The supervisor reopened it, and the employee could go on');

        // A schedule that starts after more than a year, so that it makes no checklist.
        await supervisor.open('checklists', templatePath);
        await supervisor.see(schedules, 'the schedules of the template');
        const rows = schedules.locator('.schedule-row');
        const before = await rows.count();
        const start = inDays(400);
        await schedules.getByRole('button', { name: /^(Lisää aikataulu|Add schedule)$/ }).click();
        await field(schedules, 'Toistuu|Repeats').selectOption('daily');
        await field(schedules, 'Alkaa|Starts').fill(iso(start));
        await field(schedules, 'Päättyy|Ends').fill(iso(inDays(399)));
        const save = schedules.getByRole('button', { name: /^(Tallenna aikataulu|Save schedule)$/ });
        await save.click();
        await supervisor.see(schedules.locator('.field__error'), 'the notice that a schedule cannot end before it starts');
        await field(schedules, 'Päättyy|Ends').fill(iso(inDays(402)));
        const preview = schedules.locator('.schedule-preview').getByText(/^(Seuraavat päivät|Next dates): /);
        await supervisor.see(preview.filter({ hasText: shownDay(start) }), 'the first day in the preview');
        const dates = (await preview.innerText()).split(': ')[1].split(/, (?=\d)/).length;
        check(dates === 3, `A daily schedule of three days shows ${dates} days`);
        schedule = { row: rows.filter({ hasText: shownDay(start) }), before };
        await save.click();
        await supervisor.see(schedule.row, 'the new schedule');
        check(await rows.count() === before + 1, `The template had ${before} schedules and has now ${await rows.count()}`);
        await employee.open('checklists', templatePath);
        await employee.see(own.getByText(/^(Vain esihenkilöt voivat muuttaa pohjia|Only managers can change templates)\.$/),
          'the notice that only managers change templates');
        check(!(await own.getByRole('button', { name: /^(Lisää aikataulu|Add schedule|Poista aikataulu|Delete schedule)$/ }).count()),
          'An employee can change the schedules');
        await supervisor.step('A schedule was added to the template, with its days shown beforehand. An employee cannot change it');
      }, async () => {
        if (schedule && await schedule.row.count()) {
          await schedule.row.getByRole('button', { name: /^(Poista aikataulu|Delete schedule)$/ }).click();
          await gone(schedule.row, 'The schedule was not deleted');
          check(await schedules.locator('.schedule-row').count() === schedule.before, 'The template has not the schedules that it had');
        }
        await deleteChecklist(admin, path);
      }, `The checklist "${mark}" or a schedule that starts on ${iso(inDays(400))} is left in Business Checklists: delete them there`);
      await refused(supervisor, url, nothing, mark);
      await admin.step('The schedule was deleted, and the administrator deleted the checklist');
    },
  },

  staffing: {
    who: ['hr', 'supervisor', 'employee'],
    writes: true,
    // For a moment everyone has one more type of absence, with a balance.
    alone: true,
    async run({ hr, supervisor, employee }) {
      const { page } = hr;
      const own = employee.page;
      const mark = newMark('s');
      const number = mark.split(' ')[1].toUpperCase();
      const absencesOf = (at) => card(at, 'Poissaolot|Absences');
      const balances = card(page, 'Lomasaldot|Leave balances');
      const left = async (at) => {
        const balance = card(at, 'Lomasaldot|Leave balances').locator('li.balance').filter({ hasText: mark });
        return Number((await balance.locator('.balance__left').innerText()).match(/-?\d+/)[0]);
      };
      const cancel = /^(Peru poissaolo|Cancel the absence)$/;
      const sent = own.getByRole('listitem').filter({ hasText: mark });
      const [boss, me] = await Promise.all([whoIs(supervisor), whoIs(employee)]);

      // Only HR adds people and teams.
      for (const person of [supervisor, employee]) {
        await person.open('staff', '/employees');
        await person.see(person.page.getByRole('link', { name: me.name }), 'the directory');
        check(!(await person.page.getByRole('link', { name: /^(Lisää henkilö|Add person)$/ }).count()),
          `${person === employee ? 'An employee' : 'A supervisor'} is offered to add people`);
      }
      await own.goto(`${new URL(own.url()).origin}/employees/new`);
      await own.waitForURL((u) => u.pathname === '/employees', { timeout: 8000 })
        .catch(() => { throw new Failure('The form for a person opened to an employee'); });

      let url = null;
      const team = page.getByRole('listitem').filter({ has: page.getByRole('link', { name: mark, exact: true }) });
      const removeTeam = async () => {
        await hr.open('staff', '/teams');
        await hr.see(card(page, 'Lisää tiimi|Add team'), 'the teams');
        if (await team.count()) await team.getByRole('button', { name: /^(Poista|Delete)$/ }).click();
      };
      // A type of absence whose working days use a balance. A new installation has none with a balance.
      const types = card(page, 'Poissaolojen lajit|Types of absence');
      const type = types.getByRole('listitem').filter({ hasText: mark });
      await tidily(all({ hr, supervisor, employee }), async () => {
        await hr.open('staff', '/settings');
        await (await hr.see(types.getByRole('button', { name: /^(Lisää laji|Add type)$/ }), 'the types of absence')).click();
        await field(types, 'Nimi suomeksi|Name in Finnish').fill(mark);
        await field(types, 'Nimi englanniksi|Name in English').fill(mark);
        for (let n = 0; n < 5; n++) await types.getByRole('group').getByRole('checkbox').nth(n).check();
        await types.getByRole('button', { name: /^(Tallenna|Save)$/ }).click();
        await hr.see(type.getByText(/^(Saldoa kuluttavat|Uses the balance): /), 'the new type of absence');
        await hr.open('staff', '/teams');
        await (await hr.see(field(page, 'Tiimin nimi|Name of the team'), 'the form for a team')).fill(mark);
        await hr.button(/^(Lisää tiimi|Add team)$/).click();
        await hr.see(team, 'the new team');
        await hr.open('staff', '/employees');
        await page.getByRole('link', { name: /^(Lisää henkilö|Add person)$/ }).click();
        await (await hr.see(field(page, 'Nimi|Name'), 'the form for a person')).fill(mark);
        await field(page, 'Tehtävänimike|Job title').fill('Painter');
        await field(page, 'Henkilönumero|Employee number').fill(number);
        await field(page, 'Tiimi|Team').selectOption({ label: mark });
        await field(page, 'Esihenkilö|Supervisor').selectOption({ label: boss.name });
        await hr.button(/^(Tallenna|Save)$/).click();
        await page.waitForURL(/\/employees\/\d+$/, { timeout: 12_000 }).catch(() => { throw new Failure('The person was not saved'); });
        url = page.url();
        const details = card(page, 'Tiedot|Details');
        await hr.see(details.getByText(number), 'the details of the person');
        check(await fact(details, 'Tiimi|Team') === mark && (await fact(details, 'Esihenkilö|Supervisor')).includes(boss.name),
          'The person has another team or supervisor than was chosen');

        const employments = card(page, 'Työsuhteet|Employments');
        await employments.getByRole('button', { name: /^(Lisää työsuhde|Add employment)$/ }).click();
        await field(employments, 'Tyyppi|Type').selectOption('fixed_term');
        await field(employments, 'Viikkotunnit|Weekly hours').fill('30');
        await field(employments, 'Alkamispäivä|Start date').fill(iso(inDays(0)));
        const save = employments.getByRole('button', { name: /^(Tallenna|Save)$/ });
        await save.click();
        await hr.see(employments.getByText(/^(Määräaikainen työsuhde tarvitsee päättymispäivän|A fixed-term employment needs an end date)\.$/),
          'the notice that a fixed-term employment needs an end');
        await field(employments, 'Päättymispäivä|End date').fill(iso(inDays(180)));
        await save.click();
        const employment = employments.getByRole('listitem').filter({ hasText: /30 h (viikossa|a week)/ });
        await hr.see(employment.filter({ hasText: shownDay(inDays(180)) }), 'the employment');
        await balances.getByRole('button', { name: /^(Muuta saldoa|Change balance)$/ }).click();
        await field(balances, 'Laji|Type').selectOption({ label: mark });
        await field(balances, 'Päiviä|Days').fill('10');
        await field(balances, 'Selite|Explanation').fill(mark);
        await balances.getByRole('button', { name: /^(Tallenna|Save)$/ }).click();
        await until(page, () => left(page), 10, 'The balance');
        await hr.step('HR added a type of absence with a balance, a team, and a person with a supervisor, a fixed-term employment and 10 days of leave');

        // The same employee number again.
        await hr.open('staff', '/employees/new');
        await (await hr.see(field(page, 'Nimi|Name'), 'the form for a person')).fill(`${mark} again`);
        await field(page, 'Henkilönumero|Employee number').fill(number);
        await hr.button(/^(Tallenna|Save)$/).click();
        await hr.see(page.getByText(/^(Henkilönumero on jo toisella henkilöllä|Another person already has this employee number)\.$/),
          'the notice that the employee number is in use');

        // An absence of three working days over a weekend, from the supervisor.
        const { page: lead } = supervisor;
        const first = inDays(40);
        while (first.getUTCDay() !== 4) first.setUTCDate(first.getUTCDate() + 1);
        await supervisor.visit(url);
        const absences = absencesOf(lead);
        await (await supervisor.see(absences.getByRole('button', { name: /^(Lisää poissaolo|Add absence)$/ }), 'the button to add an absence')).click();
        await field(absences, 'Ensimmäinen päivä|First day').fill(iso(first));
        await field(absences, 'Viimeinen päivä|Last day').fill(iso(new Date(first.getTime() + 4 * DAY)));
        await field(absences, 'Laji|Type').selectOption({ label: mark });
        await field(absences, 'Lisätieto|Note').fill(mark);
        await absences.getByRole('button', { name: /^(Tallenna|Save)$/ }).click();
        const absence = absences.getByRole('listitem').filter({ hasText: mark });
        await supervisor.see(absence.filter({ hasText: /Hyväksytty|Approved/ }).filter({ hasText: shownDay(first) }), 'the approved absence');
        await until(lead, () => left(lead), 7, 'The balance after an absence from Thursday to Monday');
        check(!(await card(lead, 'Lomasaldot|Leave balances').getByRole('button', { name: /^(Muuta saldoa|Change balance)$/ }).count()),
          'A supervisor is offered to change the balance');

        // What a colleague sees of the person while the absence and the balance are there.
        await employee.visit(url);
        await employee.see(own.getByRole('heading', { level: 1, name: mark }), 'the page of the colleague');
        await employee.see(card(own, 'Tiedot|Details'), 'the details of the colleague');
        const text = await own.locator('main').innerText();
        check(!/Poissaolo|Absence|saldo|balance|Työsuh|Employment|Henkilönumero|Employee number/i.test(text),
          `An employee sees more of a colleague than the contact details: ${text.replace(/\s+/g, ' ')}`);
        await employee.step('A colleague sees no absences, balances, employment or employee number');

        await absence.getByRole('button', { name: cancel }).click();
        // The browser stops an empty field, so the app gets a space.
        await field(absence, 'Syy|Reason').fill(' ');
        await absence.getByRole('button', { name: cancel }).click();
        await supervisor.see(absences.getByText(/^(Kerro henkilölle syy|Tell the person why)\.$/), 'the notice that a reason is needed');
        await field(absence, 'Syy|Reason').fill('Moved to another week');
        await absence.getByRole('button', { name: cancel }).click();
        await supervisor.see(absence.filter({ hasText: /Peruttu|Cancelled/ }).filter({ hasText: 'Moved to another week' }),
          'the cancelled absence with its reason');
        await until(lead, () => left(lead), 10, 'The balance after the absence was cancelled');
        await supervisor.step('The supervisor added an absence from Thursday to Monday, which took 3 days of the balance, and cancelled it with a reason');

        // A request that is refused. About ten months ahead, as in the journey absence.
        const day = inDays(280 + Math.floor(Math.random() * 60));
        while ([0, 6].includes(day.getUTCDay())) day.setUTCDate(day.getUTCDate() + 1);
        await employee.open('staff', '/absences');
        await (await employee.see(employee.button(/^(Hae poissaoloa|Request absence)$/), 'the button to request an absence')).click();
        const form = own.getByRole('form', { name: /^(Hae poissaoloa|Request absence)$/ });
        await field(form, 'Ensimmäinen päivä|First day').fill(iso(day));
        // The request stays after the journey, so it is not of the journey's own type.
        const choice = field(form, 'Laji|Type');
        await choice.selectOption(await choice.locator('option').filter({ hasNotText: mark }).last().getAttribute('value'));
        await field(form, 'Lisätieto|Note').fill(mark);
        await form.getByRole('button', { name: /^(Lähetä hakemus|Send request)$/ }).click();
        await employee.see(sent.filter({ hasText: /Odottaa|Waiting|Pending/ }), 'the sent request');
        await own.goto(`${new URL(url).origin}/approvals`);
        await own.waitForURL((u) => u.pathname === '/absences', { timeout: 8000 }).catch(() => { throw new Failure('The approvals opened to an employee'); });
        await supervisor.open('staff', '/approvals');
        const request = lead.getByRole('region').filter({ hasText: mark });
        await (await supervisor.see(request.getByRole('button', { name: /^(Hylkää|Refuse)/ }), 'the request in the approvals')).click();
        const refuse = request.getByRole('button', { name: /^(Hylkää|Refuse)$/ });
        await refuse.click();
        await supervisor.see(request.locator('.field__error'), 'the notice that a reason is needed');
        await request.getByRole('textbox').fill('Too many away on that day');
        await refuse.click();
        await gone(request, 'The refused request is still waiting');
        await employee.visit(own.url());
        await employee.see(sent.filter({ hasText: /Hylätty|Refused/ }).filter({ hasText: /(Syy|Reason): Too many away on that day/ }),
          'the refusal with its reason');
        check(!(await sent.getByRole('button', { name: cancel }).count()), 'A refused request can be cancelled');
        await supervisor.step(`The request of the employee for ${iso(day)} was refused with a reason, which the employee sees`);

        // A team with people is not deleted.
        await removeTeam();
        await hr.see(page.getByText(/^(Tiimissä on henkilöitä|The team has people)/), 'the notice that the team is in use');
        await hr.see(team, 'the team in use');
        await hr.visit(url);
        check(!(await hr.button(/^(Poista pysyvästi|Delete for good)$/).count()), 'A person can be deleted before archiving');
        await hr.button(/^(Arkistoi|Archive)$/).click();
        await hr.see(page.getByText(/^(Henkilö on arkistoitu|This person is archived)\./), 'the archived person');
        await refused(supervisor, url, nothing, mark);
        await refused(employee, url, nothing, mark);
        await hr.step('HR archived the person, whom the others no longer see');
      }, async () => {
        // A request that was left waiting by a failure.
        const waiting = sent.getByRole('button', { name: cancel });
        if (new URL(own.url()).pathname === '/absences' && await waiting.count()) await waiting.click();
        if (url) {
          await hr.visit(url);
          const archive = hr.button(/^(Arkistoi|Archive)$/);
          const remove = hr.button(/^(Poista pysyvästi|Delete for good)$/);
          await hr.see(archive.or(remove), 'the button to archive or delete the person');
          if (await archive.count()) await archive.click();
          await remove.click();
          await page.waitForURL((u) => u.pathname === '/employees', { timeout: 8000 }).catch(() => { throw new Failure('The person was not deleted'); });
        }
        await removeTeam();
        if (await team.count()) await gone(team, 'The team was not deleted');
        await hr.open('staff', '/settings');
        await hr.see(types.getByRole('listitem'), 'the types of absence');
        if (await type.count()) await type.getByRole('button', { name: /^(Poista|Delete)/ }).click();
        if (await type.count()) await gone(type, 'The type of absence was not deleted');
      }, `The person, the team or the type of absence "${mark}" is left in Staff Manager: archive the person and delete them there`);
      await refused(hr, url, nothing, mark);
      await hr.step('HR deleted the person, the team and the type of absence. '
        + `The refused request "${mark}" stays among the employee's absences: nobody can remove it`);
    },
  },

  newcomer: {
    who: ['hr', 'supervisor', 'employee', 'admin'],
    writes: true,
    async run({ hr, supervisor, employee, admin }) {
      const { page } = hr;
      const { page: lead } = supervisor;
      const own = employee.page;
      const mark = newMark('n');
      const [boss, me] = await Promise.all([whoIs(supervisor), whoIs(employee)]);
      await Promise.all([hr.open('onboarding', '/account'), supervisor.open('onboarding', '/'), employee.open('onboarding', '/')]);
      check(!(await own.getByRole('link', { name: /^(Suunnitelmat|Plans|Pohjat|Templates)$/ }).count()), 'An employee is offered the plans or the templates');
      const hrName = await page.locator('main input[name=name]').inputValue();

      // The first day is far enough for the tasks not to be late, and not always the same.
      const start = inDays(30 + Math.floor(Math.random() * 40));
      await hr.open('onboarding', '/plans');
      await (await hr.see(page.getByRole('link', { name: /(Uusi suunnitelma|New plan)$/ }), 'the link to a new plan')).click();
      await page.locator('[name=employee_name]').fill(mark);
      await page.locator('[name=job_title]').fill('Painter');
      await page.locator('[name=start_date]').fill(iso(start));
      await page.locator('[name=supervisor_id]').selectOption({ label: boss.name });
      await page.locator('[name=welcome_message]').fill(`Welcome ${mark}`);
      const template = page.locator('label').filter({ has: page.locator('input[name="templates[]"]') })
        .filter({ hasText: /Ensimmäinen työpäivä|First working day/ });
      await (await hr.see(template, 'the template of the first working day (is the example data there?)')).getByRole('checkbox').check();
      const tasks = Number((await template.innerText()).match(/(\d+) (tehtävää|tasks)/)?.[1]);
      await send(hr, hr.button(/^(Luo suunnitelma|Create plan)$/));
      check(/\/plans\/\d+$/.test(new URL(page.url()).pathname), 'The plan was not made');
      const url = page.url();
      const { pathname: path } = new URL(url);
      let documentUrl = null;
      const bookings = lead.locator('[data-workspace-bookings] li');
      const cancelDesk = bookings.getByRole('button', { name: /^(Peru|Cancel)\b/ });
      await tidily(all({ hr, supervisor, employee, admin }), async () => {
        check(await page.locator('li.task-item').count() === tasks, `The template has ${tasks} tasks and the plan ${await page.locator('li.task-item').count()}`);
        check(await planProgress(page) === `0/${tasks}`, `A new plan tells ${await planProgress(page)}`);
        const keys = /^(Vastaanota avaimet ja kulkukortti|Collect the keys and access card)$/;
        await hr.see(planTask(page, keys).getByText(shownDay(start)), 'the task of the first day with its date');
        await hr.step(`HR made a plan of ${tasks} tasks from a template, with the days counted from the first day`);

        // The plan is not the employee's before it has the account.
        const response = await own.goto(url);
        check(response.status() === 403 || response.status() === 404, `The plan of another person answered ${response.status()} to an employee`);
        await hr.visit(`${url}/edit`);
        const accounts = page.locator('[name=employee_user_id]');
        await accounts.selectOption(await accounts.locator('option').filter({ hasText: me.email }).getAttribute('value'));
        await send(hr, hr.button(/^(Tallenna|Save)$/));
        await employee.visit(url);
        await employee.see(own.getByText(`Welcome ${mark}`), 'the welcome message');
        const offered = await own.getByRole('button', { name: markDone }).count();
        check(offered === 2, `The employee can mark ${offered} tasks done, and 2 are the employee's own`);
        const changes = own.locator('main').getByRole('link', { name: /^(Muokkaa|Edit)/ }).or(own.locator('[data-add-document], #workspace'));
        check(!(await changes.count()), 'The employee can change the plan');
        await employee.step("The employee saw the plan only after HR had added the employee's account to it, and can only do the own tasks");

        // HR takes one task, which the employee is to confirm, and does it on the page of own tasks.
        const buddy = /^(Nimeä työkaveri, joka auttaa ensimmäisinä viikkoina|Name a work buddy for the first weeks)$/;
        await hr.visit(url);
        await planTask(page, buddy).getByRole('link', { name: /^(Muokkaa|Edit)/ }).click();
        await page.locator('[name=responsible]').selectOption('user');
        const responsible = page.locator('[name=responsible_user_id]');
        await responsible.selectOption(await responsible.locator('option').filter({ hasText: hrName }).first().getAttribute('value'));
        await page.locator('[name=requires_confirmation]').check();
        await send(hr, hr.button(/^(Tallenna|Save)$/));
        await hr.open('onboarding', '/my-tasks');
        const mine = planTask(page, buddy).filter({ hasText: mark });
        const withNote = mine.locator('summary').filter({ hasText: /^(Merkitse tehdyksi huomautuksen kanssa|Mark done with a note)$/ });
        await (await hr.see(withNote, 'the task among the own tasks')).click();
        await mine.getByRole('textbox').fill(`${mark} note`);
        await send(hr, mine.getByRole('button', { name: /^(Merkitse tehdyksi|Mark done)$/ }));
        check(!(await mine.count()), 'The done task is still open among the own tasks');

        // The supervisor does another, and the employee the own ones and the confirmation.
        const team = /^(Esittele tiimi ja työkaveri|Introduce the team and the work buddy)$/;
        await supervisor.visit(url);
        await supervisor.see(planTask(lead, buddy).getByText(`${mark} note`), 'the note of HR');
        await send(supervisor, planTask(lead, team).getByRole('button', { name: markDone }));
        check(await planProgress(lead) === `1/${tasks}`, `With one task done and one that waits for the confirmation the plan tells ${await planProgress(lead)}`);
        await supervisor.see(lead.getByText(/1 (odottaa vahvistusta|awaiting confirmation)$/), 'the count of tasks that wait for the confirmation');
        check(!(await planTask(lead, buddy).getByRole('button', { name: /^(Vahvista|Confirm)$/ }).count()),
          'The supervisor can confirm for an employee who has an account');
        await employee.visit(url);
        await send(employee, planTask(own, buddy).getByRole('button', { name: /^(Vahvista|Confirm)$/ }));
        check(await planProgress(own) === `2/${tasks}`, `After the confirmation the plan tells ${await planProgress(own)}`);
        const guide = /^(Lue ensimmäisen päivän opas|Read the first-day guide)$/;
        for (const task of [keys, guide]) await send(employee, planTask(own, task).getByRole('button', { name: markDone }));
        check(await planProgress(own) === `4/${tasks}`, `After four tasks the plan tells ${await planProgress(own)}`);
        await supervisor.visit(url);
        await send(supervisor, planTask(lead, team).getByRole('button', { name: /^(Avaa uudelleen|Reopen)$/ }));
        check(await planProgress(lead) === `3/${tasks}`, `After a task was reopened the plan tells ${await planProgress(lead)}`);
        await supervisor.step('HR, the supervisor and the employee did their tasks, the employee confirmed the one of HR, and one task was reopened');

        // A desk for the first two days, and the same days again.
        for (const wanted of [/(Varattu Tilavarauksesta|Booked in Office Booking):/, /(Varattu jo aiemmin|Already booked earlier):/]) {
          const workspace = lead.locator('#workspace');
          await workspace.locator('[name=workspace_type][value=desk]').check();
          await workspace.locator('#workspace-from').fill(iso(start));
          await workspace.locator('#workspace-days').fill('2');
          await send(supervisor, workspace.getByRole('button', { name: /^(Näytä vapaat|Show free)$/ }));
          const free = workspace.locator('#workspace-results');
          await supervisor.see(free.locator('[name=resource]'), 'a free desk in Office Booking');
          const days = await free.locator('input[name="dates[]"]').count();
          await send(supervisor, free.getByRole('button', { name: /^(Varaa näiksi päiviksi|Book for these days)$/ }));
          const outcome = lead.locator('#workspace-result .alert');
          await supervisor.see(outcome.filter({ hasText: wanted }), `the result ${wanted}`);
          check(await outcome.count() === 1 && await outcome.getByRole('listitem').count() === days,
            `For ${days} days Office Booking answered: ${(await outcome.allInnerTexts()).join(' ')}`);
          check(await cancelDesk.count() === days, `The plan shows ${await cancelDesk.count()} bookings for ${days} days`);
        }
        const booking = await supervisor.newTab(bookings.getByRole('link').first());
        await supervisor.arrived(await supervisor.app('booking'), null, booking);
        await supervisor.see(booking.getByText(new RegExp(escape(mark))), 'the booking in Office Booking');
        while (await cancelDesk.count()) {
          const before = await cancelDesk.count();
          await send(supervisor, cancelDesk.first());
          check(await cancelDesk.count() === before - 1, `A booking was not cancelled: ${await lead.locator('#workspace-result').innerText()}`);
        }
        await supervisor.settle(booking);
        await booking.reload();
        await supervisor.see(booking.getByText(/^\W*(Peruttu|Cancelled)\b/), 'the booking as cancelled in Office Booking');
        await booking.close();
        await supervisor.step('A desk was booked in Office Booking, only once for each day, and given up');

        // A document to keep valid. The button is pressed twice, as people do.
        await hr.visit(url);
        await send(hr, page.locator('[data-add-document]'));
        const documents = page.locator('#documents');
        await documents.locator('[name=title]').fill(mark);
        await documents.locator('[name=target]').first().check();
        await documents.locator('[name=expiry_date]').fill(iso(inDays(500)));
        await documents.getByRole('button', { name: /^(Lisää asiakirja|Add the document)$/ }).dblclick();
        const added = documents.locator('[data-plan-document]').filter({ hasText: mark });
        await hr.see(added, 'the document in the plan');
        await hr.settle();
        check(await added.count() === 1, `The plan has the document ${await added.count()} times`);
        documentUrl = await added.getByRole('link').first().getAttribute('href');
        await hr.see(added.getByText(shownDay(inDays(500))), 'the day when the document expires');
        const tracked = await hr.newTab(added.getByRole('link').first());
        await hr.arrived(new URL(documentUrl).origin, null, tracked);
        await hr.see(tracked.getByRole('heading', { level: 1 }).filter({ hasText: mark }), 'the document in Document Expiry Tracker');
        await tracked.goto(`${new URL(documentUrl).origin}/documents?q=${encodeURIComponent(mark)}`);
        const rows = tracked.locator('main').getByRole('link', { name: mark });
        await hr.see(rows, 'the document in the list of Document Expiry Tracker');
        check(await rows.count() === 1, `Document Expiry Tracker has the document ${await rows.count()} times`);
        await tracked.close();
        await send(hr, added.getByRole('button', { name: /^(Poista|Remove)/ }));
        check(!(await added.count()), 'The document was not removed from the plan');
        await hr.step('A document was sent to Document Expiry Tracker once, although the button was pressed twice, and removed from the plan');

        await supervisor.visit(url);
        check(!(await supervisor.button(/^(Poista pysyvästi|Delete permanently)$/).count()), 'A supervisor is offered to delete the plan for good');
      }, async () => {
        await supervisor.open('onboarding', path);
        while (await cancelDesk.count()) await send(supervisor, cancelDesk.first());
        if (documentUrl) {
          await admin.open('documents', new URL(documentUrl).pathname);
          await send(admin, admin.page.locator('form[action$="/delete"] button'));
          const response = await admin.page.goto(documentUrl);
          check(response.status() === 404, `The deleted document answered ${response.status()}`);
        }
        await hr.open('onboarding', path);
        await send(hr, hr.button(/^(Poista pysyvästi|Delete permanently)$/));
        const response = await page.goto(url);
        check(response.status() === 404, `The deleted plan answered ${response.status()}`);
      }, `The plan "${mark}", its document or a booked desk is left: delete them in Employee Onboarding, Document Expiry Tracker and Office Booking`);
      await hr.step('HR deleted the plan and the administrator the document. The cancelled bookings stay in Office Booking');
    },
  },

  week: {
    who: ['supervisor', 'employee', 'admin'],
    writes: true,
    async run({ supervisor, employee, admin }) {
      const { page } = supervisor;
      const own = employee.page;
      const mark = newMark('w');
      const alert = (at) => at.locator('.alert-error');
      const status = async (at) => ({ 'badge-ok': 'approved', 'badge-brand': 'submitted', 'badge-warn': 'returned' })[
        (await at.locator('#week-status').getAttribute('class')).split(' ')[1]] ?? 'open';
      const becomes = (at, wanted) => until(at, () => status(at), wanted, 'The status of the week');
      const total = (at, wanted) => until(at, () => at.locator('#week-total').innerText(), wanted, 'The hours of the week');
      const submit = /^(Lähetä hyväksyttäväksi|Submit for approval)$/;
      const changed = /^(Tiedot muuttuivat sillä välin|This was changed in the meantime)\./;
      const [boss, me] = await Promise.all([whoIs(supervisor), whoIs(employee)]);
      const url = await newProject(supervisor, mark, {
        planned: 10, rate: 80, billable: true, customer: (card) => field(card, 'Nimi|Name').fill(`${mark} Oy`),
      });
      const { pathname: path } = new URL(url);
      let week = null;
      let weekUrl = null;

      // The hours of the project as Project Management tells them.
      const hours = async (person) => {
        await person.open('projects', path);
        const at = card(person.page, 'Tunnit|Hours');
        await person.see(at.getByText(/^(Toteutunut|Actual)$/), 'the hours of Timesheet in Project Management');
        const names = ['Toteutunut|Actual', 'Niistä hyväksytty|Approved of them', 'Niistä laskutettavia|Billable of them'];
        return (await Promise.all(names.map((name) => fact(at, name)))).map(figure).join(' ');
      };
      // What Invoicing offers of the project for the week.
      const billable = async (wanted) => {
        await supervisor.open('invoices', '/invoices/new');
        await page.locator('#m-find').fill(mark);
        await page.locator('#m-search').click();
        await (await supervisor.see(page.locator('#m-found').getByRole('button', { name: mark }), 'the project in Invoicing')).click();
        await page.locator('#add-hours').click();
        await page.locator('#h-from').fill(iso(week.monday));
        await page.locator('#h-to').fill(iso(new Date(week.monday.getTime() + 6 * DAY)));
        await page.locator('#h-search').click();
        const rows = page.locator('#h-found tbody tr');
        await supervisor.see(rows.or(page.locator('[role=status] .hint').filter({ hasText: /hyväksyttyjä|approved/i })), 'the answer of Timesheet in Invoicing');
        check(await rows.count() === wanted, `Invoicing offers ${await rows.count()} entries of the project, expected ${wanted}`);
        return rows.first();
      };

      await tidily(all({ supervisor, employee, admin }), async () => {
        await Promise.all([employee.open('timesheet', '/'), supervisor.open('timesheet', '/')]);
        const offered = await takeIntoTimesheet(admin, mark);
        check(offered.customer === `${mark} Oy` && offered.billable,
          `Timesheet took the project with the customer "${offered.customer}" and billable ${offered.billable}`);
        await setTeam(admin, me.name, boss.name, true);
        await admin.step('The administrator took the project into Timesheet, and put the employee in a team of the supervisor');

        // An empty week from three to ten months ago: the example data and the other journeys use the latest weeks.
        const first = Math.floor(Math.random() * 30);
        for (let i = 0; i < 30 && !week; i++) {
          const candidate = isoWeek(inDays(-7 * (14 + ((first + i) % 30))));
          await employee.open('timesheet', `/week/${candidate.id}`);
          await employee.see(own.locator('#week-total'), 'the week');
          if (await status(own) === 'open' && await own.locator('#week-total').innerText() === '0:00') week = candidate;
        }
        check(week, 'The employee has no empty week from three to ten months ago');
        const row = own.locator('table.entries tr').filter({ hasText: mark });
        const save = employee.button(/^(Tallenna|Save)$/);
        await own.locator('#e-date').selectOption(iso(new Date(week.monday.getTime() + DAY)));
        const project = own.locator('#e-project');
        await project.selectOption(await project.locator('option').filter({ hasText: mark }).getAttribute('value'));
        await until(own, () => own.locator('#e-billable').isChecked(), true, 'The hours of a billable project are billable');
        await own.locator('#e-text').fill(mark);
        await own.locator('#e-duration').fill('much');
        await save.click();
        await employee.see(alert(own).getByText(/^(Kirjoita kesto muodossa|Write the duration as)/), 'the notice of a wrong duration');
        await own.locator('#e-duration').fill('2:30');
        await save.click();
        await employee.see(row.filter({ hasText: '2:30' }), 'the entry of 2:30');
        await total(own, '2:30');

        // The week is sent from two open pages.
        const older = await olderPage(employee, own.url());
        await older.getByRole('button', { name: submit }).click({ trial: true });
        await employee.button(submit).click();
        await becomes(own, 'submitted');
        check(!(await row.getByRole('button').count()), 'The entries of a submitted week can be changed');
        await older.getByRole('button', { name: submit }).click();
        await employee.see(alert(older).getByText(changed), 'the notice that the week has changed in the meantime');
        await older.close();
        await employee.step(`The employee recorded 2:30 in the week ${week.id} and sent it, only once from two open pages`);

        // The supervisor returns it, with a reason.
        await own.goto(`${new URL(own.url()).origin}/approvals`);
        await employee.see(own.getByRole('heading', { level: 1, name: /^(Ei pääsyä|No access)$/ }), 'the refusal of the approvals to an employee');
        await supervisor.open('timesheet', '/approvals');
        const waiting = page.locator('tbody tr').filter({ has: page.locator(`a[href$="/${week.id}"]`) }).filter({ hasText: me.name });
        await supervisor.see(waiting, 'the week in the approvals of the supervisor');
        check((await waiting.locator('td.num').allInnerTexts()).join(' ') === '2:30 2:30',
          `The approvals tell ${(await waiting.innerText()).replace(/\s+/g, ' ')}`);
        weekUrl = new URL(await waiting.getByRole('link').getAttribute('href'), page.url()).href;
        const stale = await olderPage(supervisor, weekUrl);
        await stale.getByRole('button', { name: /^(Hyväksy|Approve)$/ }).click({ trial: true });
        await supervisor.visit(weekUrl);
        const give = supervisor.button(/^(Palauta korjattavaksi|Return for correction)$/);
        await give.click();
        await supervisor.see(alert(page).getByText(/^(Kirjoita viestiin syy|Write the reason in the message)\.$/), 'the notice that a reason is needed');
        check(await status(page) === 'submitted', 'The week was returned without a reason');
        await page.locator('#w-note').fill(`${mark}: half an hour is missing`);
        await give.click();
        await becomes(page, 'returned');
        await stale.getByRole('button', { name: /^(Hyväksy|Approve)$/ }).click();
        await supervisor.see(alert(stale).getByText(changed), 'the notice that the week has changed in the meantime');
        await stale.close();
        await supervisor.step('The supervisor returned it with a reason, and an older open page could not approve it');

        await employee.open('timesheet', `/week/${week.id}`);
        check(await status(own) === 'returned', `The returned week is ${await status(own)} to the employee`);
        await employee.see(own.locator('.alert-warn').getByText(`${mark}: half an hour is missing`), 'the reason of the supervisor');
        await row.getByRole('button', { name: /^(Muokkaa|Edit)$/ }).click();
        await until(own, () => own.locator('#e-text').inputValue(), mark, 'The entry in the form');
        await own.locator('#e-duration').fill('3:00');
        await save.click();
        await total(own, '3:00');
        await employee.button(submit).click();
        await becomes(own, 'submitted');
        const [before] = await Promise.all([hours(admin), billable(0)]);
        check(before === '3 0 3', `Project Management tells the hours ${before} (actual, approved, billable) before the approval`);
        await employee.step('The employee corrected it to 3:00 and sent it again. Invoicing does not offer it yet');

        await supervisor.visit(weekUrl);
        await supervisor.button(/^(Hyväksy|Approve)$/).click();
        await becomes(page, 'approved');
        await employee.visit(own.url());
        check(await status(own) === 'approved' && !(await save.count()), 'The employee can change the approved week');
        const sums = await Promise.all([hours(admin), hours(supervisor)]);
        check(sums.every((s) => s === '3 3 3'),
          `Project Management tells the hours ${sums.join(' and ')} (actual, approved, billable) to the administrator and to the supervisor`);
        const left = figure(await fact(card(admin.page, 'Tunnit|Hours'), 'Suunnitellusta jäljellä|Left of the plan'));
        check(left === 7, `Of the 10 planned hours there are ${left} left after 3`);
        await supervisor.step('The supervisor approved it, and Project Management shows 3 hours of the 10 planned');

        const entry = await billable(1);
        const told = (await entry.innerText()).replace(/\s+/g, ' ');
        check(told.includes(mark) && told.includes(me.name) && / 3 h$/.test(told.trim()), `Invoicing offers the entry as ${told}`);
        await entry.getByRole('checkbox').check();
        check(figure(await page.locator('#h-rate').inputValue()) === 80,
          `Invoicing offers the hours for ${await page.locator('#h-rate').inputValue()}, the project has 80`);
        await page.locator('#h-add').click();
        await until(page, async () => figure(await page.locator('#r-quantity-0').inputValue()), 3, 'The hours on the row of the invoice');
        const net = amount(await page.locator('.total-row td').first().innerText());
        check(net === 240, `Three hours at 80 are ${net} on the invoice`);
        await supervisor.step('Invoicing offers the 3 hours at the rate of the project: 240 without VAT. The invoice was not saved');
      }, async () => {
        if (week) {
          const again = () => employee.open('timesheet', `/week/${week.id}`);
          await again();
          if (await status(own) === 'approved') {
            await supervisor.open('timesheet', new URL(weekUrl).pathname);
            await page.locator('#w-note').fill(mark);
            await supervisor.button(/^(Avaa uudelleen|Reopen)$/).click();
            await becomes(page, 'returned');
            await again();
          }
          if (await status(own) === 'submitted') {
            await employee.button(/^(Peru lähetys|Withdraw)$/).click();
            await becomes(own, 'open');
          }
          const row = own.locator('table.entries tr').filter({ hasText: mark });
          if (await row.count()) {
            await row.getByRole('button', { name: /^(Poista|Delete)$/ }).click();
            await gone(row, 'The entry was not deleted');
          }
          // A returned week waits for the employee. Sending and withdrawing it leaves it open, as it was.
          if (await status(own) === 'returned') {
            await employee.button(submit).click();
            await becomes(own, 'submitted');
            await employee.button(/^(Peru lähetys|Withdraw)$/).click();
            await becomes(own, 'open');
          }
          await total(own, '0:00');
        }
        await setTeam(admin, me.name, boss.name, false);
        await closeInTimesheet(admin, mark);
        await deleteProject(admin, path);
      }, `The hours, the team "Journey" or the project "${mark}" is left: see the week ${week?.id} in Timesheet, and delete the project in Project Management`);
      await admin.step(`The entry and the project were deleted. In Timesheet the project "${mark}" and the team "Journey" stay out of use, `
        + `and the steps of the week ${week.id} in its history`);
    },
  },

  // An absence of Staff Manager beside the week of Timesheet: only the days, and never as hours.
  away: {
    who: ['supervisor', 'employee', 'admin'],
    writes: true,
    // The journey week uses the same team, and one of them would take it out of use while the other still needs it.
    alone: true,
    async run({ supervisor, employee, admin }) {
      const { page } = supervisor;
      const own = employee.page;
      const mark = newMark('a');
      const none = /^(Viikolla ei ole hyväksyttyjä poissaoloja|No approved absences this week)\.$/;
      const cancel = /^(Peru poissaolo|Cancel the absence)$/;
      const part = (at) => at.locator('#week-absences');
      const days = (at) => part(at).getByRole('listitem');
      const total = (at, wanted) => until(at, () => at.locator('#week-total').innerText(), wanted, 'The hours of the week');
      // The absences come after the week, so the answer of Staff Manager is waited for.
      const answered = (person) => person.see(person.page.locator('#week-absences:not([aria-busy])'), 'the absences of the week');
      // A day as the list shows it: "ma 7.12." or "Mon 7 Dec".
      const short = (date) => `${date.getUTCDate()}(\\.${date.getUTCMonth() + 1}\\.|\\s${date.toLocaleDateString('en-GB', { month: 'short', timeZone: 'UTC' }).slice(0, 3)})`;
      const [boss, me] = await Promise.all([whoIs(supervisor), whoIs(employee)]);
      let week = null;
      let weekPath = null;
      let requested = false;
      const mine = () => employee.open('timesheet', `/week/${week.id}`);
      const absence = own.getByRole('listitem').filter({ hasText: mark });
      const inStaff = card(page, 'Poissaolot|Absences').getByRole('listitem').filter({ hasText: mark });

      await tidily(all({ supervisor, employee, admin }), async () => {
        await setTeam(admin, me.name, boss.name, true);
        await admin.open('timesheet', '/admin/users');
        const row = admin.page.locator('tbody tr').filter({ has: admin.page.getByRole('cell', { name: me.email, exact: true }) });
        const link = await (await admin.see(row.locator('a[href$="/personal-data.json"]'), 'the employee among the users of Timesheet')).getAttribute('href');

        // An empty week from three to ten months ago, as in the journey week.
        const first = Math.floor(Math.random() * 30);
        for (let i = 0; i < 30 && !week; i++) {
          const candidate = isoWeek(inDays(-7 * (14 + ((first + i) % 30))));
          await employee.open('timesheet', `/week/${candidate.id}`);
          await employee.see(own.locator('#week-total'), 'the week');
          const open = (await own.locator('#week-status').getAttribute('class')).split(' ').every((c) => !['badge-ok', 'badge-brand', 'badge-warn'].includes(c));
          if (!open || await own.locator('#week-total').innerText() !== '0:00') continue;
          await answered(employee);
          check(!(await own.locator('#absences-unknown').count()), `The absences are not known: ${await part(own).innerText()}`);
          if (await part(own).getByText(none).count()) week = candidate;
        }
        check(week, 'The employee has no empty week without absences from three to ten months ago');
        weekPath = `${link.replace(/personal-data\.json$/, '')}${week.id}`;
        const [tuesday, wednesday] = [1, 2].map((n) => new Date(week.monday.getTime() + n * DAY));
        await employee.step(`The week ${week.id} of the employee is empty, and Timesheet says that it has no approved absences`);

        await employee.open('staff', '/absences');
        await (await employee.see(employee.button(/^(Hae poissaoloa|Request absence)$/), 'the button to request an absence')).click();
        const form = own.getByRole('form', { name: /^(Hae poissaoloa|Request absence)$/ });
        await field(form, 'Ensimmäinen päivä|First day').fill(iso(tuesday));
        await field(form, 'Viimeinen päivä|Last day').fill(iso(wednesday));
        // The last type is a free day that does not use the holiday balance.
        const choice = field(form, 'Laji|Type');
        const last = choice.locator('option').last();
        const type = (await last.innerText()).trim();
        await choice.selectOption(await last.getAttribute('value'));
        await field(form, 'Lisätieto|Note').fill(mark);
        await form.getByRole('button', { name: /^(Lähetä hakemus|Send request)$/ }).click();
        await employee.see(absence.filter({ hasText: /Odottaa|Waiting|Pending/ }), 'the sent request');
        requested = true;

        // A request is not an absence yet.
        await mine();
        await answered(employee);
        check(await part(own).getByText(none).count() && !(await days(own).count()), `A request that waits shows in the week: ${await part(own).innerText()}`);
        await employee.step(`The employee requested ${iso(tuesday)} and the day after in Staff Manager. The week does not show the request while it waits`);

        await supervisor.open('staff', '/approvals');
        const request = page.getByRole('region').filter({ hasText: mark });
        await (await supervisor.see(request.getByRole('button', { name: /^(Hyväksy|Approve)/ }), 'the request in the approvals')).click();
        await gone(request, 'The approved request is still waiting');

        // The same days to the employee and to the supervisor, and nothing else of the absence.
        const both = new RegExp(`${short(tuesday)}.*${short(wednesday)}`);
        const shows = async (person) => {
          await answered(person);
          const at = person.page;
          check(await days(at).count() === 1 && both.test(await days(at).innerText()), `The week shows the absence as ${await part(at).innerText()}`);
          const text = await at.locator('main').innerText();
          check(!text.includes(mark) && !(await part(at).innerText()).includes(type), 'The week of Timesheet tells the type or the note of the absence');
        };
        await mine();
        await shows(employee);
        await total(own, '0:00');
        await supervisor.open('timesheet', weekPath);
        await shows(supervisor);
        await total(page, '0:00');
        await admin.open('timesheet', weekPath);
        await shows(admin);
        await supervisor.step('The supervisor approved it. The week shows the days to the employee, the supervisor and the administrator, without the type or the note, and it has no hours');

        // The link leads to the absence in Staff Manager.
        const target = await days(own).getByRole('link').getAttribute('href');
        await employee.visit(target);
        await employee.see(absence.filter({ hasText: /Hyväksytty|Approved/ }), 'the absence in Staff Manager, from the link of the week');
        await employee.step('The link of the days opens the absence in Staff Manager');

        // Hours on a day of absence are told, and counted as they are.
        await mine();
        await employee.see(own.locator('#e-date'), 'the form for an entry');
        await own.locator('#e-date').selectOption(iso(tuesday));
        await own.locator('#e-duration').fill('1:15');
        await own.locator('#e-text').fill(mark);
        await employee.button(/^(Tallenna|Save)$/).click();
        const told = own.locator('#absences-worked');
        await employee.see(told.filter({ hasText: new RegExp(short(tuesday)) }), 'the notice of hours on a day of absence');
        check(!new RegExp(short(wednesday)).test(await told.innerText()), `The notice names a day without hours: ${await told.innerText()}`);
        await employee.see(own.locator('.day-row').getByText(/^(Poissa|Away)$/), 'the mark of an absence on the day');
        await total(own, '1:15');
        await supervisor.visit(page.url());
        await supervisor.see(page.locator('#absences-worked').filter({ hasText: new RegExp(short(tuesday)) }), 'the notice to the supervisor');
        await total(page, '1:15');
        await employee.step('The employee recorded 1:15 on the first day of the absence. Both are told of it, and the week has 1:15 and not more');

        // A person who is not in Staff Manager is not told to have no absences.
        await admin.open('staff', '/');
        await admin.see(admin.page.getByRole('heading', { level: 1 }), 'the home page of Staff Manager');
        const listed = await admin.page.locator('main a[href^="/employees/"][href$="/edit"]').count() > 0;
        await admin.open('timesheet', `/week/${week.id}`);
        await answered(admin);
        const unknown = await admin.page.locator('#absences-unknown').count() > 0;
        check(unknown !== listed, `The administrator is ${listed ? '' : 'not '}a person of Staff Manager, and the own week tells: ${await part(admin.page).innerText()}`);
        await admin.step(listed ? 'The administrator is a person of Staff Manager and sees the own absences'
          : 'The administrator is not a person of Staff Manager, and the own week says that the absences are not known');

        // The employee cannot take back what has been, and the supervisor can with a reason.
        await employee.open('staff', '/absences');
        await employee.see(absence, 'the absence of the employee');
        check(!(await absence.getByRole('button', { name: cancel }).count()), 'The employee can cancel an absence that has been');
        await supervisor.open('staff', me.path);
        await (await supervisor.see(inStaff.getByRole('button', { name: cancel }), 'the button to cancel the absence')).click();
        await field(inStaff, 'Syy|Reason').fill('Was at work after all');
        await inStaff.getByRole('button', { name: cancel }).click();
        await supervisor.see(inStaff.filter({ hasText: /Peruttu|Cancelled/ }), 'the cancelled absence');
        await mine();
        await answered(employee);
        check(await part(own).getByText(none).count() && !(await own.locator('#absences-worked').count()), `The cancelled absence is still in the week: ${await part(own).innerText()}`);
        await total(own, '1:15');
        await supervisor.step('The supervisor cancelled the absence with a reason. The week shows no absence and keeps the hours');
      }, async () => {
        if (week) {
          await mine();
          await employee.see(own.locator('#week-total'), 'the week');
          const row = own.locator('table.entries tr').filter({ hasText: mark });
          if (await row.count()) {
            await row.getByRole('button', { name: /^(Poista|Delete)$/ }).click();
            await gone(row, 'The entry was not deleted');
          }
          await total(own, '0:00');
        }
        if (requested) {
          await supervisor.open('staff', me.path);
          await supervisor.see(inStaff, 'the absence of the journey');
          const left = inStaff.getByRole('button', { name: cancel });
          if (await left.count()) {
            await left.click();
            await field(inStaff, 'Syy|Reason').fill(mark);
            await left.click();
            await supervisor.see(inStaff.filter({ hasText: /Peruttu|Cancelled/ }), 'the cancelled absence');
          }
        }
        await setTeam(admin, me.name, boss.name, false);
      }, `The entry, the absence "${mark}" or the team "Journey" is left: see the week ${week?.id} in Timesheet and the absences in Staff Manager`);
      await admin.step('The entry was deleted and the team "Journey" is out of use. The cancelled absence stays in the history of Staff Manager');
    },
  },

  // A new person of Staff Manager gets an onboarding plan, one and not two.
  arrival: {
    who: ['hr', 'supervisor', 'employee'],
    writes: true,
    async run({ hr, supervisor, employee }) {
      const { page } = hr;
      const { page: lead } = supervisor;
      const mark = newMark('r');
      const other = `${mark} other`;
      const boss = await whoIs(supervisor);
      const start = inDays(20 + Math.floor(Math.random() * 60));
      const people = [];
      const plans = '/plans?status=all&q=';
      const rows = (at) => at.locator('tbody').getByRole('link', { name: new RegExp(`^${escape(mark)}$`) });
      const offered = (at, name) => at.locator('[data-newcomer]').filter({ has: at.getByText(new RegExp(`^${escape(name)}( ↗.*)?$`)) });
      const make = /^(Tee suunnitelma|Make a plan)/;
      const list = async (person) => {
        await person.open('onboarding', '/newcomers');
        await person.see(person.page.getByRole('heading', { level: 1, name: /^(Uudet työntekijät|New employees)$/ }), 'the new employees');
        check(!(await person.page.locator('#newcomers-unknown').count()), `The new employees are not known: ${await person.page.locator('main').innerText()}`);
      };
      const deletePlans = async () => {
        await hr.open('onboarding', `${plans}${encodeURIComponent(mark)}`);
        while (await rows(page).count()) {
          await hr.visit(new URL(await rows(page).first().getAttribute('href'), page.url()).href);
          await send(hr, hr.button(/^(Poista pysyvästi|Delete permanently)$/));
          await hr.open('onboarding', `${plans}${encodeURIComponent(mark)}`);
        }
      };

      await tidily(all({ hr, supervisor, employee }), async () => {
        // Two people in Staff Manager: one of the supervisor's own, and one without a supervisor.
        for (const name of [mark, other]) {
          await hr.open('staff', '/employees/new');
          await (await hr.see(field(page, 'Nimi|Name'), 'the form for a person')).fill(name);
          await field(page, 'Tehtävänimike|Job title').fill('Painter');
          if (name === mark) await field(page, 'Esihenkilö|Supervisor').selectOption({ label: boss.name });
          await hr.button(/^(Tallenna|Save)$/).click();
          await page.waitForURL(/\/employees\/\d+$/, { timeout: 12_000 }).catch(() => { throw new Failure('The person was not saved'); });
          people.push(page.url());
          if (name === mark) {
            await list(hr);
            check(!(await offered(page, mark).count()), 'A person without an employment is offered as a new employee');
            await hr.visit(people[0]);
          }
          const employments = card(page, 'Työsuhteet|Employments');
          await employments.getByRole('button', { name: /^(Lisää työsuhde|Add employment)$/ }).click();
          await field(employments, 'Alkamispäivä|Start date').fill(iso(start));
          await employments.getByRole('button', { name: /^(Tallenna|Save)$/ }).click();
          await hr.see(employments.getByRole('listitem').filter({ hasText: shownDay(start) }), 'the employment');
        }
        await hr.step(`HR added two people to Staff Manager, who start on ${iso(start)}. They are new employees only with an employment`);

        // Who sees whom.
        await employee.open('onboarding', '/');
        check(!(await employee.page.locator('a[href$="/newcomers"]').count()), 'An employee is offered the new employees');
        const answer = await employee.page.goto(`${new URL(employee.page.url()).origin}/newcomers`);
        check(answer.status() === 403, `The new employees answered ${answer.status()} to an employee`);
        await list(hr);
        check(await offered(page, mark).count() === 1 && await offered(page, other).count() === 1, 'HR does not see both new employees');
        await supervisor.open('onboarding', '/');
        await supervisor.see(lead.locator('[data-newcomers]:not([hidden])').getByText(/(ilman perehdytyssuunnitelmaa|onboarding plan)\.$/), 'the notice of the front page');
        await lead.locator('[data-newcomers] a').click();
        await supervisor.see(offered(lead, mark).filter({ hasText: shownDay(start) }).filter({ hasText: 'Painter' }), "the supervisor's own new employee");
        check(!(await offered(lead, other).count()), 'The supervisor sees a new employee of someone else');
        await supervisor.step('The front page of Employee Onboarding told the supervisor of a new employee. The supervisor sees the own one, HR both, and an employee none');

        // The same form on two pages. A mistake does not lose the person.
        const form = new URL(await offered(lead, mark).getByRole('link', { name: make }).getAttribute('href'), lead.url()).href;
        const older = await olderPage(supervisor, form);
        await offered(lead, mark).getByRole('link', { name: make }).click();
        const name = lead.locator('[name=employee_name]');
        await until(lead, () => name.inputValue(), mark, 'The name in the form for a plan');
        check(await lead.locator('[name=job_title]').inputValue() === 'Painter' && await lead.locator('[name=start_date]').inputValue() === iso(start),
          'The form does not have the job title and the first day');
        await name.fill('');
        await lead.locator('[name=team]').fill('Painting');
        const create = (at) => at.getByRole('button', { name: /^(Luo suunnitelma|Create plan)$/ });
        await send(supervisor, create(lead));
        await supervisor.see(lead.locator('.field-error'), 'the notice that the name is missing');
        check(await lead.locator('[name=team]').inputValue() === 'Painting', 'What was typed is lost after a mistake');
        await name.fill(mark);
        const template = lead.locator('label').filter({ has: lead.locator('input[name="templates[]"]') }).filter({ hasText: /Ensimmäinen työpäivä|First working day/ });
        await (await supervisor.see(template, 'the template of the first working day (is the example data there?)')).getByRole('checkbox').check();
        await send(supervisor, create(lead));
        check(/\/plans\/\d+$/.test(new URL(lead.url()).pathname), 'The plan was not made');
        const plan = lead.url();
        check(await lead.locator('li.task-item').count() > 0, 'The plan has no tasks of the template');
        await supervisor.step('The supervisor made a plan from a template, with the details of Staff Manager');

        // The second try, from the older page, from the address of the form and by HR.
        await Promise.all([older.waitForURL(/\/plans\/\d+$/, { timeout: 12_000 }).catch(() => { throw new Failure(`The second form stayed on ${older.url()}`); }), create(older).click()]);
        check(older.url() === plan, `The second form opened ${older.url()} and not the plan that there is`);
        await supervisor.see(older.getByText(/^(Henkilöllä on jo suunnitelma|This person already has a plan)/), 'the notice that there is a plan already');
        await older.close();
        await hr.visit(form);
        check(page.url() === plan, `The form opened ${page.url()} to HR and not the plan that there is`);
        await hr.open('onboarding', `${plans}${encodeURIComponent(mark)}`);
        check(await rows(page).count() === 1, `The person has ${await rows(page).count()} plans`);
        await list(hr);
        check(!(await offered(page, mark).getByRole('link', { name: make }).count()), 'A person with a plan is still offered for a plan');
        await hr.see(offered(page, mark).getByRole('link', { name: /^(Avaa suunnitelma|Open the plan)/ }), 'the link to the plan');
        const staff = await supervisor.newTab(lead.locator(`a[href="${people[0]}"]`));
        await supervisor.arrived(new URL(people[0]).origin, null, staff);
        await supervisor.see(staff.getByRole('heading', { level: 1, name: mark }), 'the person in Staff Manager, from the link of the plan');
        await staff.close();
        await hr.step('A second form, and HR, got the same plan. The person has one plan, which links to Staff Manager');

        // A plan that is deleted frees the person, and a plan made by hand is connected.
        await deletePlans();
        await supervisor.open('onboarding', '/plans/create');
        await lead.locator('[name=employee_name]').fill(mark);
        await lead.locator('[name=start_date]').fill(iso(start));
        await send(supervisor, create(lead));
        const byHand = lead.url();
        await list(supervisor);
        await supervisor.see(offered(lead, mark).getByRole('link', { name: make }), 'the person without a plan, after the plan was deleted');
        await send(supervisor, offered(lead, mark).getByRole('button', { name: /^(Suunnitelma on samasta henkilöstä|The plan of .* is of the same person)/ }));
        check(lead.url() === byHand, `Connecting opened ${lead.url()}`);
        await list(supervisor);
        check(!(await offered(lead, mark).getByRole('link', { name: make }).count()), 'The person is without a plan after the plan was connected');
        await supervisor.step('The deleted plan freed the person. A plan made by hand was connected to the person');

        // Someone who does not come is not a new employee, and the plan stays for a person to decide.
        await hr.visit(people[0]);
        await hr.button(/^(Arkistoi|Archive)$/).click();
        await hr.see(hr.button(/^(Poista pysyvästi|Delete for good)$/), 'the archived person');
        await list(supervisor);
        check(!(await offered(lead, mark).count()), 'An archived person is still a new employee');
        await supervisor.visit(byHand);
        await supervisor.see(lead.getByRole('heading', { level: 1, name: new RegExp(escape(mark)) }), 'the plan of the archived person');
        await hr.step('HR archived the person, who is no longer among the new employees. The plan stays');
      }, async () => {
        await deletePlans();
        for (const url of people) {
          await hr.visit(url);
          const archive = hr.button(/^(Arkistoi|Archive)$/);
          const remove = hr.button(/^(Poista pysyvästi|Delete for good)$/);
          await hr.see(archive.or(remove), 'the button to archive or delete the person');
          if (await archive.count()) await archive.click();
          await remove.click();
          await page.waitForURL((u) => u.pathname === '/employees', { timeout: 8000 }).catch(() => { throw new Failure('The person was not deleted'); });
        }
      }, `The plan of "${mark}" in Employee Onboarding, or the people "${mark}" and "${other}" in Staff Manager, are left: delete them there`);
      await hr.step('HR deleted the plan and both people');
    },
  },

  references: {
    who: ['admin', 'employee'],
    writes: true,
    async run({ admin, employee }) {
      const { page } = admin;
      const own = employee.page;
      const mark = newMark('r');
      const code = mark.split(' ')[1].toUpperCase();
      // A customer of the example data, with a contact person, an email address and a phone number.
      const wanted = 'Koivurinne';
      let customer = null;
      const secrets = ['98765', '43.21'];
      const url = await newProject(admin, mark, {
        budget: '98765',
        rate: '43,21',
        customer: async (card) => {
          await field(card, 'Etsi asiakas|Search for a customer').fill(wanted);
          const source = card.locator('section').filter({ has: page.getByRole('heading', { name: /^(Asiakkuudenhallinta|Customer Management)$/ }) });
          const found = source.locator('.lookup__item').filter({ hasText: wanted });
          await (await admin.see(found, `${wanted} in Customer Management (is the example data there?)`)).click();
          customer = await field(card, 'Nimi|Name').inputValue();
          for (const names of ['Yhteyshenkilö|Contact person', 'Sähköposti|Email', 'Puhelin|Phone', 'Y-tunnus|Business ID']) {
            const value = await field(card, names).inputValue();
            if (value) secrets.push(value);
          }
        },
      });
      const { pathname: path } = new URL(url);
      check(secrets.length > 3, `${customer} has no contact details that could be looked for in the files`);
      await tidily(all({ admin, employee }), async () => {
        // Customer Management.
        await admin.open('customers', '/customers');
        await send(admin, page.locator('main').getByRole('link', { name: /(Projektiviitetiedosto|Project reference file)$/ }));
        const save = admin.button(/^(Tallenna valitut|Save the chosen ones)$/);
        await send(admin, save);
        await admin.see(page.getByText(/^(Valitse vähintään yksi asiakas|Choose at least one customer)\.$/), 'the notice that nothing was chosen');
        await page.getByRole('checkbox', { name: customer, exact: true }).first().check();
        const ofCustomers = references(await download(page, save), 'customer-management', secrets);
        check(ofCustomers.customers.length === 1 && ofCustomers.customers[0].name === customer && !ofCustomers.projects.length,
          `One customer was chosen, and the file has ${ofCustomers.customers.map((c) => c.name).join(', ')}`);
        await admin.step(`The file of Customer Management has only ${customer} that was chosen`);

        // Project Management: the journey's project and one of the example data.
        await admin.open('projects', '/projects');
        await admin.button(/^(Viitetiedosto|Reference file)$/).click();
        const load = (n) => admin.button(new RegExp(`^(Lataa|Download) \\(${n}\\)$`));
        check(await load(0).isDisabled(), 'A reference file without projects can be downloaded');
        await page.getByRole('checkbox', { name: new RegExp(`^(Valitse|Choose) ${escape(mark)}$`) }).click();
        const example = page.locator('tr').filter({ hasText: 'DEMO-001' });
        await (await admin.see(example.getByRole('checkbox'), 'the first example project')).click();
        const ofProjects = references(await download(page, load(2)), 'project-management', secrets);
        const project = ofProjects.projects.find((p) => p.name === mark);
        check(ofProjects.projects.length === 2 && ofProjects.projects.some((p) => p.code === 'DEMO-001'),
          `Two projects were chosen, and the file has ${ofProjects.projects.map((p) => p.name).join(', ')}`);
        check(project.code === code && project.id === `project:${path.split('/').pop()}`, `The project ${code} is ${JSON.stringify(project)} in the file`);
        const [given] = ofCustomers.customers;
        check(project.customer?.app === given.app && project.customer.id === given.id,
          `The customer of the project is ${JSON.stringify(project.customer)}, and in the file of Customer Management ${given.app} ${given.id}`);
        await admin.step('The file of Project Management has the two chosen projects, with the same customer as in the file of Customer Management');

        // Timesheet: the same project has the same id there.
        await takeIntoTimesheet(admin, mark);
        await admin.open('timesheet', '/admin/references');
        const file = admin.button(/^(Lataa tiedosto|Download the file)$/);
        await send(admin, file);
        await admin.see(page.getByText(/^(Valitse vähintään yksi projekti tai asiakas|Choose at least one project or customer)\.$/),
          'the notice that nothing was chosen');
        await page.getByRole('checkbox', { name: mark }).check();
        const ofTimesheet = references(await download(page, file), 'timesheet', secrets);
        check(ofTimesheet.projects.length === 1, `One project was chosen, and the file has ${ofTimesheet.projects.length}`);
        const [same] = ofTimesheet.projects;
        check(same.app === project.app && same.id === project.id && same.code === code && same.name === mark && same.customer === null,
          `The project of Project Management, ${project.id}, is ${JSON.stringify(same)} in the file of Timesheet`);
        await admin.step('The file of Timesheet has the same project with the same id, so that Mileage Tracker knows them as one');

        // The others do not get the files of projects.
        await employee.open('projects', '/projects');
        await employee.see(own.getByRole('heading', { level: 1 }), 'the list of projects');
        check(!(await employee.button(/^(Viitetiedosto|Reference file)$/).count()), 'An employee is offered the reference file of the projects');
        await employee.open('timesheet', '/');
        const response = await own.goto(`${new URL(own.url()).origin}/admin/references`);
        check(response.status() === 403, `The reference file of Timesheet answered ${response.status()} to an employee`);
        await employee.see(own.getByRole('heading', { level: 1, name: /^(Ei pääsyä|No access)$/ }), 'the refusal to an employee');
        await employee.step('An employee is not offered the files of Project Management and Timesheet');
      }, async () => {
        await closeInTimesheet(admin, mark);
        await deleteProject(admin, path);
      }, `The project "${mark}" is left: delete it in Project Management and close it in Timesheet`);
      await admin.step(`The project was deleted. In Timesheet "${mark}" stays out of use`);
    },
  },
};
