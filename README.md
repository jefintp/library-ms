# Library Management

A small Go library-management example built with [Ent](https://entgo.io/) and PostgreSQL. It creates the database schema, seeds demonstration data when the database is empty, and runs example library queries.

## Data model

| Entity | Fields |
| --- | --- |
| **Author** | `name`, `email` (unique) |
| **Book** | `title`, `isbn` (unique), `published_year` |
| **Member** | `name`, `email` (unique), `joined_at` (defaults to the current time) |
| **Loan** | `borrowed_at` (defaults to the current time), `due_at`, `returned_at` (optional) |

Each book belongs to one author. Each loan is associated with exactly one book and one member. An author can have multiple books, and a book or member can have multiple loan records. A loan with no `returned_at` value is considered active.

```mermaid
erDiagram
    AUTHOR ||--o{ BOOK : writes
    BOOK ||--o{ LOAN : appears_in
    MEMBER ||--o{ LOAN : borrows

    AUTHOR {
        int id PK
        string name
        string email UK
    }

    BOOK {
        int id PK
        string title
        string isbn UK
        int published_year
    }

    MEMBER {
        int id PK
        string name
        string email UK
        datetime joined_at
    }

    LOAN {
        int id PK
        datetime borrowed_at
        datetime due_at
        datetime returned_at "optional"
    }
```

## Requirements

- Go version specified in `go.mod` (Go 1.27.2)
- PostgreSQL

## Setup and run

1. Create a PostgreSQL database for the application.
2. Create a `.env` file beside `go.mod`:

   ```dotenv
   DB_HOST=localhost
   DB_PORT=5432
   DB_USER=your_user
   DB_PASSWORD=your_password
   DB_NAME=library
   DB_SSLMODE=disable
   ```

   Replace the values with your local PostgreSQL connection settings. Do not commit credentials.

3. From this directory, download dependencies and run the program:

   ```powershell
   go mod download
   go run .
   ```

The application connects to PostgreSQL and creates or updates the Ent schema before running the examples.

## Sample data behavior

Sample data is inserted in a transaction **only if all four tables are empty**: authors, books, members, and loans. It includes multiple authors, books, and members, plus active, overdue, and returned loans. If any table already contains data, seeding is skipped.

The seed data includes a member with no loan history. The final example returns an active loan, selects the first member with no loan records (ordered by ID), and deletes that member. If multiple members have no loans, only the one with the lowest ID is deleted. To replay the examples from the original sample state, use an empty database.

## Examples printed

1. Books by J.K. Rowling
2. Books currently on loan (not returned)
3. Members with overdue loans
4. Number of books per author
5. Return an active loan, then delete a member with no loans

## Development

Regenerate Ent code after changing a schema:

```powershell
go generate ./ent
```

Run the Go package checks:

```powershell
go test ./...
```
