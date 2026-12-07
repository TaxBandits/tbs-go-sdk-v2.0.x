## Overview

A React 19 + TypeScript single-page app built with Vite. It is a ready-to-use dashboard for the TaxBandits API 2.0.0 and works with any backend in [`../backend`](../backend):

- 🏢 **Business (payer) management**: create, update, list, delete, activate/deactivate, DBAs
- 👥 **Recipient management**: address book with assign/unassign and DBA support
- 📄 **Form 1099-NEC / 1099-MISC**: multi-step create wizard, update, validate
- 📊 **Forms dashboard**: list, status, draft and final PDFs, transmit, delete, status log
- 📎 **Attachments**: upload, view and delete a summary PDF (max 2 MB) on a saved record
- 🔑 **TIN tokenization**: turn up to 100 plain TINs into tokens per request

---

## Getting started

### Prerequisites

- **Node.js** 18 or later
- **A running backend**. All API calls go to it (see the [root README](../README.md#quick-start)).

### 1. Install dependencies

```bash
cd frontend
npm install
```

### 2. Configure the environment

```bash
cp .env.example .env
```

Set `VITE_API_BASE_URL` to your backend's URL. The default, `http://localhost:8080`, is the Go backend. The Node, Python and .NET backends default to `http://localhost:5062`.

### 3. Run the dev server

```bash
npm run dev
```

The app starts at **<http://localhost:3000>** with hot reload.

### Other commands

| Command | Purpose |
| --- | --- |
| `npm run build` | Production build into `dist/` (deploy to any static host) |
| `npm run preview` | Serve the production build locally |
| `npm run lint` | Type-check (`tsc --noEmit`) |
| `npm run clean` | Remove `dist/` |

---

## Environment variables

Vite inlines `VITE_` variables at build time.

| Variable | Default | Description |
| --- | --- | --- |
| `VITE_API_BASE_URL` | `http://localhost:8080` | Base URL of the backend server |

> ⚠️ Never put secrets in frontend env variables. TaxBandits credentials belong only in the backend `.env`.

---

## Project structure

```
frontend/
├── src/
│   ├── api/
│   │   ├── client.ts                 # Axios instance (base URL, JSON, interceptors)
│   │   └── errors.ts                 # Error helpers
│   ├── services/
│   │   ├── payerService.ts           # Business CRUD + DBAs
│   │   ├── recipientService.ts       # Recipient CRUD + assign/unassign + DBAs
│   │   ├── form1099NecService.ts     # 1099-NEC create/update/get/validate
│   │   ├── form1099MiscService.ts    # 1099-MISC create/update/get/validate
│   │   ├── form1099UtilityService.ts # List/status/PDFs/transmit/delete/log
│   │   ├── attachmentService.ts      # Summary PDF upload/view/delete
│   │   └── tinTokenizationService.ts # TIN tokenization
│   ├── components/                   # UI (see below)
│   ├── utils/
│   │   └── displayName.ts            # Business/recipient display-name helper
│   ├── types/index.ts                # Shared TypeScript interfaces
│   ├── constants.ts                  # App-wide constants
│   ├── App.tsx                       # Root component + routes
│   ├── main.tsx                      # React entry
│   └── index.css                     # Tailwind 4 styles
├── index.html
├── vite.config.ts
├── tsconfig.json
├── package.json
└── .env.example
```

---

## Services

```ts
import { payerService } from "./services/payerService";
import { recipientService } from "./services/recipientService";
import { form1099NecService } from "./services/form1099NecService";
import { form1099MiscService } from "./services/form1099MiscService";
import { form1099UtilityService } from "./services/form1099UtilityService";
import { attachmentService } from "./services/attachmentService";
import { tinTokenizationService } from "./services/tinTokenizationService";
```

### payerService

| Method | Description |
| --- | --- |
| `savePayer({ Businesses })` | Create one or more businesses |
| `updatePayer({ Businesses })` | Update businesses |
| `deletePayer(businessId)` | Delete a business |
| `getBusinesses(params)` | Paginated list with name/TIN/date filters |
| `getBusinessById(businessId)` | One business in full |
| `activatePayer(businessIds)` / `deactivatePayer(businessIds)` | Toggle active state |
| `addDBA` / `updateDBA` / `listDBA` / `deleteDBA` | DBA management |

### recipientService

| Method | Description |
| --- | --- |
| `createRecipient(data)` / `updateRecipient(data)` | Create or update recipients |
| `deleteRecipient(recipientId)` | Delete a recipient |
| `getRecipients(params)` | Filtered list (business, active, date range) |
| `getRecipientById(recipientId)` | One recipient |
| `reactivateRecipient(id)` / `deactivateRecipient(id)` | Toggle active state |
| `assignRecipient(data)` / `unassignRecipient(data)` | Assign recipients to a business |
| `addDBA` / `updateDBA` / `listDBA` / `deleteDBA` | Recipient DBA management |

### form1099NecService and form1099MiscService

| Method | Description |
| --- | --- |
| `create(request)` | Create returns (several per submission) |
| `update(request)` | Update saved returns |
| `get({ recordIds })` | Get returns by RecordId |
| `validateForm(request)` | Validate without saving |

MISC uses the same methods with MISC fields (rents, royalties, medical payments and so on).

### form1099UtilityService

Works across 1099-NEC, 1099-MISC and W-2.

| Method | Description |
| --- | --- |
| `list(request)` | Paginated list across forms |
| `status({ submissionId, recordIds })` | Federal, state and distribution status |
| `requestDraftPdfUrl(recordId)` / `getDraftPdfFileUrl(url)` | Draft PDF before transmit (downloaded through the backend) |
| `requestPdfUrls({ submissionId, recordId })` | Final PDFs after transmit (Copy B/C/1/2/D) |
| `delete({ submissionId, recordIds })` | Delete saved, untransmitted records |
| `transmit({ submissionId, recordIds })` | E-file to the IRS and states |
| `statusLog({ recordId })` | Status history |

### attachmentService

| Method | Description |
| --- | --- |
| `uploadFile(recordId, file)` | Upload a PDF (max 2 MB, `MAX_ATTACHMENT_BYTES`) |
| `uploadFromUrl(recordId, filePath)` | Attach a PDF by URL |
| `view(recordId)` | Get the attachment's file path |
| `delete(recordIds)` | Remove attachments |

### tinTokenizationService

| Export | Description |
| --- | --- |
| `tokenize(details)` | `details` is `[{ SequenceId, TINType, TIN }]`, up to `MAX_TINS_PER_REQUEST` (100). Returns `SuccessRecords[{ SequenceId, TINToken }]`, `ErrorRecords`, `Errors` |
| `TIN_TYPES` | `SSN`, `EIN`, `QI-EIN`, `WP-EIN`, `WT-EIN`, `NQI-EIN`, `ITIN`, `IRSN` |

---

## TIN details on businesses and recipients

The business form and the recipient wizard send `TINDetails` with three fields:

```json
"TINDetails": { "Format": "PLAIN_TIN", "TINType": "EIN", "TIN": "12-0239751" }
```

- `Format` is `PLAIN_TIN` or `TOKENIZED_TIN`; the API rejects any other value.
- With `TOKENIZED_TIN`, the form's **TIN Token** field is sent as `TIN`. Get tokens from the TIN Tokenization page.

---

## Components

All in `src/components/`, built with Tailwind CSS 4, lucide-react, motion and date-fns.

| Component | Purpose |
| --- | --- |
| `LoginPage.tsx` | Login |
| `OAuthPage.tsx` | Fetch an access token for a scope and categories |
| `Dashboard.tsx` | App shell and navigation |
| `OverviewPage.tsx` | Landing page |
| `PayerOffcanvas.tsx` | Business create/edit panel |
| `AddressBookPage.tsx` | Recipient directory |
| `AddRecipientWizard.tsx` | Multi-step recipient create/edit |
| `RecipientDetailPanel.tsx` | Recipient details |
| `AssignRecipientModal.tsx` | Assign recipients to a business |
| `Form1099SeriesPage.tsx` | Forms dashboard |
| `CreateForm1099Wizard.tsx` | Multi-step 1099-NEC/MISC create |
| `Form1099ActionsCell.tsx` | Row actions (view, transmit, delete, ...) |
| `Form1099NecViewModal.tsx` | Return details |
| `Form1099StatusModal.tsx` / `Form1099StatusLogModal.tsx` | Status and status history |
| `Form1099DraftPdfModal.tsx` / `Form1099PdfUrlsModal.tsx` | Draft and final PDFs |
| `Form1099AttachmentModal.tsx` | Summary PDF upload, view and delete |
| `Form1099TransmitModal.tsx` | Transmit confirmation |
| `Form1099ErrorsModal.tsx` / `Form1099SuccessModal.tsx` | Validation errors and success |
| `TinTokenizationPage.tsx` | Tokenize up to 100 TINs and copy the tokens |
| `Input.tsx` | Shared input |

---

## Routes

Defined in `App.tsx` (React Router 7):

| Path | Page |
| --- | --- |
| `/login` | Login (public) |
| `/` | Overview (redirects to `/login` when signed out) |
| `/address-book` | Recipients |
| `/oauth` | OAuth token |
| `/form-1099-series` | 1099-NEC / 1099-MISC dashboard |
| `/tin-tokenization` | TIN tokenization |
| `*` | Falls back to `/` or `/login` |

---

## Tech stack

React 19 · TypeScript 5.8 (strict) · Vite 6 · React Router 7 · Axios · Tailwind CSS 4 · lucide-react · motion · date-fns

---

## Related documentation

- [Root README](../README.md): overview and quick start for all backends
- [Go backend README](../backend/go/README.md)
- [TaxBandits API 2.0.0 docs](https://developer.taxbandits.com/docs/2.0.0/Business/Overview)
