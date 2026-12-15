package httpapi

import "time"

type User struct {
	ID          int64  `json:"id"`
	Handle      string `json:"handle"`
	DisplayName string `json:"display_name"`
}

type Media struct {
	ID          int64  `json:"id"`
	URL         string `json:"url"`
	ContentType string `json:"content_type"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
}

type Post struct {
	ID         int64      `json:"id"`
	Author     User       `json:"author"`
	Body       string     `json:"body"`
	Media      []Media    `json:"media"`
	CreatedAt  time.Time  `json:"created_at"`
	EditedAt   *time.Time `json:"edited_at"`
	ReplyCount int        `json:"reply_count"`
	Owned      bool       `json:"owned"`
}

type sessionResponse struct {
	User  User   `json:"user"`
	Token string `json:"token"`
}

type meResponse struct {
	User User `json:"user"`
}

type threadsResponse struct {
	Threads    []Post  `json:"threads"`
	NextCursor *string `json:"next_cursor"`
}

type threadResponse struct {
	Thread  Post   `json:"thread"`
	Replies []Post `json:"replies"`
}

type threadPostResponse struct {
	Thread Post `json:"thread"`
}

type replyResponse struct {
	Reply Post `json:"reply"`
}

type mediaResponse struct {
	Media Media `json:"media"`
}

type errorEnvelope struct {
	Error apiError `json:"error"`
}

type apiError struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}
