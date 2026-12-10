package main

import (
	"context"
	"fmt"
	"time"

	"library-ent/ent"
	"library-ent/ent/author"
	"library-ent/ent/loan"
	"library-ent/ent/member"
)

func getBooksByAuthor(ctx context.Context, client *ent.Client, authorName string) error {
	books, err := client.Author.
		Query().
		Where(author.NameEQ(authorName)).
		QueryBooks().
		All(ctx)
	if err != nil {
		return fmt.Errorf("query books by author %q: %w", authorName, err)
	}

	fmt.Printf("Books by %s:\n", authorName)
	if len(books) == 0 {
		fmt.Println("  (none)")
		return nil
	}
	for _, book := range books {
		fmt.Printf("  %s\n", book.Title)
	}
	return nil
}

func printBooksOnLoanNow(ctx context.Context, client *ent.Client) error {
	loans, err := client.Loan.
		Query().
		Where(loan.ReturnedAtIsNil()).
		WithBook().
		WithMember().
		All(ctx)
	if err != nil {
		return fmt.Errorf("query active loans: %w", err)
	}

	fmt.Println("Books on loan now:")
	if len(loans) == 0 {
		fmt.Println("  (none)")
		return nil
	}
	for _, l := range loans {
		title, memberName := "(book unavailable)", "(member unavailable)"
		if l.Edges.Book != nil {
			title = l.Edges.Book.Title
		}
		if l.Edges.Member != nil {
			memberName = l.Edges.Member.Name
		}
		fmt.Printf("  %s — borrowed by %s\n", title, memberName)
	}
	return nil
}

func printMembersWithOverdueLoans(ctx context.Context, client *ent.Client) error {
	loans, err := client.Loan.
		Query().
		Where(
			loan.ReturnedAtIsNil(),
			loan.DueAtLT(time.Now()),
		).
		WithBook().
		WithMember().
		All(ctx)
	if err != nil {
		return fmt.Errorf("query overdue loans: %w", err)
	}

	fmt.Println("Members with overdue loans:")
	if len(loans) == 0 {
		fmt.Println("  (none)")
		return nil
	}
	for _, l := range loans {
		memberName, title := "(member unavailable)", "(book unavailable)"
		if l.Edges.Member != nil {
			memberName = l.Edges.Member.Name
		}
		if l.Edges.Book != nil {
			title = l.Edges.Book.Title
		}
		fmt.Printf("  %s — %s, due %s\n",
			memberName, title, l.DueAt.Format("2006-01-02"))
	}
	return nil
}

func printBookCountsPerAuthor(ctx context.Context, client *ent.Client) error {
	authors, err := client.Author.
		Query().
		WithBooks().
		All(ctx)
	if err != nil {
		return fmt.Errorf("query book counts per author: %w", err)
	}

	fmt.Println("Number of books per author:")
	if len(authors) == 0 {
		fmt.Println("  (none)")
		return nil
	}
	for _, a := range authors {
		fmt.Printf("  %s: %d\n", a.Name, len(a.Edges.Books))
	}
	return nil
}

func returnLoanThenDeleteMemberWithoutLoans(ctx context.Context, client *ent.Client) error {
	fmt.Println("Return a loan, then delete a member with no loans:")

	activeLoan, err := client.Loan.
		Query().
		Where(loan.ReturnedAtIsNil()).
		First(ctx)
	if err != nil {
		return fmt.Errorf("find active loan to return: %w", err)
	}

	returnedAt := time.Now()
	if err := client.Loan.
		UpdateOneID(activeLoan.ID).
		SetReturnedAt(returnedAt).
		Exec(ctx); err != nil {
		return fmt.Errorf("return loan %d: %w", activeLoan.ID, err)
	}
	fmt.Printf("Returned loan %d at %s\n", activeLoan.ID, returnedAt.Format("2006-01-02"))

	memberToDelete, err := client.Member.
		Query().
		Where(
			member.EmailEQ("no-loans@example.com"),
			member.Not(member.HasLoans()),
		).
		First(ctx)
	if err != nil {
		return fmt.Errorf("find member without loans to delete: %w", err)
	}

	if err := client.Member.DeleteOneID(memberToDelete.ID).Exec(ctx); err != nil {
		return fmt.Errorf("delete member %q: %w", memberToDelete.Email, err)
	}
	fmt.Printf("Deleted member with no loans: %s\n", memberToDelete.Name)
	return nil
}
