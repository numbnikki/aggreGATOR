package main

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/numbnikki/aggreGATOR/internal/database"
)

func handlerAgg(s *state, cmd command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %v <time-between-reqs>", cmd.Name)
	}

	interval, err := time.ParseDuration(cmd.Args[0])
	if err != nil {
		return fmt.Errorf("error parsing Time Duration from Argument: %w", err)
	}
	ticker := time.NewTicker(interval)
	for ; ; <-ticker.C {
		err = scrapeFeeds(s)
		if err != nil {
			return err
		}
	}
}

func scrapeFeeds(s *state) error {
	// Get the next feed to fetch from the DB.
	dbNextFeed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return fmt.Errorf("error getting the next feed to fetch from databse: %w", err)
	}
	// Mark it as fetched.
	err = s.db.MarkFeedFetched(context.Background(), database.MarkFeedFetchedParams{
		UpdatedAt:     time.Now().UTC(),
		LastFetchedAt: sql.NullTime{Time: time.Now().UTC(), Valid: true},
		ID:            dbNextFeed.ID,
	})
	if err != nil {
		return fmt.Errorf("error marking feed as fetched: %w", err)
	}

	// Fetch the feed using the URL
	var feed *RSSFeed
	feed, err = fetchFeed(context.Background(), dbNextFeed.Url)
	if err != nil {
		return fmt.Errorf("error fetching feed %w", err)
	}

	// print feed
	// Print channel
	// fmt.Println("Channel:")
	// fmt.Printf("  Title: %s\n", feed.Channel.Title)
	// fmt.Printf("  Link: %s\n", feed.Channel.Link)
	// fmt.Printf("  Description: %s\n\n", feed.Channel.Description)

	// Iterate over the items in the feed and print their titles to the console.
	if len(feed.Channel.Item) == 0 {
		fmt.Println("No items.")
		return nil
	}
	for i, it := range feed.Channel.Item {
		// save post

		_, err := s.db.GetPostByURL(context.Background(), it.Link)
		if err != nil {
			if err != sql.ErrNoRows {
				return fmt.Errorf("error checking if post exists: %w", err)
			}
		} else {
			// post already exists
			continue
		}

		// Convert XML publication date
		const layout string = "Mon, 02 Jan 2006 15:04:05 -0700"
		publishedAt, err := time.Parse(layout, it.PubDate)
		if err != nil {
			fmt.Println("Error parsing date:", err)
			continue
		}

		// Save the post
		_, err = s.db.CreatePost(context.Background(), database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
			Title:       it.Title,
			Url:         it.Link,
			Description: sql.NullString{String: it.Description, Valid: true},
			PublishedAt: publishedAt,
			FeedID:      dbNextFeed.ID,
		})
		if err != nil {
			return fmt.Errorf("error saving post: %w", err)
		}

		fmt.Printf("Item %d:\n", i+1)
		fmt.Printf("  Title: %s\n", it.Title)
		fmt.Printf("  Link: %s\n", it.Link)
		fmt.Printf("  Description: %s\n", it.Description)
		if it.PubDate != "" {
			fmt.Printf("  PubDate: %s\n", publishedAt.String())
		}
		fmt.Println()
	}

	return nil
}

// Add the browse command.
// It should take an optional "limit" parameter.
// If it's not provided, default the limit to 2.
// Print the posts in the terminal.
func handlerBrowse(s *state, cmd command, dbUser database.User) error {
	limit := 2
	if len(cmd.Args) > 1 {
		return fmt.Errorf("usage: %v [limit]", cmd.Name)
	}
	if len(cmd.Args) == 1 {
		var err error
		limit, err = strconv.Atoi(cmd.Args[0])
		if err != nil {
			return fmt.Errorf("error parsing limit: %w", err)
		}
	}

	posts, err := s.db.GetPostsForUser(context.Background(), dbUser.ID)
	if err != nil {
		return fmt.Errorf("error listing posts: %w", err)
	}
	// print posts up to limit and wait
	// print next "batch" on user input
	count := 0
	for i, post := range posts {
		if count == limit {
			fmt.Printf("Displayed %d posts. Press Enter to see more...", limit)
			fmt.Scanln()
			count = 0
		}
		fmt.Printf("Post %d:\n", i+1)
		fmt.Printf("  Title: %s\n", post.Title)
		fmt.Printf("  Link: %s\n", post.Url)
		if post.Description.Valid {
			fmt.Printf("  Description: %s\n", post.Description.String)
		}
		// print publisheed at in user local time and readable format
		fmt.Printf("  PublishedAt: %s\n", post.PublishedAt.Local().Format("Mon Jan 2 2006 15:04:05 MST"))
		fmt.Println()
		count++
	}
	return nil
}
