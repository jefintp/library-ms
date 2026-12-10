package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"library-ent/ent"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_SSLMODE"),
	)

	client, err := ent.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("Failed connecting to database: %v", err)
	}
	defer client.Close()

	ctx := context.Background()

	if err := client.Schema.Create(ctx); err != nil {
		log.Fatalf("Failed creating schema: %v", err)
	}

	if err := seedData(ctx, client); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Connected to PostgreSQL successfully!")
	fmt.Println("Database tables created successfully!")

	if err := getBooksByAuthor(ctx, client, "J.K. Rowling"); err != nil {
		log.Fatal(err)
	}
	if err := printBooksOnLoanNow(ctx, client); err != nil {
		log.Fatal(err)
	}
	if err := printMembersWithOverdueLoans(ctx, client); err != nil {
		log.Fatal(err)
	}
	if err := printBookCountsPerAuthor(ctx, client); err != nil {
		log.Fatal(err)
	}
	if err := returnLoanThenDeleteMemberWithoutLoans(ctx, client); err != nil {
		log.Fatal(err)
	}
}
