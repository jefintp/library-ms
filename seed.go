package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"library-ent/ent"
)

func seedData(ctx context.Context, client *ent.Client) (retErr error) {
	tx, err := client.Tx(ctx)
	if err != nil {
		return fmt.Errorf("start seed transaction: %w", err)
	}
	defer func() {
		if retErr != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				retErr = fmt.Errorf("%w; rollback seed transaction: %v", retErr, rollbackErr)
			}
		}
	}()

	txClient := tx.Client()
	hasAuthors, err := txClient.Author.Query().Exist(ctx)
	if err != nil {
		return fmt.Errorf("check authors table: %w", err)
	}
	hasBooks, err := txClient.Book.Query().Exist(ctx)
	if err != nil {
		return fmt.Errorf("check books table: %w", err)
	}
	hasMembers, err := txClient.Member.Query().Exist(ctx)
	if err != nil {
		return fmt.Errorf("check members table: %w", err)
	}
	hasLoans, err := txClient.Loan.Query().Exist(ctx)
	if err != nil {
		return fmt.Errorf("check loans table: %w", err)
	}
	if hasAuthors || hasBooks || hasMembers || hasLoans {
		if err := tx.Rollback(); err != nil {
			return fmt.Errorf("close seed check transaction: %w", err)
		}
		log.Println("Library tables are not all empty; skipping sample data.")
		return nil
	}

	authorSpecs := []struct {
		name  string
		email string
	}{
		{name: "J.K. Rowling", email: "jk@example.com"},
		{name: "George Orwell", email: "george@example.com"},
		{name: "Jane Austen", email: "jane@example.com"},
	}
	authors := make(map[string]*ent.Author, len(authorSpecs))
	for _, spec := range authorSpecs {
		author, err := txClient.Author.
			Create().
			SetName(spec.name).
			SetEmail(spec.email).
			Save(ctx)
		if err != nil {
			return fmt.Errorf("seed author %q: %w", spec.name, err)
		}
		authors[spec.email] = author
	}

	bookSpecs := []struct {
		title         string
		isbn          string
		publishedYear int
		authorEmail   string
	}{
		{title: "Harry Potter and the Philosopher's Stone", isbn: "ISBN001", publishedYear: 1997, authorEmail: "jk@example.com"},
		{title: "Harry Potter and the Chamber of Secrets", isbn: "ISBN002", publishedYear: 1998, authorEmail: "jk@example.com"},
		{title: "1984", isbn: "ISBN003", publishedYear: 1949, authorEmail: "george@example.com"},
		{title: "Animal Farm", isbn: "ISBN004", publishedYear: 1945, authorEmail: "george@example.com"},
		{title: "Pride and Prejudice", isbn: "ISBN005", publishedYear: 1813, authorEmail: "jane@example.com"},
		{title: "Emma", isbn: "ISBN006", publishedYear: 1815, authorEmail: "jane@example.com"},
	}
	books := make(map[string]*ent.Book, len(bookSpecs))
	for _, spec := range bookSpecs {
		book, err := txClient.Book.
			Create().
			SetTitle(spec.title).
			SetIsbn(spec.isbn).
			SetPublishedYear(spec.publishedYear).
			SetAuthor(authors[spec.authorEmail]).
			Save(ctx)
		if err != nil {
			return fmt.Errorf("seed book %q: %w", spec.title, err)
		}
		books[spec.isbn] = book
	}

	memberSpecs := []struct {
		name  string
		email string
	}{
		{name: "Jefin", email: "jefin@example.com"},
		{name: "Ada Lovelace", email: "ada@example.com"},
		{name: "Grace Hopper", email: "grace@example.com"},
		{name: "No Loan Member", email: "no-loans@example.com"},
	}
	members := make(map[string]*ent.Member, len(memberSpecs))
	for _, spec := range memberSpecs {
		member, err := txClient.Member.
			Create().
			SetName(spec.name).
			SetEmail(spec.email).
			Save(ctx)
		if err != nil {
			return fmt.Errorf("seed member %q: %w", spec.name, err)
		}
		members[spec.email] = member
	}

	now := time.Now()
	returnedAt := now.AddDate(0, 0, -12)
	loanSpecs := []struct {
		bookISBN    string
		memberEmail string
		borrowedAt  time.Time
		dueAt       time.Time
		returnedAt  *time.Time
	}{
		{bookISBN: "ISBN001", memberEmail: "jefin@example.com", borrowedAt: now.AddDate(0, 0, -3), dueAt: now.AddDate(0, 0, 11)},
		{bookISBN: "ISBN003", memberEmail: "ada@example.com", borrowedAt: now.AddDate(0, 0, -30), dueAt: now.AddDate(0, 0, -10)},
		{bookISBN: "ISBN004", memberEmail: "grace@example.com", borrowedAt: now.AddDate(0, 0, -30), dueAt: now.AddDate(0, 0, -15), returnedAt: &returnedAt},
		{bookISBN: "ISBN005", memberEmail: "jefin@example.com", borrowedAt: now.AddDate(0, 0, -1), dueAt: now.AddDate(0, 0, 13)},
	}
	for _, spec := range loanSpecs {
		create := txClient.Loan.
			Create().
			SetBook(books[spec.bookISBN]).
			SetMember(members[spec.memberEmail]).
			SetBorrowedAt(spec.borrowedAt).
			SetDueAt(spec.dueAt)
		if spec.returnedAt != nil {
			create.SetReturnedAt(*spec.returnedAt)
		}
		if _, err := create.Save(ctx); err != nil {
			return fmt.Errorf("seed loan for book %s: %w", spec.bookISBN, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit sample data: %w", err)
	}
	log.Println("Sample data inserted successfully.")
	return nil
}
