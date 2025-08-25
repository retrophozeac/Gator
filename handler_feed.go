package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/retrophozeac/gator/internal/database"
)

func handlerAddFeed(s *state, cmd command, user database.User) error {

	createFeedParams := database.CreateFeedParams{
		Name:   cmd.Arguments[0],
		Url:    cmd.Arguments[1],
		UserID: user.ID,
	}
	feed, err1 := s.db.CreateFeed(context.Background(), createFeedParams)
	if err1 != nil {
		return errors.New("error creating feed")
	}
	createFeedFollowParams := database.CreateFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}
	_, err2 := s.db.CreateFeedFollow(context.Background(), createFeedFollowParams)
	if err2 != nil {
		return errors.New("error creating feed follow")
	}
	fmt.Println(feed.Name)
	fmt.Println(feed.Url)
	fmt.Println(feed.UserID)
	return nil
}

func handlerGetFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return errors.New("error getting feeds")
	}

	for _, feed := range feeds {
		fmt.Println(feed.Name)
		fmt.Println(feed.Url)
		fmt.Println(feed.Name_2)
	}

	return nil
}

func scrapeFeeds(s *state) error {
	// Get the next feed to fetch from the DB
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return errors.New("error getting next feed to fetch")
	}

	// Mark it as fetched
	err = s.db.MarkFeedFetched(context.Background(), feed.ID)
	if err != nil {
		return errors.New("error marking feed as fetched")
	}

	// Fetch the feed using the URL (assuming fetchFeed is implemented)
	items, err := fetchFeed(context.Background(), feed.Url)
	if err != nil {
		return errors.New("error fetching feed")
	}

	// Iterate over the items and print their titles
	for _, item := range items.Channel.Item {
		publishedAt := sql.NullTime{}
		if t, err := time.Parse(time.RFC1123Z, item.PubDate); err == nil {
			publishedAt = sql.NullTime{
				Time:  t,
				Valid: true,
			}
		}

		_, err = s.db.CreatePost(context.Background(), database.CreatePostParams{
			ID:        uuid.New(),
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
			FeedID:    feed.ID,
			Title:     item.Title,
			Description: sql.NullString{
				String: item.Description,
				Valid:  true,
			},
			Url:         item.Link,
			PublishedAt: publishedAt,
		})
		if err != nil {
			if strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
				continue
			}
			log.Printf("Couldn't create post: %v", err)
			continue
		}
	}

	return nil
}
