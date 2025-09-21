package database

import (
	"github.com/nyier/RESTfulAPI/models"
	"gorm.io/gorm"
)

func SeedBooks(db *gorm.DB) error {
	books := []models.Book{
		{Title: "1984", Author: "George Orwell", Description: "Dystopian novel about the future."},
		{Title: "The Great Gatsby", Author: "F. Scott Fitzgerald", Description: "Narrative on the American dreams."},
		{Title: "To Kill a Mockingbird", Author: "Harper Lee", Description: "Novel about racial injustice in the Deep South."},
		{Title: "Pride and Prejudice", Author: "Jane Austen", Description: "Classic novel about love and social standing."},
		{Title: "The Catcher in the Rye", Author: "J.D. Salinger", Description: "Story about teenage rebellion and angst."},
		{Title: "Moby Dick", Author: "Herman Melville", Description: "Epic tale of the obsessive quest for revenge against the white whale."},
		{Title: "War and Peace", Author: "Leo Tolstoy", Description: "Historical novel set during the Napoleonic Wars."},
		{Title: "The Odyssey", Author: "Homer", Description: "Ancient Greek epic poem about Odysseus' journey home."},
		{Title: "The Brothers Karamazov", Author: "Fyodor Dostoevsky", Description: "Philosophical novel exploring faith, doubt, and morality."},
		{Title: "Crime and Punishment", Author: "Fyodor Dostoevsky", Description: "Psychological drama about guilt and redemption."},
	}

	for _, book := range books {
		err := db.FirstOrCreate(&book, models.Book{Title: book.Title}).Error
		if err != nil {
			return err
		}
	}
	return nil
}
