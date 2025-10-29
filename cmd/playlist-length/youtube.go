package main

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"sync"
	"time"
)

func getPlaylistLength(playlistID, apiKey string) (time.Duration, error) {
	api := base(apiKey)

	videoIDs := make(chan string, 100)
	playlistErrs := getVideoIDs(api, playlistID, videoIDs)

	videoDurations := make(chan time.Duration, 100)
	videoErrs := getVideoDurations(api, videoIDs, videoDurations)

	var playlistDuration time.Duration
	for videoDuration := range videoDurations {
		playlistDuration += videoDuration
	}

	select {
	case err := <-playlistErrs:
		return 0, err
	case err := <-videoErrs:
		return 0, err
	default:
	}

	return playlistDuration, nil
}

type APIResponse struct {
	NextPageToken *string `json:"nextPageToken"`
	Items         []struct {
		ContentDetails map[string]any `json:"contentDetails"`
	} `json:"items"`
}

func (r *APIResponse) getDetail(key string) []any {
	details := []any{}
	for _, item := range r.Items {
		if detail, ok := item.ContentDetails[key]; ok {
			details = append(details, detail)
		}
	}
	return details
}

func getVideoIDs(api Request, playlistID string, out chan<- string) <-chan error {
	errch := make(chan error, 1)

	go func() {
		defer close(out)

		search := api.playlistSearch(playlistID)

		for {
			response, err := search.get(context.Background())
			if err != nil {
				errch <- err
				return
			}

			for _, videoID := range response.getDetail("videoId") {
				out <- videoID.(string)
			}

			if response.NextPageToken != nil {
				search = search.nextPage(*response.NextPageToken)
			} else {
				return
			}
		}
	}()

	return errch
}

func getVideoDurations(
	api Request,
	in <-chan string,
	out chan<- time.Duration,
) <-chan error {
	errch := make(chan error, 1)
	wg := sync.WaitGroup{}
	ctx, cancel := context.WithCancel(context.Background())

	processIDs := func(ids []string) {
		defer wg.Done()
		response, err := api.videoSearch(ids...).get(ctx)
		if err != nil {
			if !errors.Is(err, context.Canceled) {
				cancel()
				errch <- err
			}
			return
		}
		for _, duration := range response.getDetail("duration") {
			out <- parseISO8601(duration.(string))
		}
	}

	go func() {
		defer close(out)
		ids := []string{}

	outer:
		for {
			select {
			case <-ctx.Done():
				return
			case id, ok := <-in:
				if ok {
					ids = append(ids, id)
				}
				if len(ids) == 50 || (!ok && len(ids) > 0) {
					wg.Add(1)
					go processIDs(ids)
					ids = []string{}
				}
				if !ok {
					break outer
				}
			}
		}
		wg.Wait()
	}()

	return errch
}

func getPlaylistID(playlistURL string) (string, error) {
	invalidURL := errors.New("invalid playlist URL")

	u, err := url.Parse(playlistURL)
	if err != nil || u.Hostname() != "www.youtube.com" {
		return "", invalidURL
	}

	q := u.Query()
	if !q.Has("list") {
		return "", invalidURL
	}

	return q.Get("list"), nil
}

func parseISO8601(stamp string) time.Duration {
	start := 0
	var duration time.Duration

	for i, r := range stamp {
		switch r {
		case 'P', 'T':
			start = i + 1
		case 'D':
			days, _ := strconv.Atoi(stamp[start:i])
			duration += time.Duration(days*24) * time.Hour
			start = i + 1
		case 'H':
			hours, _ := strconv.Atoi(stamp[start:i])
			duration += time.Duration(hours) * time.Hour
			start = i + 1
		case 'M':
			minutes, _ := strconv.Atoi(stamp[start:i])
			duration += time.Duration(minutes) * time.Minute
			start = i + 1
		case 'S':
			seconds, _ := strconv.Atoi(stamp[start:i])
			duration += time.Duration(seconds) * time.Second
			start = i + 1
		}
	}

	return duration
}
