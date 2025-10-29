package main

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/url"
)

type Request struct {
	u *url.URL
	q url.Values
}

func base(key string) Request {
	u, _ := url.Parse("https://www.googleapis.com/youtube/v3/")
	return Request{
		u: u,
		q: url.Values{
			"key": []string{key},
		},
	}
}

func (r Request) get(ctx context.Context) (APIResponse, error) {
	const errFmt = "API request failed: %w"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.String(), nil)
	if err != nil {
		return APIResponse{}, fmt.Errorf(errFmt, err)
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return APIResponse{}, fmt.Errorf(errFmt, err)
	}

	if res.StatusCode > 299 {
		return APIResponse{}, fmt.Errorf(
			"API request failed with code %d",
			res.StatusCode,
		)
	}

	data := APIResponse{}
	err = json.NewDecoder(res.Body).Decode(&data)
	if err != nil {
		return APIResponse{}, fmt.Errorf(errFmt, err)
	}

	return data, nil
}

func (r Request) String() string {
	r.u.RawQuery = r.q.Encode()
	return r.u.String()
}

func (r Request) playlistSearch(id string) Request {
	r.q = maps.Clone(r.q)
	r.q.Set("part", "ContentDetails")
	r.q.Set("playlistId", id)
	r.q.Set("maxResults", "50")
	r.u = r.u.JoinPath("playlistItems")
	return r
}

func (r Request) videoSearch(ids ...string) Request {
	r.q = maps.Clone(r.q)
	r.q.Set("part", "ContentDetails")
	for _, id := range ids {
		r.q.Add("id", id)
	}
	r.u = r.u.JoinPath("videos")
	return r
}

func (r Request) nextPage(token string) Request {
	r.q = maps.Clone(r.q)
	r.q.Set("pageToken", token)
	return r
}
