# The example company

The example data that an administrator adds from the dashboard is one invented company, the same in every app:
**Esimerkki Oy** (Example Ltd in English). It renovates, maintains and cleans offices and housing companies, and it has
an office, a warehouse and a small café at the same address.

Each app adds its own part, in the language of the person who adds it and with dates counted from that day. The apps do
not read this page or each other's example data: when example data changes in one app, keep to the names and figures here.

## People

Everyone is invented. Their address is `first.last@demo.invalid` without ä and ö, and nobody can sign in as them.
The person who adds the example data gets a part of the work in their own name.

| Person | Work | Team in Staff Manager |
| --- | --- | --- |
| Maija Virtanen | Finance manager | Office |
| Laura Hämäläinen | HR specialist | Office |
| Timo Korhonen | Office manager: premises and IT | Office |
| Juha Nieminen | Sales manager | Sales and customer service |
| Anna Mäkinen | Customer service manager | Sales and customer service |
| Noora Salminen | Customer service specialist | Sales and customer service |
| Veera Lahtinen | Customer service specialist, started three working days ago | Sales and customer service |
| Emilia Lehtonen | Sales coordinator, starts in four working days | Sales and customer service |
| Mikko Rantanen | Team lead of the installers | Installations |
| Oskari Heikkinen | Installer | Installations |
| Kerttu Laakso | Trainee | Installations |
| Sanna Koivisto | Shift supervisor of the warehouse and the café | Warehouse and café |
| Jari Salonen | Driver | Warehouse and café |
| Pekka Heinonen | Warehouse operative | Warehouse and café |
| Sofia Salo | Warehouse operative | Warehouse and café |
| Antti Laine | Warehouse operative, starts today | Warehouse and café |

## Rooms

Meeting rooms Saimaa (10 people), Päijänne (6) and Inari (4), a phone booth, desks B1–B6, a service van and a portable
projector.

## Customers

| Customer | Contact |
| --- | --- |
| Asunto Oy Koivurinne (Koivurinne Housing Company), Koivurinteentie 4, Espoo | Anna Laine |
| Tilitoimisto Numeropaja Oy (Numeropaja Accounting Ltd) | Mikko Heikkinen |
| Kahvila Pikkukuppi (Pikkukuppi Café) | Sari Koskinen |
| Hotelli Järvenhelmi (Hotel Järvenhelmi) | Timo Järvinen |
| Lakitoimisto Pykälä Oy (Pykälä Law Office Ltd) | Elina Lehtonen |
| Hammasklinikka Hymykuoppa Oy (Hymykuoppa Dental Clinic Ltd) | Petri Salminen |
| Kuntosali Voimala Oy (Voimala Gym Ltd) | Kaisa Mäkelä |
| Päiväkoti Satumetsä (Satumetsä Day Care Centre) | Jari Hämäläinen |

## Threads that go through several apps

**The club room renovation** (Kerhohuoneen remontti) for Koivurinne:

1. Quotation Calculator: the accepted quotation, 4,510.80 euros without VAT.
2. Contract Reminder: the draft made from it with the same sum. Work starts in two weeks.
3. Document Expiry Tracker: the liability insurance certificate the customer asks for.
4. Meeting Minutes: the steering group with Anna Laine and its action items.
5. Customer Management: Koivurinne with its contacts, notes and billing details.
6. Project Management: the project with its tasks, members and milestones.
7. Invoicing: the draft of an invoice for the first part of the work, the materials.

**The maintenance of Koivurinne** (Kiinteistön huoltosopimus): the contract in Contract Reminder, the hours in
Timesheet and the customer meeting about renewing it in Meeting Minutes.

**A newcomer, Antti Laine:** the onboarding in Employee Onboarding, his occupational safety card in Document Expiry
Tracker and his employment in Staff Manager.

**Oskari Heikkinen's leave** starts today in Staff Manager; his hours in Timesheet end yesterday.

## Links between the records

After adding the example data to every app, the dashboard tells the apps each other's addresses, so that for example the
draft in Contract Reminder opens the quotation it was made from. The keys are in the
[integration contract](integration.md#links-between-the-example-records). A name without a link comes from an app that is
not installed, or from a version older than the links. The records are examples also in this: the apps do not ask each
other how the linked record is doing, as they do with [real connections](app-connections.md).

The page's own example in Cashflow Planner, and the sample data that an app loads without the suite, are for trying one
app alone and have companies of their own.
