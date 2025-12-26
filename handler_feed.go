package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/numbnikki/aggreGATOR/internal/database"
)

func handlerAddFeed(s *state, cmd command, dbUser database.User) error {
	if len(cmd.Args) != 2 {
		return fmt.Errorf("usage: %v <name> <url>", cmd.Name)
	}

	name := cmd.Args[0]
	url := cmd.Args[1]

	params := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Name:      name,
		Url:       url,
		UserID:    dbUser.ID,
	}

	dbFeed, err := s.db.CreateFeed(context.Background(), params)
	if err != nil {
		return fmt.Errorf("error inserting a new feed in database: %w", err)
	}
	// follow the new feed
	dbFeedFollow, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		UserID:    dbUser.ID,
		FeedID:    dbFeed.ID,
	})
	if err != nil {
		return fmt.Errorf("error inserting a new following this feed: %w", err)
	}
	fmt.Printf("%v added feed `%v` and is following it!\n", dbFeedFollow.UserName, dbFeed.Name)
	return nil
}

func handerFeeds(s *state, cmd command) error {
	if len(cmd.Args) != 0 {
		return fmt.Errorf("usage: %v", cmd.Name)
	}

	dbFeeds, err := s.db.GetAllFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("error fetching feeds from database: %w", err)
	}

	for _, feed := range dbFeeds {
		user, err := s.db.GetUserById(context.Background(), feed.UserID)
		if err != nil {
			return fmt.Errorf("couldn't get user: %w", err)
		}
		printFeed(feed, user)
		fmt.Println("=====================================")
	}

	return nil
}

func printFeed(feed database.Feed, user database.User) {
	fmt.Printf("* ID:            %s\n", feed.ID)
	fmt.Printf("* Created:       %v\n", feed.CreatedAt)
	fmt.Printf("* Updated:       %v\n", feed.UpdatedAt)
	fmt.Printf("* Name:          %s\n", feed.Name)
	fmt.Printf("* URL:           %s\n", feed.Url)
	fmt.Printf("* User:          %s\n", user.Name)
}
