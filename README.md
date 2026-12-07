## Overview

The **TaxBandits Go SDK 2.0.x** is a full-stack integration package for the TaxBandits API. It lets businesses manage tax filings in code: Business (payer) and Recipient management, Form 1099-NEC and 1099-MISC, attachments and TIN tokenization.

This SDK provides:

- **Go Backend Server**: a Gin-based API wrapper that handles OAuth 2.0 authentication, request routing, AWS S3 draft PDF proxying and TIN encryption
- **React Frontend Client**: a TypeScript + Vite dashboard with pre-built components for Business, Recipient, Form and TIN tokenization
- **Pre-built Modules**: Business (Payer), Recipient, Form 1099-NEC, Form 1099-MISC, cross-form utilities, attachments and TIN tokenization
- **Importable Go packages**: `server/pkg/` can be used as a dependency on its own, without running the sample server ([below](#use-it-as-a-go-module))

> 🔗 **Full API Reference**: [TaxBandits Developer Docs 2.0.0](https://developer.taxbandits.com/docs/2.0.0/Business/Overview)

---

## Use it as a Go module

The packages under `server/pkg/` are importable, so you can call the TaxBandits API from your own Go code without running the sample server. Gin stays under `internal/`. AWS PDF retrieval (`server/pkg/helper/pdfretriever`) and TIN encryption (`server/pkg/helper/tincrypto`) can be used on their own.

Run `go get` from the directory of a consuming Go module, not from this repository root. For a new application, first run `go mod init example.com/my-app`.

```bash
go get github.com/TaxBandits/tbs-go-sdk-v2.0.x/server
```

```go
import (
	"github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/pkg/config"
	"github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/pkg/dtos"
	"github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/pkg/service"
)

auth := service.NewAuthService(httpClient, config.OAuthConfig{
	URL:          "https://testoauth.expressauth.net/v2",
	TokenPath:    "/token",
	ClientID:     clientID,
	ClientSecret: clientSecret,
	UserToken:    userToken,
	DefaultScope: "Read_Write",
	DefaultForms: []string{"All"},
})

misc := service.NewForm1099MiscService(auth, httpClient, config.APIConfig{
	URL: "https://testapi.taxbandits.com/v2.0.0",
})

result, err := misc.ValidateForm(ctx, dtos.Form1099MiscCreateRequest{})
```

One `AuthService` is shared across the services. It signs the JWS, exchanges it for a JWT and caches the token. See [server/README.md](./server/README.md#use-it-as-a-go-module) for the full example and for which upstream statuses come back as a result rather than an error.

### Install the latest release

The module lives in `server/`, so its release tags must carry the `server/` prefix. After a release tag has been pushed, install the newest release with:

```bash
go get github.com/TaxBandits/tbs-go-sdk-v2.0.x/server@latest
```

List the published versions or pin a specific release with:

```bash
go list -m -versions github.com/TaxBandits/tbs-go-sdk-v2.0.x/server
go get github.com/TaxBandits/tbs-go-sdk-v2.0.x/server@v0.1.3
```

Until a `server/v*` tag is pushed, `@latest` resolves to a pseudo-version. To publish a release, tag the release commit:

```bash
git tag server/v0.1.3
git push upstream server/v0.1.3
```

The repository name contains an API version; keep Go module release tags below v2 unless the module path is intentionally migrated to a `/v2` suffix.

### Retrieve a PDF from S3

`pkg/helper/pdfretriever` works for any SSE-C encrypted PDF URL, including a draft-PDF URL returned by the TaxBandits API:

```go
retriever := pdfretriever.New(config.S3Config{
	AccessKey:  os.Getenv("AWS_ACCESS_KEY"),
	SecretKey:  os.Getenv("AWS_SECRET_KEY"),
	BucketName: os.Getenv("BUCKET_NAME"),
	Base64Key:  os.Getenv("BASE_64_KEY"),
	Region:     "us-east-1",
})

file, err := retriever.Fetch(ctx, pdfURL)
// file.Bytes, file.ContentType, and file.FileName
```

Import `pdfretriever` and `os` alongside the imports in the preceding example.

---

## Project Structure

```
tbs-go-sdk-2.0.x/
├── client/                      # React + TypeScript frontend (Vite)
│   ├── src/
│   │   ├── api/client.ts        # Axios HTTP client wrapper
│   │   ├── services/            # Business, Recipient, 1099, attachment, TIN tokenization
│   │   ├── components/          # Pre-built UI components
│   │   └── types/index.ts       # TypeScript interfaces
│   ├── .env.example             # Client env template
│   ├── README.md
│   └── package.json
├── server/                      # Go + Gin backend (Go module: github.com/TaxBandits/tbs-go-sdk-v2.0.x/server)
│   ├── pkg/                     # Importable: use these as a dependency
│   │   ├── config/              # Env-driven configuration loader
│   │   ├── dtos/                # Request/response/query models
│   │   ├── helper/              # HTTP retry, S3 PDF retrieval, TIN encryption
│   │   ├── service/             # OAuth + the TaxBandits API calls
│   │   └── utils/               # Endpoint paths, mapping, query helpers
│   ├── internal/                # The sample server's own wiring
│   │   ├── handler/             # Gin request handlers
│   │   ├── middleware/          # CORS, loopback guard, logging, panic recovery
│   │   └── router/              # Route registration
│   ├── tests/                   # Public-package tests
│   ├── cmd/tbs-server/
│   │   └── main.go              # Entrypoint: wires config → services → router
│   ├── .env.example             # Server env template (placeholders only)
│   ├── .env                     # Your local secrets (gitignored)
│   ├── README.md
│   └── go.mod
└── README.md                    # This file
```

---

## Available API Modules

Full route details, query parameters and request bodies are in the [server README](./server/README.md#api-routes).

### Authentication

| Method | Endpoint         | Description                           |
| ------ | ---------------- | ------------------------------------- |
| POST   | `/auth/gettoken` | Obtain JWT access token via OAuth 2.0 |

### Business Management

Manage payers/employers for whom you are filing tax forms.

| Method | Endpoint               | Description                                           |
| ------ | ---------------------- | ----------------------------------------------------- |
| POST   | `/business/create`     | Create a new business (returns `BusinessId`)          |
| GET    | `/business/get`        | Retrieve business by `BusinessId` or `PayerRef`       |
| PUT    | `/business/update`     | Update existing business details                      |
| GET    | `/business/list`       | Paginated list with filters (TIN, active, date range) |
| DELETE | `/business/delete`     | Delete business permanently                           |
| GET    | `/business/deactivate` | Temporarily deactivate a business                     |
| GET    | `/business/reactivate` | Reactivate a deactivated business                     |
| POST   | `/business/adddba`     | Add DBA (Doing Business As) names                     |
| PUT    | `/business/updatedba`  | Update DBA name/address                               |
| GET    | `/business/listdba`    | List all DBAs for a business                          |
| DELETE | `/business/deletedba`  | Remove a DBA from a business                          |

> 📘 **Read more**: [Business Endpoints Documentation](https://developer.taxbandits.com/docs/2.0.0/Business/Overview)

**Key Concepts:**

- **BusinessId**: unique GUID generated on creation; use it as the primary reference
- **PayerRef**: optional user-defined identifier, usable in place of BusinessId
- **TINDetails**: `Format`, `TINType` and `TIN` (see [TIN details](#tin-details))
- **IsDefaultBusiness**: used automatically when no business is specified

### Recipient Management

Manage payees/recipients (contractors, vendors, etc.) for 1099 filings.

| Method | Endpoint                        | Description                                       |
| ------ | ------------------------------- | ------------------------------------------------- |
| POST   | `/recipient/create`             | Create a new recipient                            |
| GET    | `/recipient/get`                | Get recipient details by ID                       |
| PUT    | `/recipient/update`             | Update recipient information                      |
| GET    | `/recipient/list`               | Paginated list (filter by business, date, active) |
| DELETE | `/recipient/delete`             | Delete a recipient                                |
| GET    | `/recipient/deactivate`         | Deactivate recipient                              |
| GET    | `/recipient/reactivate`         | Reactivate recipient                              |
| POST   | `/recipient/assignrecipients`   | Assign recipients to a business                   |
| POST   | `/recipient/unassignrecipients` | Unassign recipients from a business               |
| POST   | `/recipient/adddba`             | Add recipient-level DBA names                     |
| PUT    | `/recipient/updatedba`          | Update recipient DBA                              |
| GET    | `/recipient/listdba`            | List recipient DBAs                               |
| DELETE | `/recipient/deletedba`          | Delete recipient DBA                              |

### Form 1099-NEC

Nonemployee Compensation reporting (contractors, freelancers).

| Method | Endpoint                    | Description                               |
| ------ | --------------------------- | ----------------------------------------- |
| POST   | `/form1099nec/create`       | Create and save 1099-NEC form records     |
| GET    | `/form1099nec/get`          | Retrieve saved 1099-NEC records           |
| PUT    | `/form1099nec/update`       | Update existing 1099-NEC records          |
| POST   | `/form1099nec/validateform` | Validate form data before creation/update |

**Key Fields:** NEC amount, Cash Tips, Federal Tax WH, EPP, State withholding & income, Direct Sales indicator.

### Form 1099-MISC

Miscellaneous Income reporting (rents, royalties, medical payments, etc.).

| Method | Endpoint                     | Description                               |
| ------ | ---------------------------- | ----------------------------------------- |
| POST   | `/form1099misc/create`       | Create and save 1099-MISC form records    |
| GET    | `/form1099misc/get`          | Retrieve saved 1099-MISC records          |
| PUT    | `/form1099misc/update`       | Update existing 1099-MISC records         |
| POST   | `/form1099misc/validateform` | Validate form data before creation/update |

**Key Fields:** Rents, Royalties, Other Income, Medical Payments, Gross Proceeds, Crop Insurance, Section 409A, Nonqualified Deferred Compensation.

`StateReconData` goes at the top level of 1099-NEC and 1099-MISC create, update and validate requests, next to `ReturnData`.

### Form Utilities

Cross-form operations for 1099s (list, status, PDFs, transmit, delete).

| Method | Endpoint                              | Description                                             |
| ------ | ------------------------------------- | ------------------------------------------------------- |
| POST   | `/form1099utility/list`               | Paginated list of forms (by tax year, business, status) |
| GET    | `/form1099utility/status`             | Get real-time federal/state/distribution status         |
| GET    | `/form1099utility/requestdraftpdfurl` | Request pre-transmission draft PDF                      |
| GET    | `/form1099utility/draftpdffile`       | Download draft PDF (S3 SSE-C proxy)                     |
| GET    | `/form1099utility/requestpdfurls`     | Get post-transmission PDF URLs (Copy B, C, 1, 2, D)     |
| DELETE | `/form1099utility/delete`             | Delete saved (untransmitted) form records               |
| POST   | `/form1099utility/transmit`           | E-file forms to IRS/SSA + state agencies                |
| GET    | `/form1099utility/statuslog`          | Full audit trail of all status transitions              |

### Attachments

Attach one summary PDF (max 2 MB) to a saved form record.

| Method | Endpoint                 | Description                                                    |
| ------ | ------------------------ | -------------------------------------------------------------- |
| POST   | `/attachment/upload`     | Upload by base64 bytes or file URL (`SummaryAttachment[]`)     |
| POST   | `/attachment/uploadfile` | Upload a PDF as `multipart/form-data` (`RecordId` + `file`)    |
| GET    | `/attachment/view`       | Get the attachment's file path by `RecordId`                   |
| DELETE | `/attachment/delete`     | Delete attachments by `RecordIds`                              |

### TIN Tokenization

Turn plain TINs into tokens (up to 100 per request). The server encrypts each TIN with your RSA public key before sending it.

| Method | Endpoint                   | Description                                                      |
| ------ | -------------------------- | ---------------------------------------------------------------- |
| POST   | `/utility/tintokenize`     | Plain TINs, encrypted by the server: `{ TINDetails: [{ SequenceId, TINType, TIN }] }` |
| POST   | `/utility/tintokenization` | Passthrough for TINs you encrypted yourself                      |

`TINType` is one of `SSN`, `EIN`, `QI-EIN`, `WP-EIN`, `WT-EIN`, `NQI-EIN`, `ITIN` or `IRSN`. The response is `SuccessRecords[{ SequenceId, TINToken }]`, `ErrorRecords` and `Errors`.

---

## TIN details

Businesses and recipients take `TINDetails` with three fields:

```json
"TINDetails": { "Format": "PLAIN_TIN", "TINType": "EIN", "TIN": "12-0239751" }
```

- `Format` is `PLAIN_TIN` (the TIN itself) or `TOKENIZED_TIN` (a token from TIN tokenization). The API rejects any other value.
- With `TOKENIZED_TIN`, pass the token in `TIN`.

---

## Quick Start

### Prerequisites

- **Go** >= 1.24 (module targets `go 1.26.1`)
- **Node.js** >= 18.x (for the client)
- **TaxBandits API Credentials** (Client ID, Client Secret, User Token) from the [TaxBandits Developer Console](https://sandbox.taxbandits.com/)
- **RSA public key and key ID** from the console (for TIN tokenization only)
- **AWS S3 Credentials** (for the draft PDF proxy only)

### 1. Clone and install dependencies

```bash
git clone <repository-url>
cd tbs-go-sdk-2.0.x

# Fetch server module dependencies
cd server
go mod download

# Install client dependencies
cd ../client
npm install
```

### 2. Configure environment variables

Copy both templates and fill in your values (see [Environment Variables](#environment-variables)):

```bash
cp server/.env.example server/.env
cp client/.env.example client/.env
```

### 3. Start the stack

```bash
# Terminal 1 — Backend server (port from SERVER_PORT, e.g. 8080)
cd server
go run ./cmd/tbs-server

# Terminal 2 — Frontend client (port 3000)
cd client
npm run dev
```

Open <http://localhost:3000> in your browser.

---

## Environment Variables

### Server (`server/.env`)

| Variable                      | Required | Description                                                            |
| ----------------------------- | -------- | ---------------------------------------------------------------------- |
| `SERVER_PORT`                 | ✅       | Port the Gin server listens on (e.g. `8080`)                           |
| `SERVER_READ_TIMEOUT_SEC`     | ⚠️       | Read header timeout in seconds (default `15`)                          |
| `SERVER_WRITE_TIMEOUT_SEC`    | ⚠️       | Write timeout in seconds (default `15`)                                |
| `SERVER_SHUTDOWN_TIMEOUT_SEC` | ⚠️       | Graceful shutdown timeout in seconds (default `10`)                    |
| `PUBLIC_API_URL`              | ✅       | TaxBandits API base URL (e.g. `https://testapi.taxbandits.com/v2.0.0`) |
| `OAUTH_URL`                   | ✅       | OAuth 2.0 base URL (e.g. `https://testoauth.expressauth.net/v2`)       |
| `OAUTH_TOKEN_PATH`            | ⚠️       | OAuth token path appended to `OAUTH_URL` (default `/token`)            |
| `OAUTH_CLIENT_ID`             | ✅       | Your TaxBandits Client ID                                              |
| `OAUTH_CLIENT_SECRET`         | ✅       | Your TaxBandits Client Secret                                          |
| `OAUTH_USER_TOKEN`            | ✅       | Your TaxBandits User Token                                             |
| `AWS_ACCESS_KEY`              | ⚠️       | AWS Access Key (required for the draft PDF download proxy)             |
| `AWS_SECRET_KEY`              | ⚠️       | AWS Secret Key (required for the draft PDF download proxy)             |
| `BUCKET_NAME`                 | ⚠️       | S3 bucket holding draft PDFs                                           |
| `BASE_64_KEY`                 | ⚠️       | Base64-encoded SSE-C encryption key for draft PDFs                     |
| `TIN_KEY_ID`                  | ⚠️       | "RSA Public Key ID" from the console (for TIN tokenization)            |
| `TIN_PUBLIC_KEY`              | ⚠️       | "RSA Public Key" from the console, on one line with newlines as `\n`   |

The server README lists the optional host, CORS and OAuth scope settings.

### Client (`client/.env`)

| Variable            | Required | Default                 | Description             |
| ------------------- | -------- | ----------------------- | ----------------------- |
| `VITE_API_BASE_URL` | ✅       | `http://localhost:8080` | Backend server base URL |

> 🔒 Keep real credentials only in your local, gitignored `.env` files. The `.env.example` files hold placeholders only.

---

## Typical Workflow

1. **Authenticate**: get a JWT token via `POST /auth/gettoken`
2. **Create Business**: `POST /business/create`, then store the `BusinessId`
3. **Tokenize TINs** (optional): `POST /utility/tintokenize`, then send tokens with `Format: TOKENIZED_TIN`
4. **Add Recipients**: `POST /recipient/create`, then store the `RecipientId`s
5. **Create Form**: `POST /form1099nec/create` (or 1099-MISC) with `BusinessId` + `RecipientId`
6. **Validate** (optional): `POST /form1099nec/validateform` to check for errors before saving
7. **Attach a summary PDF** (optional): `POST /attachment/uploadfile`
8. **Review Draft PDF**: `/form1099utility/requestdraftpdfurl`, then download the preview
9. **Transmit**: `POST /form1099utility/transmit` to e-file with the IRS and state agencies
10. **Track Status**: `/form1099utility/status` or `/form1099utility/statuslog`
11. **Get PDFs**: `/form1099utility/requestpdfurls` for Copy B, C, 1, 2 and D

---

## Documentation

- 🔗 [Official TaxBandits API 2.0.0 Docs](https://developer.taxbandits.com/docs/2.0.0/Business/Overview)
  - [Business Endpoints](https://developer.taxbandits.com/docs/2.0.0/Business/Overview)
  - [Form 1099-NEC](https://developer.taxbandits.com/docs/2.0.0/Form-1099-NEC/Overview)
  - [Form 1099-MISC](https://developer.taxbandits.com/docs/2.0.0/Form-1099-MISC/Overview)
- 📂 [Server README](./server/README.md): backend setup, routes, architecture
- 📂 [Client README](./client/README.md): frontend setup, components, service layer

---

## Tech Stack

| Layer         | Technology                                                       |
| ------------- | ---------------------------------------------------------------- |
| Backend       | Go 1.26, Gin, golang-jwt, AWS SDK for Go v2                      |
| Frontend      | React 19, TypeScript 5.8, Vite 6, Tailwind CSS 4, React Router 7 |
| Auth          | OAuth 2.0 Bearer tokens, JWT (HS256)                             |
| Encryption    | RSA-OAEP + AES-GCM (TIN tokenization), S3 SSE-C (draft PDFs)     |
| UI Components | lucide-react (icons), motion (animations), date-fns              |

---

## License

Internal SDK for TaxBandits API integration.