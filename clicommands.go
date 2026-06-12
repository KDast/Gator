package main

import (
	"Gator/internal/database"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
)

type commands struct {
	cmdmap map[string]func(*state, command) error
}
type command struct {
	name string
	args []string
}

func handlerbrowse(s *state, cmd command) error {

	var limit int32

	if len(cmd.args) < 1 || cmd.args[0] == "0" || cmd.args[0] == "" {
		limit = 2
	} else {
		limit64, err := strconv.ParseInt(cmd.args[0], 10, 32)
		if err != nil {
			fmt.Println("Please enter a number only")
			return err
		}
		limit = int32(limit64)
	}
	posts, err := s.db.GetPost(context.Background(), limit)
	if err != nil {
		return err
	}

	for _, post := range posts {
		fmt.Printf("Post Title: %q\n, ", post.Title)
		fmt.Printf("Content:%q\n", post.Description.String)
		fmt.Print("\n----------\n")
	}
	return nil

}

func handlerunfollow(s *state, cmd command, user database.User) error {
	return s.db.DeleteUserFollow(context.Background(), database.DeleteUserFollowParams{
		Name: user.Name,
		Url:  cmd.args[0],
	})

}

func handlerfollows(s *state, cmd command) error {

	following, err := s.db.GetFeedFollowsForUser(context.Background(), s.cfg.Current_User_Name)
	if err != nil {
		return err
	}

	for _, f := range following {
		fmt.Printf("%v", f.FeedName)
		fmt.Printf("%v", f.UserName)
	}

	return nil
}
func handlerfollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("please enter a url.")
	}

	followurl := cmd.args[0]

	creatorid_of_url, err := s.db.GetUserfeedidFromURL(context.Background(), followurl)
	if err != nil {
		return err
	}
	fmt.Printf("%v", creatorid_of_url)

	feeds_id := creatorid_of_url.FeedID

	feedfollowtable, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		FeedsID:   feeds_id,
		UsersID:   user.ID,
	})
	if err != nil {
		return err
	}

	fmt.Printf("feed id %v", feedfollowtable.FeedName)
	fmt.Printf("user id %v", feedfollowtable.UserName)

	return nil
}

func handlerfeeds(s *state, cmd command) error {
	feedstable, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return err
	}

	for _, feed := range feedstable {
		user_name, err := s.db.GetUserName(context.Background(), feed.UserID)
		if err != nil {
			return err
		}

		fmt.Printf("%v", feed.Name)
		fmt.Printf("%v", feed.Url)
		fmt.Printf("%v", user_name)

	}

	return nil

}
func handleraddfeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 2 {
		return fmt.Errorf("please enter a url.")
	}
	feedname := cmd.args[0]

	feedurl := cmd.args[1]

	newfeed, err := s.db.CreateFeedTable(context.Background(), database.CreateFeedTableParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      feedname,
		Url:       feedurl,
		UserID:    user.ID,
	})
	if err != nil {
		return err
	}

	cmd_handlerfollowarg := command{
		name: cmd.name,
		args: cmd.args[1:],
	}

	fmt.Printf("%v", newfeed.Name)
	err2 := handlerfollow(s, cmd_handlerfollowarg, user)
	if err2 != nil {
		return err2
	}
	return nil

}

func handlerAgg(s *state, cmd command) error {
	timeBetweenRequests, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return err
	}

	ticker := time.NewTicker(timeBetweenRequests)
	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}

}

func handlerUsers(s *state, cmd command) error {
	userlist, err := s.db.Getusers(context.Background())
	if err != nil {
		return fmt.Errorf("couldn't access users table: %w", err)
	}
	for _, user := range userlist {
		if user.Name == s.cfg.Current_User_Name {
			fmt.Printf("%v (current)\n", user.Name)
		} else {
			fmt.Printf("%v\n", user.Name)
		}
	}

	return nil
}

func handlerReset(s *state, cmd command) error {
	err := s.db.Reset(context.Background())
	if err != nil {
		return fmt.Errorf("couldn't delete users table: %w", err)
	}
	return nil

}

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("the login handler expects a single argument, the username.")
	}
	name := cmd.args[0]

	user, err1 := s.db.GetUser(context.Background(), name)
	if err1 != nil {
		return fmt.Errorf("name does not exist")
	}

	err := s.cfg.SetUser(user.Name)
	if err != nil {
		return err
	}

	fmt.Printf("username has been set to %v", name)
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("please enter a name")
	}
	name := cmd.args[0]

	_, err1 := s.db.GetUser(context.Background(), name)
	if err1 == nil {
		return fmt.Errorf("name is taken")
	}
	newuser, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      name,
	})

	if err != nil {
		return fmt.Errorf("could not register user: %w", err)
	}
	s.cfg.SetUser(newuser.Name)

	return nil

}

func (c *commands) run(s *state, cmd command) error {
	if f, ok := c.cmdmap[cmd.name]; !ok {
		return errors.New("command does not exist")
	} else {
		return f(s, cmd)
	}

}

func (c *commands) register(name string, f func(*state, command) error) {
	if _, ok := c.cmdmap[name]; ok {
		fmt.Println("command already existed and has been overwritten")
	}
	c.cmdmap[name] = f
}
func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error { //states that our handler func will be called with these two arguments
		// we inject the third arguments, and return it with the expected signature our command expects
		user, err := s.db.GetUser(context.Background(), s.cfg.Current_User_Name)
		if err != nil {
			return err
		}
		return handler(s, cmd, user)

	}
}

func scrapeFeeds(s *state) error {
	fmt.Print("scrapefeed started\n")

	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}

	err = s.db.MarkFeedFetched(context.Background(), feed.ID)
	if err != nil {
		return err
	}

	feed_content, err := fetchFeed(context.Background(), feed.Url)

	for _, item := range feed_content.Channel.Item {
		pubDate, err := time.Parse(time.RFC1123, item.PubDate)
		if err != nil {
			return err
		}
		err1 := s.db.CreatePost(context.Background(), database.CreatePostParams{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Title:     item.Title,
			Url:       feed.Url,
			Description: sql.NullString{
				String: item.Description,
				Valid:  true,
			},
			PublishedAt: pubDate,
			FeedsID:     feed.ID,
		})

		if err1 != nil {
			if errors.Is(err1, sql.ErrNoRows) {
				return nil
			}
			return err1
		}
	}

	return nil
}
