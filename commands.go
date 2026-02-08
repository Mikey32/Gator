package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	_ "github.com/lib/pq"

	"github.com/Mikey32/GatorProject/internal/config"
	"github.com/Mikey32/GatorProject/internal/database"
)

type state struct {
	db  *database.Queries
	cfg *config.Config
}

type command struct {
	Name string
	Args []string
}

type commands struct {
	cmds map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	handler, ok := c.cmds[cmd.Name]

	if !ok {
		return fmt.Errorf("unknown command")
	}
	err := handler(s, cmd)
	if err != nil {
		return err
	}
	return nil
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.cmds[name] = f
}

func feeds(s *state, cmd command) error {
	if len(cmd.Args) != 0 {
		return fmt.Errorf("usage: %s", cmd.Name)
	}
	feeds, err := s.db.ReturnFeeds(context.Background())
	if err != nil {
		return err
	}
	for _, feed := range feeds {
		fmt.Printf("Feed name: %+v, URL: %+v, User Name: %+v\n", feed.Name, feed.Url, feed.Name_2)
	}
	return nil

}

func hanlderAgg(s *state, t time.Duration) error {
	fmt.Println("Collecting feed every " + t.String())
	ticker := time.NewTicker(t)
	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}
	return nil

}

func handlerLogin(s *state, cmd command) error {

	if len(cmd.Args) < 1 {
		return fmt.Errorf("username is required")
	}

	user, err := s.db.GetUser(context.Background(), cmd.Args[0])
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("user does not exist")
		}
		return fmt.Errorf("Error: %w", err)
	}

	err = s.cfg.SetUser(user.Name)
	if err != nil {
		return fmt.Errorf("Something went wrong with setting the user: %w", err)
	}
	fmt.Println("Username set to", cmd.Args[0])
	return nil
}

func register(s *state, cmd command) error {
	if len(cmd.Args) < 1 {
		return fmt.Errorf("name is required")
	}
	user, err := s.db.CreateUser(
		context.Background(),
		database.CreateUserParams{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Name:      cmd.Args[0],
		},
	)

	if err != nil {
		if strings.Contains(err.Error(), "unique constraint") {
			return fmt.Errorf("user already exists.")
		}
		return err
	}
	fmt.Println(user)
	err = s.cfg.SetUser(cmd.Args[0])
	if err != nil {
		return fmt.Errorf("something went wrong with setting the user: %w", err)
	}
	fmt.Println("Username set to", user.Name)

	return nil
}

func reset(s *state, cmd command) error {
	err := s.db.RemoveUsers(context.Background())
	if err != nil {
		return err
	}
	return nil
}

func users(s *state, cmd command) error {
	names, err := s.db.ReturnUsers(context.Background())
	if err != nil {
		return err
	}
	whom := s.cfg.CurrentName
	for _, name := range names {
		if name == whom {
			fmt.Println("* " + name + " (current)")
		} else {
			fmt.Println("* " + name)
		}
	}
	return nil
}

func agg(s *state, cmd command) error {
	text := cmd.Args[0]
	length, err := time.ParseDuration(text)
	if err != nil {
		return err
	}
	err = hanlderAgg(s, length)
	if err != nil {
		return err
	}
	return nil
}

func addFeed(s *state, cmd command, user database.User) error {
	if len(cmd.Args) < 2 {
		return fmt.Errorf("Missing information. 2 arguments required.")
	}
	name := cmd.Args[0]
	url := cmd.Args[1]
	record, err := s.db.AddFeed(
		context.Background(),
		database.AddFeedParams{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Name:      name,
			Url:       url,
			UserID:    user.ID,
		},
	)
	if err != nil {
		return err
	}

	follow, err := s.db.CreateFeedFollow(
		context.Background(),
		database.CreateFeedFollowParams{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			UserID:    record.UserID,
			FeedID:    record.ID,
		},
	)

	fmt.Println(record)
	fmt.Println(follow)

	return nil

}

func follow(s *state, cmd command, user database.User) error {
	if len(cmd.Args) < 1 {
		return fmt.Errorf("Missing information. Argument required.")
	}
	feed_id, err := s.db.GetFeedId(context.Background(), cmd.Args[0])
	if err != nil {
		return err
	}
	query, err := s.db.CreateFeedFollow(
		context.Background(),
		database.CreateFeedFollowParams{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			UserID:    user.ID,
			FeedID:    feed_id,
		},
	)
	fmt.Println(query)
	return nil

}

func following(s *state, cmd command, user database.User) error {
	query, err := s.db.GetFeedFollowsForUser(context.Background(), s.cfg.CurrentName)
	if err != nil {
		return err
	}
	fmt.Println(query)

	return nil
}

func middlewareLoggedIn(
	handler func(s *state, cmd command, user database.User) error,
) func(*state, command) error {
	return func(s *state, cmd command) error {
		user, err := s.db.GetUser(context.Background(), s.cfg.CurrentName)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("user does not exist")
			}
			return fmt.Errorf("Error: %w", err)
		}

		return handler(s, cmd, user)
	}

}

func unFollow(s *state, cmd command, user database.User) error {
	if len(cmd.Args) < 1 {
		return fmt.Errorf("Missing information. Argument required.")
	}
	feed_id, err := s.db.GetFeedId(context.Background(), cmd.Args[0])
	if err != nil {
		return err
	}
	query, err := s.db.RemoveFollow(
		context.Background(),
		database.RemoveFollowParams{
			UserID: user.ID,
			FeedID: feed_id,
		},
	)
	fmt.Println(query)
	return nil

}

func scrapeFeeds(s *state) error {
	query, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}
	err = s.db.MarkFeedFetched(context.Background(), query.ID)
	if err != nil {
		return err
	}

	rss, err := fetchFeed(context.Background(), query.Url)
	if err != nil {
		return nil
	}
	for _, item := range rss.Channel.Item {
		s.db.AddPost(context.Background(), database.AddPostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Title:       item.Title,
			Url:         item.Link,
			Description: item.Description,
			PublishedAt: item.PubDate,
			FeedID:      query.ID,
		},
		)
	}

	return nil
}

func browse(s *state, cmd command, user database.User) error {
	var count int

	if len(cmd.Args) < 1 {
		count = 2
	} else {
		numStr := cmd.Args[0]
		count0, err := strconv.Atoi(numStr)
		if err != nil {
			return err
		}
		count = count0
	}
	count32 := int32(count)
	query, err := s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  count32,
	},
	)
	if err != nil {
		return err
	}
	fmt.Println(query)

	return nil
}
