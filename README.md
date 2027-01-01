# Gator

## Setup Guide

Requirements
 - PostgreSQL
 - Go

Install the program using ```go install```.

Configure a file called ```.gatorconfig.json``` in your root directory with the following schema

```
{"db_url":"URL",
"current_user_name":"NAME"}
```

## Commands

- reset - Resets the database.
- register (username) - Registers a user with the given username and logs them in.
- login (username) - Logs in a preexisting user.
- users - Lists all users, marking the logged in user.
- addfeed (feed_name) (url) - Adds a feed for the logged in user.
- feeds - Lists all added feeds.
- follow (url) - Follows a given feed for the logged in user.
- following - Lists all followed feeds for the logged in user.
- unfollows (url) - Unfollows a feed for the logged in user.
- agg (time_between_requests) - Fetches posts from the provided feeds once every time_between_requests.
- browse (limit) - Lists the most recent posts.

