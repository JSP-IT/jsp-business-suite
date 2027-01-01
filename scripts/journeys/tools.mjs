// What the journeys share: the checks, the tidying, and the records that several journeys make and remove.

export class Failure extends Error {}
export function check(ok, message) {
  if (!ok) throw new Failure(message);
}

export const escape = (s) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');

// Does the work and tidies up after it in any case. When both fail, the failure of the work is the one that is told.
export async function tidily(person, work, tidy, left) {
  try {
    await work();
  } catch (e) {
    // The picture is of what failed, not of the tidying after it.
    e.pictures = await person.pictures(`${person.journey.name}-failed`);
    await tidy().catch(() => person.note(left));
    throw e;
  }
  await tidy();
}

// An accepted quotation with one row of work. Returns its address.
export async function acceptedQuotation(person, title) {
  const { page } = person;
  await person.open('quotes', '/quotes/new');
  await page.waitForTimeout(1500);
  await page.locator('#title').fill(title);
  await page.locator('#customer').selectOption({ index: 1 });
  for (const [field, value] of [['desc', title], ['qty', '2'], ['unit', 'h'], ['cost', '40']]) await page.locator(`input[id$="-${field}"]`).first().fill(value);
  const status = page.locator('#status');
  await status.selectOption(await status.locator('option').filter({ hasText: /^(Hyväksytty|Accepted)$/ }).getAttribute('value'));
  await person.button(/^(Tallenna|Save)$/).click();
  await page.waitForURL(/\/quotes\/\d+/, { timeout: 12_000 }).catch(() => { throw new Failure('The quotation was not saved'); });
  return page.url();
}

export async function deleteQuotation(person, url) {
  const { page } = person;
  await person.open('quotes', new URL(url).pathname);
  await page.waitForTimeout(1500);
  const remove = person.button(/^(Poista|Delete)$/);
  await remove.first().click({ timeout: 6000 });
  // The question opens below the buttons, with a button of the same name.
  await remove.nth(1).click({ timeout: 6000 });
  await page.waitForURL((u) => !/\/quotes\/\d+/.test(u.pathname), { timeout: 8000 });
}

// Only an administrator deletes a project of Project Management, and only from the archive.
export async function deleteProject(admin, path) {
  await admin.open('projects', path);
  await (await admin.see(admin.button(/^(Arkistoi|Archive)$/), 'the button to archive the project')).click();
  await (await admin.see(admin.button(/^(Poista pysyvästi|Delete for good)$/), 'the button to delete the project')).click();
  await admin.page.waitForURL((u) => !/\/projects\/\d+/.test(u.pathname), { timeout: 8000 });
}

// Issues the draft on the page. Returns false when Invoicing says what is missing, such as the seller's own details.
export async function issueInvoice(person) {
  const { page } = person;
  await person.see(page.locator('#issue-button, #issue-problems'), 'the part that issues the invoice');
  if (await page.locator('#issue-problems').count()) {
    person.note(`The draft cannot be issued, so that part was left out: ${(await page.locator('#issue-problems').innerText()).replace(/\s*\n\s*/g, '; ')}`);
    return false;
  }
  await page.locator('#issue-button').click();
  await person.see(page.locator('#open-amount'), 'the issued invoice');
  return true;
}

// A draft is deleted. An issued invoice never is: it is credited in full, and its hours become free again.
export async function undoInvoice(person, path, issued) {
  const { page } = person;
  await person.open('invoices', issued ? `${path}/credit` : path);
  await page.waitForTimeout(1500);
  if (!issued) {
    await person.button(/^(Poista luonnos|Delete the draft)…$/).click({ timeout: 6000 });
    await person.button(/^(Poista luonnos|Delete the draft)$/).click({ timeout: 6000 });
    await page.waitForURL((u) => u.pathname !== path, { timeout: 8000 });
    return;
  }
  await page.locator('#credit-all').click();
  await page.locator('#c-reason').fill('Journey');
  if (await page.locator('#c-hours').count()) await page.locator('#c-hours').check();
  await person.button(/^(Tee hyvityslasku|Make the credit note)$/).click();
  await person.see(page.getByRole('heading', { level: 1, name: /^(Hyvityslasku|Credit note) \d/ }), 'the credit note');
}

// The money amounts of the apps are written in the person's language: 5 661,05 € or €5,661.05.
export function amount(text) {
  const digits = text.match(/\d[\d\s\u00a0\u202f.,]*[.,]\d{2}(?!\d)/)?.[0].replace(/\D/g, '');
  return digits ? Number(digits) / 100 : null;
}
