package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/numbnikki/aggreGATOR/internal/database"
)

func handlerFollow(s *state, cmd command, dbUser database.User) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %v <URL>", cmd.Name)
	}

	url := cmd.Args[0]

	dbFeed, err := s.db.GetFeedByURL(context.Background(), url)
	if err != nil {
		return fmt.Errorf("error fetching feed '%v' from database: %w", s.cfg.CurrentUserName, err)
	}

	params := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		UserID:    dbUser.ID,
		FeedID:    dbFeed.ID,
	}
	dbRecord, err := s.db.CreateFeedFollow(context.Background(), params)
	if err != nil {
		return fmt.Errorf("error inserting a new feed_follow in database: %w", err)
	}

	fmt.Printf("User: %v is now following Feed: %v \n", dbRecord.UserName, dbRecord.FeedName)

	return nil
}

func handlerFollowing(s *state, cmd command, dbUser database.User) error {
	if len(cmd.Args) != 0 {
		return fmt.Errorf("usage: %v", cmd.Name)
	}

	dbFollows, err := s.db.GetFeedFollowsForUser(context.Background(), dbUser.ID)
	if err != nil {
		return fmt.Errorf("error fetching follows from database: %w", err)
	}
	if len(dbFollows) == 0 {
		fmt.Printf("User %v is not following anything!", dbUser.Name)
	}
	fmt.Printf("User %v is following:\n", dbUser.Name)
	for i, follow := range dbFollows {
		fmt.Printf("%v. %v\n", i+1, follow.FeedName)
	}
	return nil
}

func handlerUnFollow(s *state, cmd command, dbUser database.User) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %v <URL>", cmd.Name)
	}

	url := cmd.Args[0]

	dbFeed, err := s.db.GetFeedByURL(context.Background(), url)
	if err != nil {
		return fmt.Errorf("can't find the feed `%v` in databse", url)
	}

	err = s.db.DeleteFeedFollow(context.Background(), database.DeleteFeedFollowParams{
		UserID: dbUser.ID,
		FeedID: dbFeed.ID,
	})
	if err != nil {
		return fmt.Errorf("error unfollowing feed, user %v may not be following the feed %v", dbUser.Name, url)

	}
	fmt.Printf("User %v unfollowed feed %v[%v]\n", dbUser.Name, dbFeed.Name, url)

	return nil
}
